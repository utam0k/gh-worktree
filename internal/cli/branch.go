package cli

import (
	"fmt"
	"io"

	"github.com/utam0k/gh-worktree/internal/git"
	"github.com/utam0k/gh-worktree/internal/worktree"
)

// openRemoteBranch creates a worktree with a local branch for branch.
func openRemoteBranch(wtManager *worktree.Manager, branch git.RemoteBranch, progress io.Writer) error {
	fetchBranches(progress, branch.Remote, branch.Name)
	fmt.Fprintf(progress, "Opening %s\n", branch)
	return wtManager.CheckoutRemoteBranch(branch)
}

// newBranchBase returns what a new branch called name should start from: the
// newest default branch. The remotes are asked once for both that and whether
// they already have a branch called name, since every connection may make the
// user approve the use of an SSH key. git.RemoteBranches knows the answer to
// the second question afterwards.
func newBranchBase(name string, progress io.Writer) (rev string, label string, err error) {
	if !git.ValidBranchName(name) {
		return "", "", fmt.Errorf("'%s' is not a valid branch name", name)
	}

	local := git.GetDefaultBranch()
	remote, ok := git.DefaultRemoteBranch()
	if !ok {
		return local, local, nil
	}

	fetched := fetchBranches(progress, remote.Remote, remote.Name, name+"*")
	if own := git.GetDefaultRemote(); fetched && own != remote.Remote {
		fetchBranches(progress, own, name+"*")
	}

	if !git.RefExists(remote.Ref()) {
		return local, local, nil
	}
	if git.BranchExists(local) {
		localRef := "refs/heads/" + local
		if behind, err := git.CommitsMissing(localRef, remote.Ref()); err == nil && behind == 0 {
			return local, local, nil
		}
		if ahead, err := git.CommitsMissing(remote.Ref(), localRef); err == nil && ahead > 0 {
			fmt.Fprintf(progress, "Note: the new branch starts from %s, without %d commit(s) that only the local %s has\n", remote, ahead, local)
		}
	}
	return remote.Ref(), remote.String(), nil
}

// fetchBranches reports whether the fetch worked. If not, the user is told and
// can go on with what is there from the last fetch, for example when offline.
func fetchBranches(progress io.Writer, remote string, names ...string) bool {
	fmt.Fprintf(progress, "Fetching from %s...\n", remote)
	if err := git.FetchBranches(remote, names...); err != nil {
		fmt.Fprintf(progress, "Warning: could not fetch from %s, using what was fetched before: %v\n", remote, err)
		return false
	}
	return true
}
