package git

import (
	"fmt"
	"os/exec"
	"strconv"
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
	return RefExists("refs/heads/" + name)
}

// ValidBranchName reports whether git accepts name for a branch.
func ValidBranchName(name string) bool {
	return exec.Command("git", "check-ref-format", "refs/heads/"+name).Run() == nil
}

// RefExists reports whether there is a ref with this full name.
func RefExists(ref string) bool {
	return exec.Command("git", "show-ref", "--verify", "--quiet", ref).Run() == nil
}

// CommitsMissing returns how many commits of rev are not in from.
func CommitsMissing(from string, rev string) (int, error) {
	output, err := exec.Command("git", "rev-list", "--count", from+".."+rev, "--").Output()
	if err != nil {
		return 0, fmt.Errorf("failed to compare %s and %s: %w", from, rev, err)
	}
	return strconv.Atoi(strings.TrimSpace(string(output)))
}
