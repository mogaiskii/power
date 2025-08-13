package commands

import (
	"fmt"
	"os"
	"os/exec"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

func showInfo(cmd *cobra.Command, args []string) {
	// Show progress for information display
	ShowProgress("info", "Gathering Power CLI Information")

	fmt.Println("=== Power CLI Information ===")

	// Show version
	fmt.Printf("Version: %s\n", viper.GetString("version"))

	// Show current directory
	currentDir, err := os.Getwd()
	if err != nil {
		fmt.Printf("Error getting current directory: %v\n", err)
	} else {
		fmt.Printf("Current Directory: %s\n", currentDir)
	}

	// Show environment info
	fmt.Println("\n=== Environment ===")
	showEnvironmentInfo()

	// Show directory listing
	fmt.Println("\n=== Directory Listing ===")
	showDirectoryListing()

	// Show git status if in git repo
	if isGitRepo() {
		fmt.Println("\n=== Git Status ===")
		showGitStatus()
	}
}

func isGitRepo() bool {
	_, err := os.Stat(".git")
	return err == nil
}

func showEnvironmentInfo() {
	envVars := []string{"PATH", "HOME", "USER", "SHELL", "GOPATH", "PYTHONPATH"}

	for _, envVar := range envVars {
		if value := os.Getenv(envVar); value != "" {
			// Truncate long values
			if len(value) > 100 {
				value = value[:100] + "..."
			}
			fmt.Printf("%s: %s\n", envVar, value)
		}
	}
}

func showDirectoryListing() {
	entries, err := os.ReadDir(".")
	if err != nil {
		fmt.Printf("Error reading directory: %v\n", err)
		return
	}

	for _, entry := range entries {
		info, err := entry.Info()
		if err != nil {
			continue
		}

		mode := info.Mode().String()
		size := info.Size()
		modTime := info.ModTime().Format("Jan 02 15:04")
		name := entry.Name()

		if entry.IsDir() {
			name += "/"
		}

		fmt.Printf("%s %8d %s %s\n", mode, size, modTime, name)
	}
}

func showGitStatus() {
	// Show current branch
	branchCmd := exec.Command("git", "branch", "--show-current")
	if output, err := branchCmd.Output(); err == nil {
		fmt.Printf("Current Branch: %s", string(output))
	}

	// Show status
	statusCmd := exec.Command("git", "status", "--short")
	statusCmd.Stdout = os.Stdout
	statusCmd.Stderr = os.Stderr
	statusCmd.Run()
}
