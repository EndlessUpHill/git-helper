package cmd

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/spf13/cobra"
)

var (
	squashMessage string
)

var rebaseSquashCmd = &cobra.Command{
	Use:   "rebase-squash [base-branch]",
	Short: "Rebase onto base branch and squash all commits into one",
	Long: `Rebase current branch onto main (or specified branch), squash all commits into one, and force push.

This command is useful for cleaning up feature branches before creating a PR:
1. Fetches latest changes from base branch
2. Rebases your branch onto the base branch
3. Squashes all your commits into a single commit
4. Opens editor for commit message (unless --message is provided)
5. Force pushes with --force-with-lease for safety

⚠️  WARNING: This rewrites history and force pushes! Make sure you're working on a feature branch.

Example:
  githelper rebase-squash              # Rebase onto main and squash
  githelper rebase-squash develop      # Rebase onto develop and squash
  githelper rebase-squash -m "feat: add feature"  # With custom message`,
	RunE: runRebaseSquash,
}

func init() {
	rootCmd.AddCommand(rebaseSquashCmd)
	rebaseSquashCmd.Flags().StringVarP(&squashMessage, "message", "m", "", "commit message for squashed commit (otherwise opens editor)")
}

func runRebaseSquash(cmd *cobra.Command, args []string) error {
	if err := checkGitRepo(); err != nil {
		return err
	}

	// Check for uncommitted changes
	hasChanges, err := hasUncommittedChanges()
	if err != nil {
		return err
	}
	if hasChanges {
		return fmt.Errorf("you have uncommitted changes. Please commit or stash them first")
	}

	// Get current branch
	currentBranch, err := getCurrentBranch()
	if err != nil {
		return err
	}

	// Detect or use specified base branch
	var baseBranch string
	if len(args) > 0 {
		baseBranch = args[0]
	} else {
		detected, err := detectMainBranch()
		if err != nil {
			return fmt.Errorf("could not detect base branch: %w\nPlease specify: githelper rebase-squash <branch>", err)
		}
		baseBranch = detected
	}

	// Validate base branch exists
	if err := validateBranchExists(baseBranch); err != nil {
		return fmt.Errorf("base branch '%s' does not exist: %w", baseBranch, err)
	}

	// Check if we're already on base branch
	if currentBranch == baseBranch {
		return fmt.Errorf("cannot rebase-squash onto current branch '%s'", baseBranch)
	}

	// Count commits to squash
	commitCount, err := getCommitCount(baseBranch, currentBranch)
	if err != nil {
		return err
	}

	if commitCount == 0 {
		return fmt.Errorf("no commits to squash (branch is up to date with %s)", baseBranch)
	}

	// Show what will happen
	fmt.Printf("📋 Current branch: %s\n", currentBranch)
	fmt.Printf("📋 Base branch: %s\n", baseBranch)
	fmt.Printf("📋 Commits to squash: %d\n\n", commitCount)

	// Confirm action
	fmt.Printf("⚠️  This will:\n")
	fmt.Printf("   1. Rebase %s onto %s\n", currentBranch, baseBranch)
	fmt.Printf("   2. Squash %d commit(s) into one\n", commitCount)
	fmt.Printf("   3. Force push to origin/%s\n\n", currentBranch)
	if !confirmAction() {
		fmt.Println("❌ Operation cancelled")
		return nil
	}

	// Fetch latest changes
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	if err := RunGitWithProgress(ctx, fmt.Sprintf("Fetching latest changes from origin/%s", baseBranch), "fetch", "origin", baseBranch); err != nil {
		return err
	}

	// Rebase onto base branch
	spinner := NewSpinner(fmt.Sprintf("Rebasing onto origin/%s...", baseBranch))
	spinner.Start()
	
	rebaseCmd := exec.CommandContext(ctx, "git", "rebase", fmt.Sprintf("origin/%s", baseBranch))
	rebaseCmd.Stdout = os.Stdout
	rebaseCmd.Stderr = os.Stderr
	err = rebaseCmd.Run()
	
	spinner.Stop()
	
	if err != nil {
		fmt.Println("\n⚠️  Rebase had conflicts or failed.")
		fmt.Println("Please resolve conflicts and run:")
		fmt.Println("  git rebase --continue")
		fmt.Println("Then run this command again, or:")
		fmt.Println("  git rebase --abort  (to cancel)")
		return fmt.Errorf("rebase failed: %w", err)
	}

	// Reset to base branch (soft reset to keep changes)
	if err := RunGitWithProgress(ctx, "Resetting to prepare for squash", "reset", "--soft", fmt.Sprintf("origin/%s", baseBranch)); err != nil {
		return err
	}

	// Get commit message
	var finalMessage string
	if squashMessage != "" {
		finalMessage = squashMessage
	} else {
		// Get original commit messages for reference
		originalMsgs, err := getOriginalCommitMessages(commitCount)
		if err != nil {
			fmt.Printf("⚠️  Could not get original commit messages: %v\n", err)
		}

		// Create template
		template := createCommitMessageTemplate(originalMsgs, commitCount)

		// Open editor
		edited, err := editMessageWithEditor(template)
		if err != nil {
			return fmt.Errorf("failed to edit commit message: %w", err)
		}
		if edited == "" {
			return fmt.Errorf("commit message cannot be empty")
		}
		finalMessage = edited
	}

	if finalMessage == "" {
		return fmt.Errorf("commit message cannot be empty")
	}

	// Create squashed commit
	if err := RunGitWithProgress(ctx, "Creating squashed commit", "commit", "-m", finalMessage); err != nil {
		return fmt.Errorf("failed to create commit: %w", err)
	}

	// Force push with lease
	spinner = NewSpinner(fmt.Sprintf("Force pushing to origin/%s...", currentBranch))
	spinner.Start()
	
	pushCmd := exec.CommandContext(ctx, "git", "push", "origin", currentBranch, "--force-with-lease")
	pushCmd.Stdout = os.Stdout
	pushCmd.Stderr = os.Stderr
	err = pushCmd.Run()
	
	spinner.Stop()
	
	if err != nil {
		return fmt.Errorf("failed to push: %w\n\nYour changes are safe locally. You can try again later.", err)
	}

	fmt.Printf("\n✅ Successfully rebased and squashed %d commit(s) into one!\n", commitCount)
	fmt.Printf("✅ Pushed to origin/%s\n", currentBranch)
	return nil
}

func validateBranchExists(branch string) error {
	// Check local branch
	cmd := exec.Command("git", "rev-parse", "--verify", branch)
	if err := cmd.Run(); err == nil {
		return nil
	}

	// Check remote branch
	cmd = exec.Command("git", "rev-parse", "--verify", fmt.Sprintf("origin/%s", branch))
	if err := cmd.Run(); err == nil {
		return nil
	}

	return fmt.Errorf("branch '%s' not found locally or remotely", branch)
}

func getOriginalCommitMessages(count int) (string, error) {
	cmd := exec.Command("git", "reflog", "-n", fmt.Sprintf("%d", count+5), "--format=%B")
	output, err := cmd.Output()
	if err != nil {
		return "", err
	}
	return string(output), nil
}

func createCommitMessageTemplate(originalMsgs string, count int) string {
	var template strings.Builder
	template.WriteString("# Rebase-squash commit message\n")
	template.WriteString("# This will become a single commit combining ")
	template.WriteString(fmt.Sprintf("%d commit(s)\n", count))
	template.WriteString("#\n")
	template.WriteString("# Original commits:\n")

	// Add first few lines of original messages
	lines := strings.Split(originalMsgs, "\n")
	added := 0
	for _, line := range lines {
		if strings.TrimSpace(line) != "" && !strings.HasPrefix(strings.TrimSpace(line), "#") {
			template.WriteString("# ")
			template.WriteString(line)
			template.WriteString("\n")
			added++
			if added >= 5 {
				break
			}
		}
	}

	template.WriteString("#\n")
	template.WriteString("# Write your commit message above. Lines starting with '#' will be ignored.\n")
	template.WriteString("#\n")
	template.WriteString("feat: your commit message here\n")

	return template.String()
}


