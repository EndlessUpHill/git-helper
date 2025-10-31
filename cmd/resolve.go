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

var (
	resolveOursAll   bool
	resolveTheirsAll bool
	resolveAll       bool
	resolveAuto      bool
)

var resolveCmd = &cobra.Command{
	Use:   "resolve [file]",
	Short: "Resolve merge conflicts easily",
	Long: `Resolve git merge conflicts with enhanced features including 3-way merge visualization,
batch resolution, and auto-detection based on history.

This command helps you resolve merge conflicts quickly:
1. Lists all files with conflicts
2. Shows 3-way merge visualization (ours, theirs, common ancestor)
3. Allows you to pick between your version (ours) or their version (theirs)
4. Supports batch resolution of all conflicts
5. Can auto-detect resolution based on file history

Examples:
  githelper resolve                    # Interactive file selection
  githelper resolve config.json        # Resolve specific file
  githelper resolve --ours-all        # Resolve all conflicts using ours
  githelper resolve --theirs-all      # Resolve all conflicts using theirs
  githelper resolve --all             # Batch resolve all conflicts interactively
  githelper resolve --auto            # Auto-detect resolution based on history`,
	RunE: runResolve,
}

func init() {
	rootCmd.AddCommand(resolveCmd)
	resolveCmd.Flags().BoolVar(&resolveOursAll, "ours-all", false, "resolve all conflicts using our version")
	resolveCmd.Flags().BoolVar(&resolveTheirsAll, "theirs-all", false, "resolve all conflicts using their version")
	resolveCmd.Flags().BoolVar(&resolveAll, "all", false, "batch resolve all conflicts interactively")
	resolveCmd.Flags().BoolVar(&resolveAuto, "auto", false, "auto-detect resolution based on history")
}

func runResolve(cmd *cobra.Command, args []string) error {
	// Check git repo first
	if err := checkGitRepo(); err != nil {
		return err
	}

	// Check if there are any conflicts
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	conflictedFiles, err := getConflictedFiles(ctx)
	if err != nil {
		return fmt.Errorf("failed to check for conflicts: %w", err)
	}

	// Filter out empty strings
	var filteredFiles []string
	for _, f := range conflictedFiles {
		if f != "" {
			filteredFiles = append(filteredFiles, f)
		}
	}
	conflictedFiles = filteredFiles

	if len(conflictedFiles) == 0 {
		return fmt.Errorf("no merge conflicts found")
	}

	// Handle batch operations
	if resolveOursAll || resolveTheirsAll {
		return resolveAllConflicts(resolveOursAll)
	}

	if resolveAll {
		return batchResolveAll(conflictedFiles)
	}

	if resolveAuto {
		return autoResolveAll(conflictedFiles)
	}

	// Single file resolution
	var fileToResolve string
	if len(args) > 0 {
		// Verify the specified file has conflicts
		fileToResolve = args[0]
		if !isFileInList(conflictedFiles, fileToResolve) {
			return fmt.Errorf("specified file '%s' has no conflicts", fileToResolve)
		}
	} else {
		// Interactive file selection
		var err error
		fileToResolve, err = selectConflictedFile(conflictedFiles)
		if err != nil {
			return err
		}
		if fileToResolve == "" {
			return fmt.Errorf("no file selected")
		}
	}

	// Show 3-way merge visualization
	if err := showThreeWayMerge(fileToResolve); err != nil {
		fmt.Printf("⚠️  Failed to show 3-way merge visualization: %v\n", err)
		fmt.Println("Continuing with basic diff...")
		if err := showConflictDiff(fileToResolve); err != nil {
			fmt.Printf("⚠️  Failed to show diff, continuing anyway...\n")
		}
	}

	// Get resolution choice (or auto-detect)
	var choice string
	if resolveAuto {
		choice, err = autoDetectResolution(fileToResolve)
		if err != nil {
			fmt.Printf("⚠️  Auto-detection failed: %v\n", err)
			fmt.Println("Falling back to manual selection...")
			choice = getResolutionChoice(fileToResolve)
		} else {
			fmt.Printf("🤖 Auto-detected: using %s\n", choice)
			if !confirmAction() {
				fmt.Println("Using auto-detected choice...")
			}
		}
	} else {
		choice = getResolutionChoice(fileToResolve)
	}

	// Resolve the conflict
	return resolveConflict(fileToResolve, choice)
}


// isFileInList checks if a file is in the list
func isFileInList(files []string, file string) bool {
	for _, f := range files {
		if f == file {
			return true
		}
	}
	return false
}

// selectConflictedFile allows user to select a conflicted file
func selectConflictedFile(files []string) (string, error) {
	// Try using fzf if available
	if !noFzf {
		if _, err := exec.LookPath("fzf"); err == nil {
			return selectConflictedFileWithFzf(files)
		}
	}
	return selectConflictedFileWithList(files)
}

// selectConflictedFileWithFzf uses fzf for file selection
func selectConflictedFileWithFzf(files []string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Check if bat is available for preview
	batAvailable := false
	if _, err := exec.LookPath("bat"); err == nil {
		batAvailable = true
	}

	// Create preview command that shows the conflict markers
	previewCmd := "git diff {}"
	if batAvailable {
		previewCmd = "git diff {} | bat --style=numbers --color=always --language=diff"
	}

	fzfCmd := exec.CommandContext(ctx, "fzf",
		"--height", "50%",
		"--reverse",
		"--preview", previewCmd,
		"--preview-window", "right:60%")

	fzfCmd.Stdin = strings.NewReader(strings.Join(files, "\n"))
	fzfCmd.Stderr = os.Stderr

	var stdout bytes.Buffer
	fzfCmd.Stdout = &stdout

	if err := fzfCmd.Run(); err != nil {
		return "", nil // User cancelled
	}

	return strings.TrimSpace(stdout.String()), nil
}

// selectConflictedFileWithList shows a numbered list for file selection
func selectConflictedFileWithList(files []string) (string, error) {
	fmt.Println("\nConflicted files:")
	for i, file := range files {
		fmt.Printf("%2d: %s\n", i+1, file)
	}

	fmt.Print("\nSelect file number (or press Enter to cancel): ")
	scanner := bufio.NewScanner(os.Stdin)
	if !scanner.Scan() {
		return "", fmt.Errorf("failed to read input: %w", scanner.Err())
	}

	input := strings.TrimSpace(scanner.Text())
	if input == "" {
		return "", nil
	}

	var index int
	if _, err := fmt.Sscanf(input, "%d", &index); err != nil {
		return "", fmt.Errorf("invalid selection: %w", err)
	}

	if index < 1 || index > len(files) {
		return "", fmt.Errorf("invalid selection: number out of range")
	}

	return files[index-1], nil
}

// showThreeWayMerge displays a 3-way merge visualization
func showThreeWayMerge(file string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	// Get common ancestor
	ancestor, err := getCommonAncestor(file)
	if err != nil {
		return fmt.Errorf("failed to get common ancestor: %w", err)
	}

	// Get current branch (ours)
	currentBranch, err := getCurrentBranch()
	if err != nil {
		return fmt.Errorf("failed to get current branch: %w", err)
	}

	// Get merging branch (theirs)
	mergingBranch, err := getMergingBranch()
	if err != nil {
		return fmt.Errorf("failed to get merging branch: %w", err)
	}

	fmt.Printf("\n📊 3-Way Merge Visualization for: %s\n", file)
	fmt.Println(strings.Repeat("=", 70))
	fmt.Printf("Common Ancestor: %s\n", ancestor)
	fmt.Printf("Our Version (Current Branch): %s\n", currentBranch)
	fmt.Printf("Their Version (Merging Branch): %s\n", mergingBranch)
	fmt.Println(strings.Repeat("=", 70))

	// Show ancestor version
	fmt.Printf("\n📜 Common Ancestor Version:\n")
	fmt.Println(strings.Repeat("-", 70))
	if err := showFileAtCommit(ctx, file, ancestor); err != nil {
		fmt.Printf("⚠️  Could not show ancestor version: %v\n", err)
	}

	// Show our version
	fmt.Printf("\n✅ Our Version (%s):\n", currentBranch)
	fmt.Println(strings.Repeat("-", 70))
	if err := showFileAtCommit(ctx, file, currentBranch); err != nil {
		fmt.Printf("⚠️  Could not show our version: %v\n", err)
	}

	// Show their version
	fmt.Printf("\n✅ Their Version (%s):\n", mergingBranch)
	fmt.Println(strings.Repeat("-", 70))
	if err := showFileAtCommit(ctx, file, mergingBranch); err != nil {
		fmt.Printf("⚠️  Could not show their version: %v\n", err)
	}

	// Show conflict diff
	fmt.Printf("\n🔀 Conflict Diff:\n")
	fmt.Println(strings.Repeat("-", 70))
	return showConflictDiff(file)
}

// getCommonAncestor finds the common ancestor commit for the merge
func getCommonAncestor(file string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Get merge base between HEAD and MERGE_HEAD
	cmd := exec.CommandContext(ctx, "git", "merge-base", "HEAD", "MERGE_HEAD")
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		// Try alternative: get merge base between current branch and merging branch
		currentBranch, err1 := getCurrentBranch()
		if err1 != nil {
			return "", fmt.Errorf("failed to get merge base: %w\nstderr: %s", err, stderr.String())
		}

		mergingBranch, err2 := getMergingBranch()
		if err2 != nil {
			return "", fmt.Errorf("failed to get merge base: %w\nstderr: %s", err, stderr.String())
		}

		cmd = exec.CommandContext(ctx, "git", "merge-base", currentBranch, mergingBranch)
		stdout.Reset()
		stderr.Reset()
		cmd.Stdout = &stdout
		cmd.Stderr = &stderr

		if err := cmd.Run(); err != nil {
			return "", fmt.Errorf("failed to get merge base: %w\nstderr: %s", err, stderr.String())
		}
	}

	hash := strings.TrimSpace(stdout.String())
	if hash == "" {
		return "", fmt.Errorf("common ancestor hash is empty")
	}

	// Get short hash for display
	cmd = exec.CommandContext(ctx, "git", "rev-parse", "--short", hash)
	stdout.Reset()
	stderr.Reset()
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err == nil {
		shortHash := strings.TrimSpace(stdout.String())
		if shortHash != "" {
			return shortHash, nil
		}
	}

	return hash[:min(8, len(hash))], nil
}

// getMergingBranch gets the branch being merged in
func getMergingBranch() (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Try to read MERGE_HEAD
	cmd := exec.CommandContext(ctx, "git", "rev-parse", "--abbrev-ref", "MERGE_HEAD")
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err == nil {
		branch := strings.TrimSpace(stdout.String())
		if branch != "" && branch != "MERGE_HEAD" {
			return branch, nil
		}
	}

	// Alternative: get the branch from merge message or reflog
	cmd = exec.CommandContext(ctx, "git", "log", "-1", "--pretty=format:%s", "MERGE_HEAD")
	stdout.Reset()
	stderr.Reset()
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err == nil {
		msg := strings.TrimSpace(stdout.String())
		// Try to extract branch name from merge message
		if strings.HasPrefix(msg, "Merge branch '") {
			parts := strings.Split(msg, "'")
			if len(parts) >= 2 {
				return parts[1], nil
			}
		}
	}

	// Fallback: just return "MERGE_HEAD"
	return "MERGE_HEAD", nil
}

// showFileAtCommit shows file content at a specific commit
func showFileAtCommit(ctx context.Context, file, commit string) error {
	cmd := exec.CommandContext(ctx, "git", "show", fmt.Sprintf("%s:%s", commit, file))
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to show file at commit: %w\nstderr: %s", err, stderr.String())
	}

	content := stdout.String()
	if len(content) > 500 {
		// Show first 500 chars
		lines := strings.Split(content, "\n")
		displayLines := lines[:min(20, len(lines))]
		fmt.Println(strings.Join(displayLines, "\n"))
		fmt.Printf("... (showing first 20 lines, %d total lines)\n", len(lines))
	} else {
		fmt.Println(content)
	}

	return nil
}

// showConflictDiff shows the conflict diff for a file
func showConflictDiff(file string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	diffCmd := exec.CommandContext(ctx, "git", "diff", file)

	// Use bat if available
	if _, err := exec.LookPath("bat"); err == nil {
		diffCmd = exec.CommandContext(ctx, "sh", "-c", fmt.Sprintf("git diff %s | bat --style=numbers --color=always --language=diff", file))
	}

	diffCmd.Stdout = os.Stdout
	diffCmd.Stderr = os.Stderr
	return diffCmd.Run()
}

// getResolutionChoice prompts user for resolution choice
func getResolutionChoice(file string) string {
	fmt.Printf("\nResolving conflicts in '%s'\n", file)
	fmt.Println("Choose resolution:")
	fmt.Println("  (o)urs   - Keep our version (current branch)")
	fmt.Println("  (t)heirs - Keep their version (merging branch)")

	fmt.Print("\nYour choice [o/t]: ")
	scanner := bufio.NewScanner(os.Stdin)
	if !scanner.Scan() {
		fmt.Printf("⚠️  Failed to read input: %v\n", scanner.Err())
		return ""
	}

	choice := strings.ToLower(strings.TrimSpace(scanner.Text()))
	if choice == "o" || choice == "ours" {
		return "ours"
	}
	if choice == "t" || choice == "theirs" {
		return "theirs"
	}

	return choice
}

// resolveConflict resolves a conflict by checking out the chosen version
func resolveConflict(file, choice string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	var checkoutFlag string
	switch choice {
	case "o", "ours":
		checkoutFlag = "--ours"
	case "t", "theirs":
		checkoutFlag = "--theirs"
	default:
		return fmt.Errorf("invalid choice: %s", choice)
	}

	// Checkout the chosen version using git checkout
	checkoutCmd := exec.CommandContext(ctx, "git", "checkout", checkoutFlag, "--", file)
	var stdout, stderr bytes.Buffer
	checkoutCmd.Stdout = &stdout
	checkoutCmd.Stderr = &stderr

	if err := checkoutCmd.Run(); err != nil {
		return fmt.Errorf("failed to checkout version: %w\nstderr: %s", err, stderr.String())
	}

	// Stage the resolved file
	addCmd := exec.CommandContext(ctx, "git", "add", file)
	stdout.Reset()
	stderr.Reset()
	addCmd.Stdout = &stdout
	addCmd.Stderr = &stderr

	if err := addCmd.Run(); err != nil {
		return fmt.Errorf("failed to stage resolved file: %w\nstderr: %s", err, stderr.String())
	}

	fmt.Printf("✅ Conflict in '%s' resolved!\n", file)
	return nil
}

// resolveAllConflicts resolves all conflicts using the specified version
func resolveAllConflicts(useOurs bool) error {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	conflictedFiles, err := getConflictedFiles(ctx)
	if err != nil {
		return err
	}

	// Filter out empty strings
	var filteredFiles []string
	for _, f := range conflictedFiles {
		if f != "" {
			filteredFiles = append(filteredFiles, f)
		}
	}
	conflictedFiles = filteredFiles

	if len(conflictedFiles) == 0 {
		return fmt.Errorf("no conflicts to resolve")
	}

	fmt.Printf("📋 Found %d conflicted file(s)\n", len(conflictedFiles))
	fmt.Println("Files to resolve:")
	for _, file := range conflictedFiles {
		fmt.Printf("  - %s\n", file)
	}

	var choice string
	if useOurs {
		choice = "ours"
		fmt.Println("\n⚠️  This will resolve ALL conflicts using OUR version")
	} else {
		choice = "theirs"
		fmt.Println("\n⚠️  This will resolve ALL conflicts using THEIR version")
	}

	if !confirmAction() {
		fmt.Println("❌ Operation cancelled")
		return nil
	}

	fmt.Printf("\n🔄 Resolving all conflicts...\n")
	resolved := 0
	failed := 0

	for _, file := range conflictedFiles {
		if err := resolveConflict(file, choice); err != nil {
			fmt.Printf("❌ Failed to resolve '%s': %v\n", file, err)
			failed++
		} else {
			resolved++
		}
	}

	fmt.Printf("\n✅ Resolved %d file(s), %d failed\n", resolved, failed)
	return nil
}

// batchResolveAll resolves all conflicts interactively one by one
func batchResolveAll(files []string) error {
	fmt.Printf("📋 Found %d conflicted file(s)\n", len(files))
	fmt.Println("Resolving conflicts interactively...\n")

	resolved := 0
	skipped := 0

	for i, file := range files {
		fmt.Printf("\n[%d/%d] %s\n", i+1, len(files), file)
		fmt.Println(strings.Repeat("-", 70))

		// Show 3-way merge visualization
		if err := showThreeWayMerge(file); err != nil {
			fmt.Printf("⚠️  Failed to show 3-way merge: %v\n", err)
			if err := showConflictDiff(file); err != nil {
				fmt.Printf("⚠️  Failed to show diff\n")
			}
		}

		choice := getResolutionChoice(file)
		if choice == "" {
			fmt.Println("⏭️  Skipping this file...")
			skipped++
			continue
		}

		if err := resolveConflict(file, choice); err != nil {
			fmt.Printf("❌ Failed to resolve '%s': %v\n", file, err)
			continue
		}

		resolved++
	}

	fmt.Printf("\n✅ Resolved %d file(s), skipped %d\n", resolved, skipped)
	return nil
}

// autoResolveAll automatically resolves all conflicts based on history
func autoResolveAll(files []string) error {
	fmt.Printf("📋 Found %d conflicted file(s)\n", len(files))
	fmt.Println("🤖 Auto-detecting resolution based on history...\n")

	resolved := 0
	failed := 0

	for _, file := range files {
		fmt.Printf("Analyzing: %s\n", file)
		choice, err := autoDetectResolution(file)
		if err != nil {
			fmt.Printf("⚠️  Auto-detection failed for '%s': %v\n", file, err)
			failed++
			continue
		}

		fmt.Printf("  → Detected: %s\n", choice)
		if err := resolveConflict(file, choice); err != nil {
			fmt.Printf("❌ Failed to resolve '%s': %v\n", file, err)
			failed++
		} else {
			resolved++
		}
	}

	fmt.Printf("\n✅ Auto-resolved %d file(s), %d failed\n", resolved, failed)
	return nil
}

// autoDetectResolution attempts to auto-detect which version to use based on history
func autoDetectResolution(file string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	// Get current branch (ours)
	currentBranch, err := getCurrentBranch()
	if err != nil {
		return "", fmt.Errorf("failed to get current branch: %w", err)
	}

	// Get merging branch (theirs)
	mergingBranch, err := getMergingBranch()
	if err != nil {
		return "", fmt.Errorf("failed to get merging branch: %w", err)
	}

	// Get common ancestor
	ancestor, err := getCommonAncestor(file)
	if err != nil {
		return "", fmt.Errorf("failed to get common ancestor: %w", err)
	}

	// Get full ancestor hash
	ancestorCmd := exec.CommandContext(ctx, "git", "rev-parse", ancestor)
	var stdout, stderr bytes.Buffer
	ancestorCmd.Stdout = &stdout
	ancestorCmd.Stderr = &stderr

	if err := ancestorCmd.Run(); err != nil {
		// Try without rev-parse if ancestor is already a hash
		stdout.Reset()
		stdout.WriteString(ancestor)
	}

	ancestorHash := strings.TrimSpace(stdout.String())

	// Check which branch modified the file more recently
	// Count commits that modified the file in each branch since ancestor
	oursCountCmd := exec.CommandContext(ctx, "git", "rev-list", "--count", fmt.Sprintf("%s..%s", ancestorHash, currentBranch), "--", file)
	stdout.Reset()
	stderr.Reset()
	oursCountCmd.Stdout = &stdout
	oursCountCmd.Stderr = &stderr

	oursCount := 0
	if err := oursCountCmd.Run(); err == nil {
		fmt.Sscanf(stdout.String(), "%d", &oursCount)
	}

	theirsCountCmd := exec.CommandContext(ctx, "git", "rev-list", "--count", fmt.Sprintf("%s..%s", ancestorHash, mergingBranch), "--", file)
	stdout.Reset()
	stderr.Reset()
	theirsCountCmd.Stdout = &stdout
	theirsCountCmd.Stderr = &stderr

	theirsCount := 0
	if err := theirsCountCmd.Run(); err == nil {
		fmt.Sscanf(stdout.String(), "%d", &theirsCount)
	}

	// Heuristic: prefer the branch with more recent modifications
	// If both are equal, prefer ours (safer)
	if theirsCount > oursCount {
		return "theirs", nil
	}

	return "ours", nil
}
