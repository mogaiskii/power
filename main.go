package main

import (
	"fmt"
	"os"

	"power/commands"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "power",
	Short: "Power CLI - A powerful command line tool for development",
	Long: `🚀 Power CLI - A powerful command line tool for development

✨ Features:
  🔧 Git branch management (delete, checkout, create)
  🌟 Environment setup (pip, poetry, docker)
  ⚙️  Configuration management
  🗺️  Directory navigation
  🎯 Custom command execution

💡 Use 'power --help' to see all available commands`,
}

func init() {
	// Add git commands
	for _, cmd := range commands.GetGitCommands() {
		rootCmd.AddCommand(cmd)
	}

	// Add up commands for environment setup
	upCmd := &cobra.Command{
		Use:   "up",
		Short: "Set up development environments",
	}

	for _, cmd := range commands.GetUpCommands() {
		upCmd.AddCommand(cmd)
	}
	rootCmd.AddCommand(upCmd)

	// Add configuration commands
	for _, cmd := range commands.GetConfigCommands() {
		rootCmd.AddCommand(cmd)
	}

	// Add jump commands
	for _, cmd := range commands.GetJumpCommands() {
		rootCmd.AddCommand(cmd)
	}

	// Add mount commands
	for _, cmd := range commands.GetMountCommands() {
		rootCmd.AddCommand(cmd)
	}

	// Add custom commands
	for _, cmd := range commands.GetCustomCommands() {
		rootCmd.AddCommand(cmd)
	}
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
