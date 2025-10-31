package cmd

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"github.com/EndlessUphill/git-helper/internal/github"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var (
	prTitle       string
	prBody        string
	prBase        string
	prDraft       bool
	prLabels      []string
	prReviewers   []string
	prMergeMethod string
)

var prCmd = &cobra.Command{
	Use:   "pr",
	Short: "Manage GitHub pull requests",
	Long: `Create, view, and manage GitHub pull requests from the command line.

This command provides a convenient way to interact with GitHub pull requests
without leaving your terminal.`,
}

var prCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a new pull request",
	Long: `Create a new pull request from the current branch to the base branch.

This command will:
1. Detect the current branch and base branch (main/master)
2. Open an editor for PR title and description (unless provided via flags)
3. Create the pull request on GitHub
4. Optionally add labels, reviewers, and assignees

Example:
  githelper pr create
  githelper pr create --title "Add feature X" --draft
  githelper pr create --base develop --reviewers user1,user2`,
	RunE: runPRCreate,
}

var prListCmd = &cobra.Command{
	Use:   "list",
	Short: "List pull requests",
	Long: `List pull requests for the current repository.

Example:
  githelper pr list
  githelper pr list --state open
  githelper pr list --state closed`,
	RunE: runPRList,
}

var prViewCmd = &cobra.Command{
	Use:   "view [number]",
	Short: "View a pull request",
	Long: `View details of a specific pull request.

Example:
  githelper pr view 123`,
	Args: cobra.ExactArgs(1),
	RunE: runPRView,
}

var prMergeCmd = &cobra.Command{
	Use:   "merge [number]",
	Short: "Merge a pull request",
	Long: `Merge a pull request on GitHub.

Merge methods:
  - merge: Create a merge commit
  - squash: Squash and merge
  - rebase: Rebase and merge

Example:
  githelper pr merge 123
  githelper pr merge 123 --method squash`,
	Args: cobra.ExactArgs(1),
	RunE: runPRMerge,
}

var prCloseCmd = &cobra.Command{
	Use:   "close [number]",
	Short: "Close a pull request",
	Long: `Close a pull request without merging.

Example:
  githelper pr close 123`,
	Args: cobra.ExactArgs(1),
	RunE: runPRClose,
}

var prCommentCmd = &cobra.Command{
	Use:   "comment [number]",
	Short: "Add a comment to a pull request",
	Long: `Add a comment to a pull request.

Example:
  githelper pr comment 123
  githelper pr comment 123 --message "LGTM!"`,
	Args: cobra.ExactArgs(1),
	RunE: runPRComment,
}

func init() {
	rootCmd.AddCommand(prCmd)
	prCmd.AddCommand(prCreateCmd)
	prCmd.AddCommand(prListCmd)
	prCmd.AddCommand(prViewCmd)
	prCmd.AddCommand(prMergeCmd)
	prCmd.AddCommand(prCloseCmd)
	prCmd.AddCommand(prCommentCmd)

	// PR create flags
	prCreateCmd.Flags().StringVarP(&prTitle, "title", "t", "", "PR title")
	prCreateCmd.Flags().StringVarP(&prBody, "body", "b", "", "PR description")
	prCreateCmd.Flags().StringVar(&prBase, "base", "", "base branch (default: main/master)")
	prCreateCmd.Flags().BoolVar(&prDraft, "draft", false, "create as draft PR")
	prCreateCmd.Flags().StringSliceVar(&prLabels, "labels", []string{}, "comma-separated labels")
	prCreateCmd.Flags().StringSliceVar(&prReviewers, "reviewers", []string{}, "comma-separated reviewers")

	// PR list flags
	prListCmd.Flags().StringP("state", "s", "open", "filter by state: open, closed, all")

	// PR merge flags
	prMergeCmd.Flags().StringVarP(&prMergeMethod, "method", "m", "merge", "merge method: merge, squash, rebase")
}

func runPRCreate(cmd *cobra.Command, args []string) error {
	if err := checkGitRepo(); err != nil {
		return err
	}

	// Get GitHub client
	client, owner, repo, err := getGitHubClient()
	if err != nil {
		return err
	}

	// Get current branch
	currentBranch, err := getCurrentBranch()
	if err != nil {
		return err
	}

	// Detect base branch
	var baseBranch string
	if prBase != "" {
		baseBranch = prBase
	} else {
		detected, err := detectMainBranch()
		if err != nil {
			return fmt.Errorf("could not detect base branch: %w\nPlease specify with --base", err)
		}
		baseBranch = detected
	}

	// Check if branch is pushed
	if err := ensureBranchPushed(currentBranch); err != nil {
		return err
	}

	// Get title and body
	var title, body string
	if prTitle == "" || prBody == "" {
		edited, err := editPRDescription(prTitle, prBody, currentBranch, baseBranch)
		if err != nil {
			return err
		}
		title = edited.Title
		body = edited.Body
	} else {
		title = prTitle
		body = prBody
	}

	if title == "" {
		return fmt.Errorf("PR title cannot be empty")
	}

	// Parse labels and reviewers
	labels := parseStringSlice(prLabels)
	reviewers := parseStringSlice(prReviewers)

	// Create PR
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	fmt.Printf("📝 Creating pull request: %s -> %s\n", currentBranch, baseBranch)
	
	spinner := NewSpinner("Creating pull request on GitHub...")
	spinner.Start()
	
	pr, err := client.CreatePullRequest(ctx, owner, repo, github.PRConfig{
		Title:     title,
		Body:      body,
		Base:      baseBranch,
		Head:      currentBranch,
		Draft:     prDraft,
		Labels:    labels,
		Reviewers: reviewers,
	})
	
	spinner.Stop()
	
	if err != nil {
		return err
	}

	fmt.Printf("\n✅ Pull request created!\n")
	fmt.Printf("🔗 %s\n", pr.GetHTMLURL())
	fmt.Printf("📋 PR #%d: %s\n", pr.GetNumber(), pr.GetTitle())

	return nil
}

func runPRList(cmd *cobra.Command, args []string) error {
	if err := checkGitRepo(); err != nil {
		return err
	}

	client, owner, repo, err := getGitHubClient()
	if err != nil {
		return err
	}

	state, _ := cmd.Flags().GetString("state")
	if state == "" {
		state = "open"
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	spinner := NewSpinner(fmt.Sprintf("Fetching %s pull requests...", state))
	spinner.Start()
	
	prs, err := client.ListPullRequests(ctx, owner, repo, state)
	
	spinner.Stop()
	if err != nil {
		return err
	}

	if len(prs) == 0 {
		fmt.Printf("No %s pull requests found.\n", state)
		return nil
	}

	fmt.Printf("\n📋 Pull Requests (%d):\n\n", len(prs))
	for _, pr := range prs {
		stateIcon := "🟢"
		if pr.GetState() == "closed" {
			stateIcon = "🔴"
		}
		fmt.Printf("%s #%d: %s\n", stateIcon, pr.GetNumber(), pr.GetTitle())
		fmt.Printf("   %s\n", pr.GetHTMLURL())
		if pr.GetUser() != nil {
			fmt.Printf("   👤 %s\n", pr.GetUser().GetLogin())
		}
		fmt.Println()
	}

	return nil
}

func runPRView(cmd *cobra.Command, args []string) error {
	if err := checkGitRepo(); err != nil {
		return err
	}

	client, owner, repo, err := getGitHubClient()
	if err != nil {
		return err
	}

	number, err := strconv.Atoi(args[0])
	if err != nil {
		return fmt.Errorf("invalid PR number: %s", args[0])
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	pr, err := client.GetPullRequest(ctx, owner, repo, number)
	if err != nil {
		return err
	}

	fmt.Printf("📋 PR #%d: %s\n", pr.GetNumber(), pr.GetTitle())
	fmt.Printf("🔗 %s\n", pr.GetHTMLURL())
	fmt.Printf("📊 State: %s\n", pr.GetState())
	if pr.GetUser() != nil {
		fmt.Printf("👤 Author: %s\n", pr.GetUser().GetLogin())
	}
	fmt.Printf("🌿 Base: %s ← Head: %s\n", pr.GetBase().GetRef(), pr.GetHead().GetRef())
	if pr.GetBody() != "" {
		fmt.Printf("\n📝 Description:\n%s\n", pr.GetBody())
	}

	return nil
}

func runPRMerge(cmd *cobra.Command, args []string) error {
	if err := checkGitRepo(); err != nil {
		return err
	}

	client, owner, repo, err := getGitHubClient()
	if err != nil {
		return err
	}

	number, err := strconv.Atoi(args[0])
	if err != nil {
		return fmt.Errorf("invalid PR number: %s", args[0])
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	spinner := NewSpinner(fmt.Sprintf("Merging PR #%d using %s method...", number, prMergeMethod))
	spinner.Start()
	
	if err := client.MergePullRequest(ctx, owner, repo, number, prMergeMethod, ""); err != nil {
		spinner.Stop()
		return err
	}
	
	spinner.Stop()
	fmt.Printf("✅ Successfully merged PR #%d!\n", number)
	return nil
}

func runPRClose(cmd *cobra.Command, args []string) error {
	if err := checkGitRepo(); err != nil {
		return err
	}

	client, owner, repo, err := getGitHubClient()
	if err != nil {
		return err
	}

	number, err := strconv.Atoi(args[0])
	if err != nil {
		return fmt.Errorf("invalid PR number: %s", args[0])
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	spinner := NewSpinner(fmt.Sprintf("Closing PR #%d...", number))
	spinner.Start()
	
	if err := client.ClosePullRequest(ctx, owner, repo, number); err != nil {
		spinner.Stop()
		return err
	}
	
	spinner.Stop()
	fmt.Printf("✅ Successfully closed PR #%d!\n", number)
	return nil
}

func runPRComment(cmd *cobra.Command, args []string) error {
	if err := checkGitRepo(); err != nil {
		return err
	}

	client, owner, repo, err := getGitHubClient()
	if err != nil {
		return err
	}

	number, err := strconv.Atoi(args[0])
	if err != nil {
		return fmt.Errorf("invalid PR number: %s", args[0])
	}

	var comment string
	if prBody != "" {
		comment = prBody
	} else {
		// Open editor for comment
		edited, err := editMessageWithEditor("# Add your comment\n# Lines starting with '#' will be ignored\n")
		if err != nil {
			return err
		}
		comment = edited
	}

	if comment == "" {
		return fmt.Errorf("comment cannot be empty")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	spinner := NewSpinner(fmt.Sprintf("Adding comment to PR #%d...", number))
	spinner.Start()
	
	if err := client.AddCommentToPR(ctx, owner, repo, number, comment); err != nil {
		spinner.Stop()
		return err
	}
	
	spinner.Stop()
	fmt.Printf("✅ Comment added to PR #%d!\n", number)
	return nil
}

// Helper functions

func getGitHubClient() (*github.Client, string, string, error) {
	token := viper.GetString("github_token")
	if token == "" {
		token = os.Getenv("GITHELPER_GITHUB_TOKEN")
		if token == "" {
			return nil, "", "", fmt.Errorf("GitHub token not found. Set GITHELPER_GITHUB_TOKEN or add github_token to config")
		}
	}

	client := github.NewClient(token)

	// Get repo owner/name from git remote
	owner, repo, err := getRepoFromRemote()
	if err != nil {
		return nil, "", "", fmt.Errorf("failed to detect repository: %w", err)
	}

	return client, owner, repo, nil
}

func getRepoFromRemote() (string, string, error) {
	cmd := exec.Command("git", "remote", "get-url", "origin")
	output, err := cmd.Output()
	if err != nil {
		return "", "", err
	}

	url := strings.TrimSpace(string(output))
	// Handle git@github.com:owner/repo.git
	if strings.HasPrefix(url, "git@github.com:") {
		path := strings.TrimPrefix(url, "git@github.com:")
		path = strings.TrimSuffix(path, ".git")
		parts := strings.Split(path, "/")
		if len(parts) == 2 {
			return parts[0], parts[1], nil
		}
	}

	// Handle https://github.com/owner/repo.git
	if strings.Contains(url, "github.com") {
		parts := strings.Split(url, "/")
		for i, part := range parts {
			if part == "github.com" && i+2 < len(parts) {
				owner := parts[i+1]
				repo := strings.TrimSuffix(parts[i+2], ".git")
				return owner, repo, nil
			}
		}
	}

	return "", "", fmt.Errorf("could not parse GitHub repository from remote URL")
}

func ensureBranchPushed(branch string) error {
	// Check if branch exists on remote
	cmd := exec.Command("git", "ls-remote", "--heads", "origin", branch)
	output, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("failed to check remote branch: %w", err)
	}

	if len(output) == 0 {
		fmt.Printf("📤 Branch '%s' not found on remote. Pushing...\n", branch)
		pushCmd := exec.Command("git", "push", "-u", "origin", branch)
		pushCmd.Stdout = os.Stdout
		pushCmd.Stderr = os.Stderr
		if err := pushCmd.Run(); err != nil {
			return fmt.Errorf("failed to push branch: %w", err)
		}
	}

	return nil
}

type PRDescription struct {
	Title string
	Body  string
}

func editPRDescription(title, body, currentBranch, baseBranch string) (PRDescription, error) {
	var template strings.Builder
	template.WriteString("# Pull Request Title and Description\n")
	template.WriteString("# Lines starting with '#' will be ignored\n")
	template.WriteString("# Leave a blank line between title and body\n\n")

	if title != "" {
		template.WriteString(title)
	} else {
		template.WriteString("feat: your PR title here\n")
	}
	template.WriteString("\n")
	if body != "" {
		template.WriteString(body)
	} else {
		template.WriteString("## Description\n\n")
		template.WriteString(fmt.Sprintf("This PR merges `%s` into `%s`.\n\n", currentBranch, baseBranch))
		template.WriteString("## Changes\n\n")
		template.WriteString("- \n")
	}

	// Create temp file
	tmpfile, err := os.CreateTemp("", "githelper-pr-*")
	if err != nil {
		return PRDescription{}, err
	}
	defer os.Remove(tmpfile.Name())

	if _, err := tmpfile.WriteString(template.String()); err != nil {
		return PRDescription{}, err
	}
	tmpfile.Close()

	// Open editor
	editor := getEditor()
	editCmd := exec.Command(editor, tmpfile.Name())
	editCmd.Stdin = os.Stdin
	editCmd.Stdout = os.Stdout
	editCmd.Stderr = os.Stderr
	if err := editCmd.Run(); err != nil {
		return PRDescription{}, fmt.Errorf("failed to open editor: %w", err)
	}

	// Read result
	content, err := os.ReadFile(tmpfile.Name())
	if err != nil {
		return PRDescription{}, err
	}

	// Parse title and body
	lines := strings.Split(string(content), "\n")
	var titleLines, bodyLines []string
	inBody := false

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			if !inBody && len(titleLines) > 0 {
				inBody = true
			}
			continue
		}

		if !inBody {
			titleLines = append(titleLines, line)
		} else {
			bodyLines = append(bodyLines, line)
		}
	}

	result := PRDescription{
		Title: strings.Join(titleLines, " "),
		Body:  strings.Join(bodyLines, "\n"),
	}

	if result.Title == "" {
		return PRDescription{}, fmt.Errorf("PR title cannot be empty")
	}

	return result, nil
}

func parseStringSlice(input []string) []string {
	var result []string
	for _, item := range input {
		parts := strings.Split(item, ",")
		for _, part := range parts {
			trimmed := strings.TrimSpace(part)
			if trimmed != "" {
				result = append(result, trimmed)
			}
		}
	}
	return result
}


