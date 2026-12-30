# Getting started

## Requirements

- git
- [GitHub CLI](https://cli.github.com/), logged in with `gh auth login`

## Install

```sh
gh extension install utam0k/gh-worktree
```

Prebuilt binaries are published for Linux, macOS, Windows, and FreeBSD. Development and testing happen on Linux.

To upgrade later:

```sh
gh extension upgrade worktree
```

## Set up `gw`

Add this line to `~/.zshrc` or `~/.bashrc`:

```sh
eval "$(gh worktree shell-init)"
```

It defines `gw`, which runs `gh worktree` and then changes to the worktree the command led to. `gw` is the one command to remember:

```sh
gw                                             # pick a worktree, or create one
gw 123                                         # PR #123
gw https://github.com/owner/repo/pull/123      # the same, pasted from the browser
gw feature/awesome                             # a branch
```

If there is no worktree yet, `gw` creates it. That includes branches that exist only on a remote, such as one a teammate pushed. For a branch that does not exist, it first shows what it would create, so a typo leaves nothing behind. To go back to the main checkout, name the branch checked out there, usually `gw main`.

Every other command works through `gw` too: `gw sync`, `gw rm`, `gw clean`. Leave out the argument to choose from a list.

The rest of this page uses the full commands, which have more options.

## Check out a pull request

Inside a clone of the repository, run:

```sh
gh worktree pr 123
```

This fetches `refs/pull/123/head` and adds a worktree at `.worktree/pr/pr-123`. No local branch is created. The worktree is a detached checkout of the PR head, and your current checkout is not touched.

Leave out the number to pick from the open PRs. Type to filter by title, branch, author, or number, move with the arrow keys, and press Enter.

```sh
gh worktree pr
```

In a clone of a fork, `gh` looks for the PR in the parent repository. To take it from another repository, name the remote:

```sh
gh worktree pr -r upstream 456
```

The worktree of a PR that does not come from `origin` goes to `.worktree/pr/<remote>/`, here `.worktree/pr/upstream/pr-456`.

New PR worktrees are in [review mode](./review-mode) unless you pass `--no-review`.

## Start a branch

```sh
gh worktree new feature/awesome
gh worktree new -b develop hotfix/urgent
```

The branch starts from the newest default branch, or from the branch given with `-b`. The default branch is fetched first, so your local `main` does not have to be up to date. See [`new`](./commands#new) for the details. The worktree goes to `.worktree/work/<branch>`.

## Use worktrees in scripts

`gh worktree cd` prints the path of a worktree:

```sh
cd "$(gh worktree cd 123)"               # PR #123
cd "$(gh worktree cd feature/awesome)"   # a branch
cd "$(gh worktree cd)"                   # pick from a list
```

`pr` and `new` take `--cd` to print only the path of the worktree they create. Add `--reuse` to get the existing worktree instead of an error when there already is one:

```sh
cd "$(gh worktree pr --reuse --cd 123)"
```

## Where worktrees live

```
<repo>/
└── .worktree/
    ├── pr/
    │   ├── pr-123/              # gh worktree pr 123
    │   └── upstream/
    │       └── pr-456/          # gh worktree pr -r upstream 456
    └── work/
        └── feature/awesome/     # gh worktree new feature/awesome
```

Paths are relative to the top of the main checkout, also when you run gh-worktree inside one of its worktrees. The directory can be changed in the [configuration](./configuration).

## Clean up

```sh
gh worktree remove 123            # one worktree
gh worktree clean --dry-run       # list what clean would remove
gh worktree clean
```

`clean` removes worktrees of PRs that are no longer open and of branches already merged into the default branch, as long as they have no local changes. Branches are kept. See [`clean`](./commands#clean) for the details.
