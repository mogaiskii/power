package commands

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var jumpCmd = &cobra.Command{
	Use:   "jump [shortcut]",
	Short: "Move cdir to shortcut path",
	Args:  cobra.MaximumNArgs(1),
	Run:   jumpToPath,
}

func GetJumpCommands() []*cobra.Command {
	return []*cobra.Command{jumpCmd}
}

func jumpToPath(cmd *cobra.Command, args []string) {
	if len(args) == 0 {
		// Jump to default path
		defaultPath := viper.GetString("default_path")
		if defaultPath == "" {
			defaultPath = getDefaultPath()
		}

		if err := changeDirectory(defaultPath); err != nil {
			fmt.Printf("Error changing directory: %v\n", err)
		}
		return
	}

	// Jump to shortcut path
	shortcut := args[0]
	shortcutPath := getShortcutPath(shortcut)

	if shortcutPath == "" {
		fmt.Printf("Shortcut '%s' not found\n", shortcut)
		fmt.Println("Available shortcuts:")
		listShortcuts()
		return
	}

	if err := changeDirectory(shortcutPath); err != nil {
		fmt.Printf("Error changing directory: %v\n", err)
	}
}

func getShortcutPath(shortcut string) string {
	shortcuts := viper.GetStringMapString("shortcuts")
	return shortcuts[shortcut]
}

func changeDirectory(path string) error {
	fmt.Printf("cd %s\n", path)
	return nil
}

func getDefaultPath() string {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "."
	}

	// Try to find common development directories
	devDirs := []string{"Projects", "Development", "Code", "Workspace"}
	for _, dir := range devDirs {
		devPath := filepath.Join(homeDir, dir)
		if _, err := os.Stat(devPath); err == nil {
			return devPath
		}
	}

	return homeDir
}
