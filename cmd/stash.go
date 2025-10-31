package cmd

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"
)

var stashCmd = &cobra.Command{
	Use:   "stash",
	Short: "Manage git stashes",
	Long: `Manage git stashes with convenient commands.

This command provides easy access to common stash operations:
- list: List all stashes
- show: Show stash contents
- apply: Apply a stash without removing it
- pop: Apply and remove a stash
- drop: Remove a stash
- create: Create a new stash`,
}

var stashListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all stashes",
	Long: `List all available stashes with their indexes and descriptions.

Example:
  githelper stash list`,
	RunE: runStashList,
}

var stashShowCmd = &cobra.Command{
	Use:   "show [index]",
	Short: "Show stash contents",
	Long: `Show the contents of a stash. If no index is provided, shows the most recent stash.

Example:
  githelper stash show
  githelper stash show 0
  githelper stash show 1`,
	RunE: runStashShow,
}

var stashApplyCmd = &cobra.Command{
	Use:   "apply [index]",
	Short: "Apply a stash without removing it",
	Long: `Apply a stash to the working directory without removing it from the stash list.
If no index is provided, applies the most recent stash.

Example:
  githelper stash apply
  githelper stash apply 0`,
	RunE: runStashApply,
}

var stashDropCmd = &cobra.Command{
	Use:   "drop [index]",
	Short: "Remove a stash",
	Long: `Remove a stash from the stash list. This is a destructive operation.
If no index is provided, removes the most recent stash.

Example:
  githelper stash drop
  githelper stash drop 0`,
	RunE: runStashDrop,
}

var stashPopCmd = &cobra.Command{
	Use:   "pop [index]",
	Short: "Apply and remove a stash",
	Long: `Apply a stash to the working directory and remove it from the stash list.
If no index is provided, pops the most recent stash.

Example:
  githelper stash pop
  githelper stash pop 0`,
	RunE: runStashPop,
}

var stashCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a new stash",
	Long: `Create a new stash with uncommitted changes. Optionally include untracked files.

Example:
  githelper stash create
  githelper stash create --include-untracked`,
	RunE: runStashCreate,
}

var (
	stashIncludeUntracked bool
	stashMessage          string
)

func init() {
	rootCmd.AddCommand(stashCmd)
	stashCmd.AddCommand(stashListCmd)
	stashCmd.AddCommand(stashShowCmd)
	stashCmd.AddCommand(stashApplyCmd)
	stashCmd.AddCommand(stashDropCmd)
	stashCmd.AddCommand(stashPopCmd)
	stashCmd.AddCommand(stashCreateCmd)

	stashCreateCmd.Flags().BoolVar(&stashIncludeUntracked, "include-untracked", false, "include untracked files in stash")
	stashCreateCmd.Flags().StringVarP(&stashMessage, "message", "m", "", "stash message")
}

func runStashList(cmd *cobra.Command, args []string) error {
	if err := checkGitRepo(); err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	// Get stash list
	var stdout, stderr bytes.Buffer
	listCmd := exec.CommandContext(ctx, "git", "stash", "list")
	listCmd.Stdout = &stdout
	listCmd.Stderr = &stderr

	if err := listCmd.Run(); err != nil {
		if stderr.Len() > 0 {
			return fmt.Errorf("failed to list stashes: %s", stderr.String())
		}
		return fmt.Errorf("failed to list stashes: %w", err)
	}

	output := stdout.String()
	if strings.TrimSpace(output) == "" {
		fmt.Println("No stashes found.")
		return nil
	}

	// Parse and display stashes
	lines := strings.Split(strings.TrimSpace(output), "\n")
	fmt.Printf("📋 Stashes (%d):\n\n", len(lines))
	for i, line := range lines {
		fmt.Printf("  %d: %s\n", i, line)
	}

	return nil
}

func runStashShow(cmd *cobra.Command, args []string) error {
	if err := checkGitRepo(); err != nil {
		return err
	}

	// Get stash index (default to 0 if not provided)
	stashIndex := "0"
	if len(args) > 0 {
		stashIndex = args[0]
		if !isValidStashIndex(stashIndex) {
			return fmt.Errorf("invalid stash index: %s", stashIndex)
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	// Show stash
	var stdout, stderr bytes.Buffer
	showCmd := exec.CommandContext(ctx, "git", "stash", "show", "-p", fmt.Sprintf("stash@{%s}", stashIndex))
	showCmd.Stdout = &stdout
	showCmd.Stderr = &stderr

	if err := showCmd.Run(); err != nil {
		if stderr.Len() > 0 {
			return fmt.Errorf("failed to show stash: %s", stderr.String())
		}
		return fmt.Errorf("failed to show stash: %w", err)
	}

	output := stdout.String()
	if output == "" {
		return fmt.Errorf("stash %s is empty or does not exist", stashIndex)
	}

	fmt.Println(output)
	return nil
}

func runStashApply(cmd *cobra.Command, args []string) error {
	if err := checkGitRepo(); err != nil {
		return err
	}

	// Check for conflicts before applying
	hasChanges, err := hasUncommittedChanges()
	if err != nil {
		return fmt.Errorf("failed to check working directory: %w", err)
	}
	if hasChanges {
		fmt.Println("⚠️  Warning: You have uncommitted changes.")
		fmt.Println("Applying stash may cause conflicts.")
		if !confirmAction() {
			fmt.Println("❌ Operation cancelled")
			return nil
		}
	}

	// Get stash index (default to 0 if not provided)
	stashIndex := "0"
	if len(args) > 0 {
		stashIndex = args[0]
		if !isValidStashIndex(stashIndex) {
			return fmt.Errorf("invalid stash index: %s", stashIndex)
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	// Apply stash
	var stdout, stderr bytes.Buffer
	applyCmd := exec.CommandContext(ctx, "git", "stash", "apply", fmt.Sprintf("stash@{%s}", stashIndex))
	applyCmd.Stdout = &stdout
	applyCmd.Stderr = &stderr

	if err := applyCmd.Run(); err != nil {
		if stderr.Len() > 0 {
			return fmt.Errorf("failed to apply stash: %s\n%s", stderr.String(), stdout.String())
		}
		return fmt.Errorf("failed to apply stash: %w", err)
	}

	fmt.Printf("✅ Successfully applied stash %s\n", stashIndex)
	if stdout.Len() > 0 {
		fmt.Println(stdout.String())
	}
	return nil
}

func runStashDrop(cmd *cobra.Command, args []string) error {
	if err := checkGitRepo(); err != nil {
		return err
	}

	// Get stash index (default to 0 if not provided)
	stashIndex := "0"
	if len(args) > 0 {
		stashIndex = args[0]
		if !isValidStashIndex(stashIndex) {
			return fmt.Errorf("invalid stash index: %s", stashIndex)
		}
	}

	// Get stash info for confirmation
	stashInfo, err := getStashInfo(stashIndex)
	if err != nil {
		return fmt.Errorf("failed to get stash info: %w", err)
	}

	fmt.Printf("⚠️  This will permanently remove stash %s:\n", stashIndex)
	fmt.Printf("   %s\n\n", stashInfo)
	if !confirmAction() {
		fmt.Println("❌ Operation cancelled")
		return nil
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	// Drop stash
	var stdout, stderr bytes.Buffer
	dropCmd := exec.CommandContext(ctx, "git", "stash", "drop", fmt.Sprintf("stash@{%s}", stashIndex))
	dropCmd.Stdout = &stdout
	dropCmd.Stderr = &stderr

	if err := dropCmd.Run(); err != nil {
		if stderr.Len() > 0 {
			return fmt.Errorf("failed to drop stash: %s", stderr.String())
		}
		return fmt.Errorf("failed to drop stash: %w", err)
	}

	fmt.Printf("✅ Successfully dropped stash %s\n", stashIndex)
	if stdout.Len() > 0 {
		fmt.Println(stdout.String())
	}
	return nil
}

func runStashPop(cmd *cobra.Command, args []string) error {
	if err := checkGitRepo(); err != nil {
		return err
	}

	// Check for conflicts before popping
	hasChanges, err := hasUncommittedChanges()
	if err != nil {
		return fmt.Errorf("failed to check working directory: %w", err)
	}
	if hasChanges {
		fmt.Println("⚠️  Warning: You have uncommitted changes.")
		fmt.Println("Popping stash may cause conflicts.")
		if !confirmAction() {
			fmt.Println("❌ Operation cancelled")
			return nil
		}
	}

	// Get stash index (default to 0 if not provided)
	stashIndex := "0"
	if len(args) > 0 {
		stashIndex = args[0]
		if !isValidStashIndex(stashIndex) {
			return fmt.Errorf("invalid stash index: %s", stashIndex)
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	// Pop stash
	var stdout, stderr bytes.Buffer
	popCmd := exec.CommandContext(ctx, "git", "stash", "pop", fmt.Sprintf("stash@{%s}", stashIndex))
	popCmd.Stdout = &stdout
	popCmd.Stderr = &stderr

	if err := popCmd.Run(); err != nil {
		if stderr.Len() > 0 {
			return fmt.Errorf("failed to pop stash: %s\n%s", stderr.String(), stdout.String())
		}
		return fmt.Errorf("failed to pop stash: %w", err)
	}

	fmt.Printf("✅ Successfully popped stash %s\n", stashIndex)
	if stdout.Len() > 0 {
		fmt.Println(stdout.String())
	}
	return nil
}

func runStashCreate(cmd *cobra.Command, args []string) error {
	if err := checkGitRepo(); err != nil {
		return err
	}

	// Check if there are changes to stash
	hasChanges, err := hasUncommittedChanges()
	if err != nil {
		return fmt.Errorf("failed to check working directory: %w", err)
	}

	// Check for untracked files if --include-untracked is specified
	hasUntracked := false
	if stashIncludeUntracked {
		hasUntracked, err = hasUntrackedFiles()
		if err != nil {
			return fmt.Errorf("failed to check untracked files: %w", err)
		}
	}

	if !hasChanges && !hasUntracked {
		return fmt.Errorf("no changes to stash")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	// Build stash command
	stashArgs := []string{"stash", "push"}
	if stashIncludeUntracked {
		stashArgs = append(stashArgs, "--include-untracked")
	}
	if stashMessage != "" {
		stashArgs = append(stashArgs, "-m", stashMessage)
	}

	var stdout, stderr bytes.Buffer
	stashCmd := exec.CommandContext(ctx, "git", stashArgs...)
	stashCmd.Stdout = &stdout
	stashCmd.Stderr = &stderr

	if err := stashCmd.Run(); err != nil {
		if stderr.Len() > 0 {
			return fmt.Errorf("failed to create stash: %s", stderr.String())
		}
		return fmt.Errorf("failed to create stash: %w", err)
	}

	fmt.Println("✅ Successfully created stash")
	if stdout.Len() > 0 {
		fmt.Println(stdout.String())
	}
	return nil
}

// Helper functions

// isValidStashIndex validates that the stash index is a valid non-negative integer
func isValidStashIndex(index string) bool {
	num, err := strconv.Atoi(index)
	if err != nil {
		return false
	}
	return num >= 0
}

// getStashInfo returns the description of a stash at the given index
func getStashInfo(index string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	// Get all stashes and find the one at the given index
	var stdout, stderr bytes.Buffer
	cmd := exec.CommandContext(ctx, "git", "stash", "list")
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		if stderr.Len() > 0 {
			return "", fmt.Errorf("failed to list stashes: %s", stderr.String())
		}
		return "", fmt.Errorf("failed to list stashes: %w", err)
	}

	lines := strings.Split(strings.TrimSpace(stdout.String()), "\n")
	if len(lines) == 0 || (len(lines) == 1 && strings.TrimSpace(lines[0]) == "") {
		return "", fmt.Errorf("no stashes found")
	}

	idx, err := strconv.Atoi(index)
	if err != nil {
		return "", fmt.Errorf("invalid stash index: %s", index)
	}

	if idx < 0 || idx >= len(lines) {
		return "", fmt.Errorf("stash index %d out of range (0-%d)", idx, len(lines)-1)
	}

	return strings.TrimSpace(lines[idx]), nil
}

// hasUntrackedFiles checks if there are untracked files in the repository
func hasUntrackedFiles() (bool, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	var stdout bytes.Buffer
	cmd := exec.CommandContext(ctx, "git", "ls-files", "--others", "--exclude-standard")
	cmd.Stdout = &stdout

	if err := cmd.Run(); err != nil {
		return false, fmt.Errorf("failed to check untracked files: %w", err)
	}

	return len(strings.TrimSpace(stdout.String())) > 0, nil
}

