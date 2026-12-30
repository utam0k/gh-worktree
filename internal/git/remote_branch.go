package git

import (
	"bytes"
	"errors"
	"os/exec"
	"regexp"
	"strings"
)

// RemoteBranch is a branch on a remote.
type RemoteBranch struct {
	Remote string
	Name   string
}

func (b RemoteBranch) String() string {
	return b.Remote + "/" + b.Name
}

// Ref returns the ref that holds the branch as of the last fetch.
func (b RemoteBranch) Ref() string {
	return "refs/remotes/" + b.String()
}

// prHeadRegex matches what follows the remote's name in the refs that
// github.Client.FetchPRWithRepo stores PR heads in.
var prHeadRegex = regexp.MustCompile(`^pr/\d+$`)

// RemoteBranches returns the branches called name on all remotes, as of the
// last fetch.
func RemoteBranches(name string) []RemoteBranch {
	if name == "" || prHeadRegex.MatchString(name) {
		return nil
	}
	output, err := exec.Command("git", "remote").Output()
	if err != nil {
		return nil
	}
	var branches []RemoteBranch
	for _, remote := range strings.Fields(string(output)) {
		if branch := (RemoteBranch{Remote: remote, Name: name}); RefExists(branch.Ref()) {
			branches = append(branches, branch)
		}
	}
	return branches
}

// DefaultRemoteBranch returns the default branch of the remote gh takes PRs
// from. It may not have been fetched yet. ok is false if there is no remote.
func DefaultRemoteBranch() (branch RemoteBranch, ok bool) {
	remote := GuessBaseRemote()
	if remote == "" {
		return RemoteBranch{}, false
	}
	// Only the remote that was cloned is sure to have a HEAD here.
	prefix := "refs/remotes/" + remote + "/"
	output, err := exec.Command("git", "symbolic-ref", "--quiet", prefix+"HEAD").Output()
	if name, found := strings.CutPrefix(strings.TrimSpace(string(output)), prefix); err == nil && found {
		return RemoteBranch{Remote: remote, Name: name}, true
	}
	return RemoteBranch{Remote: remote, Name: GetDefaultBranch()}, true
}

// FetchBranches updates the refs of the given branches of remote. A name may
// end in "*". Unlike a plain name, such a pattern may match nothing.
func FetchBranches(remote string, names ...string) error {
	args := []string{"fetch", "--quiet", "--no-tags", remote}
	for _, name := range names {
		args = append(args, "+refs/heads/"+name+":"+RemoteBranch{Remote: remote, Name: name}.Ref())
	}
	cmd := exec.Command("git", args...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		if msg := strings.TrimSpace(stderr.String()); msg != "" {
			return errors.New(msg)
		}
		return err
	}
	return nil
}
