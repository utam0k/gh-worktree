package github

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"

	"github.com/utam0k/gh-worktree/internal/git"
)

func (c *Client) FetchPRWithRepo(prNumber string, repo string, remoteName string) (*PRData, error) {
	// Use gh to fetch the PR metadata including the commit SHA and base info
	args := []string{"pr", "view", prNumber, "--json", "headRefName,headRefOid,baseRefName,url"}
	if repo != "" {
		args = append(args, "--repo", repo)
	}

	cmd := exec.Command("gh", args...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	output, err := cmd.Output()
	if err != nil {
		errMsg := stderr.String()
		if errMsg != "" {
			return nil, fmt.Errorf("failed to get PR information: %s", strings.TrimSpace(errMsg))
		}
		return nil, fmt.Errorf("failed to get PR information: %w", err)
	}

	// Parse the JSON to get the commit SHA and branch info
	var prInfo struct {
		HeadRefOid  string `json:"headRefOid"`
		HeadRefName string `json:"headRefName"`
		BaseRefName string `json:"baseRefName"`
		URL         string `json:"url"`
	}

	if err := json.Unmarshal(output, &prInfo); err != nil {
		return nil, fmt.Errorf("failed to parse PR information: %w", err)
	}

	// refs/pull/<number>/head exists only in the repository the PR was opened
	// against, which in a fork is usually not origin.
	baseRepo := repo
	if baseRepo == "" {
		baseRepo, _, _ = ParsePRURL(prInfo.URL)
	}
	remote := remoteName
	if remote == "" && baseRepo != "" {
		remote, _ = git.FindRemoteForRepo(".", baseRepo)
	}
	if remote == "" {
		remote = git.GuessBaseRemote()
	}

	// Fetch the PR ref using the determined remote
	refSpec := fmt.Sprintf("+refs/pull/%s/head:refs/remotes/%s/pr/%s", prNumber, remote, prNumber)
	fetchCmd := exec.Command("git", "fetch", remote, refSpec)
	var fetchStderr bytes.Buffer
	fetchCmd.Stderr = &fetchStderr

	if err := fetchCmd.Run(); err != nil {
		// If fetch with PR ref fails, try fetching the branch directly
		fetchCmd = exec.Command("git", "fetch", remote, prInfo.HeadRefName)
		fetchCmd.Stderr = &fetchStderr

		if err := fetchCmd.Run(); err != nil {
			errMsg := fetchStderr.String()
			if errMsg != "" {
				return nil, fmt.Errorf("failed to fetch PR: %s", strings.TrimSpace(errMsg))
			}
			return nil, fmt.Errorf("failed to fetch PR: %w", err)
		}
	}

	return &PRData{
		CommitSHA:   prInfo.HeadRefOid,
		RefName:     prInfo.HeadRefName,
		BaseRepo:    baseRepo,
		BaseRefName: prInfo.BaseRefName,
		Remote:      remote,
	}, nil
}
