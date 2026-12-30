package cli

import (
	"fmt"
	"os"
)

// cdFileEnv names the file through which the gw shell function learns where to
// go. A process cannot change its parent shell's directory, and using stdout
// for the path would leave no place for prompts and messages.
const cdFileEnv = "GH_WORKTREE_CD_FILE"

// shellInit works in bash and zsh. It avoids a variable named "path", which
// zsh ties to PATH.
const shellInit = `gw() {
  local file dir ret
  file=$(mktemp) || return
  GH_WORKTREE_CD_FILE=$file command gh worktree "$@"
  ret=$?
  dir=$(command cat "$file")
  command rm -f "$file"
  if [ -n "$dir" ]; then
    cd "$dir" || return
  fi
  return $ret
}
`

func executeShellInit() error {
	fmt.Print(shellInit)
	return nil
}

// enter ends a command that leads to a worktree. Under gw the shell changes to
// path. Otherwise path is printed, alone if pathOnly is set.
func enter(path string, pathOnly bool) error {
	if file := os.Getenv(cdFileEnv); file != "" {
		return os.WriteFile(file, []byte(path), 0o600)
	}
	if pathOnly {
		fmt.Print(path)
		return nil
	}
	fmt.Printf("To enter the worktree: cd %s\n", path)
	fmt.Println("To go there directly, use gw (see gh worktree help).")
	return nil
}
