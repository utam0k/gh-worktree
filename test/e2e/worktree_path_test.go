package e2e

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestWorktreeBasePath(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	tests := []struct {
		name     string
		config   string // contents of .gh-worktree.yml; no file when empty
		envPath  string // GH_WORKTREE_BASE_PATH; unset when empty
		branch   string
		wantBase string
	}{
		{name: "default", branch: "test-branch", wantBase: ".worktree"},
		{name: "nested branch name", branch: "feature/test-structure", wantBase: ".worktree"},
		{name: "config file", config: "worktree_base_path: .custom-worktrees\n", branch: "test-branch", wantBase: ".custom-worktrees"},
		{name: "environment variable", envPath: ".env-worktrees", branch: "test-branch", wantBase: ".env-worktrees"},
		{name: "environment variable overrides config file", config: "worktree_base_path: .custom-worktrees\n", envPath: ".env-worktrees", branch: "test-branch", wantBase: ".env-worktrees"},
		{name: "invalid config falls back to default", config: "invalid: yaml: content: [", branch: "test-branch", wantBase: ".worktree"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repoDir, baseBranch := newTestRepo(t)
			if tt.config != "" {
				if err := os.WriteFile(filepath.Join(repoDir, ".gh-worktree.yml"), []byte(tt.config), 0644); err != nil {
					t.Fatal(err)
				}
			}
			var env []string
			if tt.envPath != "" {
				env = append(env, "GH_WORKTREE_BASE_PATH="+tt.envPath)
			}

			want := filepath.Join(repoDir, tt.wantBase, "work", tt.branch)
			got := strings.TrimSpace(runIsolated(t, repoDir, env, "new", "-b", baseBranch, "--cd", tt.branch))
			if got != want {
				t.Fatalf("Expected worktree path %s, got %s", want, got)
			}
			if _, err := os.Stat(want); err != nil {
				t.Fatalf("Expected worktree to exist at %s: %v", want, err)
			}

			// list shows paths relative to the top of the repository.
			wantListed := filepath.Join(tt.wantBase, "work", tt.branch)
			list := runIsolated(t, repoDir, env, "list")
			if !strings.Contains(list, "Work Worktrees:") || !strings.Contains(list, wantListed) {
				t.Fatalf("List output doesn't show %s as a work worktree:\n%s", wantListed, list)
			}
		})
	}
}

// newTestRepo creates a repository with one commit in a temporary directory
// and returns its path and current branch.
func newTestRepo(t *testing.T) (string, string) {
	t.Helper()
	repoDir := t.TempDir()
	mustRunInDir(t, repoDir, "git", "init")
	mustRunInDir(t, repoDir, "git", "config", "user.email", "test@example.com")
	mustRunInDir(t, repoDir, "git", "config", "user.name", "Test User")
	mustRunInDir(t, repoDir, "git", "config", "commit.gpgsign", "false")
	mustRunInDir(t, repoDir, "git", "commit", "--allow-empty", "-m", "Initial commit")
	baseBranch := strings.TrimSpace(mustRunInDir(t, repoDir, "git", "rev-parse", "--abbrev-ref", "HEAD"))
	return repoDir, baseBranch
}

// runIsolated runs the built binary in dir and returns its stdout. HOME points
// at an empty directory and GH_WORKTREE_BASE_PATH is cleared, so the
// developer's own configuration does not affect the result.
func runIsolated(t *testing.T, dir string, env []string, args ...string) string {
	t.Helper()
	binaryPath, err := filepath.Abs(binaryName)
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(binaryPath, args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "HOME="+t.TempDir(), "GH_WORKTREE_BASE_PATH=")
	cmd.Env = append(cmd.Env, env...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	stdout, err := cmd.Output()
	if err != nil {
		t.Fatalf("%s %s failed: %v\nstderr:\n%s", binaryName, strings.Join(args, " "), err, stderr.String())
	}
	return string(stdout)
}
