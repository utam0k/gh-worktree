package git

import (
	"os/exec"
	"path/filepath"
	"strings"
)

// MainRoot returns the top of the main checkout, also when called from inside
// one of its linked worktrees.
func MainRoot() (string, error) {
	output, err := exec.Command("git", "rev-parse", "--show-toplevel", "--git-common-dir").Output()
	if err != nil {
		return "", err
	}
	toplevel, commonDir, _ := strings.Cut(strings.TrimSpace(string(output)), "\n")

	// In the main checkout the common directory is relative (or its own .git).
	// When it is not named .git (bare repositories, submodules), the main
	// checkout cannot be derived from it.
	if !filepath.IsAbs(commonDir) || filepath.Base(commonDir) != ".git" {
		return toplevel, nil
	}
	return filepath.Dir(commonDir), nil
}
