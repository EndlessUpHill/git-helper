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

	"github.com/spf13/cobra"
)

var rebaseInteractiveCmd = &cobra.Command{
	Use:   "rebase-interactive [base]",
	Short: "Interactive rebase helper with conflict resolution",
	Long: `Interactive rebase helper that simplifies the rebase workflow.

This command provides:
1. Visual commit tree before starting
2. Template generation for rebase operations
3. Conflict resolution helper
4. Automatic continue after fixes

⚠️  WARNING: This rewrites history! Make sure you're working on a feature branch.

Example:
  githelper rebase-interactive              # Rebase onto main
  githelper rebase-interactive develop      # Rebase onto develop`,
	RunE: runRebaseInteractive,
}

func init() {
	rootCmd.AddCommand(rebaseInteractiveCmd)
}

func runRebaseInteractive(cmd *cobra.Command, args []string) error {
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
			return fmt.Errorf("could not detect base branch: %w\nPlease specify: githelper rebase-interactive <branch>", err)
		}
		baseBranch = detected
	}

	// Validate base branch exists
	if err := validateBranchExists(baseBranch); err != nil {
		return fmt.Errorf("base branch '%s' does not exist: %w", baseBranch, err)
	}

	// Check if we're already on base branch
	if currentBranch == baseBranch {
		return fmt.Errorf("cannot rebase-interactive onto current branch '%s'", baseBranch)
	}

	// Count commits to rebase
	commitCount, err := getCommitCount(baseBranch, currentBranch)
	if err != nil {
		return err
	}

	if commitCount == 0 {
		return fmt.Errorf("no commits to rebase (branch is up to date with %s)", baseBranch)
	}

	// Show commit list and visual tree
	fmt.Printf("\n📋 Current branch: %s\n", currentBranch)
	fmt.Printf("📋 Base branch: %s\n", baseBranch)
	fmt.Printf("📋 Commits to rebase: %d\n\n", commitCount)

	fmt.Println("📊 Commit tree:")
	if err := showCommitTree(baseBranch, currentBranch); err != nil {
		fmt.Printf("⚠️  Could not show commit tree: %v\n", err)
	}

	fmt.Println("\n📝 Commits to be rebased:")
	if err := showCommitList(baseBranch, currentBranch); err != nil {
		return fmt.Errorf("failed to show commit list: %w", err)
	}

	// Confirm action
	fmt.Printf("\n⚠️  This will start an interactive rebase of %d commit(s) onto %s\n", commitCount, baseBranch)
	if !confirmAction() {
		fmt.Println("❌ Operation cancelled")
		return nil
	}

	// Generate rebase template
	template, err := generateRebaseTemplate(baseBranch, currentBranch, commitCount)
	if err != nil {
		return fmt.Errorf("failed to generate rebase template: %w", err)
	}

	// Edit template with user
	editedTemplate, err := editRebaseTemplate(template)
	if err != nil {
		return fmt.Errorf("failed to edit rebase template: %w", err)
	}

	// Start interactive rebase
	if err := startInteractiveRebase(baseBranch, editedTemplate); err != nil {
		return fmt.Errorf("failed to start interactive rebase: %w", err)
	}

	// Monitor rebase progress and handle conflicts
	if err := monitorRebaseProgress(); err != nil {
		return fmt.Errorf("rebase failed: %w", err)
	}

	fmt.Println("\n✅ Interactive rebase completed successfully!")
	return nil
}

func showCommitTree(baseBranch, currentBranch string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, "git", "log", "--oneline", usingGraphOption(), fmt.Sprintf("%s..%s", baseBranch, currentBranch))
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		// Try without graph if graph fails
		cmd2 := exec.CommandContext(ctx, "git", "log", "--oneline", fmt.Sprintf("%s..%s", baseBranch, currentBranch))
		cmd2.Stdout = os.Stdout
		cmd2.Stderr = os.Stderr
		return cmd2.Run()
	}

	fmt.Print(stdout.String())
	return nil
}

func usingGraphOption() string {
	// Try to use --graph for visual tree, but fallback gracefully
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	testCmd := exec.CommandContext(ctx, "git", "log", "--graph", "--oneline", "-n", "1")
	if err := testCmd.Run(); err == nil {
		return "--graph"
	}
	return ""
}

func showCommitList(baseBranch, currentBranch string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, "git", "log", "--oneline", "--reverse", fmt.Sprintf("%s..%s", baseBranch, currentBranch))
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to get commit list: %w (stderr: %s)", err, stderr.String())
	}

	lines := strings.Split(strings.TrimSpace(stdout.String()), "\n")
	for i, line := range lines {
		if strings.TrimSpace(line) == "" {
			continue
		}
		parts := strings.Fields(line)
		if len(parts) < 2 {
			continue
		}
		hash := parts[0]
		message := strings.Join(parts[1:], " ")
		fmt.Printf("  %2d. %s %s\n", i+1, hash[:min(7, len(hash))], message)
	}

	return nil
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func generateRebaseTemplate(baseBranch, currentBranch string, commitCount int) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Get commits with hash and message (format: hash + space + message)
	cmd := exec.CommandContext(ctx, "git", "log", "--reverse", "--format=%H %s", fmt.Sprintf("%s..%s", baseBranch, currentBranch))
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("failed to get commits: %w (stderr: %s)", err, stderr.String())
	}

	var template strings.Builder
	template.WriteString("# Interactive rebase template\n")
	template.WriteString(fmt.Sprintf("# Rebase %d commit(s) from %s onto %s\n", commitCount, currentBranch, baseBranch))
	template.WriteString("#\n")
	template.WriteString("# Commands:\n")
	template.WriteString("#  p, pick <commit> = use commit\n")
	template.WriteString("#  r, reword <commit> = use commit, but edit the commit message\n")
	template.WriteString("#  e, edit <commit> = use commit, but stop for amending\n")
	template.WriteString("#  s, squash <commit> = use commit, but meld into previous commit\n")
	template.WriteString("#  f, fixup <commit> = like \"squash\", but discard this commit's log message\n")
	template.WriteString("#  x, exec <command> = run command (the rest of the line) using shell\n")
	template.WriteString("#  b, break = stop here (continue rebase later with 'git rebase --continue')\n")
	template.WriteString("#  d, drop <commit> = remove commit\n")
	template.WriteString("#  l, label <label> = label current HEAD with adjustable name\n")
	template.WriteString("#  t, reset <label> = reset HEAD to a label\n")
	template.WriteString("#  m, merge [-C <commit> | -c <commit>] <label> [# <oneline>]\n")
	template.WriteString("#\n")
	template.WriteString("# Lines starting with '#' will be ignored.\n")
	template.WriteString("#\n")

	// Add commits with pick command (format: pick <hash> <message>)
	lines := strings.Split(strings.TrimSpace(stdout.String()), "\n")
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}
		// Split into hash and message
		parts := strings.Fields(trimmed)
		if len(parts) < 2 {
			continue
		}
		hash := parts[0]
		message := strings.Join(parts[1:], " ")
		template.WriteString(fmt.Sprintf("pick %s %s\n", hash, message))
	}

	return template.String(), nil
}

func editRebaseTemplate(template string) (string, error) {
	// Create temporary file for rebase template
	tmpfile, err := os.CreateTemp("", "githelper-rebase-template-*")
	if err != nil {
		return "", fmt.Errorf("failed to create temporary file: %w", err)
	}
	defer os.Remove(tmpfile.Name())

	// Write template to file
	if _, err := tmpfile.WriteString(template); err != nil {
		return "", fmt.Errorf("failed to write template: %w", err)
	}
	tmpfile.Close()

	// Get editor
	editor := getEditor()

	// Open editor
	fmt.Println("\n📝 Opening editor to edit rebase template...")
	fmt.Println("Edit the commands (pick, reword, edit, squash, etc.) as needed.")
	editCmd := exec.Command(editor, tmpfile.Name())
	editCmd.Stdin = os.Stdin
	editCmd.Stdout = os.Stdout
	editCmd.Stderr = os.Stderr
	if err := editCmd.Run(); err != nil {
		return "", fmt.Errorf("failed to open editor %s: %w", editor, err)
	}

	// Read edited template
	content, err := os.ReadFile(tmpfile.Name())
	if err != nil {
		return "", fmt.Errorf("failed to read edited template: %w", err)
	}

	edited := string(content)

	// Validate that we have at least one valid command
	lines := strings.Split(edited, "\n")
	hasValidCommand := false
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		parts := strings.Fields(trimmed)
		if len(parts) >= 1 {
			cmd := strings.ToLower(parts[0])
			if cmd == "pick" || cmd == "p" || cmd == "reword" || cmd == "r" ||
				cmd == "edit" || cmd == "e" || cmd == "squash" || cmd == "s" ||
				cmd == "fixup" || cmd == "f" || cmd == "drop" || cmd == "d" {
				hasValidCommand = true
				break
			}
		}
	}

	if !hasValidCommand {
		return "", fmt.Errorf("rebase template must contain at least one valid command (pick, reword, edit, etc.)")
	}

	return edited, nil
}

func startInteractiveRebase(baseBranch, template string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	// Create temporary file for rebase todo list
	tmpfile, err := os.CreateTemp("", "git-rebase-todo-*")
	if err != nil {
		return fmt.Errorf("failed to create temporary file: %w", err)
	}
	defer os.Remove(tmpfile.Name())

	// Write template to file
	if _, err := tmpfile.WriteString(template); err != nil {
		return fmt.Errorf("failed to write template: %w", err)
	}
	tmpfile.Close()

	// Start rebase using GIT_SEQUENCE_EDITOR to inject our template
	fmt.Printf("\n🔄 Starting interactive rebase onto %s...\n", baseBranch)

	// Use GIT_SEQUENCE_EDITOR to copy our template file to the rebase todo file
	// Git will call this editor with the todo file path
	script := fmt.Sprintf("#!/bin/sh\ncp %s \"$1\"\n", tmpfile.Name())
	scriptFile, err := os.CreateTemp("", "git-sequence-editor-*")
	if err != nil {
		return fmt.Errorf("failed to create script file: %w", err)
	}
	defer os.Remove(scriptFile.Name())

	if _, err := scriptFile.WriteString(script); err != nil {
		return fmt.Errorf("failed to write script: %w", err)
	}
	scriptFile.Close()

	// Make script executable
	if err := os.Chmod(scriptFile.Name(), 0755); err != nil {
		return fmt.Errorf("failed to make script executable: %w", err)
	}

	rebaseCmd := exec.CommandContext(ctx, "git", "rebase", "-i", baseBranch)
	rebaseCmd.Env = append(os.Environ(), fmt.Sprintf("GIT_SEQUENCE_EDITOR=%s", scriptFile.Name()))
	var stdout, stderr bytes.Buffer
	rebaseCmd.Stdout = &stdout
	rebaseCmd.Stderr = &stderr

	if err := rebaseCmd.Run(); err != nil {
		// Check if rebase is in progress (conflicts or waiting for user)
		if isRebaseInProgress() {
			// Rebase started, may have conflicts or be waiting
			if stderr.Len() > 0 {
				fmt.Printf("Rebase output: %s\n", stderr.String())
			}
			return nil
		}
		return fmt.Errorf("failed to start rebase: %w (stderr: %s)", err, stderr.String())
	}

	return nil
}

func isRebaseInProgress() bool {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, "git", "rev-parse", "--git-path", "rebase-merge")
	output, err := cmd.Output()
	if err != nil {
		return false
	}

	rebaseDir := strings.TrimSpace(string(output))
	if _, err := os.Stat(rebaseDir); err == nil {
		return true
	}

	// Also check for rebase-apply
	cmd = exec.CommandContext(ctx, "git", "rev-parse", "--git-path", "rebase-apply")
	output, err = cmd.Output()
	if err != nil {
		return false
	}

	rebaseDir = strings.TrimSpace(string(output))
	_, err = os.Stat(rebaseDir)
	return err == nil
}

func monitorRebaseProgress() error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()

	for {
		if !isRebaseInProgress() {
			break
		}

		// Check for conflicts
		hasConflicts, err := checkForConflicts()
		if err != nil {
			return fmt.Errorf("failed to check conflicts: %w", err)
		}

		if hasConflicts {
			fmt.Println("\n⚠️  Conflicts detected!")
			if err := handleConflicts(ctx); err != nil {
				return fmt.Errorf("failed to handle conflicts: %w", err)
			}
		}

		// Try to continue rebase
		if err := continueRebase(ctx); err != nil {
			// If rebase is complete, this is fine
			if !isRebaseInProgress() {
				break
			}
			// Otherwise, wait for user to resolve conflicts
			fmt.Println("\n⏸️  Waiting for you to resolve conflicts...")
			fmt.Println("After resolving conflicts, run: git add . && git rebase --continue")
			fmt.Println("Or abort with: git rebase --abort")
			return nil
		}

		// Small delay to avoid tight loop
		time.Sleep(500 * time.Millisecond)
	}

	return nil
}

func checkForConflicts() (bool, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, "git", "diff", "--check", "--diff-filter=U")
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	if err != nil {
		// Exit code 1 means conflicts found
		if exitError, ok := err.(*exec.ExitError); ok && exitError.ExitCode() == 1 {
			return true, nil
		}
		return false, fmt.Errorf("failed to check conflicts: %w (stderr: %s)", err, stderr.String())
	}

	// Also check git status for unmerged paths
	statusCmd := exec.CommandContext(ctx, "git", "status", "--porcelain")
	var statusStdout bytes.Buffer
	statusCmd.Stdout = &statusStdout
	if err := statusCmd.Run(); err != nil {
		return false, fmt.Errorf("failed to check git status: %w", err)
	}

	// Check for unmerged files (UU, AA, DD, etc.)
	lines := strings.Split(statusStdout.String(), "\n")
	for _, line := range lines {
		if len(line) >= 2 {
			status := line[:2]
			// Check for conflict markers: UU (both modified), AA (both added), DD (both deleted), etc.
			if strings.Contains(status, "U") || (status == "AA") || (status == "DD") {
				return true, nil
			}
		}
	}

	return false, nil
}

func handleConflicts(ctx context.Context) error {
	fmt.Println("\n🔧 Conflict Resolution Helper")
	fmt.Println("Conflicted files:")

	// List conflicted files
	conflictFiles, err := getConflictedFiles(ctx)
	if err != nil {
		return fmt.Errorf("failed to get conflicted files: %w", err)
	}

	if len(conflictFiles) == 0 {
		return nil
	}

	for i, file := range conflictFiles {
		fmt.Printf("  %d. %s\n", i+1, file)
	}

	fmt.Println("\nOptions:")
	fmt.Println("  1. Show conflict details")
	fmt.Println("  2. Use theirs (accept incoming changes)")
	fmt.Println("  3. Use ours (keep current changes)")
	fmt.Println("  4. Edit manually")
	fmt.Println("  5. Skip (resolve manually later)")

	fmt.Print("\nSelect option: ")
	scanner := bufio.NewScanner(os.Stdin)
	if !scanner.Scan() {
		return fmt.Errorf("failed to read input: %w", scanner.Err())
	}
	choice := strings.TrimSpace(scanner.Text())

	switch choice {
	case "1":
		if err := showConflictDetails(ctx, conflictFiles); err != nil {
			return err
		}
		return handleConflicts(ctx) // Recurse to show options again
	case "2":
		return resolveConflictsTheirs(ctx, conflictFiles)
	case "3":
		return resolveConflictsOurs(ctx, conflictFiles)
	case "4":
		fmt.Println("\n📝 Opening editor for manual resolution...")
		if len(conflictFiles) > 0 {
			editor := getEditor()
			editCmd := exec.Command(editor, conflictFiles[0])
			editCmd.Stdin = os.Stdin
			editCmd.Stdout = os.Stdout
			editCmd.Stderr = os.Stderr
			if err := editCmd.Run(); err != nil {
				return fmt.Errorf("failed to open editor: %w", err)
			}
		}
		return nil
	case "5":
		fmt.Println("⏸️  Skipping automatic resolution. Resolve conflicts manually.")
		return nil
	default:
		fmt.Println("Invalid option. Please resolve conflicts manually.")
		return nil
	}
}

func getConflictedFiles(ctx context.Context) ([]string, error) {
	cmd := exec.CommandContext(ctx, "git", "diff", "--name-only", "--diff-filter=U")
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("failed to get conflicted files: %w (stderr: %s)", err, stderr.String())
	}

	output := strings.TrimSpace(stdout.String())
	if output == "" {
		return []string{}, nil
	}

	return strings.Split(output, "\n"), nil
}

func showConflictDetails(ctx context.Context, files []string) error {
	if len(files) == 0 {
		return nil
	}

	fmt.Printf("\n📄 Conflict details for: %s\n", files[0])
	cmd := exec.CommandContext(ctx, "git", "diff", "--check", files[0])
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func resolveConflictsTheirs(ctx context.Context, files []string) error {
	fmt.Println("\n✅ Resolving conflicts by accepting incoming changes...")
	for _, file := range files {
		cmd := exec.CommandContext(ctx, "git", "checkout", "--theirs", file)
		var stderr bytes.Buffer
		cmd.Stderr = &stderr
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("failed to resolve conflict for %s: %w (stderr: %s)", file, err, stderr.String())
		}
		// Stage the resolved file
		addCmd := exec.CommandContext(ctx, "git", "add", file)
		addCmd.Stderr = &stderr
		if err := addCmd.Run(); err != nil {
			return fmt.Errorf("failed to stage resolved file %s: %w (stderr: %s)", file, err, stderr.String())
		}
	}
	fmt.Println("✅ Conflicts resolved using 'theirs' strategy")
	return nil
}

func resolveConflictsOurs(ctx context.Context, files []string) error {
	fmt.Println("\n✅ Resolving conflicts by keeping current changes...")
	for _, file := range files {
		cmd := exec.CommandContext(ctx, "git", "checkout", "--ours", file)
		var stderr bytes.Buffer
		cmd.Stderr = &stderr
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("failed to resolve conflict for %s: %w (stderr: %s)", file, err, stderr.String())
		}
		// Stage the resolved file
		addCmd := exec.CommandContext(ctx, "git", "add", file)
		addCmd.Stderr = &stderr
		if err := addCmd.Run(); err != nil {
			return fmt.Errorf("failed to stage resolved file %s: %w (stderr: %s)", file, err, stderr.String())
		}
	}
	fmt.Println("✅ Conflicts resolved using 'ours' strategy")
	return nil
}

func continueRebase(ctx context.Context) error {
	// Check if there are staged changes (conflicts resolved)
	hasStaged, err := hasStagedChanges(ctx)
	if err != nil {
		return fmt.Errorf("failed to check staged changes: %w", err)
	}

	if !hasStaged {
		// No staged changes, check if we need to continue
		hasConflicts, err := checkForConflicts()
		if err != nil {
			return err
		}
		if hasConflicts {
			// Conflicts exist but not resolved, don't continue
			return fmt.Errorf("conflicts need to be resolved")
		}
	}

	// Continue rebase
	fmt.Println("\n▶️  Continuing rebase...")
	cmd := exec.CommandContext(ctx, "git", "rebase", "--continue")
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		// Check if rebase completed successfully
		if !isRebaseInProgress() {
			return nil
		}
		return fmt.Errorf("failed to continue rebase: %w (stderr: %s)", err, stderr.String())
	}

	return nil
}

func hasStagedChanges(ctx context.Context) (bool, error) {
	cmd := exec.CommandContext(ctx, "git", "diff", "--cached", "--quiet")
	err := cmd.Run()
	if err != nil {
		if exitError, ok := err.(*exec.ExitError); ok {
			// Exit code 1 means there are staged changes
			return exitError.ExitCode() == 1, nil
		}
		return false, err
	}
	// Exit code 0 means no staged changes
	return false, nil
}

