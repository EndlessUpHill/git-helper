package cmd

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/spf13/cobra"
)

var worktreeCmd = &cobra.Command{
	Use:   "worktree",
	Short: "Manage git worktrees",
	Long: `Simplify git worktree management with easy-to-use commands.

This command helps you manage multiple git worktrees:
- List all worktrees
- Get information about worktrees
- Create new worktrees
- Remove worktrees
- Switch between worktrees
- Lock/unlock worktrees
- Prune stale worktrees
- Repair broken worktrees
- Clean up merged worktrees
- Pull updates in worktrees

Example:
  githelper worktree list                    # List all worktrees
  githelper worktree info                    # Show info about current worktree
  githelper worktree create dev              # Create new worktree for 'dev' branch
  githelper worktree switch                  # Switch to another worktree
  githelper worktree remove ../dev-worktree  # Remove a worktree
  githelper worktree lock ../dev-worktree    # Lock a worktree
  githelper worktree unlock ../dev-worktree  # Unlock a worktree
  githelper worktree prune                   # Prune stale worktrees
  githelper worktree repair                 # Repair broken worktrees
  githelper worktree cleanup                # Remove worktrees for merged branches`,
}

// Subcommands
var (
	listCmd = &cobra.Command{
		Use:   "list",
		Short: "List all worktrees",
		Long: `List all git worktrees in the repository.

 throughlytrees are displayed with their paths, branches, and lock status.

Example:
  githelper worktree list`,
		RunE: runWorktreeList,
	}

	infoCmd = &cobra.Command{
		Use:   "info [path]",
		Short: "Show information about a worktree",
		Long: `Show detailed information about a specific worktree.

If no path is provided, shows information about the current worktree.

Example:
  githelper worktree info
  githelper worktree info ../dev-worktree`,
		RunE: runWorktreeInfo,
	}

	switchCmd = &cobra.Command{
		Use:   "switch",
		Short: "Switch to another worktree",
		Long: `Switch to another worktree by selecting it interactively.

This command lists all available worktrees and lets you select one.
Note: This prints instructions rather than changing directory, as directory
changes don't work properly in shell integration.

Example:
  githelper worktree switch`,
		RunE: runWorktreeSwitch,
	}

	createCmd = &cobra.Command{
		Use:   "create [branch] [path]",
		Short: "Create a new worktree",
		Long: `Create a new worktree for a branch.

If path is not provided, it will be created next to the main worktree.
If branch doesn't exist, it will be created.

Example:
  githelper worktree create dev
  githelper worktree create feature-x ../feature-x-worktree
  githelper worktree create -b new-feature ../new-feature-worktree`,
		Args: cobra.RangeArgs(1, 2),
		RunE: runWorktreeCreate,
	}

	removeCmd = &cobra.Command{
		Use:   "remove [path]",
		Short: "Remove a worktree",
		Long: `Remove a worktree. The worktree must be clean (no uncommitted changes).

Example:
  githelper worktree remove ../dev-worktree`,
		Args: cobra.ExactArgs(1),
		RunE: runWorktreeRemove,
	}

	lockCmd = &cobra.Command{
		Use:   "lock [path]",
		Short: "Lock a worktree",
		Long: `Lock a worktree to prevent it from being pruned automatically.

Example:
  githelper worktree lock ../dev-worktree`,
		Args: cobra.ExactArgs(1),
		RunE: runWorktreeLock,
	}

	unlockCmd = &cobra.Command{
		Use:   "unlock [path]",
		Short: "Unlock a worktree",
		Long: `Unlock a worktree to allow it to be pruned.

Example:
  githelper worktree unlock ../dev-worktree`,
		Args: cobra.ExactArgs(1),
		RunE: runWorktreeUnlock,
	}

	worktreePruneCmd = &cobra.Command{
		Use:   "prune",
		Short: "Prune stale worktrees",
		Long: `Prune worktrees that have been removed but still have an entry in
the repository's worktree list.

Example:
  githelper worktree prune`,
		RunE: runWorktreePrune,
	}

	repairCmd = &cobra.Command{
		Use:   "repair [path]",
		Short: "Repair a broken worktree",
		Long: `Repair a worktree if its administrative files have been corrupted.

Example:
  githelper worktree repair ../dev-worktree`,
		Args: cobra.ExactArgs(1),
		RunE: runWorktreeRepair,
	}

	cleanupCmd = &cobra.Command{
		Use:   "cleanup",
		Short: "Remove worktrees for merged branches",
		Long: `Remove worktrees for branches that have been merged into the main branch.

Example:
  githelper worktree cleanup`,
		RunE: runWorktreeCleanup,
	}

	pullCmd = &cobra.Command{
		Use:   "pull [path]",
		Short: "Pull updates in a worktree",
		Long: `Pull updates in a worktree. If no path is provided, uses current worktree.

Example:
  githelper worktree pull
  githelper worktree pull ../dev-worktree`,
		RunE: runWorktreePull,
	}
)

var (
	worktreeCreateBranch bool
)

func init() {
	rootCmd.AddCommand(worktreeCmd)
	worktreeCmd.AddCommand(listCmd)
	worktreeCmd.AddCommand(infoCmd)
	worktreeCmd.AddCommand(switchCmd)
	worktreeCmd.AddCommand(createCmd)
	worktreeCmd.AddCommand(removeCmd)
	worktreeCmd.AddCommand(lockCmd)
	worktreeCmd.AddCommand(unlockCmd)
	worktreeCmd.AddCommand(worktreePruneCmd)
	worktreeCmd.AddCommand(repairCmd)
	worktreeCmd.AddCommand(cleanupCmd)
	worktreeCmd.AddCommand(pullCmd)

	createCmd.Flags().BoolVarP(&worktreeCreateBranch, "branch", "b", false, "create branch if it doesn't exist")
}

// WorktreeInfo represents information about a worktree
type WorktreeInfo struct {
	Path       string
	Branch     string
	Commit     string
	Locked     bool
	Bare       bool
	Detached   bool
}

func runWorktreeList(cmd *cobra.Command, args []string) error {
	if err := checkGitRepo(); err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	worktrees, err := listWorktrees(ctx)
	if err != nil {
		return fmt.Errorf("failed to list worktrees: %w", err)
	}

	if len(worktrees) == 0 {
		fmt.Println("No worktrees found.")
		return nil
	}

	fmt.Printf("\n📋 Worktrees (%d):\n\n", len(worktrees))
	for i, wt := range worktrees {
		locked := ""
		if wt.Locked {
			locked = " 🔒"
		}
		branch := wt.Branch
		if branch == "" {
			branch = "(detached)"
		}
		fmt.Printf("%d. %s%s\n", i+1, wt.Path, locked)
		fmt.Printf("   Branch: %s\n", branch)
		if wt.Commit != "" {
			fmt.Printf("   Commit: %s\n", wt.Commit)
		}
		fmt.Println()
	}

	return nil
}

func runWorktreeInfo(cmd *cobra.Command, args []string) error {
	if err := checkGitRepo(); err != nil {
		return err
	}

	var targetPath string
	if len(args) > 0 {
		targetPath = args[0]
	} else {
		// Get current worktree path
		var err error
		targetPath, err = getCurrentWorktreePath()
		if err != nil {
			return fmt.Errorf("failed to get current worktree path: %w", err)
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	info, err := getWorktreeInfo(ctx, targetPath)
	if err != nil {
		return fmt.Errorf("failed to get worktree info: %w", err)
	}

	fmt.Printf("\n📋 Worktree Information:\n\n")
	fmt.Printf("Path:   %s\n", info.Path)
	if info.Branch != "" {
		fmt.Printf("Branch: %s\n", info.Branch)
	} else {
		fmt.Printf("Branch: (detached HEAD)\n")
	}
	if info.Commit != "" {
		fmt.Printf("Commit: %s\n", info.Commit)
	}
	if info.Locked {
		fmt.Printf("Status: 🔒 Locked\n")
	} else {
		fmt.Printf("Status: ✓ Active\n")
	}
	if info.Bare {
		fmt.Printf("Type:   Bare repository\n")
	}
	if info.Detached {
		fmt.Printf("State:  Detached HEAD\n")
	}

	return nil
}

func runWorktreeSwitch(cmd *cobra.Command, args []string) error {
	if err := checkGitRepo(); err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	worktree, err := selectWorktree(ctx)
	if err != nil {
		return err
	}
	if worktree == "" {
		return fmt.Errorf("no worktree selected")
	}

	// Get absolute path
	absPath, err := filepath.Abs(worktree)
	if err != nil {
		return fmt.Errorf("failed to get absolute path: %w", err)
	}

	fmt.Printf("\n🔄 Selected worktree: %s\n", worktree)
	fmt.Printf("✅ To switch to this worktree, run:\n")
	fmt.Printf("   cd %s\n", absPath)
	fmt.Printf("\nOr use your shell's cd command:\n")
	fmt.Printf("   cd %s\n", worktree)

	return nil
}

func runWorktreeCreate(cmd *cobra.Command, args []string) error {
	if err := checkGitRepo(); err != nil {
		return err
	}

	branch := args[0]
	var worktreePath string

	if len(args) > 1 {
		worktreePath = args[1]
	} else {
		// Generate path based on branch name
		mainWorktreePath, err := getMainWorktreePath()
		if err != nil {
			return fmt.Errorf("failed to get main worktree path: %w", err)
		}
		mainDir := filepath.Dir(mainWorktreePath)
		worktreePath = filepath.Join(mainDir, branch+"-worktree")
	}

	// Validate path doesn't exist
	if _, err := os.Stat(worktreePath); err == nil {
		return fmt.Errorf("path already exists: %s", worktreePath)
	}

	// Validate branch exists (unless creating new branch)
	if !worktreeCreateBranch {
		validateCtx, validateCancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer validateCancel()

		if err := validateBranchExistsWithContext(validateCtx, branch); err != nil {
			return fmt.Errorf("branch '%s' does not exist: %w\nUse --branch/-b to create it", branch, err)
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	fmt.Printf("🌱 Creating worktree for branch '%s' at '%s'...\n", branch, worktreePath)

	var createArgs []string
	if worktreeCreateBranch {
		createArgs = []string{"worktree", "add", "-b", branch, worktreePath}
	} else {
		createArgs = []string{"worktree", "add", worktreePath, branch}
	}

	var stdout, stderr bytes.Buffer
	createCmd := exec.CommandContext(ctx, "git", createArgs...)
	createCmd.Stdout = &stdout
	createCmd.Stderr = &stderr

	if err := createCmd.Run(); err != nil {
		return fmt.Errorf("failed to create worktree: %w\nstdout: %s\nstderr: %s", err, stdout.String(), stderr.String())
	}

	fmt.Printf("✅ Worktree created at: %s\n", worktreePath)
	fmt.Printf("✅ To switch to this worktree, run:\n")
	fmt.Printf("   cd %s\n", worktreePath)

	return nil
}

func runWorktreeRemove(cmd *cobra.Command, args []string) error {
	if err := checkGitRepo(); err != nil {
		return err
	}

	worktreePath := args[0]

	// Validate worktree exists
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	worktrees, err := listWorktrees(ctx)
	if err != nil {
		return fmt.Errorf("failed to list worktrees: %w", err)
	}

	var found bool
	for _, wt := range worktrees {
		if wt.Path == worktreePath {
			found = true
			break
		}
	}

	if !found {
		return fmt.Errorf("worktree not found: %s", worktreePath)
	}

	// Confirm removal
	fmt.Printf("🗑️  This will remove worktree: %s\n", worktreePath)
	if !confirmAction() {
		fmt.Println("❌ Operation cancelled")
		return nil
	}

	fmt.Printf("🗑️  Removing worktree: %s\n", worktreePath)

	var stdout, stderr bytes.Buffer
	removeCmd := exec.CommandContext(ctx, "git", "worktree", "remove", worktreePath)
	removeCmd.Stdout = &stdout
	removeCmd.Stderr = &stderr

	if err := removeCmd.Run(); err != nil {
		return fmt.Errorf("failed to remove worktree: %w\nstdout: %s\nstderr: %s", err, stdout.String(), stderr.String())
	}

	fmt.Printf("✅ Worktree removed: %s\n", worktreePath)
	return nil
}

func runWorktreeLock(cmd *cobra.Command, args []string) error {
	if err := checkGitRepo(); err != nil {
		return err
	}

	worktreePath := args[0]

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	fmt.Printf("🔒 Locking worktree: %s\n", worktreePath)

	var stdout, stderr bytes.Buffer
	lockCmd := exec.CommandContext(ctx, "git", "worktree", "lock", worktreePath)
	lockCmd.Stdout = &stdout
	lockCmd.Stderr = &stderr

	if err := lockCmd.Run(); err != nil {
		return fmt.Errorf("failed to lock worktree: %w\nstdout: %s\nstderr: %s", err, stdout.String(), stderr.String())
	}

	fmt.Printf("✅ Worktree locked: %s\n", worktreePath)
	return nil
}

func runWorktreeUnlock(cmd *cobra.Command, args []string) error {
	if err := checkGitRepo(); err != nil {
		return err
	}

	worktreePath := args[0]

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	fmt.Printf("🔓 Unlocking worktree: %s\n", worktreePath)

	var stdout, stderr bytes.Buffer
	unlockCmd := exec.CommandContext(ctx, "git", "worktree", "unlock", worktreePath)
	unlockCmd.Stdout = &stdout
	unlockCmd.Stderr = &stderr

	if err := unlockCmd.Run(); err != nil {
		return fmt.Errorf("failed to unlock worktree: %w\nstdout: %s\nstderr: %s", err, stdout.String(), stderr.String())
	}

	fmt.Printf("✅ Worktree unlocked: %s\n", worktreePath)
	return nil
}

func runWorktreePrune(cmd *cobra.Command, args []string) error {
	if err := checkGitRepo(); err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	fmt.Printf("🧹 Pruning stale worktrees...\n")

	var stdout, stderr bytes.Buffer
	pruneCmd := exec.CommandContext(ctx, "git", "worktree", "prune")
	pruneCmd.Stdout = &stdout
	pruneCmd.Stderr = &stderr

	if err := pruneCmd.Run(); err != nil {
		return fmt.Errorf("failed to prune worktrees: %w\nstdout: %s\nstderr: %s", err, stdout.String(), stderr.String())
	}

	output := stdout.String()
	if output != "" {
		fmt.Print(output)
	}

	fmt.Println("✅ Prune complete!")
	return nil
}

func runWorktreeRepair(cmd *cobra.Command, args []string) error {
	if err := checkGitRepo(); err != nil {
		return err
	}

	worktreePath := args[0]

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	fmt.Printf("🔧 Repairing worktree: %s\n", worktreePath)

	var stdout, stderr bytes.Buffer
	repairCmd := exec.CommandContext(ctx, "git", "worktree", "repair", worktreePath)
	repairCmd.Stdout = &stdout
	repairCmd.Stderr = &stderr

	if err := repairCmd.Run(); err != nil {
		return fmt.Errorf("failed to repair worktree: %w\nstdout: %s\nstderr: %s", err, stdout.String(), stderr.String())
	}

	output := stdout.String()
	if output != "" {
		fmt.Print(output)
	}

	fmt.Printf("✅ Worktree repaired: %s\n", worktreePath)
	return nil
}

func runWorktreeCleanup(cmd *cobra.Command, args []string) error {
	if err := checkGitRepo(); err != nil {
		return err
	}

	// Detect main branch
	mainBranch, err := detectMainBranch()
	if err != nil {
		return fmt.Errorf("could not detect main branch: %w\nPlease specify with --base", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	// Get merged branches
	var stdout, stderr bytes.Buffer
	mergedCmd := exec.CommandContext(ctx, "git", "branch", "--merged", mainBranch)
	mergedCmd.Stdout = &stdout
	mergedCmd.Stderr = &stderr

	if err := mergedCmd.Run(); err != nil {
		return fmt.Errorf("failed to get merged branches: %w\nstderr: %s", err, stderr.String())
	}

	branches := strings.Split(strings.TrimSpace(stdout.String()), "\n")
	worktrees, err := listWorktrees(ctx)
	if err != nil {
		return fmt.Errorf("failed to list worktrees: %w", err)
	}

	var toRemove []WorktreeInfo
	for _, branch := range branches {
		branch = strings.TrimSpace(branch)
		branch = strings.TrimPrefix(branch, "* ")
		branch = strings.TrimSpace(branch)
		if branch == mainBranch || branch == "" {
			continue
		}

		// Find worktree for this branch
		for _, wt := range worktrees {
			if wt.Branch == branch {
				toRemove = append(toRemove, wt)
				break
			}
		}
	}

	if len(toRemove) == 0 {
		fmt.Println("✅ No worktrees for merged branches found.")
		return nil
	}

	fmt.Printf("\n🗑️  Found %d worktree(s) for merged branches:\n", len(toRemove))
	for _, wt := range toRemove {
		fmt.Printf("   - %s (branch: %s)\n", wt.Path, wt.Branch)
	}

	if !confirmAction() {
		fmt.Println("❌ Operation cancelled")
		return nil
	}

	// Remove worktrees
	for _, wt := range toRemove {
		fmt.Printf("\n🗑️  Removing worktree: %s\n", wt.Path)
		var removeStdout, removeStderr bytes.Buffer
		removeCmd := exec.CommandContext(ctx, "git", "worktree", "remove", wt.Path)
		removeCmd.Stdout = &removeStdout
		removeCmd.Stderr = &removeStderr

		if err := removeCmd.Run(); err != nil {
			fmt.Printf("⚠️  Failed to remove %s: %v\n", wt.Path, err)
			if removeStderr.String() != "" {
				fmt.Printf("   Error: %s\n", removeStderr.String())
			}
			continue
		}
		fmt.Printf("✅ Removed: %s\n", wt.Path)
	}

	fmt.Println("\n✅ Cleanup complete!")
	return nil
}

func runWorktreePull(cmd *cobra.Command, args []string) error {
	if err := checkGitRepo(); err != nil {
		return err
	}

	var worktreePath string
	if len(args) > 0 {
		worktreePath = args[0]
	} else {
		var err error
		worktreePath, err = getCurrentWorktreePath()
		if err != nil {
			return fmt.Errorf("failed to get current worktree path: %w", err)
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	fmt.Printf("🔄 Pulling updates in worktree: %s\n", worktreePath)

	// Change to worktree directory for pull
	var stdout, stderr bytes.Buffer
	pullCmd := exec.CommandContext(ctx, "git", "-C", worktreePath, "pull")
	pullCmd.Stdout = &stdout
	pullCmd.Stderr = &stderr

	if err := pullCmd.Run(); err != nil {
		return fmt.Errorf("failed to pull updates: %w\nstdout: %s\nstderr: %s", err, stdout.String(), stderr.String())
	}

	output := stdout.String()
	if output != "" {
		fmt.Print(output)
	}

	fmt.Println("✅ Updates pulled successfully!")
	return nil
}

// Helper functions

func listWorktrees(ctx context.Context) ([]WorktreeInfo, error) {
	var stdout, stderr bytes.Buffer
	cmd := exec.CommandContext(ctx, "git", "worktree", "list", "--porcelain")
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("git worktree list failed: %w\nstderr: %s", err, stderr.String())
	}

	var worktrees []WorktreeInfo
	var current WorktreeInfo

	lines := strings.Split(stdout.String(), "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			if current.Path != "" {
				worktrees = append(worktrees, current)
				current = WorktreeInfo{}
			}
			continue
		}

		if strings.HasPrefix(line, "worktree ") {
			if current.Path != "" {
				worktrees = append(worktrees, current)
			}
			current = WorktreeInfo{
				Path: strings.TrimPrefix(line, "worktree "),
			}
		} else if strings.HasPrefix(line, "HEAD ") {
			commit := strings.TrimPrefix(line, "HEAD ")
			current.Commit = commit
		} else if strings.HasPrefix(line, "branch ") {
			branch := strings.TrimPrefix(line, "branch ")
			// Remove refs/heads/ prefix if present
			branch = strings.TrimPrefix(branch, "refs/heads/")
			current.Branch = branch
		} else if strings.HasPrefix(line, "locked") {
			current.Locked = true
		} else if strings.HasPrefix(line, "bare") {
			current.Bare = true
		} else if strings.HasPrefix(line, "detached") {
			current.Detached = true
		}
	}

	if current.Path != "" {
		worktrees = append(worktrees, current)
	}

	return worktrees, nil
}

func getWorktreeInfo(ctx context.Context, path string) (*WorktreeInfo, error) {
	worktrees, err := listWorktrees(ctx)
	if err != nil {
		return nil, err
	}

	absPath, err := filepath.Abs(path)
	if err != nil {
		return nil, fmt.Errorf("failed to get absolute path: %w", err)
	}

	for _, wt := range worktrees {
		wtAbsPath, err := filepath.Abs(wt.Path)
		if err == nil && wtAbsPath == absPath {
			return &wt, nil
		}
		if wt.Path == path {
			return &wt, nil
		}
	}

	return nil, fmt.Errorf("worktree not found: %s", path)
}

func getCurrentWorktreePath() (string, error) {
	cmd := exec.Command("git", "rev-parse", "--show-toplevel")
	output, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("failed to get current worktree path: %w", err)
	}
	return strings.TrimSpace(string(output)), nil
}

func getMainWorktreePath() (string, error) {
	// Get git dir
	cmd := exec.Command("git", "rev-parse", "--git-dir")
	output, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("failed to get git dir: %w", err)
	}

	gitDir := strings.TrimSpace(string(output))
	// Git dir might be relative, so resolve it
	absGitDir, err := filepath.Abs(gitDir)
	if err != nil {
		return "", fmt.Errorf("failed to resolve git dir: %w", err)
	}

	// Main worktree is the parent of .git directory (or the git dir itself if bare)
	// For worktrees, git dir is .git/worktrees/<name>
	if strings.Contains(absGitDir, filepath.Join(".git", "worktrees")) {
		// We're in a worktree, find the main one
		// Go up from .git/worktrees/<name> to .git/worktrees to git dir to main worktree
		parts := strings.Split(absGitDir, filepath.Join(".git", "worktrees"))
		if len(parts) > 0 {
			mainGitDir := parts[0] + ".git"
			mainWorktree := filepath.Dir(mainGitDir)
			return mainWorktree, nil
		}
	}

	// Main worktree is parent of .git
	mainWorktree := filepath.Dir(absGitDir)
	return mainWorktree, nil
}

func selectWorktree(ctx context.Context) (string, error) {
	worktrees, err := listWorktrees(ctx)
	if err != nil {
		return "", err
	}

	if len(worktrees) == 0 {
		return "", fmt.Errorf("no worktrees found")
	}

	var worktreePaths []string
	for _, wt := range worktrees {
		worktreePaths = append(worktreePaths, wt.Path)
	}

	// Try using fzf if available
	if !noFzf {
		if _, err := exec.LookPath("fzf"); err == nil {
			return selectWorktreeWithFzf(worktreePaths)
		}
	}
	return selectWorktreeWithList(worktreePaths)
}

func selectWorktreeWithFzf(worktrees []string) (string, error) {
	// Create input for fzf
	var input strings.Builder
	for _, worktree := range worktrees {
		fmt.Fprintln(&input, worktree)
	}

	// Create preview command that shows git status
	previewCmd := "cd {} && git status --short"

	fzfCmd := exec.Command("fzf",
		"--height", "50%",
		"--reverse",
		"--preview", previewCmd,
		"--preview-window", "right:50%")

	fzfCmd.Stdin = strings.NewReader(input.String())
	fzfCmd.Stderr = os.Stderr

	output, err := fzfCmd.Output()
	if err != nil {
		return "", nil // User cancelled
	}

	return strings.TrimSpace(string(output)), nil
}

func selectWorktreeWithList(worktrees []string) (string, error) {
	fmt.Println("\nAvailable worktrees:")
	for i, worktree := range worktrees {
		fmt.Printf("%2d: %s\n", i+1, worktree)
	}

	fmt.Print("\nSelect worktree number (or press Enter to cancel): ")
	scanner := bufio.NewScanner(os.Stdin)
	if !scanner.Scan() {
		if err := scanner.Err(); err != nil {
			return "", fmt.Errorf("failed to read input: %w", err)
		}
		return "", nil // EOF
	}

	input := strings.TrimSpace(scanner.Text())
	if input == "" {
		return "", nil
	}

	var index int
	if _, err := fmt.Sscanf(input, "%d", &index); err != nil || index < 1 || index > len(worktrees) {
		return "", fmt.Errorf("invalid selection: must be a number between 1 and %d", len(worktrees))
	}

	return worktrees[index-1], nil
}

func validateBranchExistsWithContext(ctx context.Context, branch string) error {
	// Check local branch
	var stdout, stderr bytes.Buffer
	cmd := exec.CommandContext(ctx, "git", "rev-parse", "--verify", branch)
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err == nil {
		return nil
	}

	// Check remote branch
	stdout.Reset()
	stderr.Reset()
	cmd = exec.CommandContext(ctx, "git", "rev-parse", "--verify", fmt.Sprintf("origin/%s", branch))
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err == nil {
		return nil
	}

	return fmt.Errorf("branch '%s' not found locally or remotely", branch)
}
