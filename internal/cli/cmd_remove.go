package cli

import (
	"fmt"
	"os"
	"strconv"

	"github.com/utam0k/gh-worktree/internal/worktree"
)

func executeRemove() error {
	fs := newFlagSet("remove")

	var remoteName string
	fs.StringVar(&remoteName, "remote", "", "Specify git remote name (e.g., origin, upstream)")
	fs.StringVar(&remoteName, "r", "", "Specify git remote name (e.g., origin, upstream)")

	var workBranch string
	fs.StringVar(&workBranch, "work", "", "Work branch name (optional)")

	var help bool
	fs.BoolVar(&help, "help", false, "Show help")
	fs.BoolVar(&help, "h", false, "Show help")

	if err := parseFlagSet(fs, os.Args[2:]); err != nil {
		return err
	}
	if help {
		printRemoveHelp()
		return nil
	}

	args := fs.Args()
	if workBranch != "" && len(args) > 0 {
		return fmt.Errorf("unexpected argument: %s", args[0])
	}

	if remoteName != "" && workBranch != "" {
		return fmt.Errorf("--remote cannot be used with --work")
	}

	wtManager := worktree.NewManager()

	if workBranch != "" {
		return removeWorkBranch(wtManager, workBranch)
	}

	if len(args) == 0 {
		if !isTerminal() {
			return fmt.Errorf("target required")
		}
		worktrees, err := wtManager.List()
		if err != nil {
			return err
		}
		if len(worktrees) == 0 {
			return fmt.Errorf("no worktrees found")
		}
		wt, err := selectWorktree("Remove a worktree (its branch is kept)", wtManager, worktrees)
		if err != nil {
			return err
		}
		return removeWorktree(wtManager, wt.Path, worktreeName(wt))
	}

	target := args[0]
	if _, err := strconv.Atoi(target); err != nil {
		if remoteName != "" {
			return fmt.Errorf("--remote cannot be used with work branches")
		}
		return removeWorkBranch(wtManager, target)
	}
	prNumber := target

	// Prefer the path from `git worktree list` so config changes don't break removal.
	path, ok, err := lookupPRWorktreePath(wtManager, prNumber, remoteName)
	if err != nil {
		return err
	}
	if !ok {
		if remoteName != "" {
			path = wtManager.GetWorktreePathWithRemote(prNumber, remoteName)
		} else {
			path = wtManager.GetWorktreePath(prNumber)
		}
	}

	label := "PR #" + prNumber
	if remoteName != "" {
		label += " (" + remoteName + ")"
	}
	return removeWorktree(wtManager, path, label)
}

func removeWorkBranch(wtManager *worktree.Manager, branch string) error {
	path, err := findWorkBranchWorktreePath(wtManager, branch)
	if err != nil {
		return err
	}
	return removeWorktree(wtManager, path, "branch "+branch)
}

func removeWorktree(wtManager *worktree.Manager, path string, label string) error {
	inside := currentTop() == path
	if err := wtManager.RemovePath(path); err != nil {
		return err
	}
	fmt.Printf("✓ Successfully removed worktree for %s\n", label)

	// Do not leave the user's shell in a directory that is gone.
	if inside && os.Getenv(cdFileEnv) != "" {
		return enter(wtManager.Root(), true)
	}
	return nil
}

func printRemoveHelp() {
	fmt.Println("Usage: gh worktree remove [target] [-r/--remote <name>] [--work <branch>]")
	fmt.Println()
	fmt.Println("Remove a PR worktree (by number) or a work worktree (by branch name)")
	fmt.Println("Without a target, pick one from a list")
	fmt.Println()
	fmt.Println("Options:")
	fmt.Println("  -r, --remote <name>    Specify git remote name (e.g., origin, upstream)")
	fmt.Println("  --work <branch>        Specify a work branch name explicitly")
	fmt.Println("  -h, --help             Show this help message")
	fmt.Println()
	fmt.Println("Examples:")
	fmt.Println("  gh worktree remove 123              Remove PR #123 worktree")
	fmt.Println("  gh worktree remove -r upstream 123  Remove PR #123 from upstream remote")
	fmt.Println("  gh worktree remove feature/my-branch         Remove worktree for a work branch")
}
