package commands

import (
	"fmt"
	"os/exec"
	"runtime"
	"strings"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

// Environment represents an environment configuration
type Environment struct {
	Name    string `yaml:"name"`
	Env     string `yaml:"env"`
	Command string `yaml:"command"`
}

// setupEnvironment sets up an environment based on configuration
func setupEnvironment(envName string) {
	// Show progress for environment setup
	ShowProgress("env_setup", fmt.Sprintf("Setting up %s environment", envName))

	// Get up commands from config
	var upCommands []Environment
	if err := viper.UnmarshalKey("up", &upCommands); err != nil {
		fmt.Printf("Error reading up commands from config: %v\n", err)
		return
	}

	// Find the up command configuration
	var targetEnv *Environment
	for _, env := range upCommands {
		if env.Name == envName {
			targetEnv = &env
			break
		}
	}

	if targetEnv == nil {
		fmt.Printf("Up command '%s' not found in configuration\n", envName)
		fmt.Println("Available up commands:")
		listUpCommands()
		return
	}

	// Execute the command to get the environment value
	envValue, err := executeCommand(targetEnv.Command)
	if err != nil {
		fmt.Printf("Error executing command '%s': %v\n", targetEnv.Command, err)
		return
	}

	// Trim whitespace from the output
	envValue = strings.TrimSpace(envValue)

	// Print the export command for the user to run
	if runtime.GOOS == "windows" {
		fmt.Printf("set %s=%s\n", targetEnv.Env, envValue)
	} else {
		fmt.Printf("export %s=%s\n", targetEnv.Env, envValue)
	}
}

// executeCommand runs a shell command and returns the output
func executeCommand(command string) (string, error) {
	var shellCmd string
	var shellArgs []string

	if runtime.GOOS == "windows" {
		shellCmd = "powershell"
		shellArgs = []string{"-Command", command}
	} else {
		shellCmd = "bash"
		shellArgs = []string{"-c", command}
	}

	execCmd := exec.Command(shellCmd, shellArgs...)
	output, err := execCmd.Output()
	if err != nil {
		return "", err
	}

	return string(output), nil
}

// listUpCommands shows available up commands from config
func listUpCommands() {
	var upCommands []Environment
	if err := viper.UnmarshalKey("up", &upCommands); err != nil {
		fmt.Println("No up commands configured")
		return
	}

	if len(upCommands) == 0 {
		fmt.Println("No up commands configured")
		return
	}

	for _, env := range upCommands {
		fmt.Printf("  %s: %s (command: %s)\n", env.Name, env.Env, env.Command)
	}
}

// createUpCommand creates a cobra command for a specific up command
func createUpCommand(env Environment) *cobra.Command {
	return &cobra.Command{
		Use:   env.Name,
		Short: fmt.Sprintf("Sets up %s environment", env.Name),
		Run: func(cmd *cobra.Command, args []string) {
			setupEnvironment(env.Name)
		},
	}
}

// GetUpCommands returns all up commands based on configuration
func GetUpCommands() []*cobra.Command {
	var upCommands []Environment
	if err := viper.UnmarshalKey("up", &upCommands); err != nil {
		return []*cobra.Command{}
	}

	var commands []*cobra.Command
	for _, env := range upCommands {
		commands = append(commands, createUpCommand(env))
	}

	return commands
}
