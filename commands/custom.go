package commands

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

func runCustomCommand(cmd *cobra.Command, args []string) {
	commandName := args[0]

	// Get custom commands from config
	customCommands := getCustomCommandsList()
	if len(customCommands) == 0 {
		fmt.Println("No custom commands configured")
		fmt.Printf("Edit %s to add custom commands\n", filepath.Join(getConfigPath(), configFile))
		return
	}

	// Find the command
	var targetCommand *CustomCommand
	for _, customCmd := range customCommands {
		if customCmd.Name == commandName {
			targetCommand = &customCmd
			break
		}
	}

	if targetCommand == nil {
		fmt.Printf("Custom command '%s' not found\n", commandName)
		fmt.Println("Available custom commands:")
		for _, cmd := range customCommands {
			fmt.Printf("  %s: %s\n", cmd.Name, cmd.Description)
		}
		return
	}

	// Show progress for custom command execution
	ShowProgress("git", fmt.Sprintf("Running custom command: %s", targetCommand.Name))

	// Execute the script
	fmt.Printf("Description: %s\n", targetCommand.Description)
	fmt.Printf("Script: %s\n\n", targetCommand.Script)

	// Determine shell based on OS
	var shellCmd string
	var shellArgs []string

	if runtime.GOOS == "windows" {
		shellCmd = "powershell"
		shellArgs = []string{"-Command", targetCommand.Script}
	} else {
		shellCmd = "bash"
		shellArgs = []string{"-c", targetCommand.Script}
	}

	// Execute the command
	execCmd := exec.Command(shellCmd, shellArgs...)
	execCmd.Stdout = os.Stdout
	execCmd.Stderr = os.Stderr
	execCmd.Stdin = os.Stdin

	if err := execCmd.Run(); err != nil {
		fmt.Printf("Error executing custom command: %v\n", err)
	}
}

func getCustomCommandsList() []CustomCommand {
	var commands []CustomCommand
	if err := viper.UnmarshalKey("custom_commands", &commands); err != nil {
		return nil
	}
	return commands
}

// GetConfigCommands returns all configuration management commands
func GetCustomCommands() []*cobra.Command {
	return []*cobra.Command{runCmd}
}
