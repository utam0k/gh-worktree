# Commands

A number given as a target means a PR, anything else a branch name. `gh worktree help` prints a summary of all commands, and most commands accept `--help`.

## Go to a worktree

```
gh worktree [<number> | <url> | <branch>]
```

Goes to the worktree for a PR or a branch, and creates it if there is none. Through the `gw` shell function (see [shell-init](#shell-init)) your shell changes to it. Without `gw`, the path is printed.

| Target | What happens |
|---|---|
| a PR number or URL | The PR worktree is opened or created, in [review mode](./review-mode). A URL needs a git remote for its repository. |
| a branch with a worktree | The worktree is opened. The branch checked out in the main checkout leads there. |
| a branch without a worktree | A worktree is created for the branch. |
| a branch that only a remote has | The branch is fetched, and a local branch that tracks it is created with a worktree. If several remotes have it, the list opens to choose one. |
| any other name | The list opens with the name filled in, and offers to create the branch like [`new`](#new). If a remote turns out to have it by now, that one is opened. |
| nothing | The list opens. |

The list shows the main checkout and all worktrees with their last commit. Type to search, or type a new branch name, a PR number or a PR URL. Leaving it with Esc or Ctrl-C exits with status 130.

A branch named like a command, such as `list`, has to be opened with `cd --work` or created with `new`.

## pr

```
gh worktree pr [<number>] [-r <remote>] [--cd] [--reuse] [--no-review]
```

Creates a worktree for a pull request at `<base>/pr/pr-<number>`, or `<base>/pr/<remote>/pr-<number>` with `-r` or when the PR does not come from the default remote. Without `-r`, `gh` picks the repository, which in a clone of a fork is usually the parent.

| Option | Description |
|---|---|
| `-r`, `--remote <name>` | Take the PR from the repository behind this remote. |
| `--cd` | Print only the path of the worktree. Needs a PR number. |
| `--reuse` | If a worktree for the PR exists, use it instead of failing. |
| `--no-review` | Check out the PR head without [review mode](./review-mode). |

Without a number, up to 30 open PRs are listed to pick from. This needs a terminal.

## new

```
gh worktree new [<branch>] [-b <base>] [--cd] [--reuse]
```

Creates a branch and a worktree for it at `<base>/work/<branch>`.

| Option | Description |
|---|---|
| `-b`, `--base <branch>` | Branch to start from, taken as it is without fetching. Defaults to the newest default branch. |
| `--cd` | Print only the path of the worktree. |
| `--reuse` | If a worktree for the branch exists, use it instead of failing. |

Without a branch name, it asks for one. This needs a terminal.

Without `-b`, the default branch is fetched from the remote `gh` takes PRs from: the one set with `gh repo set-default`, otherwise `upstream`, `github`, or `origin`, whichever exists first. The new branch starts from there, or from the local default branch if that already has everything the remote has. If your local default branch has commits of its own and is also behind, the branch starts from the remote and a note says how many commits it lacks. When the fetch fails, for example offline, a warning is printed and the state of the last fetch is used.

If a remote already has a branch with this name, `new` fails. Open that branch with `gh worktree <branch>`, or pass `-b` to create an unrelated one.

## list

```
gh worktree list
```

Alias: `ls`. Lists the PR worktrees and branch worktrees under the base directory.

```
PR Worktrees:
PR         REMOTE     BRANCH               COMMIT          PATH
---        ------     ------               ------          ----
#123       -          (detached)           72d59db         .worktree/pr/pr-123
#456       upstream   (detached)           72d59db         .worktree/pr/upstream/pr-456

Work Worktrees:
BRANCH                         COMMIT          PATH
------                         ------          ----
feature/awesome                72d59db         .worktree/work/feature/awesome
```

## cd

```
gh worktree cd [<target>] [-r <remote>] [--work <branch>]
```

Prints the path of a worktree, for use as `cd "$(gh worktree cd 123)"`.

| Option | Description |
|---|---|
| `-r`, `--remote <name>` | Use the PR worktree for this remote. |
| `--work <branch>` | Treat the target as a branch name, for branches whose names are numbers. |

Without a target, the worktrees are listed to pick from. The list is drawn on stderr, so only the chosen path ends up in `$(...)`. This needs a terminal.

## sync

```
gh worktree sync [<number>] [-r <remote>] [--force]
```

Fetches `refs/pull/<number>/head` again and checks out the new head in the PR's worktree. The PR is fetched from the remote given with `-r`, otherwise from the remote in the worktree's path, otherwise from `origin` (or the first remote).

| Option | Description |
|---|---|
| `-r`, `--remote <name>` | Select the worktree and the remote to fetch from. |
| `--force` | Discard local changes in the worktree. |

Without a number, the PR worktree you are in is updated. Anywhere else you choose one from a list, which needs a terminal.

See [following new commits](./review-mode#following-new-commits) for how this works in review mode.

## remove

```
gh worktree remove [<target>] [-r <remote>] [--work <branch>]
```

Alias: `rm`. Removes a worktree with `git worktree remove`. The branch is kept. Without a target, you choose one from a list, which needs a terminal.

| Option | Description |
|---|---|
| `-r`, `--remote <name>` | Remove the PR worktree for this remote. |
| `--work <branch>` | Treat the target as a branch name. |

A worktree with local changes is not removed. Commit, stash, or discard them first. In review mode, the PR's changes do not count as local changes. If worktrees for the same PR number exist for more than one remote, `remove` and `sync` ask you to pass `-r`.

## clean

```
gh worktree clean [--pr=false] [--work=false] [--dry-run] [-y]
```

Runs `git worktree prune`, then removes:

- PR worktrees whose PR is no longer open, as reported by `gh pr view`,
- branch worktrees whose branch is merged into the default branch, that is, an ancestor of the default branch, either the local one or as last fetched from `origin` or the remote `new` starts from.

Worktrees with local changes are skipped and listed. Branches are kept. A branch merged by squash or rebase is not an ancestor of the default branch, so `clean` does not see it as merged.

| Option | Description |
|---|---|
| `--pr=false` | Leave PR worktrees alone. |
| `--work=false` | Leave branch worktrees alone. |
| `--dry-run` | Only list what would be removed. |
| `-y`, `--yes` | Do not ask for confirmation. Required without a terminal. |

## config

```
gh worktree config
```

Shows the configuration in effect and where it came from. See [configuration](./configuration).

## shell-init

```
eval "$(gh worktree shell-init)"
```

Prints the shell function `gw` for bash and zsh. `gw` passes its arguments to `gh worktree` and sets `GH_WORKTREE_CD_FILE` to a temporary file. A command that leads to a worktree writes the path there, and `gw` changes to it. After `gw rm` of the worktree you are in, that is the main checkout.

## Without a terminal

When stdin is not a terminal, nothing is prompted for: `pr` needs a number, `new` a branch name, `cd` and `remove` a target, `sync` a number unless it runs inside a PR worktree, and `clean` needs `--yes`. `gh worktree <name>` fails for a name that is neither a worktree nor a branch.
