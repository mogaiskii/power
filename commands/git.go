package commands

import (
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/manifoldco/promptui"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var (
	delCmd = &cobra.Command{
		Use:   "del",
		Short: "Delete branch (opens selector of branches)",
		Run:   deleteBranch,
	}

	delForceCmd = &cobra.Command{
		Use:   "del!",
		Short: "Delete branch force (opens selector of branches)",
		Run:   deleteBranchForce,
	}

	goCmd = &cobra.Command{
		Use:   "go [branch]",
		Short: "Checkout to branch (or default branch if none specified)",
		Args:  cobra.MaximumNArgs(1),
		Run:   checkoutBranchOrDefault,
	}

	goCreateCmd = &cobra.Command{
		Use:   "go! [branch]",
		Short: "Checkout to branch or create if not exists",
		Args:  cobra.ExactArgs(1),
		Run:   checkoutOrCreateBranch,
	}

	goMasterCmd = &cobra.Command{
		Use:   "master",
		Short: "Checkout to master branch",
		Run:   checkoutMaster,
	}
)

func init() {
	goCmd.AddCommand(goMasterCmd)
}

func deleteBranch(cmd *cobra.Command, args []string) {
	branches, err := getBranches()
	if err != nil {
		fmt.Printf("Error getting branches: %v\n", err)
		return
	}

	if len(branches) == 0 {
		fmt.Println("No branches found")
		return
	}

	selectedBranch := selectBranch(branches, "Select branch to delete:")
	if selectedBranch == "" {
		return
	}

	// Don't allow deleting current branch
	currentBranch, err := getCurrentBranch()
	if err == nil && currentBranch == selectedBranch {
		fmt.Printf("Cannot delete current branch: %s\n", selectedBranch)
		return
	}

	// Confirm deletion
	prompt := promptui.Prompt{
		Label:     fmt.Sprintf("Are you sure you want to delete branch '%s'", selectedBranch),
		IsConfirm: true,
	}

	if _, err := prompt.Run(); err != nil {
		fmt.Println("Deletion cancelled")
		return
	}

	// Show progress and delete the branch
	ShowProgress("delete", fmt.Sprintf("Deleting branch '%s'", selectedBranch))
	
	deleteCmd := exec.Command("git", "branch", "-d", selectedBranch)
	deleteCmd.Stdout = os.Stdout
	deleteCmd.Stderr = os.Stderr

	if err := deleteCmd.Run(); err != nil {
		fmt.Printf("Error deleting branch: %v\n", err)
	} else {
		fmt.Printf("Branch '%s' deleted successfully\n", selectedBranch)
	}
}

func deleteBranchForce(cmd *cobra.Command, args []string) {
	branches, err := getBranches()
	if err != nil {
		fmt.Printf("Error getting branches: %v\n", err)
		return
	}

	if len(branches) == 0 {
		fmt.Println("No branches found")
		return
	}

	selectedBranch := selectBranch(branches, "Select branch to force delete:")
	if selectedBranch == "" {
		return
	}

	// Don't allow deleting current branch
	currentBranch, err := getCurrentBranch()
	if err == nil && currentBranch == selectedBranch {
		fmt.Printf("Cannot delete current branch: %s\n", selectedBranch)
		return
	}

	// Confirm force deletion
	prompt := promptui.Prompt{
		Label:     fmt.Sprintf("Are you sure you want to FORCE delete branch '%s'", selectedBranch),
		IsConfirm: true,
	}

	if _, err := prompt.Run(); err != nil {
		fmt.Println("Deletion cancelled")
		return
	}

	// Show progress and force delete the branch
	ShowProgress("delete_force", fmt.Sprintf("Force deleting branch '%s'", selectedBranch))
	
	deleteCmd := exec.Command("git", "branch", "-D", selectedBranch)
	deleteCmd.Stdout = os.Stdout
	deleteCmd.Stderr = os.Stderr

	if err := deleteCmd.Run(); err != nil {
		fmt.Printf("Error force deleting branch: %v\n", err)
	} else {
		fmt.Printf("Branch '%s' force deleted successfully\n", selectedBranch)
	}
}

func checkoutBranchOrDefault(cmd *cobra.Command, args []string) {
	if len(args) == 0 {
		// No branch specified, go to default branch
		checkoutDefaultBranch()
		return
	}
	
	// Branch specified, use existing logic
	checkoutBranch(cmd, args)
}

func checkoutBranch(cmd *cobra.Command, args []string) {
	branchName := args[0]
	
	// Check if branch exists
	branches, err := getBranches()
	if err != nil {
		fmt.Printf("Error getting branches: %v\n", err)
		return
	}

	branchExists := false
	for _, branch := range branches {
		if branch == branchName {
			branchExists = true
			break
		}
	}

	if !branchExists {
		fmt.Printf("Branch '%s' does not exist\n", branchName)
		return
	}

	// Show progress and checkout the branch
	ShowProgress("navigate", fmt.Sprintf("Switching to branch '%s'", branchName))
	
	checkoutCmd := exec.Command("git", "checkout", branchName)
	checkoutCmd.Stdout = os.Stdout
	checkoutCmd.Stderr = os.Stderr

	if err := checkoutCmd.Run(); err != nil {
		fmt.Printf("Error checking out branch: %v\n", err)
	} else {
		fmt.Printf("Switched to branch '%s'\n", branchName)
	}
}

func checkoutOrCreateBranch(cmd *cobra.Command, args []string) {
	branchName := args[0]
	
	// First, try to checkout the branch (this will work for existing local and remote branches)
	checkoutCmd := exec.Command("git", "checkout", branchName)
	checkoutCmd.Stdout = os.Stdout
	checkoutCmd.Stderr = os.Stderr

	if err := checkoutCmd.Run(); err != nil {
		// If checkout failed, try to create a new branch
		fmt.Printf("Branch '%s' not found, creating new branch...\n", branchName)
		
		// Show progress for creating and checking out new branch
		ShowProgress("navigate_create", fmt.Sprintf("Creating and switching to new branch '%s'", branchName))
		
		createCmd := exec.Command("git", "checkout", "-b", branchName)
		createCmd.Stdout = os.Stdout
		createCmd.Stderr = os.Stderr

		if err := createCmd.Run(); err != nil {
			fmt.Printf("Error creating and checking out branch: %v\n", err)
		} else {
			fmt.Printf("Created and switched to new branch '%s'\n", branchName)
		}
	} else {
		// Show progress for switching to existing branch
		ShowProgress("navigate", fmt.Sprintf("Switching to existing branch '%s'", branchName))
		fmt.Printf("Switched to existing branch '%s'\n", branchName)
	}
}

func checkoutDefaultBranch() {
	// Get default branch from config, fallback to "master"
	defaultBranch := "master"
	
	// Try to get from viper config
	if viper.IsSet("default_branch") {
		defaultBranch = viper.GetString("default_branch")
	}
	
	// Show progress for switching to default branch
	ShowProgress("navigate", fmt.Sprintf("Switching to default branch: %s", defaultBranch))
	
	checkoutCmd := exec.Command("git", "checkout", defaultBranch)
	checkoutCmd.Stdout = os.Stdout
	checkoutCmd.Stderr = os.Stderr

	if err := checkoutCmd.Run(); err != nil {
		// Try main branch if default branch doesn't exist
		checkoutCmd = exec.Command("git", "checkout", "main")
		checkoutCmd.Stdout = os.Stdout
		checkoutCmd.Stderr = os.Stderr

		if err := checkoutCmd.Run(); err != nil {
			fmt.Printf("Error checking out default branch '%s' or main: %v\n", defaultBranch, err)
		} else {
			fmt.Println("Switched to main branch")
		}
	} else {
		fmt.Printf("Switched to default branch '%s'\n", defaultBranch)
	}
}

func checkoutMaster(cmd *cobra.Command, args []string) {
	checkoutDefaultBranch()
}

func getBranches() ([]string, error) {
	// First, fetch latest remote information
	fetchCmd := exec.Command("git", "fetch", "--quiet")
	fetchCmd.Stderr = os.Stderr
	// We don't care if fetch fails, just continue with what we have
	fetchCmd.Run()

	// Get local branches
	localCmd := exec.Command("git", "branch", "--format=%(refname:short)")
	localOutput, err := localCmd.Output()
	if err != nil {
		return nil, err
	}

	// Get remote branches
	remoteCmd := exec.Command("git", "branch", "-r", "--format=%(refname:short)")
	remoteOutput, err := remoteCmd.Output()
	if err != nil {
		// If remote branches fail, just use local branches
		remoteOutput = []byte("")
	}

	// Combine local and remote branches
	localBranches := strings.Split(strings.TrimSpace(string(localOutput)), "\n")
	remoteBranches := strings.Split(strings.TrimSpace(string(remoteOutput)), "\n")
	
	var result []string
	seen := make(map[string]bool)
	
	// Add local branches first
	for _, branch := range localBranches {
		if branch != "" && !seen[branch] {
			result = append(result, branch)
			seen[branch] = true
		}
	}
	
	// Add remote branches (remove origin/ prefix for display)
	for _, branch := range remoteBranches {
		if branch != "" && !seen[branch] {
			// Remove origin/ prefix for cleaner display
			cleanBranch := strings.TrimPrefix(branch, "origin/")
			if !seen[cleanBranch] {
				result = append(result, cleanBranch)
				seen[cleanBranch] = true
			}
		}
	}

	return result, nil
}

func getCurrentBranch() (string, error) {
	cmd := exec.Command("git", "branch", "--show-current")
	output, err := cmd.Output()
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(output)), nil
}

func selectBranch(branches []string, prompt string) string {
	// Format branches for display
	var items []string
	for i, branch := range branches {
		items = append(items, fmt.Sprintf("%d-%s", i+1, branch))
	}

	selector := promptui.Select{
		Label: prompt,
		Items: items,
	}

	_, result, err := selector.Run()
	if err != nil {
		return ""
	}

	// Extract branch name from selection (remove the number prefix)
	parts := strings.SplitN(result, "-", 2)
	if len(parts) != 2 {
		return ""
	}

	return parts[1]
}

// GetCommands returns all git-related commands
func GetGitCommands() []*cobra.Command {
	return []*cobra.Command{delCmd, delForceCmd, goCmd, goCreateCmd}
}
