package commands

import (
	"fmt"
	"time"
)

// ProgressBar represents a progress bar with emoji patterns
type ProgressBar struct {
	pattern []string
	delay   time.Duration
}

// NewProgressBar creates a new progress bar with the given pattern
func NewProgressBar(pattern []string, delay time.Duration) *ProgressBar {
	return &ProgressBar{
		pattern: pattern,
		delay:   delay,
	}
}

// Show displays the progress bar with animation
func (pb *ProgressBar) Show(message string) {
	fmt.Print(message + " ")
	
	for i := 0; i < len(pb.pattern); i++ {
		fmt.Print(pb.pattern[i])
		time.Sleep(pb.delay)
	}
	fmt.Println()
}

// ShowInstant displays the progress bar instantly without animation
func (pb *ProgressBar) ShowInstant(message string) {
	fmt.Print(message + " ")
	for _, emoji := range pb.pattern {
		fmt.Print(emoji)
	}
	fmt.Println()
}

// Predefined progress bar patterns
var (
	// Delete operations
	DeleteProgress = NewProgressBar([]string{"🪄", "...", "💥"}, 200*time.Millisecond)
	DeleteForceProgress = NewProgressBar([]string{"💣", "...", "💥"}, 200*time.Millisecond)
	
	// Navigation operations
	NavigateProgress = NewProgressBar([]string{"🛫", "...", "🛬"}, 200*time.Millisecond)
	NavigateCreateProgress = NewProgressBar([]string{"🛫", ".", "🏗️", ".", "🛬"}, 150*time.Millisecond)
	
	// Environment setup
	EnvSetupProgress = NewProgressBar([]string{"🪄", "...", "🌟"}, 200*time.Millisecond)
	
	// Configuration operations
	ConfigProgress = NewProgressBar([]string{"📖", "...", "👌"}, 200*time.Millisecond)
	
	// Information display
	InfoProgress = NewProgressBar([]string{"🔎"}, 100*time.Millisecond)
	
	// Path navigation
	PathProgress = NewProgressBar([]string{"🗺️"}, 100*time.Millisecond)
	
	// Git operations
	GitProgress = NewProgressBar([]string{"📝", "...", "✅"}, 200*time.Millisecond)
	GitBranchProgress = NewProgressBar([]string{"🌿", "...", "✅"}, 200*time.Millisecond)
)

// ShowProgress displays a progress bar based on operation type
func ShowProgress(operation string, message string) {
	switch operation {
	case "delete":
		DeleteProgress.Show(message)
	case "delete_force":
		DeleteForceProgress.Show(message)
	case "navigate":
		NavigateProgress.Show(message)
	case "navigate_create":
		NavigateCreateProgress.Show(message)
	case "env_setup":
		EnvSetupProgress.Show(message)
	case "config":
		ConfigProgress.Show(message)
	case "info":
		InfoProgress.ShowInstant(message)
	case "path":
		PathProgress.ShowInstant(message)
	case "git":
		GitProgress.Show(message)
	case "git_branch":
		GitBranchProgress.Show(message)
	default:
		fmt.Println(message)
	}
}
