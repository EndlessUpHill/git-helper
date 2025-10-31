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
)

var (
	issueTitle    string
	issueBody     string
	issueLabels   []string
	issueAssignee string
	issueComment  string
)

var issueCmd = &cobra.Command{
	Use:   "issue",
	Short: "Manage GitHub issues",
	Long: `Create, view, and manage GitHub issues from the command line.

This command provides a convenient way to interact with GitHub issues
without leaving your terminal.`,
}

var issueCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a new issue",
	Long: `Create a new issue on GitHub.

This command will:
1. Open an editor for issue title and description (unless provided via flags)
2. Create the issue on GitHub
3. Optionally add labels and assignees

Example:
  githelper issue create
  githelper issue create --title "Bug: Fix crash" --body "Description here"
  githelper issue create --title "Feature request" --labels bug,enhancement`,
	RunE: runIssueCreate,
}

var issueListCmd = &cobra.Command{
	Use:   "list",
	Short: "List issues",
	Long: `List issues for the current repository.

Example:
  githelper issue list
  githelper issue list --state open
  githelper issue list --state closed
  githelper issue list --state all`,
	RunE: runIssueList,
}

var issueViewCmd = &cobra.Command{
	Use:   "view [number]",
	Short: "View an issue",
	Long: `View details of a specific issue.

Example:
  githelper issue view 123`,
	Args: cobra.ExactArgs(1),
	RunE: runIssueView,
}

var issueCloseCmd = &cobra.Command{
	Use:   "close [number]",
	Short: "Close an issue",
	Long: `Close an issue without resolving it.

Example:
  githelper issue close 123`,
	Args: cobra.ExactArgs(1),
	RunE: runIssueClose,
}

var issueReopenCmd = &cobra.Command{
	Use:   "reopen [number]",
	Short: "Reopen a closed issue",
	Long: `Reopen a previously closed issue.

Example:
  githelper issue reopen 123`,
	Args: cobra.ExactArgs(1),
	RunE: runIssueReopen,
}

var issueCommentCmd = &cobra.Command{
	Use:   "comment [number]",
	Short: "Add a comment to an issue",
	Long: `Add a comment to an issue.

Example:
  githelper issue comment 123
  githelper issue comment 123 --message "This is fixed!"`,
	Args: cobra.ExactArgs(1),
	RunE: runIssueComment,
}

var issueAssignCmd = &cobra.Command{
	Use:   "assign [number] [user]",
	Short: "Assign a user to an issue",
	Long: `Assign a user to an issue.

Example:
  githelper issue assign 123 username
  githelper issue assign 123 @team-name`,
	Args: cobra.ExactArgs(2),
	RunE: runIssueAssign,
}

var issueLabelCmd = &cobra.Command{
	Use:   "label [number] [labels...]",
	Short: "Add labels to an issue",
	Long: `Add labels to an issue. Multiple labels can be specified.

Example:
  githelper issue label 123 bug
  githelper issue label 123 bug enhancement priority-high`,
	Args: cobra.MinimumNArgs(2),
	RunE: runIssueLabel,
}

var issueEditCmd = &cobra.Command{
	Use:   "edit [number]",
	Short: "Edit an issue",
	Long: `Edit an issue's title and/or description.

This command will:
1. Fetch the current issue details
2. Open an editor to modify title and description
3. Update the issue on GitHub

Example:
  githelper issue edit 123`,
	Args: cobra.ExactArgs(1),
	RunE: runIssueEdit,
}

func init() {
	rootCmd.AddCommand(issueCmd)
	issueCmd.AddCommand(issueCreateCmd)
	issueCmd.AddCommand(issueListCmd)
	issueCmd.AddCommand(issueViewCmd)
	issueCmd.AddCommand(issueCloseCmd)
	issueCmd.AddCommand(issueReopenCmd)
	issueCmd.AddCommand(issueCommentCmd)
	issueCmd.AddCommand(issueAssignCmd)
	issueCmd.AddCommand(issueLabelCmd)
	issueCmd.AddCommand(issueEditCmd)

	// Issue create flags
	issueCreateCmd.Flags().StringVarP(&issueTitle, "title", "t", "", "issue title")
	issueCreateCmd.Flags().StringVarP(&issueBody, "body", "b", "", "issue description")
	issueCreateCmd.Flags().StringSliceVar(&issueLabels, "labels", []string{}, "comma-separated labels")
	issueCreateCmd.Flags().StringVar(&issueAssignee, "assign", "", "assignee username")

	// Issue list flags
	issueListCmd.Flags().StringP("state", "s", "open", "filter by state: open, closed, all")

	// Issue comment flags
	issueCommentCmd.Flags().StringVarP(&issueComment, "message", "m", "", "comment message")
}

func runIssueCreate(cmd *cobra.Command, args []string) error {
	if err := checkGitRepo(); err != nil {
		return err
	}

	client, owner, repo, err := getGitHubClient()
	if err != nil {
		return err
	}

	// Get title and body
	var title, body string
	if issueTitle == "" || issueBody == "" {
		edited, err := editIssueDescription(issueTitle, issueBody)
		if err != nil {
			return err
		}
		title = edited.Title
		body = edited.Body
	} else {
		title = issueTitle
		body = issueBody
	}

	if title == "" {
		return fmt.Errorf("issue title cannot be empty")
	}

	// Parse labels and assignees
	labels := parseStringSlice(issueLabels)
	var assignees []string
	if issueAssignee != "" {
		assignees = []string{issueAssignee}
	}

	// Create issue
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	spinner := NewSpinner("Creating issue...")
	spinner.Start()

	issue, err := client.CreateIssue(ctx, owner, repo, github.IssueConfig{
		Title:     title,
		Body:      body,
		Labels:    labels,
		Assignees: assignees,
	})

	spinner.Stop()

	if err != nil {
		return err
	}

	fmt.Printf("\n✅ Issue created!\n")
	fmt.Printf("🔗 %s\n", issue.GetHTMLURL())
	fmt.Printf("📋 Issue #%d: %s\n", issue.GetNumber(), issue.GetTitle())

	return nil
}

func runIssueList(cmd *cobra.Command, args []string) error {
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

	spinner := NewSpinner(fmt.Sprintf("Fetching %s issues...", state))
	spinner.Start()

	issues, err := client.ListIssues(ctx, owner, repo, state)

	spinner.Stop()
	if err != nil {
		return err
	}

	if len(issues) == 0 {
		fmt.Printf("No %s issues found.\n", state)
		return nil
	}

	fmt.Printf("\n📋 Issues (%d):\n\n", len(issues))
	for _, issue := range issues {
		stateIcon := "🟢"
		if issue.GetState() == "closed" {
			stateIcon = "🔴"
		}
		fmt.Printf("%s #%d: %s\n", stateIcon, issue.GetNumber(), issue.GetTitle())
		fmt.Printf("   %s\n", issue.GetHTMLURL())
		if issue.GetUser() != nil {
			fmt.Printf("   👤 %s\n", issue.GetUser().GetLogin())
		}
		if len(issue.Labels) > 0 {
			labelNames := make([]string, len(issue.Labels))
			for i, label := range issue.Labels {
				labelNames[i] = label.GetName()
			}
			fmt.Printf("   🏷️  %s\n", strings.Join(labelNames, ", "))
		}
		fmt.Println()
	}

	return nil
}

func runIssueView(cmd *cobra.Command, args []string) error {
	if err := checkGitRepo(); err != nil {
		return err
	}

	client, owner, repo, err := getGitHubClient()
	if err != nil {
		return err
	}

	number, err := strconv.Atoi(args[0])
	if err != nil {
		return fmt.Errorf("invalid issue number: %s", args[0])
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	spinner := NewSpinner(fmt.Sprintf("Fetching issue #%d...", number))
	spinner.Start()

	issue, err := client.GetIssue(ctx, owner, repo, number)

	spinner.Stop()
	if err != nil {
		return err
	}

	fmt.Printf("📋 Issue #%d: %s\n", issue.GetNumber(), issue.GetTitle())
	fmt.Printf("🔗 %s\n", issue.GetHTMLURL())
	fmt.Printf("📊 State: %s\n", issue.GetState())
	if issue.GetUser() != nil {
		fmt.Printf("👤 Author: %s\n", issue.GetUser().GetLogin())
	}
	if len(issue.Assignees) > 0 {
		assigneeNames := make([]string, len(issue.Assignees))
		for i, assignee := range issue.Assignees {
			assigneeNames[i] = assignee.GetLogin()
		}
		fmt.Printf("👥 Assignees: %s\n", strings.Join(assigneeNames, ", "))
	}
	if len(issue.Labels) > 0 {
		labelNames := make([]string, len(issue.Labels))
		for i, label := range issue.Labels {
			labelNames[i] = label.GetName()
		}
		fmt.Printf("🏷️  Labels: %s\n", strings.Join(labelNames, ", "))
	}
	if issue.GetBody() != "" {
		fmt.Printf("\n📝 Description:\n%s\n", issue.GetBody())
	}

	return nil
}

func runIssueClose(cmd *cobra.Command, args []string) error {
	if err := checkGitRepo(); err != nil {
		return err
	}

	client, owner, repo, err := getGitHubClient()
	if err != nil {
		return err
	}

	number, err := strconv.Atoi(args[0])
	if err != nil {
		return fmt.Errorf("invalid issue number: %s", args[0])
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	fmt.Printf("🔒 Closing issue #%d...\n", number)
	if err := client.CloseIssue(ctx, owner, repo, number); err != nil {
		return err
	}

	fmt.Printf("✅ Successfully closed issue #%d!\n", number)
	return nil
}

func runIssueReopen(cmd *cobra.Command, args []string) error {
	if err := checkGitRepo(); err != nil {
		return err
	}

	client, owner, repo, err := getGitHubClient()
	if err != nil {
		return err
	}

	number, err := strconv.Atoi(args[0])
	if err != nil {
		return fmt.Errorf("invalid issue number: %s", args[0])
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	fmt.Printf("🔓 Reopening issue #%d...\n", number)
	if err := client.ReopenIssue(ctx, owner, repo, number); err != nil {
		return err
	}

	fmt.Printf("✅ Successfully reopened issue #%d!\n", number)
	return nil
}

func runIssueComment(cmd *cobra.Command, args []string) error {
	if err := checkGitRepo(); err != nil {
		return err
	}

	client, owner, repo, err := getGitHubClient()
	if err != nil {
		return err
	}

	number, err := strconv.Atoi(args[0])
	if err != nil {
		return fmt.Errorf("invalid issue number: %s", args[0])
	}

	var comment string
	if issueComment != "" {
		comment = issueComment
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

	fmt.Printf("💬 Adding comment to issue #%d...\n", number)
	if err := client.AddCommentToIssue(ctx, owner, repo, number, comment); err != nil {
		return err
	}

	fmt.Printf("✅ Comment added to issue #%d!\n", number)
	return nil
}

func runIssueAssign(cmd *cobra.Command, args []string) error {
	if err := checkGitRepo(); err != nil {
		return err
	}

	client, owner, repo, err := getGitHubClient()
	if err != nil {
		return err
	}

	number, err := strconv.Atoi(args[0])
	if err != nil {
		return fmt.Errorf("invalid issue number: %s", args[0])
	}

	assignee := args[1]
	if assignee == "" {
		return fmt.Errorf("assignee cannot be empty")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	fmt.Printf("👤 Assigning %s to issue #%d...\n", assignee, number)
	if err := client.AssignIssue(ctx, owner, repo, number, []string{assignee}); err != nil {
		return err
	}

	fmt.Printf("✅ Successfully assigned %s to issue #%d!\n", assignee, number)
	return nil
}

func runIssueLabel(cmd *cobra.Command, args []string) error {
	if err := checkGitRepo(); err != nil {
		return err
	}

	client, owner, repo, err := getGitHubClient()
	if err != nil {
		return err
	}

	number, err := strconv.Atoi(args[0])
	if err != nil {
		return fmt.Errorf("invalid issue number: %s", args[0])
	}

	if len(args) < 2 {
		return fmt.Errorf("at least one label must be specified")
	}

	labels := args[1:]
	for i, label := range labels {
		labels[i] = strings.TrimSpace(label)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	fmt.Printf("🏷️  Adding labels to issue #%d: %s\n", number, strings.Join(labels, ", "))
	if err := client.AddLabelsToIssue(ctx, owner, repo, number, labels); err != nil {
		return err
	}

	fmt.Printf("✅ Successfully added labels to issue #%d!\n", number)
	return nil
}

func runIssueEdit(cmd *cobra.Command, args []string) error {
	if err := checkGitRepo(); err != nil {
		return err
	}

	client, owner, repo, err := getGitHubClient()
	if err != nil {
		return err
	}

	number, err := strconv.Atoi(args[0])
	if err != nil {
		return fmt.Errorf("invalid issue number: %s", args[0])
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Get current issue
	issue, err := client.GetIssue(ctx, owner, repo, number)
	if err != nil {
		return err
	}

	// Edit in editor with current issue data
	edited, err := editIssueDescription(issue.GetTitle(), issue.GetBody())
	if err != nil {
		return err
	}

	// Update issue
	spinner := NewSpinner(fmt.Sprintf("Updating issue #%d...", number))
	spinner.Start()

	updated, err := client.UpdateIssue(ctx, owner, repo, number, edited.Title, edited.Body)

	spinner.Stop()
	if err != nil {
		return err
	}

	fmt.Printf("\n✅ Issue updated!\n")
	fmt.Printf("🔗 %s\n", updated.GetHTMLURL())
	fmt.Printf("📋 Issue #%d: %s\n", updated.GetNumber(), updated.GetTitle())

	return nil
}

// Helper functions

type IssueDescription struct {
	Title string
	Body  string
}

func editIssueDescription(title, body string) (IssueDescription, error) {
	var template strings.Builder
	template.WriteString("# Issue Title and Description\n")
	template.WriteString("# Lines starting with '#' will be ignored\n")
	template.WriteString("# Leave a blank line between title and body\n\n")

	if title != "" {
		template.WriteString(title)
	} else {
		template.WriteString("Issue title here\n")
	}
	template.WriteString("\n")
	if body != "" {
		template.WriteString(body)
	} else {
		template.WriteString("## Description\n\n")
		template.WriteString("(Add description here)\n\n")
		template.WriteString("## Steps to Reproduce (if applicable)\n\n")
		template.WriteString("1. \n")
		template.WriteString("2. \n")
		template.WriteString("3. \n")
	}

	// Create temp file
	tmpfile, err := os.CreateTemp("", "githelper-issue-*")
	if err != nil {
		return IssueDescription{}, fmt.Errorf("failed to create temporary file: %w", err)
	}
	defer os.Remove(tmpfile.Name())

	if _, err := tmpfile.WriteString(template.String()); err != nil {
		return IssueDescription{}, fmt.Errorf("failed to write template: %w", err)
	}
	tmpfile.Close()

	// Open editor
	editor := getEditor()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	editCmd := exec.CommandContext(ctx, editor, tmpfile.Name())
	editCmd.Stdin = os.Stdin
	editCmd.Stdout = os.Stdout
	editCmd.Stderr = os.Stderr
	if err := editCmd.Run(); err != nil {
		return IssueDescription{}, fmt.Errorf("failed to open editor %s: %w", editor, err)
	}

	// Read result
	content, err := os.ReadFile(tmpfile.Name())
	if err != nil {
		return IssueDescription{}, fmt.Errorf("failed to read edited content: %w", err)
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

	result := IssueDescription{
		Title: strings.Join(titleLines, " "),
		Body:  strings.Join(bodyLines, "\n"),
	}

	if result.Title == "" {
		return IssueDescription{}, fmt.Errorf("issue title cannot be empty")
	}

	return result, nil
}
