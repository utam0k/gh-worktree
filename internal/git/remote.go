package git

import (
	"fmt"
	"os/exec"
	"regexp"
	"strings"
)

// GetRemoteURL returns the URL for the specified git remote
func GetRemoteURL(remoteName string) (string, error) {
	if remoteName == "" {
		remoteName = "origin"
	}

	cmd := exec.Command("git", "remote", "get-url", remoteName)
	output, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("failed to get remote URL for %s: %w", remoteName, err)
	}

	return strings.TrimSpace(string(output)), nil
}

// ParseGitHubRepo extracts owner/repo from a GitHub URL
func ParseGitHubRepo(remoteURL string) (string, error) {
	// Remove .git suffix if present
	remoteURL = strings.TrimSuffix(remoteURL, ".git")

	// Handle HTTPS URLs: https://github.com/owner/repo
	httpsRegex := regexp.MustCompile(`https://github\.com/([^/]+)/([^/]+)`)
	if matches := httpsRegex.FindStringSubmatch(remoteURL); len(matches) == 3 {
		return fmt.Sprintf("%s/%s", matches[1], matches[2]), nil
	}

	// Handle SSH URLs: git@github.com:owner/repo
	sshRegex := regexp.MustCompile(`git@github\.com:([^/]+)/([^/]+)`)
	if matches := sshRegex.FindStringSubmatch(remoteURL); len(matches) == 3 {
		return fmt.Sprintf("%s/%s", matches[1], matches[2]), nil
	}

	// Handle SSH URLs with ssh:// prefix: ssh://git@github.com/owner/repo
	sshPrefixRegex := regexp.MustCompile(`ssh://git@github\.com/([^/]+)/([^/]+)`)
	if matches := sshPrefixRegex.FindStringSubmatch(remoteURL); len(matches) == 3 {
		return fmt.Sprintf("%s/%s", matches[1], matches[2]), nil
	}

	return "", fmt.Errorf("could not parse GitHub repository from URL: %s", remoteURL)
}

// GetRepoFromRemote gets the GitHub repository (owner/repo) from a git remote
func GetRepoFromRemote(remoteName string) (string, error) {
	url, err := GetRemoteURL(remoteName)
	if err != nil {
		return "", err
	}

	return ParseGitHubRepo(url)
}

// FindRemoteForRepo returns the remote of the repository at dir that points to
// the given GitHub repository (owner/repo), or "" if there is none. After a
// repository has been renamed, remotes may still use the old name; those are
// recognized if `gh repo set-default` has recorded the new one.
func FindRemoteForRepo(dir string, repo string) (string, error) {
	output, err := exec.Command("git", "-C", dir, "remote").Output()
	if err != nil {
		return "", fmt.Errorf("failed to list remotes: %w", err)
	}
	remotes := strings.Fields(string(output))
	for _, remote := range remotes {
		url, err := exec.Command("git", "-C", dir, "remote", "get-url", remote).Output()
		if err != nil {
			continue
		}
		remoteRepo, err := ParseGitHubRepo(strings.TrimSpace(string(url)))
		if err == nil && strings.EqualFold(remoteRepo, repo) {
			return remote, nil
		}
	}
	for _, remote := range remotes {
		resolved, err := exec.Command("git", "-C", dir, "config", "remote."+remote+".gh-resolved").Output()
		if err == nil && strings.EqualFold(strings.TrimSpace(string(resolved)), repo) {
			return remote, nil
		}
	}
	return "", nil
}

// GuessBaseRemote returns the remote gh takes PRs from: the one recorded by
// `gh repo set-default`, or the first of upstream, github and origin that exists.
func GuessBaseRemote() string {
	output, err := exec.Command("git", "config", "--name-only", "--get-regexp", `^remote\..+\.gh-resolved$`).Output()
	if err == nil {
		name, _, _ := strings.Cut(string(output), "\n")
		return strings.TrimSuffix(strings.TrimPrefix(name, "remote."), ".gh-resolved")
	}
	for _, remote := range []string{"upstream", "github", "origin"} {
		if exec.Command("git", "remote", "get-url", remote).Run() == nil {
			return remote
		}
	}
	return GetDefaultRemote()
}

// GetDefaultRemote returns the default remote (usually origin)
func GetDefaultRemote() string {
	// Check if origin exists
	cmd := exec.Command("git", "remote", "get-url", "origin")
	if err := cmd.Run(); err == nil {
		return "origin"
	}

	// If origin doesn't exist, get the first remote
	cmd = exec.Command("git", "remote")
	output, err := cmd.Output()
	if err != nil {
		return ""
	}

	remotes := strings.Split(strings.TrimSpace(string(output)), "\n")
	if len(remotes) > 0 && remotes[0] != "" {
		return remotes[0]
	}

	return ""
}
