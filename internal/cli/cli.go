package cli

import (
	"fmt"
	"os"
	"strings"
)

func Execute() error {
	if len(os.Args) < 2 {
		if isTerminal() {
			return executeGoto("")
		}
		printUsage()
		return fmt.Errorf("no command specified")
	}

	command := os.Args[1]

	switch command {
	case "pr":
		return executePR()
	case "new":
		return executeNew()
	case "list", "ls":
		return executeList()
	case "clean":
		return executeClean()
	case "remove", "rm":
		return executeRemove()
	case "cd":
		return executeCd()
	case "sync":
		return executeSync()
	case "config":
		return executeConfig()
	case "help", "-h", "--help":
		printUsage()
		return nil
	case "shell-init":
		return executeShellInit()
	default:
		if len(os.Args) > 2 || strings.HasPrefix(command, "-") {
			printUsage()
			return fmt.Errorf("unknown command: %s", command)
		}
		return executeGoto(command)
	}
}

func printUsage() {
	fmt.Println(`gh-worktree - one git worktree per pull request and branch

Usage:
  gh worktree              Pick a worktree, or create one
  gh worktree <pr>         Go to the worktree for a PR, given its number or URL
  gh worktree <branch>     Go to the worktree for a branch
The worktree is created if there is none yet.

To have your shell change to the worktree, add this line to ~/.zshrc or
~/.bashrc and type gw instead of gh worktree, also for the commands below:
  eval "$(gh worktree shell-init)"

Commands (leave out the argument to choose from a list):
  sync [pr-number]         Update a PR worktree to the latest commit of the PR
  remove, rm [target]      Remove a worktree, keep its branch
  clean                    Remove worktrees of closed PRs and merged branches
  list, ls                 List all worktrees

  pr [pr-number]           Create a PR worktree, with options
  new [branch]             Create a branch and its worktree, with options
  cd [target]              Print the path of a worktree
  config                   Show the configuration in effect
  shell-init               Print the gw shell function

Run gh worktree <command> --help for the options of a command.`)
}
