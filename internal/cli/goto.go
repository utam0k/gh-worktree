package cli

import (
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strings"

	"golang.org/x/term"

	"github.com/utam0k/gh-worktree/internal/git"
	"github.com/utam0k/gh-worktree/internal/github"
	"github.com/utam0k/gh-worktree/internal/ui"
	"github.com/utam0k/gh-worktree/internal/worktree"
)

// target is what the user wants to work on: a PR or a branch. The zero value
// means they have not said.
type target struct {
	PR     string // PR number
	Repo   string // owner/repo of the PR, only known when given as a URL
	Branch string
}

var prNumberRegex = regexp.MustCompile(`^#?(\d+)$`)

func parseTarget(s string) target {
	s = strings.TrimSpace(s)
	if repo, number, ok := github.ParsePRURL(s); ok {
		return target{PR: number, Repo: repo}
	}
	if m := prNumberRegex.FindStringSubmatch(s); m != nil {
		return target{PR: m[1]}
	}
	return target{Branch: s}
}

// find returns the worktrees for t.
func (t target) find(worktrees []worktree.WorktreeInfo) []worktree.WorktreeInfo {
	remote := ""
	if t.Repo != "" {
		remote, _ = git.FindRemoteForRepo(".", t.Repo)
	}

	var found []worktree.WorktreeInfo
	for _, wt := range worktrees {
		var matches bool
		switch {
		case t.PR != "":
			matches = wt.Type == "pr" && wt.PRNumber == t.PR && (t.Repo == "" || prRemote(wt) == remote)
		case t.Branch != "":
			matches = wt.Type != "pr" && (wt.Branch == t.Branch || wt.CheckedOut == t.Branch)
		}
		if matches {
			found = append(found, wt)
		}
	}
	return found
}

// prRemote returns the remote the PR in wt comes from.
func prRemote(wt worktree.WorktreeInfo) string {
	if wt.Remote != "" {
		return wt.Remote
	}
	return git.GetDefaultRemote()
}

// exists reports whether t names one thing that can be opened as it is.
func (t target) exists() bool {
	return t.PR != "" || git.BranchExists(t.Branch) || len(git.RemoteBranches(t.Branch)) == 1
}

// executeGoto goes to the worktree for arg and creates it if needed. A new
// branch is only created after the user picks it in the list, so a mistyped
// command does not leave a branch behind.
func executeGoto(arg string) error {
	wtManager := worktree.NewManager()
	worktrees, err := wtManager.All()
	if err != nil {
		return err
	}

	t := parseTarget(arg)
	found := t.find(worktrees)

	var path string
	switch {
	case len(found) == 1:
		path = found[0].Path
	case len(found) == 0 && t.exists():
		path, err = t.open(wtManager)
	case isTerminal():
		path, err = pickOrCreate(wtManager, worktrees, arg)
	case len(found) > 1:
		err = fmt.Errorf("multiple worktrees match %s; use `gh worktree cd` with --remote or --work", arg)
	default:
		err = fmt.Errorf("unknown command or worktree: %s", arg)
	}
	if err != nil {
		return err
	}
	return enter(path, !term.IsTerminal(int(os.Stdout.Fd())))
}

// open creates the worktree for t and returns its path.
func (t target) open(wtManager *worktree.Manager) (string, error) {
	if t.PR != "" {
		if t.Repo != "" {
			remote, err := git.FindRemoteForRepo(".", t.Repo)
			if err != nil {
				return "", err
			}
			if remote == "" {
				return "", fmt.Errorf("no git remote points to %s", t.Repo)
			}
		}
		return createPRWorktree(wtManager, t.PR, t.Repo, "", true, os.Stderr)
	}

	path := wtManager.GetWorkBranchPath(t.Branch)
	if git.BranchExists(t.Branch) {
		return path, wtManager.CheckoutWorkBranch(t.Branch)
	}
	if remotes := git.RemoteBranches(t.Branch); len(remotes) == 1 {
		return path, openRemoteBranch(wtManager, remotes[0], os.Stderr)
	}

	base, label, err := newBranchBase(t.Branch, os.Stderr)
	if err != nil {
		return "", err
	}
	switch remotes := git.RemoteBranches(t.Branch); len(remotes) {
	case 0:
		fmt.Fprintf(os.Stderr, "Creating branch %s from %s\n", t.Branch, label)
		return path, wtManager.CreateWorkBranch(t.Branch, base)
	case 1:
		fmt.Fprintf(os.Stderr, "%s already exists; opening it instead of creating a new branch\n", remotes[0])
		return path, wtManager.CheckoutRemoteBranch(remotes[0])
	default:
		return "", fmt.Errorf("%s and %s both exist; run `gh worktree %s` to choose one", remotes[0], remotes[1], t.Branch)
	}
}

// pickOrCreate lists the worktrees, and below them what can be created from
// the text typed so far. It returns the path of the chosen worktree.
func pickOrCreate(wtManager *worktree.Manager, worktrees []worktree.WorktreeInfo, query string) (string, error) {
	type action func() (string, error)

	var items []ui.Item[action]
	for _, item := range worktreeItems(wtManager, worktrees) {
		path := item.Value.Path
		items = append(items, ui.Item[action]{Label: item.Label, Search: item.Search, Value: func() (string, error) {
			return path, nil
		}})
	}
	items = append(items, ui.Item[action]{Label: "+ Review an open pull request…", Search: "review open pull request pr", Value: func() (string, error) {
		number, err := selectPRWithRepo("")
		if err != nil {
			return "", err
		}
		selected := target{PR: number}
		if found := selected.find(worktrees); len(found) == 1 {
			return found[0].Path, nil
		}
		return selected.open(wtManager)
	}})

	base := git.GetDefaultBranch()
	create := func(query string) []ui.Item[action] {
		t := parseTarget(query)
		if t == (target{}) || strings.ContainsAny(t.Branch, " \t") || len(t.find(worktrees)) > 0 {
			return nil
		}
		open := func() (string, error) { return t.open(wtManager) }
		if t.PR != "" {
			return []ui.Item[action]{{Label: fmt.Sprintf("+ Review PR #%s", t.PR), Value: open}}
		}
		if git.BranchExists(t.Branch) {
			return []ui.Item[action]{{Label: fmt.Sprintf("+ Open branch %s", t.Branch), Value: open}}
		}
		var items []ui.Item[action]
		for _, branch := range git.RemoteBranches(t.Branch) {
			label := fmt.Sprintf("+ Open branch %s from %s", branch.Name, branch.Remote)
			items = append(items, ui.Item[action]{Label: label, Value: func() (string, error) {
				return wtManager.GetWorkBranchPath(branch.Name), openRemoteBranch(wtManager, branch, os.Stderr)
			}})
		}
		if len(items) == 0 {
			items = append(items, ui.Item[action]{Label: fmt.Sprintf("+ New branch %s from %s", t.Branch, base), Value: open})
		}
		return items
	}

	chosen, err := ui.Pick("Go to a worktree, or type a new branch name, PR number or PR URL", query, items, create)
	if err != nil {
		return "", err
	}
	return chosen()
}

// selectWorktree lets the user choose one of worktrees.
func selectWorktree(title string, wtManager *worktree.Manager, worktrees []worktree.WorktreeInfo) (worktree.WorktreeInfo, error) {
	return ui.Pick(title, "", worktreeItems(wtManager, worktrees), nil)
}

func worktreeItems(wtManager *worktree.Manager, worktrees []worktree.WorktreeInfo) []ui.Item[worktree.WorktreeInfo] {
	names := make([]string, len(worktrees))
	width := 0
	for i, wt := range worktrees {
		names[i] = worktreeName(wt)
		width = max(width, len(names[i]))
	}
	width = min(width, 45)

	summaries := wtManager.Summaries(worktrees)
	items := make([]ui.Item[worktree.WorktreeInfo], len(worktrees))
	for i, wt := range worktrees {
		items[i] = ui.Item[worktree.WorktreeInfo]{
			Label:  fmt.Sprintf("%-*s  %s", width, names[i], summaries[i]),
			Search: names[i] + " " + summaries[i],
			Value:  wt,
		}
	}
	return items
}

func worktreeName(wt worktree.WorktreeInfo) string {
	switch wt.Type {
	case "main":
		if wt.CheckedOut == "" {
			return "(main checkout)"
		}
		return wt.CheckedOut + " (main checkout)"
	case "pr":
		if wt.Remote != "" {
			return fmt.Sprintf("#%s %s", wt.PRNumber, wt.Remote)
		}
		return "#" + wt.PRNumber
	}
	if wt.CheckedOut != "" && wt.CheckedOut != wt.Branch {
		return fmt.Sprintf("%s (on %s)", wt.Branch, wt.CheckedOut)
	}
	return wt.Branch
}

// currentTop returns the top of the checkout the command runs in, or "".
func currentTop() string {
	output, err := exec.Command("git", "rev-parse", "--show-toplevel").Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(output))
}
