package e2e

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestGotoBranch(t *testing.T) {
	repoDir, baseBranch := newTestRepo(t)
	mustRunInDir(t, repoDir, "git", "branch", "existing")
	existing := filepath.Join(repoDir, ".worktree", "work", "existing")

	// The first call creates the worktree, the second finds it.
	for range 2 {
		if got := runIsolated(t, repoDir, nil, "existing"); got != existing {
			t.Fatalf("got %q, want %q", got, existing)
		}
	}

	// From inside a worktree, others are created next to it, not below it.
	nested := runIsolated(t, existing, nil, "new", "--cd", "second")
	if want := filepath.Join(repoDir, ".worktree", "work", "second"); nested != want {
		t.Errorf("new inside a worktree: got %q, want %q", nested, want)
	}

	// The branch of the main checkout leads back to it.
	if got := runIsolated(t, existing, nil, baseBranch); got != repoDir {
		t.Errorf("got %q, want the main checkout %q", got, repoDir)
	}

	// A worktree is also found by the branch checked out in it now.
	mustRunInDir(t, existing, "git", "switch", "-c", "renamed")
	if got := runIsolated(t, repoDir, nil, "renamed"); got != existing {
		t.Errorf("got %q, want %q", got, existing)
	}
}

func TestGotoUnknownNameCreatesNothing(t *testing.T) {
	repoDir, _ := newTestRepo(t)
	cmd := exec.Command(absBinary(t), "lsit")
	cmd.Dir = repoDir
	if output, err := cmd.CombinedOutput(); err == nil {
		t.Fatalf("expected an error, got: %s", output)
	}
	if branches := mustRunInDir(t, repoDir, "git", "branch", "--list", "lsit"); branches != "" {
		t.Errorf("branch was created: %s", branches)
	}
}

func TestConfigOfMainCheckoutAppliesInWorktree(t *testing.T) {
	repoDir, _ := newTestRepo(t)
	if err := os.WriteFile(filepath.Join(repoDir, ".gh-worktree.yml"), []byte("worktree_base_path: .wt\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	first := runIsolated(t, repoDir, nil, "new", "--cd", "first")
	want := filepath.Join(repoDir, ".wt", "work", "second")
	if got := runIsolated(t, first, nil, "new", "--cd", "second"); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

// In a clone of a fork, gh resolves PR numbers to the parent repository.
func TestGotoPRInFork(t *testing.T) {
	repoDir, env := newForkWithPR(t, 7)
	want := filepath.Join(repoDir, ".worktree", "pr", "upstream", "pr-7")

	for _, arg := range []string{"7", "#7", "https://github.com/parent/repo/pull/7/files"} {
		if got := runIsolated(t, repoDir, env, arg); got != want {
			t.Fatalf("%s: got %q, want %q", arg, got, want)
		}
	}
	if status := mustRunInDir(t, want, "git", "status", "--porcelain"); !strings.Contains(status, "pr.txt") {
		t.Errorf("expected the PR's changes to show in review mode, got status %q", status)
	}

	// The parent was renamed, but the remote still has the old name.
	mustRunInDir(t, repoDir, "git", "config", "remote.upstream.gh-resolved", "renamed/repo")
	if got := runIsolated(t, repoDir, env, "https://github.com/renamed/repo/pull/7"); got != want {
		t.Errorf("renamed repository: got %q, want %q", got, want)
	}

	// Inside the worktree, sync needs no number.
	output := runIsolated(t, want, env, "sync")
	if !strings.Contains(output, "Synced PR #7") {
		t.Errorf("unexpected sync output: %s", output)
	}
}

func TestGwChangesDirectory(t *testing.T) {
	for _, shell := range []string{"bash", "zsh"} {
		t.Run(shell, func(t *testing.T) {
			if _, err := exec.LookPath(shell); err != nil {
				t.Skipf("%s not found", shell)
			}
			repoDir, _ := newTestRepo(t)
			binDir := t.TempDir()
			writeScript(t, filepath.Join(binDir, "gh"), fmt.Sprintf("[ \"$1\" = worktree ] || exit 1\nshift\nexec %q \"$@\"\n", absBinary(t)))

			// stdin is not a terminal, so nothing can prompt.
			script := `eval "$(gh worktree shell-init)"
gw new 'with space' >/dev/null 2>&1; echo "invalid=$? $PWD"
gw new topic >/dev/null; echo "new=$? $PWD"
gw rm topic >/dev/null; echo "rm=$? $PWD"
gw topic >/dev/null; echo "again=$? $PWD"
gw list >/dev/null; echo "list=$? $PWD"
gw nosuch >/dev/null 2>&1; echo "unknown=$? $PWD"
`
			cmd := exec.Command(shell, "-c", script)
			cmd.Dir = repoDir
			cmd.Env = append(os.Environ(), "HOME="+t.TempDir(), "GH_WORKTREE_BASE_PATH=", "PATH="+binDir+":"+os.Getenv("PATH"))
			output, err := cmd.Output()
			if err != nil {
				t.Fatalf("%v\n%s", err, output)
			}
			topic := filepath.Join(repoDir, ".worktree", "work", "topic")
			want := strings.Join([]string{
				"invalid=1 " + repoDir,
				"new=0 " + topic,
				"rm=0 " + repoDir, // the directory the shell was in is gone
				"again=0 " + topic,
				"list=0 " + topic,
				"unknown=1 " + topic,
			}, "\n") + "\n"
			if string(output) != want {
				t.Errorf("got:\n%swant:\n%s", output, want)
			}
		})
	}
}

// newForkWithPR sets up a clone with the remotes origin (a fork) and upstream
// (its parent), and a PR that exists only in the parent. It returns the clone
// and an environment in which gh answers for that PR.
func newForkWithPR(t *testing.T, number int) (string, []string) {
	t.Helper()
	repoDir, baseBranch := newTestRepo(t)

	// Local directories whose paths parse as GitHub remotes.
	remotes := t.TempDir()
	for name, owner := range map[string]string{"origin": "fork", "upstream": "parent"} {
		path := filepath.Join(remotes, "git@github.com:"+owner, "repo")
		mustRunInDir(t, remotes, "git", "init", "--bare", path)
		mustRunInDir(t, repoDir, "git", "remote", "add", name, path)
		mustRunInDir(t, repoDir, "git", "push", name, baseBranch)
	}

	mustRunInDir(t, repoDir, "git", "switch", "-c", "pr-source")
	if err := os.WriteFile(filepath.Join(repoDir, "pr.txt"), []byte("from the PR\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	mustRunInDir(t, repoDir, "git", "add", "pr.txt")
	mustRunInDir(t, repoDir, "git", "commit", "-m", "Add pr.txt")
	head := strings.TrimSpace(mustRunInDir(t, repoDir, "git", "rev-parse", "HEAD"))
	mustRunInDir(t, repoDir, "git", "push", "upstream", fmt.Sprintf("HEAD:refs/pull/%d/head", number))
	mustRunInDir(t, repoDir, "git", "switch", baseBranch)
	mustRunInDir(t, repoDir, "git", "branch", "-D", "pr-source")

	binDir := t.TempDir()
	writeScript(t, filepath.Join(binDir, "gh"), fmt.Sprintf(
		"echo '{\"headRefName\":\"topic\",\"headRefOid\":\"%s\",\"baseRefName\":\"%s\",\"url\":\"https://github.com/parent/repo/pull/%d\"}'\n",
		head, baseBranch, number))
	return repoDir, []string{"PATH=" + binDir + ":" + os.Getenv("PATH")}
}

func writeScript(t *testing.T, path string, body string) {
	t.Helper()
	if err := os.WriteFile(path, []byte("#!/bin/sh\n"+body), 0o755); err != nil {
		t.Fatal(err)
	}
}

func absBinary(t *testing.T) string {
	t.Helper()
	path, err := filepath.Abs(binaryName)
	if err != nil {
		t.Fatal(err)
	}
	return path
}
