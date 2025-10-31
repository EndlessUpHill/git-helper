package cmd

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/EndlessUphill/git-helper/internal/github"
	"github.com/spf13/cobra"
)

var (
	branchRemote   bool
	branchForce    bool
	branchSwitch   bool
)

var branchCmd = &cobra.Command{
	Use:   "branch",
	Short: "Manage git branches",
	Long: `Manage git branches including cleanup, renaming, comparing, syncing, and protection.

This command provides various utilities for branch management:
- Cleanup merged branches
- Rename branches
- Compare branches
- Sync branches with remote
- Protect branches (GitHub API)
- Create new branches`,
}

var branchCleanupCmd = &cobra.Command{
	Use:   "cleanup",
	Short: "Delete merged branches",
	Long: `Delete branches that have been merged into the main branch.

This command will:
1. Detect the main branch (main/master)
2. List all merged branches
3. Ask for confirmation before deleting

Example:
  githelper branch cleanup
  githelper branch cleanup --remote  # Also delete remote branches`,
	RunE: runBranchCleanup,
}

var branchRenameCmd = &cobra.Command{
	Use:   "rename <old-name> <new-name>",
	Short: "Rename a branch",
	Long: `Rename a local branch and optionally update the remote.

Example:
  githelper branch rename old-feature new-feature
  githelper branch rename old-feature new-feature --remote  # Also update remote`,
	Args: cobra.ExactArgs(2),
	RunE: runBranchRename,
}

var branchCompareCmd = &cobra.Command{
	Use:   "compare <branch1> <branch2>",
	Short: "Compare two branches",
	Long: `Show differences between two branches.

Example:
  githelper branch compare feature main
  githelper branch compare HEAD origin/main`,
	Args: cobra.ExactArgs(2),
	RunE: runBranchCompare,
}

var branchSyncCmd = &cobra.Command{
	Use:   "sync",
	Short: "Sync current branch with remote",
	Long: `Sync the current branch with its remote counterpart.

This command will:
1. Fetch latest changes from remote
2. Pull changes if behind
3. Push changes if ahead

Example:
  githelper branch sync`,
	RunE: runBranchSync,
}

var branchProtectCmd = &cobra.Command{
	Use:   "protect <branch>",
	Short: "Protect a branch via GitHub API",
	Long: `Set branch protection rules via GitHub API.

This requires a GitHub token and will configure branch protection settings.

Example:
  githelper branch protect main`,
	Args: cobra.ExactArgs(1),
	RunE: runBranchProtect,
}

var branchCreateCmd = &cobra.Command{
	Use:   "create <name>",
	Short: "Create a new branch",
	Long: `Create a new branch and optionally switch to it.

Example:
  githelper branch create feature/new-feature
  githelper branch create feature/new-feature --switch  # Switch to new branch`,
	Args: cobra.ExactArgs(1),
	RunE: runBranchCreate,
}

func init() {
	rootCmd.AddCommand(branchCmd)
	branchCmd.AddCommand(branchCleanupCmd)
	branchCmd.AddCommand(branchRenameCmd)
	branchCmd.AddCommand(branchCompareCmd)
	branchCmd.AddCommand(branchSyncCmd)
	branchCmd.AddCommand(branchProtectCmd)
	branchCmd.AddCommand(branchCreateCmd)

	branchCleanupCmd.Flags().BoolVar(&branchRemote, "remote", false, "also delete remote branches")
	branchRenameCmd.Flags().BoolVar(&branchRemote, "remote", false, "also update remote branch name")
	branchRenameCmd.Flags().BoolVar(&branchForce, "force", false, "force rename even if branch exists")
	branchCreateCmd.Flags().BoolVarP(&branchSwitch, "switch", "s", false, "switch to the new branch after creating")
}

func runBranchCleanup(cmd *cobra.Command, args []string) error {
	if err := checkGitRepo(); err != nil {
		return err
	}

	// Detect main branch
	mainBranch, err := detectMainBranch()
	if err != nil {
		return fmt.Errorf("could not detect main branch: %w", err)
	}

	// Get current branch
	currentBranch, err := getCurrentBranch()
	if err != nil {
		return fmt.Errorf("failed to get current branch: %w", err)
	}

	// Fetch latest changes
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	fmt.Printf("🔄 Fetching latest changes...\n")
	fetchCmd := exec.CommandContext(ctx, "git", "fetch", "--prune")
	var fetchStdout, fetchStderr bytes.Buffer
	fetchCmd.Stdout = &fetchStdout
	fetchCmd.Stderr = &fetchStderr
	if err := fetchCmd.Run(); err != nil {
		return fmt.Errorf("failed to fetch: %w\nstdout: %s\nstderr: %s", err, fetchStdout.String(), fetchStderr.String())
	}

	// Get merged branches
	mergedBranches, err := getMergedBranchesForCleanup(ctx, mainBranch, currentBranch)
	if err != nil {
		return fmt.Errorf("failed to get merged branches: %w", err)
	}

	if len(mergedBranches) == 0 {
		fmt.Println("✅ No merged branches to clean up")
		return nil
	}

	// Show branches to delete
	fmt.Printf("\n📋 Branches merged into %s:\n", mainBranch)
	for _, branch := range mergedBranches {
		fmt.Printf("  - %s\n", branch)
	}

	// Confirm deletion
	fmt.Printf("\n⚠️  This will delete %d local branch(es)\n", len(mergedBranches))
	if branchRemote {
		fmt.Printf("⚠️  Remote branches will also be deleted\n")
	}
	if !confirmBranchAction() {
		fmt.Println("❌ Operation cancelled")
		return nil
	}

	// Delete branches
	deleted := 0
	for _, branch := range mergedBranches {
		deleteCmd := exec.CommandContext(ctx, "git", "branch", "-d", branch)
		var deleteStdout, deleteStderr bytes.Buffer
		deleteCmd.Stdout = &deleteStdout
		deleteCmd.Stderr = &deleteStderr
		if err := deleteCmd.Run(); err != nil {
			fmt.Printf("⚠️  Failed to delete %s: %s\n", branch, deleteStderr.String())
			continue
		}
		fmt.Printf("✅ Deleted branch: %s\n", branch)
		deleted++

		// Delete remote branch if requested
		if branchRemote {
			remoteDeleteCmd := exec.CommandContext(ctx, "git", "push", "origin", "--delete", branch)
			var remoteStdout, remoteStderr bytes.Buffer
			remoteDeleteCmd.Stdout = &remoteStdout
			remoteDeleteCmd.Stderr = &remoteStderr
			if err := remoteDeleteCmd.Run(); err != nil {
				fmt.Printf("⚠️  Failed to delete remote branch %s: %s\n", branch, remoteStderr.String())
			} else {
				fmt.Printf("✅ Deleted remote branch: %s\n", branch)
			}
		}
	}

	fmt.Printf("\n✅ Cleanup complete! Deleted %d branch(es)\n", deleted)
	return nil
}

func runBranchRename(cmd *cobra.Command, args []string) error {
	if err := checkGitRepo(); err != nil {
		return err
	}

	oldName := args[0]
	newName := args[1]

	// Validate branch names
	if oldName == "" || newName == "" {
		return fmt.Errorf("branch names cannot be empty")
	}

	// Check if old branch exists
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	checkCmd := exec.CommandContext(ctx, "git", "rev-parse", "--verify", oldName)
	if err := checkCmd.Run(); err != nil {
		return fmt.Errorf("branch '%s' does not exist: %w", oldName, err)
	}

	// Check if new branch already exists
	checkNewCmd := exec.CommandContext(ctx, "git", "rev-parse", "--verify", newName)
	if checkNewCmd.Run() == nil && !branchForce {
		return fmt.Errorf("branch '%s' already exists. Use --force to overwrite", newName)
	}

	// Get current branch
	currentBranch, err := getCurrentBranch()
	if err != nil {
		return fmt.Errorf("failed to get current branch: %w", err)
	}

	// Rename local branch
	renameCmd := exec.CommandContext(ctx, "git", "branch", "-m", oldName, newName)
	var renameStdout, renameStderr bytes.Buffer
	renameCmd.Stdout = &renameStdout
	renameCmd.Stderr = &renameStderr
	if err := renameCmd.Run(); err != nil {
		return fmt.Errorf("failed to rename branch: %w\nstdout: %s\nstderr: %s", err, renameStdout.String(), renameStderr.String())
	}

	fmt.Printf("✅ Renamed branch '%s' to '%s'\n", oldName, newName)

	// Update remote if requested
	if branchRemote {
		// Delete old remote branch
		deleteRemoteCmd := exec.CommandContext(ctx, "git", "push", "origin", "--delete", oldName)
		var deleteStdout, deleteStderr bytes.Buffer
		deleteRemoteCmd.Stdout = &deleteStdout
		deleteRemoteCmd.Stderr = &deleteStderr
		if err := deleteRemoteCmd.Run(); err != nil {
			fmt.Printf("⚠️  Failed to delete old remote branch: %s\n", deleteStderr.String())
		}

		// Push new branch
		pushCmd := exec.CommandContext(ctx, "git", "push", "-u", "origin", newName)
		var pushStdout, pushStderr bytes.Buffer
		pushCmd.Stdout = &pushStdout
		pushCmd.Stderr = &pushStderr
		if err := pushCmd.Run(); err != nil {
			return fmt.Errorf("failed to push new branch: %w\nstdout: %s\nstderr: %s", err, pushStdout.String(), pushStderr.String())
		}

		// Update upstream if we're on the renamed branch
		if currentBranch == oldName {
			setUpstreamCmd := exec.CommandContext(ctx, "git", "branch", "--set-upstream-to", fmt.Sprintf("origin/%s", newName), newName)
			var upstreamStdout, upstreamStderr bytes.Buffer
			setUpstreamCmd.Stdout = &upstreamStdout
			setUpstreamCmd.Stderr = &upstreamStderr
			if err := setUpstreamCmd.Run(); err != nil {
				fmt.Printf("⚠️  Failed to set upstream: %s\n", upstreamStderr.String())
			}
		}

		fmt.Printf("✅ Updated remote branch\n")
	}

	return nil
}

func runBranchCompare(cmd *cobra.Command, args []string) error {
	if err := checkGitRepo(); err != nil {
		return err
	}

	branch1 := args[0]
	branch2 := args[1]

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	// Validate branches exist
	if err := validateBranchExists(branch1); err != nil {
		return fmt.Errorf("branch '%s' does not exist: %w", branch1, err)
	}
	if err := validateBranchExists(branch2); err != nil {
		return fmt.Errorf("branch '%s' does not exist: %w", branch2, err)
	}

	// Get commit count difference
	aheadCmd := exec.CommandContext(ctx, "git", "rev-list", "--count", fmt.Sprintf("%s..%s", branch2, branch1))
	var aheadStdout, aheadStderr bytes.Buffer
	aheadCmd.Stdout = &aheadStdout
	aheadCmd.Stderr = &aheadStderr
	if err := aheadCmd.Run(); err != nil {
		return fmt.Errorf("failed to count commits ahead: %w\nstderr: %s", err, aheadStderr.String())
	}

	behindCmd := exec.CommandContext(ctx, "git", "rev-list", "--count", fmt.Sprintf("%s..%s", branch1, branch2))
	var behindStdout, behindStderr bytes.Buffer
	behindCmd.Stdout = &behindStdout
	behindCmd.Stderr = &behindStderr
	if err := behindCmd.Run(); err != nil {
		return fmt.Errorf("failed to count commits behind: %w\nstderr: %s", err, behindStderr.String())
	}

	var aheadCount, behindCount int
	if _, err := fmt.Sscanf(strings.TrimSpace(aheadStdout.String()), "%d", &aheadCount); err != nil {
		return fmt.Errorf("failed to parse ahead count: %w", err)
	}
	if _, err := fmt.Sscanf(strings.TrimSpace(behindStdout.String()), "%d", &behindCount); err != nil {
		return fmt.Errorf("failed to parse behind count: %w", err)
	}

	// Show summary
	fmt.Printf("📊 Comparison: %s vs %s\n\n", branch1, branch2)
	fmt.Printf("  %s is %d commit(s) ahead\n", branch1, aheadCount)
	fmt.Printf("  %s is %d commit(s) behind\n\n", branch1, behindCount)

	// Show file differences
	diffCmd := exec.CommandContext(ctx, "git", "diff", "--stat", branch2, branch1)
	var diffStdout, diffStderr bytes.Buffer
	diffCmd.Stdout = &diffStdout
	diffCmd.Stderr = &diffStderr
	if err := diffCmd.Run(); err != nil {
		return fmt.Errorf("failed to get diff: %w\nstderr: %s", err, diffStderr.String())
	}

	if diffStdout.Len() > 0 {
		fmt.Printf("📝 File changes:\n")
		fmt.Println(diffStdout.String())
	} else {
		fmt.Println("✅ No file differences")
	}

	return nil
}

func runBranchSync(cmd *cobra.Command, args []string) error {
	if err := checkGitRepo(); err != nil {
		return err
	}

	// Get current branch
	currentBranch, err := getCurrentBranch()
	if err != nil {
		return fmt.Errorf("failed to get current branch: %w", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	// Fetch latest changes
	fmt.Printf("🔄 Fetching latest changes...\n")
	fetchCmd := exec.CommandContext(ctx, "git", "fetch", "origin", currentBranch)
	var fetchStdout, fetchStderr bytes.Buffer
	fetchCmd.Stdout = &fetchStdout
	fetchCmd.Stderr = &fetchStderr
	if err := fetchCmd.Run(); err != nil {
		return fmt.Errorf("failed to fetch: %w\nstdout: %s\nstderr: %s", err, fetchStdout.String(), fetchStderr.String())
	}

	// Check if branch exists on remote
	remoteCheckCmd := exec.CommandContext(ctx, "git", "ls-remote", "--heads", "origin", currentBranch)
	var remoteStdout, remoteStderr bytes.Buffer
	remoteCheckCmd.Stdout = &remoteStdout
	remoteCheckCmd.Stderr = &remoteStderr
	if err := remoteCheckCmd.Run(); err != nil {
		return fmt.Errorf("failed to check remote branch: %w\nstderr: %s", err, remoteStderr.String())
	}

	remoteExists := len(remoteStdout.Bytes()) > 0

	// Check for uncommitted changes
	hasChanges, err := hasUncommittedChanges()
	if err != nil {
		return fmt.Errorf("failed to check for uncommitted changes: %w", err)
	}

	if hasChanges {
		return fmt.Errorf("you have uncommitted changes. Please commit or stash them first")
	}

	// Check if behind remote
	if remoteExists {
		behindCmd := exec.CommandContext(ctx, "git", "rev-list", "--count", fmt.Sprintf("%s..origin/%s", currentBranch, currentBranch))
		var behindStdout, behindStderr bytes.Buffer
		behindCmd.Stdout = &behindStdout
		behindCmd.Stderr = &behindStderr
		if err := behindCmd.Run(); err == nil {
			var behindCount int
			if _, err := fmt.Sscanf(strings.TrimSpace(behindStdout.String()), "%d", &behindCount); err == nil && behindCount > 0 {
				fmt.Printf("📥 Pulling %d commit(s) from remote...\n", behindCount)
				pullCmd := exec.CommandContext(ctx, "git", "pull", "origin", currentBranch)
				pullCmd.Stdout = os.Stdout
				pullCmd.Stderr = os.Stderr
				if err := pullCmd.Run(); err != nil {
					return fmt.Errorf("failed to pull: %w", err)
				}
			}
		}
	}

	// Check if ahead of remote
	if remoteExists {
		aheadCmd := exec.CommandContext(ctx, "git", "rev-list", "--count", fmt.Sprintf("origin/%s..%s", currentBranch, currentBranch))
		var aheadStdout, aheadStderr bytes.Buffer
		aheadCmd.Stdout = &aheadStdout
		aheadCmd.Stderr = &aheadStderr
		if err := aheadCmd.Run(); err == nil {
			var aheadCount int
			if _, err := fmt.Sscanf(strings.TrimSpace(aheadStdout.String()), "%d", &aheadCount); err == nil && aheadCount > 0 {
				fmt.Printf("📤 Pushing %d commit(s) to remote...\n", aheadCount)
				pushCmd := exec.CommandContext(ctx, "git", "push", "origin", currentBranch)
				pushCmd.Stdout = os.Stdout
				pushCmd.Stderr = os.Stderr
				if err := pushCmd.Run(); err != nil {
					return fmt.Errorf("failed to push: %w", err)
				}
			}
		}
	} else {
		// Push new branch
		fmt.Printf("📤 Pushing new branch to remote...\n")
		pushCmd := exec.CommandContext(ctx, "git", "push", "-u", "origin", currentBranch)
		pushCmd.Stdout = os.Stdout
		pushCmd.Stderr = os.Stderr
		if err := pushCmd.Run(); err != nil {
			return fmt.Errorf("failed to push: %w", err)
		}
	}

	fmt.Println("✅ Branch synced successfully!")
	return nil
}

func runBranchProtect(cmd *cobra.Command, args []string) error {
	if err := checkGitRepo(); err != nil {
		return err
	}

	branchName := args[0]

	// Get GitHub client
	var client *github.Client
	client, owner, repo, err := getGitHubClient()
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	fmt.Printf("🔒 Protecting branch '%s' on GitHub...\n", branchName)

	// Apply branch protection
	if err := client.ProtectBranch(ctx, owner, repo, branchName); err != nil {
		return fmt.Errorf("failed to protect branch: %w", err)
	}

	fmt.Printf("✅ Branch '%s' is now protected\n", branchName)
	return nil
}

func runBranchCreate(cmd *cobra.Command, args []string) error {
	if err := checkGitRepo(); err != nil {
		return err
	}

	branchName := args[0]

	// Validate branch name
	if branchName == "" {
		return fmt.Errorf("branch name cannot be empty")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Check if branch already exists
	checkCmd := exec.CommandContext(ctx, "git", "rev-parse", "--verify", branchName)
	if checkCmd.Run() == nil && !branchForce {
		return fmt.Errorf("branch '%s' already exists. Use --force to overwrite", branchName)
	}

	// Create branch
	createCmd := exec.CommandContext(ctx, "git", "branch", branchName)
	var createStdout, createStderr bytes.Buffer
	createCmd.Stdout = &createStdout
	createCmd.Stderr = &createStderr
	if err := createCmd.Run(); err != nil {
		return fmt.Errorf("failed to create branch: %w\nstdout: %s\nstderr: %s", err, createStdout.String(), createStderr.String())
	}

	fmt.Printf("✅ Created branch '%s'\n", branchName)

	// Switch to branch if requested
	if branchSwitch {
		switchCmd := exec.CommandContext(ctx, "git", "switch", branchName)
		var switchStdout, switchStderr bytes.Buffer
		switchCmd.Stdout = &switchStdout
		switchCmd.Stderr = &switchStderr
		if err := switchCmd.Run(); err != nil {
			return fmt.Errorf("failed to switch to branch: %w\nstdout: %s\nstderr: %s", err, switchStdout.String(), switchStderr.String())
		}
		fmt.Printf("✅ Switched to branch '%s'\n", branchName)
	}

	return nil
}

// Helper functions

func getMergedBranchesForCleanup(ctx context.Context, mainBranch, currentBranch string) ([]string, error) {
	// Get all merged branches
	cmd := exec.CommandContext(ctx, "git", "branch", "--merged", mainBranch)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("failed to get merged branches: %w\nstderr: %s", err, stderr.String())
	}

	var branches []string
	scanner := bufio.NewScanner(strings.NewReader(stdout.String()))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		// Remove asterisk and whitespace
		branch := strings.TrimPrefix(line, "*")
		branch = strings.TrimSpace(branch)

		// Skip main branch and current branch
		if branch == mainBranch || branch == currentBranch {
			continue
		}

		// Skip if it's a remote branch reference
		if strings.HasPrefix(branch, "remotes/") {
			continue
		}

		branches = append(branches, branch)
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("failed to read branch list: %w", err)
	}

	return branches, nil
}

func confirmBranchAction() bool {
	fmt.Print("Are you sure you want to continue? [y/N]: ")
	scanner := bufio.NewScanner(os.Stdin)
	if !scanner.Scan() {
		return false
	}
	response := strings.TrimSpace(scanner.Text())
	return response == "y" || response == "Y"
}

