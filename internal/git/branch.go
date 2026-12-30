package git

import (
	"os/exec"
	"strings"
)

// GetDefaultBranch returns the default branch (main or master)
func GetDefaultBranch() string {
	// Try to get the default branch from origin
	cmd := exec.Command("git", "rev-parse", "--abbrev-ref", "origin/HEAD")
	output, err := cmd.Output()
	if err == nil {
		branch := strings.TrimSpace(string(output))
		// Remove "origin/" prefix
		if strings.HasPrefix(branch, "origin/") {
			return strings.TrimPrefix(branch, "origin/")
		}
	}

	// Check if main exists
	cmd = exec.Command("git", "rev-parse", "--verify", "refs/heads/main")
	if err := cmd.Run(); err == nil {
		return "main"
	}

	// Check if master exists
	cmd = exec.Command("git", "rev-parse", "--verify", "refs/heads/master")
	if err := cmd.Run(); err == nil {
		return "master"
	}

	// Fallback to current branch
	return GetCurrentBranch()
}

// GetCurrentBranch returns the current branch name
func GetCurrentBranch() string {
	cmd := exec.Command("git", "rev-parse", "--abbrev-ref", "HEAD")
	output, err := cmd.Output()
	if err != nil {
		return "main" // Fallback
	}

	return strings.TrimSpace(string(output))
}

// BranchExists reports whether there is a local branch with this name.
func BranchExists(name string) bool {
	return exec.Command("git", "show-ref", "--verify", "--quiet", "refs/heads/"+name).Run() == nil
}
