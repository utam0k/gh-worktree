package main

import (
	"errors"
	"fmt"
	"os"

	"github.com/utam0k/gh-worktree/internal/cli"
	"github.com/utam0k/gh-worktree/internal/ui"
)

func main() {
	err := cli.Execute()
	if errors.Is(err, ui.ErrCancelled) {
		os.Exit(130) // like fzf, and like a program stopped with Ctrl-C
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
