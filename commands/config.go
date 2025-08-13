package commands

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var (
	syncCmd = &cobra.Command{
		Use:   "sync",
		Short: "Syncs configs",
		Run:   syncConfigs,
	}

	showCmd = &cobra.Command{
		Use:   "show",
		Short: "Shows version, envs, cdir, ls -l",
		Run:   showInfo,
	}

	runCmd = &cobra.Command{
		Use:   "run [command]",
		Short: "Run a custom command",
		Args:  cobra.ExactArgs(1),
		Run:   runCustomCommand,
	}
)

const (
	configDir  = ".power"
	configFile = "config.yaml"
)

// UpCommand represents an up command configuration
type UpCommand struct {
	Name    string `yaml:"name"`
	Env     string `yaml:"env"`
	Command string `yaml:"command"`
}

// CustomCommand represents a user-defined command
type CustomCommand struct {
	Name        string `yaml:"name"`
	Description string `yaml:"description"`
	Script      string `yaml:"script"`
}

func init() {
	// Initialize viper configuration
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath(".")
	viper.AddConfigPath("$HOME/.power")
	viper.AddConfigPath("$HOME")

	// Set default values
	viper.SetDefault("version", "1.0.0")
	viper.SetDefault("default_path", getDefaultPath())

	// Create config directory if it doesn't exist
	configPath := getConfigPath()
	if err := os.MkdirAll(configPath, 0755); err != nil {
		fmt.Printf("Error creating config directory: %v\n", err)
	}

	// Load config
	if err := viper.ReadInConfig(); err != nil {
		// Create default config if it doesn't exist
		if _, ok := err.(viper.ConfigFileNotFoundError); ok {
			if err := viper.SafeWriteConfig(); err != nil {
				fmt.Printf("Error writing default config: %v\n", err)
			}
		}
	}

	// Create default config file if it doesn't exist
	createDefaultConfig()
}

func syncConfigs(cmd *cobra.Command, args []string) {
	// Show progress for configuration validation
	ShowProgress("config", "Validating configuration")

	// Validate the config file
	if err := validateConfig(); err != nil {
		fmt.Printf("Configuration validation failed: %v\n", err)
		return
	}

	fmt.Println("Configuration validation successful!")
}

func validateConfig() error {
	// Check if config file exists
	configPath := filepath.Join(getConfigPath(), configFile)
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		return fmt.Errorf("configuration file not found: %s", configPath)
	}

	// Validate shortcuts section
	shortcuts := viper.GetStringMapString("shortcuts")
	if len(shortcuts) == 0 {
		fmt.Println("Warning: No shortcuts configured")
	} else {
		fmt.Printf("Found %d shortcuts\n", len(shortcuts))
	}

	// Validate up section
	var upCommands []UpCommand
	if err := viper.UnmarshalKey("up", &upCommands); err != nil {
		return fmt.Errorf("invalid up section: %v", err)
	}

	if len(upCommands) == 0 {
		fmt.Println("Warning: No up commands configured")
	} else {
		fmt.Printf("Found %d up commands\n", len(upCommands))

		// Validate each up command
		for _, cmd := range upCommands {
			if cmd.Name == "" {
				return fmt.Errorf("up command missing name")
			}
			if cmd.Env == "" {
				return fmt.Errorf("up command '%s' missing env variable", cmd.Name)
			}
			if cmd.Command == "" {
				return fmt.Errorf("up command '%s' missing command", cmd.Name)
			}
		}
	}

	// Validate custom commands section
	var customCommands []CustomCommand
	if err := viper.UnmarshalKey("custom_commands", &customCommands); err != nil {
		return fmt.Errorf("invalid custom_commands section: %v", err)
	}

	if len(customCommands) == 0 {
		fmt.Println("Warning: No custom commands configured")
	} else {
		fmt.Printf("Found %d custom commands\n", len(customCommands))

		// Validate each custom command
		for _, cmd := range customCommands {
			if cmd.Name == "" {
				return fmt.Errorf("custom command missing name")
			}
			if cmd.Description == "" {
				return fmt.Errorf("custom command '%s' missing description", cmd.Name)
			}
			if cmd.Script == "" {
				return fmt.Errorf("custom command '%s' missing script", cmd.Name)
			}
		}
	}

	return nil
}

func listShortcuts() {
	shortcuts := viper.GetStringMapString("shortcuts")
	if len(shortcuts) == 0 {
		fmt.Println("No shortcuts configured")
		return
	}

	fmt.Println("Available shortcuts:")
	for name, path := range shortcuts {
		fmt.Printf("  %s: %s\n", name, path)
	}

	// Also show up commands
	var upCommands []UpCommand
	if err := viper.UnmarshalKey("up", &upCommands); err == nil && len(upCommands) > 0 {
		fmt.Println("\nAvailable up commands:")
		for _, cmd := range upCommands {
			fmt.Printf("  %s: %s (command: %s)\n", cmd.Name, cmd.Env, cmd.Command)
		}
	}

	// Also show custom commands
	customCommands := getCustomCommandsList()
	if len(customCommands) > 0 {
		fmt.Println("\nCustom commands:")
		for _, cmd := range customCommands {
			fmt.Printf("  %s: %s\n", cmd.Name, cmd.Description)
		}
	}
}

func createDefaultConfig() {
	configPath := filepath.Join(getConfigPath(), configFile)
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		file, err := os.Create(configPath)
		if err != nil {
			fmt.Printf("Error creating config file: %v\n", err)
			return
		}
		defer file.Close()

		// Create default config file with examples
		content := `# Power CLI Configuration
# This file contains path shortcuts for the 'jump' command
# and custom commands with shell scripts

# Application version
version: "1.0.0"

# Default path for 'power jump' command (without arguments)
default_path: "~/Projects"

# Default branch for 'power go' command (without arguments)
default_branch: "master"

# Path shortcuts for 'jump' command
shortcuts:
  projects: "~/Projects"
  work: "~/Work"
  temp: "/tmp"
  downloads: "~/Downloads"
  documents: "~/Documents"

# Up command configurations for 'power up' commands
# Format: name, environment variable, shell command that returns the value
up:
  - name: "pip"
    env: "MY_SPECIAL"
    command: "echo 'pip_env_data'"

  - name: "poetry"
    env: "MY_SPECIAL"
    command: "echo 'poetry_env_data'"

  - name: "dock"
    env: "MY_SPECIAL"
    command: "echo 'docker_env_data'"

# Custom commands with shell scripts
# Format: name, description, raw shell script
custom_commands:
  - name: "status"
    description: "Show git status and current branch"
    script: "git status && echo 'Current branch:' && git branch --show-current"

  - name: "update"
    description: "Pull latest changes and update dependencies"
    script: "git pull && echo 'Updating dependencies...' && npm install"

  - name: "clean"
    description: "Clean build artifacts and temporary files"
    script: "rm -rf build/ dist/ node_modules/ .cache/ && echo 'Cleanup complete!'"

  - name: "serve"
    description: "Start development server"
    script: "npm run dev"
`
		file.WriteString(content)
		fmt.Printf("Created default config file: %s\n", configPath)
	}
}

func getConfigPath() string {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return ".power"
	}
	return filepath.Join(homeDir, configDir)
}

// GetConfigCommands returns all configuration management commands
func GetConfigCommands() []*cobra.Command {
	return []*cobra.Command{syncCmd, showCmd}
}
