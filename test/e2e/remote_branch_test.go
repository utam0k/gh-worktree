package e2e

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// The local default branch is often out of date, so new branches start from
// the one on the remote.
func TestNewBranchStartsFromNewestDefaultBranch(t *testing.T) {
	repoDir, baseBranch, server := newRepoWithRemote(t, "origin")
	newest := commitOnServer(t, server, baseBranch, "new on the server")

	path, _ := runWithStderr(t, repoDir, "new", "--cd", "topic")
	if got := revParse(t, path, "HEAD"); got != newest {
		t.Errorf("topic starts at %s, want the newest commit %s", got, newest)
	}
	// Tracking origin/main would make "git pull" and "git push" act on it.
	if upstream, err := runInDir(t, path, "git", "rev-parse", "--abbrev-ref", "@{upstream}"); err == nil {
		t.Errorf("topic tracks %s", upstream)
	}

	// Commits that were not pushed yet are included as long as nothing else
	// happened on the remote.
	mustRunInDir(t, repoDir, "git", "merge", "--ff-only", "origin/"+baseBranch)
	mustRunInDir(t, repoDir, "git", "commit", "--allow-empty", "-m", "not pushed")
	path, _ = runWithStderr(t, repoDir, "new", "--cd", "ahead")
	if got, want := revParse(t, path, "HEAD"), revParse(t, repoDir, baseBranch); got != want {
		t.Errorf("ahead starts at %s, want the local %s %s", got, baseBranch, want)
	}

	// Otherwise the remote wins, and the user is told what is missing.
	newest = commitOnServer(t, server, baseBranch, "newer on the server")
	path, stderr := runWithStderr(t, repoDir, "new", "--cd", "diverged")
	if got := revParse(t, path, "HEAD"); got != newest {
		t.Errorf("diverged starts at %s, want %s", got, newest)
	}
	if !strings.Contains(stderr, "without 1 commit(s) that only the local "+baseBranch+" has") {
		t.Errorf("missing commits are not mentioned: %s", stderr)
	}

	if output, err := runInDir(t, repoDir, absBinary(t), "new", "with space"); err == nil || strings.Contains(output, "Fetching") {
		t.Errorf("invalid name: err=%v output=%s", err, output)
	}

	// An explicit base is taken as it is, without asking the remote.
	commitOnServer(t, server, baseBranch, "even newer")
	path, stderr = runWithStderr(t, repoDir, "new", "--cd", "-b", baseBranch, "explicit")
	if got, want := revParse(t, path, "HEAD"), revParse(t, repoDir, baseBranch); got != want {
		t.Errorf("explicit starts at %s, want %s", got, want)
	}
	if stderr != "" {
		t.Errorf("unexpected messages: %s", stderr)
	}
}

// Many clones of forks have an upstream remote that was never fetched.
func TestNewBranchInForkStartsFromUpstream(t *testing.T) {
	repoDir, baseBranch, _ := newRepoWithRemote(t, "origin")
	parent := newServer(t, repoDir)
	newest := commitOnServer(t, parent, baseBranch, "only in the parent")
	mustRunInDir(t, repoDir, "git", "remote", "add", "upstream", parent)

	path, _ := runWithStderr(t, repoDir, "new", "--cd", "topic")
	if got := revParse(t, path, "HEAD"); got != newest {
		t.Errorf("topic starts at %s, want %s from upstream", got, newest)
	}

	// `gh repo set-default` overrides the choice.
	mustRunInDir(t, repoDir, "git", "config", "remote.origin.gh-resolved", "base")
	path, _ = runWithStderr(t, repoDir, "new", "--cd", "from-origin")
	if got, want := revParse(t, path, "HEAD"), revParse(t, repoDir, "origin/"+baseBranch); got != want {
		t.Errorf("from-origin starts at %s, want %s", got, want)
	}
}

func TestNewBranchWithoutConnection(t *testing.T) {
	repoDir, baseBranch, server := newRepoWithRemote(t, "origin")
	newest := commitOnServer(t, server, baseBranch, "fetched before")
	mustRunInDir(t, repoDir, "git", "fetch", "origin")
	mustRunInDir(t, repoDir, "git", "remote", "set-url", "origin", filepath.Join(t.TempDir(), "gone"))

	path, stderr := runWithStderr(t, repoDir, "new", "--cd", "topic")
	if got := revParse(t, path, "HEAD"); got != newest {
		t.Errorf("topic starts at %s, want the last known %s", got, newest)
	}
	if !strings.Contains(stderr, "Warning: could not fetch from origin") {
		t.Errorf("no warning: %s", stderr)
	}
}

func TestGotoBranchOnRemote(t *testing.T) {
	repoDir, baseBranch, server := newRepoWithRemote(t, "origin")
	commitOnServer(t, server, "teammate", "their work")
	mustRunInDir(t, repoDir, "git", "fetch", "origin")
	newest := commitOnServer(t, server, "teammate", "more of their work")

	// A new branch of the same name would have nothing to do with theirs.
	if output, err := runInDir(t, repoDir, absBinary(t), "new", "teammate"); err == nil || !strings.Contains(output, "origin/teammate already exists") {
		t.Errorf("new teammate: err=%v output=%s", err, output)
	}

	path, _ := runWithStderr(t, repoDir, "teammate")
	if want := filepath.Join(repoDir, ".worktree", "work", "teammate"); path != want {
		t.Fatalf("got %q, want %q", path, want)
	}
	if got := revParse(t, path, "HEAD"); got != newest {
		t.Errorf("teammate is at %s, want %s", got, newest)
	}
	if upstream := strings.TrimSpace(mustRunInDir(t, path, "git", "rev-parse", "--abbrev-ref", "@{upstream}")); upstream != "origin/teammate" {
		t.Errorf("teammate tracks %q", upstream)
	}

	// Also if the branch was pushed after the last fetch.
	commitOnServer(t, server, "just-pushed", "brand new")
	if output, err := runInDir(t, repoDir, absBinary(t), "new", "just-pushed"); err == nil || !strings.Contains(output, "origin/just-pushed already exists") {
		t.Errorf("new just-pushed: err=%v output=%s", err, output)
	}

	// refs/remotes/origin/pr/<number> are PR heads that `pr` fetched, not branches.
	mustRunInDir(t, repoDir, "git", "update-ref", "refs/remotes/origin/pr/7", baseBranch)
	if output, err := runInDir(t, repoDir, absBinary(t), "pr/7"); err == nil {
		t.Errorf("pr/7 was taken for a branch: %s", output)
	}
}

func TestPickBranchOnRemote(t *testing.T) {
	if _, err := exec.LookPath("script"); err != nil {
		t.Skip("script not found")
	}
	repoDir, baseBranch, server := newRepoWithRemote(t, "origin")
	commitOnServer(t, server, "release", "stale copy")
	parent := newServer(t, repoDir)
	inParent := commitOnServer(t, parent, "release", "the real release")
	mustRunInDir(t, repoDir, "git", "remote", "add", "upstream", parent)
	mustRunInDir(t, repoDir, "git", "fetch", "--all")

	// Both remotes have the branch, so the user has to choose.
	screen := pick(t, repoDir, "release", "\x1b[B\r")
	for _, want := range []string{"+ Open branch release from origin", "+ Open branch release from upstream"} {
		if !strings.Contains(screen, want) {
			t.Errorf("%q is not offered:\n%s", want, screen)
		}
	}
	if got := revParse(t, repoDir, "release"); got != inParent {
		t.Errorf("release is at %s, want %s from upstream", got, inParent)
	}

	// Offered as new, because nobody fetched since it was pushed.
	theirs := commitOnServer(t, server, "just-pushed", "brand new")
	screen = pick(t, repoDir, "just-pushed", "\r")
	if !strings.Contains(screen, "+ New branch just-pushed from "+baseBranch) {
		t.Errorf("unexpected list:\n%s", screen)
	}
	if count := strings.Count(screen, "Fetching from origin"); count != 1 {
		t.Errorf("origin was asked %d times, want once", count)
	}
	if got := revParse(t, repoDir, "just-pushed"); got != theirs {
		t.Errorf("just-pushed is at %s, want %s from origin", got, theirs)
	}
}

// After new branches start from the remote, the local default branch may stay
// behind for good. clean must still see what has been merged.
func TestCleanUsesDefaultBranchOfRemote(t *testing.T) {
	repoDir, baseBranch, server := newRepoWithRemote(t, "origin")
	path, _ := runWithStderr(t, repoDir, "new", "--cd", "merged")
	mustRunInDir(t, path, "git", "commit", "--allow-empty", "-m", "work")
	mustRunInDir(t, path, "git", "push", server, "merged:"+baseBranch)
	open, _ := runWithStderr(t, repoDir, "new", "--cd", "open")
	mustRunInDir(t, open, "git", "commit", "--allow-empty", "-m", "unfinished work")

	runWithStderr(t, repoDir, "clean", "--yes", "--pr=false")
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Errorf("the merged worktree is still there")
	}
	if _, err := os.Stat(open); err != nil {
		t.Errorf("the unmerged worktree was removed: %v", err)
	}
}

// newRepoWithRemote returns a repository, its branch, and the bare repository
// that the given remote points to.
func newRepoWithRemote(t *testing.T, remote string) (repoDir string, baseBranch string, server string) {
	t.Helper()
	repoDir, baseBranch = newTestRepo(t)
	server = newServer(t, repoDir)
	mustRunInDir(t, repoDir, "git", "remote", "add", remote, server)
	mustRunInDir(t, repoDir, "git", "fetch", remote)
	return repoDir, baseBranch, server
}

func newServer(t *testing.T, repoDir string) string {
	t.Helper()
	server := filepath.Join(t.TempDir(), "repo.git")
	mustRunInDir(t, repoDir, "git", "clone", "--bare", repoDir, server)
	return server
}

// commitOnServer adds a commit to branch in the bare repository, creating the
// branch from its HEAD if needed, and returns the commit.
func commitOnServer(t *testing.T, server string, branch string, message string) string {
	t.Helper()
	parent, err := runInDir(t, server, "git", "rev-parse", "--verify", "--quiet", "refs/heads/"+branch)
	if err != nil {
		parent = revParse(t, server, "HEAD")
	}
	commit := strings.TrimSpace(mustRunInDir(t, server, "git", "-c", "user.name=Server", "-c", "user.email=server@example.com",
		"commit-tree", "-m", message, "-p", strings.TrimSpace(parent), "HEAD^{tree}"))
	mustRunInDir(t, server, "git", "update-ref", "refs/heads/"+branch, commit)
	return commit
}

func revParse(t *testing.T, dir string, rev string) string {
	t.Helper()
	return strings.TrimSpace(mustRunInDir(t, dir, "git", "rev-parse", "--verify", rev))
}

func runWithStderr(t *testing.T, dir string, args ...string) (string, string) {
	t.Helper()
	cmd := exec.Command(absBinary(t), args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "HOME="+t.TempDir(), "GH_WORKTREE_BASE_PATH=")
	var stderr strings.Builder
	cmd.Stderr = &stderr
	stdout, err := cmd.Output()
	if err != nil {
		t.Fatalf("%s failed: %v\n%s", strings.Join(args, " "), err, stderr.String())
	}
	return string(stdout), stderr.String()
}

// pick runs gh-worktree with one argument in a terminal, sends keys once the
// list shows, and returns what was on the screen.
func pick(t *testing.T, dir string, arg string, keys string) string {
	t.Helper()
	cmd := exec.Command("script", "-qec", absBinary(t)+" "+arg, "/dev/null")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "HOME="+t.TempDir(), "GH_WORKTREE_BASE_PATH=")
	stdin, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	var screen strings.Builder
	buf := make([]byte, 4096)
	sent := false
	for {
		n, err := stdout.Read(buf)
		screen.Write(buf[:n])
		if !sent && strings.Contains(screen.String(), " branch "+arg) {
			sent = true
			if _, err := stdin.Write([]byte(keys)); err != nil {
				t.Fatal(err)
			}
		}
		if err != nil {
			break
		}
	}
	if err := cmd.Wait(); err != nil {
		t.Fatalf("%v\n%s", err, screen.String())
	}
	return screen.String()
}
