package commands

import (
	"fmt"

	"github.com/spf13/cobra"
)

func GetMountCommands() []*cobra.Command {
	return []*cobra.Command{{
		Use:   "mount",
		Short: "Show needed functions for bashrc/etc profile",
		Run:   printMountCommands,
	}}
}

func printMountCommands(cmd *cobra.Command, args []string) {
	const mountCommands = `# 🌠  Add this lines to your shell profile

powerup() {
    local last_line
    last_line="$(power up "$@" | tail -n 1)"
    [[ -n "$last_line" ]] && eval "$last_line"
}

jump() {
    local last_line
    last_line="$(power jump "$@" | tail -n 1)"
    [[ -n "$last_line" ]] && eval "$last_line"
}`
	fmt.Println(mountCommands)
}
