package cmd

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"
)

var (
	logAuthor    string
	logSince     string
	logUntil     string
	logGrep      string
	logGraph     bool
	logStats     bool
	logLimit     int
	logAll       bool
	logNoFzf     bool
)

var logCmd = &cobra.Command{
	Use:   "log",
	Short: "Browse commit history interactively",
	Long: `Interactive commit history browser with filtering and preview capabilities.

This command provides an enhanced git log experience with:
- Interactive browsing using fzf (when available)
- Filter by author, date range, or message content
- Preview commit details and file changes
- Graph view showing branch structure
- Commit statistics (insertions/deletions)

Examples:
  githelper log                              # Browse all commits
  githelper log --author "John"              # Filter by author
  githelper log --since "2024-01-01"        # Commits since date
  githelper log --grep "bug"                 # Search commit messages
  githelper log --graph                      # Show branch graph
  githelper log --stats                      # Show commit statistics
  githelper log --limit 50                   # Limit to 50 commits`,
	RunE: runLog,
}

func init() {
	rootCmd.AddCommand(logCmd)

	logCmd.Flags().StringVar(&logAuthor, "author", "", "filter by author")
	logCmd.Flags().StringVar(&logSince, "since", "", "show commits after this date (YYYY-MM-DD)")
	logCmd.Flags().StringVar(&logUntil, "until", "", "show commits before this date (YYYY-MM-DD)")
	logCmd.Flags().StringVar(&logGrep, "grep", "", "search commit messages")
	logCmd.Flags().BoolVar(&logGraph, "graph", false, "show branch graph")
	logCmd.Flags().BoolVar(&logStats, "stats", false, "show commit statistics")
	logCmd.Flags().IntVar(&logLimit, "limit", 0, "limit number of commits")
	logCmd.Flags().BoolVar(&logAll, "all", false, "show all branches")
	logCmd.Flags().BoolVar(&logNoFzf, "no-fzf", false, "disable fzf even if available")
}

func runLog(cmd *cobra.Command, args []string) error {
	if err := checkGitRepo(); err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	// Get commits with filters
	commits, err := getCommitsWithFilters(ctx)
	if err != nil {
		return fmt.Errorf("failed to get commits: %w", err)
	}

	if len(commits) == 0 {
		fmt.Println("No commits found matching the specified filters.")
		return nil
	}

	// Show stats if requested
	if logStats {
		if err := showCommitStats(ctx, commits); err != nil {
			fmt.Printf("⚠️  Could not show stats: %v\n", err)
		}
		fmt.Println()
	}

	// Show graph view if requested
	if logGraph {
		if err := showGraphView(ctx); err != nil {
			return fmt.Errorf("failed to show graph: %w", err)
		}
		return nil
	}

	// Interactive browsing
	if logNoFzf {
		selectedCommit, err := selectCommitWithListForLog(ctx, commits)
		if err != nil {
			return err
		}
		if selectedCommit != "" {
			return showCommitDetails(ctx, selectedCommit)
		}
		return nil
	}

	// Try fzf first
	if _, err := exec.LookPath("fzf"); err == nil {
		selectedCommit, err := selectCommitWithFzfForLog(ctx, commits)
		if err != nil {
			return err
		}
		if selectedCommit != "" {
			return showCommitDetails(ctx, selectedCommit)
		}
		return nil
	}

	// Fallback to list
	selectedCommit, err := selectCommitWithListForLog(ctx, commits)
	if err != nil {
		return err
	}
	if selectedCommit != "" {
		return showCommitDetails(ctx, selectedCommit)
	}

	return nil
}

type Commit struct {
	Hash    string
	Message string
	Author  string
	Date    string
}

func getCommitsWithFilters(ctx context.Context) ([]Commit, error) {
	var args []string
	args = append(args, "log", "--format=%H|%an|%ad|%s", "--date=short")

	// Add filters
	if logAuthor != "" {
		args = append(args, "--author", logAuthor)
	}
	if logSince != "" {
		args = append(args, "--since", logSince)
	}
	if logUntil != "" {
		args = append(args, "--until", logUntil)
	}
	if logGrep != "" {
		args = append(args, "--grep", logGrep)
	}
	if logAll {
		args = append(args, "--all")
	}
	if logLimit > 0 {
		args = append(args, "-n", strconv.Itoa(logLimit))
	}

	var stdout, stderr bytes.Buffer
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("git log failed: %w\nstderr: %s", err, stderr.String())
	}

	// Parse output
	var commits []Commit
	scanner := bufio.NewScanner(strings.NewReader(stdout.String()))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		parts := strings.SplitN(line, "|", 4)
		if len(parts) < 4 {
			continue
		}

		commits = append(commits, Commit{
			Hash:    parts[0],
			Author:  parts[1],
			Date:    parts[2],
			Message: parts[3],
		})
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("failed to parse commits: %w", err)
	}

	return commits, nil
}

func selectCommitWithFzfForLog(ctx context.Context, commits []Commit) (string, error) {
	// Create input for fzf
	// Format: fullHash|shortHash date author|message
	// This way {1} is the full hash (for preview), {2} is shortHash+date+author, {3} is message
	var input strings.Builder
	for _, commit := range commits {
		shortHash := commit.Hash
		if len(shortHash) >= 8 {
			shortHash = shortHash[:8]
		}
		fmt.Fprintf(&input, "%s|%s %s %s|%s\n", commit.Hash, shortHash, commit.Date, commit.Author, commit.Message)
	}

	// Create preview command - use {1} to get the full hash
	previewCmd := "git show --color=always --stat {1}"

	// Build fzf command
	fzfArgs := []string{
		"--ansi",
		"--height", "50%",
		"--reverse",
		"--preview", previewCmd,
		"--preview-window", "right:50%",
		"--delimiter", "|",
		"--with-nth", "2..", // Show date, author, and message (skip hash)
	}

	fzfCmd := exec.CommandContext(ctx, "fzf", fzfArgs...)
	fzfCmd.Stdin = strings.NewReader(input.String())
	fzfCmd.Stderr = os.Stderr

	output, err := fzfCmd.Output()
	if err != nil {
		return "", nil // User cancelled
	}

	// Extract commit hash from selection
	selected := strings.TrimSpace(string(output))
	if selected == "" {
		return "", nil
	}

	// Parse the selected line - format is: fullHash|shortHash date author|message
	// Extract the full hash (first field before |)
	parts := strings.SplitN(selected, "|", 2)
	if len(parts) < 1 {
		return "", fmt.Errorf("invalid selection format")
	}

	fullHash := strings.TrimSpace(parts[0])
	if len(fullHash) < 7 {
		return "", fmt.Errorf("invalid commit hash format")
	}

	// Verify hash exists in commits
	for _, commit := range commits {
		if commit.Hash == fullHash || strings.HasPrefix(commit.Hash, fullHash) {
			return commit.Hash, nil
		}
	}

	return "", fmt.Errorf("commit not found")
}

func selectCommitWithListForLog(ctx context.Context, commits []Commit) (string, error) {
	fmt.Println("\nCommits:")
	fmt.Println(strings.Repeat("-", 80))

	// Limit display to avoid overwhelming terminal
	displayLimit := len(commits)
	if displayLimit > 50 {
		displayLimit = 50
		fmt.Printf("(Showing first %d of %d commits)\n\n", displayLimit, len(commits))
	} else {
		fmt.Println()
	}

	for i := 0; i < displayLimit; i++ {
		commit := commits[i]
		shortHash := commit.Hash
		if len(shortHash) >= 8 {
			shortHash = shortHash[:8]
		}
		fmt.Printf("%2d: %s %s | %s | %s\n", i+1, shortHash, commit.Date, commit.Author, commit.Message)
	}

	if len(commits) > displayLimit {
		fmt.Printf("\n... and %d more commits\n", len(commits)-displayLimit)
	}

	fmt.Print("\nSelect commit number (or press Enter to cancel): ")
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
	if _, err := fmt.Sscanf(input, "%d", &index); err != nil {
		return "", fmt.Errorf("invalid selection: must be a number")
	}

	if index < 1 || index > len(commits) {
		return "", fmt.Errorf("invalid selection: must be between 1 and %d", len(commits))
	}

	return commits[index-1].Hash, nil
}

func showCommitDetails(ctx context.Context, commitHash string) error {
	var stdout, stderr bytes.Buffer
	cmd := exec.CommandContext(ctx, "git", "show", "--stat", "--color=always", commitHash)
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to show commit: %w\nstderr: %s", err, stderr.String())
	}

	fmt.Println(stdout.String())
	return nil
}

func showGraphView(ctx context.Context) error {
	var args []string
	args = append(args, "log", "--graph", "--oneline", "--decorate", "--color=always")

	// Add filters
	if logAll {
		args = append(args, "--all")
	}
	if logAuthor != "" {
		args = append(args, "--author", logAuthor)
	}
	if logSince != "" {
		args = append(args, "--since", logSince)
	}
	if logUntil != "" {
		args = append(args, "--until", logUntil)
	}
	if logGrep != "" {
		args = append(args, "--grep", logGrep)
	}
	if logLimit > 0 {
		args = append(args, "-n", strconv.Itoa(logLimit))
	}

	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	return cmd.Run()
}

func showCommitStats(ctx context.Context, commits []Commit) error {
	if len(commits) == 0 {
		return nil
	}

	fmt.Println("\n📊 Commit Statistics:")
	fmt.Println(strings.Repeat("-", 80))

	var totalInsertions, totalDeletions int
	var authorStats = make(map[string]int)

	for _, commit := range commits {
		authorStats[commit.Author]++

		// Get stats for this commit
		var stdout, stderr bytes.Buffer
		cmd := exec.CommandContext(ctx, "git", "show", "--stat", "--format=", commit.Hash)
		cmd.Stdout = &stdout
		cmd.Stderr = &stderr

		if err := cmd.Run(); err != nil {
			continue // Skip if can't get stats
		}

		// Parse stats output
		scanner := bufio.NewScanner(strings.NewReader(stdout.String()))
		for scanner.Scan() {
			line := scanner.Text()
			if strings.Contains(line, "changed") && strings.Contains(line, "insertion") {
				// Parse "X files changed, Y insertions(+), Z deletions(-)"
				parts := strings.Fields(line)
				for i, part := range parts {
					if strings.Contains(part, "insertion") && i > 0 {
						if num, err := strconv.Atoi(parts[i-1]); err == nil {
							totalInsertions += num
						}
					}
					if strings.Contains(part, "deletion") && i > 0 {
						if num, err := strconv.Atoi(parts[i-1]); err == nil {
							totalDeletions += num
						}
					}
				}
			}
		}
	}

	fmt.Printf("Total commits: %d\n", len(commits))
	fmt.Printf("Total insertions: +%d\n", totalInsertions)
	fmt.Printf("Total deletions: -%d\n", totalDeletions)
	fmt.Printf("Net change: %+d\n", totalInsertions-totalDeletions)

	if len(authorStats) > 0 {
		fmt.Println("\nCommits by author:")
		for author, count := range authorStats {
			fmt.Printf("  %s: %d\n", author, count)
		}
	}

	return nil
}

