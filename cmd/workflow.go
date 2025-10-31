package cmd

import (
	"context"
	"fmt"
	"io"
	"os"
	"strconv"
	"time"

	"github.com/spf13/cobra"
)

var (
	workflowBranch string
	workflowRef    string
	workflowInputs map[string]string
	workflowEnv    string
)

var workflowCmd = &cobra.Command{
	Use:   "workflow",
	Short: "Manage GitHub Actions workflows",
	Long: `Manage GitHub Actions workflows and runs from the command line.

This command provides a convenient way to interact with GitHub Actions workflows
without leaving your terminal.`,
}

var workflowListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all workflows",
	Long: `List all GitHub Actions workflows for the current repository.

Example:
  githelper workflow list`,
	RunE: runWorkflowList,
}

var workflowRunCmd = &cobra.Command{
	Use:   "run <name>",
	Short: "Trigger a workflow run",
	Long: `Trigger a workflow dispatch event to run a workflow.

This command will:
1. Find the workflow by name
2. Trigger a workflow dispatch event
3. Show the workflow run details

Example:
  githelper workflow run "CI"
  githelper workflow run "Deploy" --branch main
  githelper workflow run "Build" --ref main --input key=value`,
	Args: cobra.ExactArgs(1),
	RunE: runWorkflowRun,
}

var workflowStatusCmd = &cobra.Command{
	Use:   "status [branch]",
	Short: "Show workflow run status",
	Long: `Show the status of recent workflow runs.

If a branch is specified, only shows runs for that branch.

Example:
  githelper workflow status
  githelper workflow status main
  githelper workflow status feature-branch`,
	Args: cobra.MaximumNArgs(1),
	RunE: runWorkflowStatus,
}

var workflowViewCmd = &cobra.Command{
	Use:   "view <run-id>",
	Short: "View a workflow run",
	Long: `View details of a specific workflow run.

Example:
  githelper workflow view 12345678`,
	Args: cobra.ExactArgs(1),
	RunE: runWorkflowView,
}

var workflowCancelCmd = &cobra.Command{
	Use:   "cancel <run-id>",
	Short: "Cancel a workflow run",
	Long: `Cancel a running workflow run.

Example:
  githelper workflow cancel 12345678`,
	Args: cobra.ExactArgs(1),
	RunE: runWorkflowCancel,
}

var workflowLogsCmd = &cobra.Command{
	Use:   "logs <run-id>",
	Short: "Download workflow run logs",
	Long: `Download and display logs from a workflow run.

Example:
  githelper workflow logs 12345678`,
	Args: cobra.ExactArgs(1),
	RunE: runWorkflowLogs,
}

var workflowApproveCmd = &cobra.Command{
	Use:   "approve <run-id>",
	Short: "Approve a workflow run",
	Long: `Approve a workflow run that requires manual approval.

This is used for workflows that deploy to environments requiring approval.

Example:
  githelper workflow approve 12345678
  githelper workflow approve 12345678 --env production`,
	Args: cobra.ExactArgs(1),
	RunE: runWorkflowApprove,
}

func init() {
	rootCmd.AddCommand(workflowCmd)
	workflowCmd.AddCommand(workflowListCmd)
	workflowCmd.AddCommand(workflowRunCmd)
	workflowCmd.AddCommand(workflowStatusCmd)
	workflowCmd.AddCommand(workflowViewCmd)
	workflowCmd.AddCommand(workflowCancelCmd)
	workflowCmd.AddCommand(workflowLogsCmd)
	workflowCmd.AddCommand(workflowApproveCmd)

	// Workflow run flags
	workflowRunCmd.Flags().StringVarP(&workflowBranch, "branch", "b", "", "branch to run workflow on (default: current branch)")
	workflowRunCmd.Flags().StringVar(&workflowRef, "ref", "", "ref to run workflow on (default: current branch)")
	workflowRunCmd.Flags().StringToStringVar(&workflowInputs, "input", map[string]string{}, "workflow inputs as key=value pairs")

	// Workflow approve flags
	workflowApproveCmd.Flags().StringVarP(&workflowEnv, "env", "e", "", "environment name (required for approval)")
}

func runWorkflowList(cmd *cobra.Command, args []string) error {
	if err := checkGitRepo(); err != nil {
		return err
	}

	client, owner, repo, err := getGitHubClient()
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	fmt.Printf("🔍 Fetching workflows...\n")
	workflows, err := client.ListWorkflows(ctx, owner, repo)
	if err != nil {
		return err
	}

	if len(workflows) == 0 {
		fmt.Printf("No workflows found.\n")
		return nil
	}

	fmt.Printf("\n📋 Workflows (%d):\n\n", len(workflows))
	for _, w := range workflows {
		stateIcon := "🟢"
		if w.State != "active" {
			stateIcon = "⚪"
		}
		fmt.Printf("%s %s\n", stateIcon, w.Name)
		fmt.Printf("   Path: %s\n", w.Path)
		fmt.Printf("   State: %s\n", w.State)
		fmt.Println()
	}

	return nil
}

func runWorkflowRun(cmd *cobra.Command, args []string) error {
	if err := checkGitRepo(); err != nil {
		return err
	}

	client, owner, repo, err := getGitHubClient()
	if err != nil {
		return err
	}

	workflowName := args[0]

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Find workflow by name
	fmt.Printf("🔍 Finding workflow '%s'...\n", workflowName)
	workflow, err := client.GetWorkflowByName(ctx, owner, repo, workflowName)
	if err != nil {
		return fmt.Errorf("failed to find workflow '%s': %w", workflowName, err)
	}

	// Determine ref to use
	var ref string
	if workflowRef != "" {
		ref = workflowRef
	} else if workflowBranch != "" {
		ref = workflowBranch
	} else {
		// Use current branch
		currentBranch, err := getCurrentBranch()
		if err != nil {
			return fmt.Errorf("failed to get current branch: %w", err)
		}
		ref = currentBranch
	}

	// Convert string inputs to interface{} map
	inputs := make(map[string]interface{})
	for k, v := range workflowInputs {
		inputs[k] = v
	}

	fmt.Printf("🚀 Triggering workflow '%s' on ref '%s'...\n", workflowName, ref)
	if err := client.CreateWorkflowDispatch(ctx, owner, repo, workflow.ID, ref, inputs); err != nil {
		return err
	}

	fmt.Printf("✅ Workflow '%s' triggered successfully!\n", workflowName)
	fmt.Printf("📊 Check status with: githelper workflow status %s\n", ref)

	return nil
}

func runWorkflowStatus(cmd *cobra.Command, args []string) error {
	if err := checkGitRepo(); err != nil {
		return err
	}

	client, owner, repo, err := getGitHubClient()
	if err != nil {
		return err
	}

	var branch string
	if len(args) > 0 {
		branch = args[0]
	} else {
		// Use current branch
		currentBranch, err := getCurrentBranch()
		if err != nil {
			return fmt.Errorf("failed to get current branch: %w", err)
		}
		branch = currentBranch
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	fmt.Printf("🔍 Fetching workflow runs for branch '%s'...\n", branch)
	runs, err := client.ListWorkflowRuns(ctx, owner, repo, branch)
	if err != nil {
		return err
	}

	if len(runs) == 0 {
		fmt.Printf("No workflow runs found for branch '%s'.\n", branch)
		return nil
	}

	fmt.Printf("\n📊 Workflow Runs (%d):\n\n", len(runs))
	for _, r := range runs {
		statusIcon := getStatusIcon(r.Status, r.Conclusion)
		fmt.Printf("%s Run #%d: %s\n", statusIcon, r.ID, r.Name)
		fmt.Printf("   Branch: %s\n", r.HeadBranch)
		shaDisplay := r.HeadSHA
		if len(shaDisplay) >= 8 {
			shaDisplay = shaDisplay[:8]
		}
		fmt.Printf("   SHA: %s\n", shaDisplay)
		fmt.Printf("   Status: %s", r.Status)
		if r.Conclusion != "" {
			fmt.Printf(" (%s)", r.Conclusion)
		}
		fmt.Println()
		fmt.Printf("   Created: %s\n", r.CreatedAt.Format(time.RFC3339))
		fmt.Printf("   🔗 %s\n", r.HTMLURL)
		fmt.Println()
	}

	return nil
}

func runWorkflowView(cmd *cobra.Command, args []string) error {
	if err := checkGitRepo(); err != nil {
		return err
	}

	client, owner, repo, err := getGitHubClient()
	if err != nil {
		return err
	}

	runID, err := strconv.ParseInt(args[0], 10, 64)
	if err != nil {
		return fmt.Errorf("invalid run ID: %s", args[0])
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	fmt.Printf("🔍 Fetching workflow run #%d...\n", runID)
	run, err := client.GetWorkflowRun(ctx, owner, repo, runID)
	if err != nil {
		return err
	}

	statusIcon := getStatusIcon(run.Status, run.Conclusion)
	fmt.Printf("\n%s Workflow Run #%d: %s\n", statusIcon, run.ID, run.Name)
	fmt.Printf("🔗 %s\n", run.HTMLURL)
	fmt.Printf("📊 Status: %s", run.Status)
	if run.Conclusion != "" {
		fmt.Printf(" (%s)", run.Conclusion)
	}
	fmt.Println()
	fmt.Printf("🌿 Branch: %s\n", run.HeadBranch)
	shaDisplay := run.HeadSHA
	if len(shaDisplay) >= 8 {
		shaDisplay = shaDisplay[:8]
	}
	fmt.Printf("🔖 SHA: %s\n", shaDisplay)
	fmt.Printf("📅 Created: %s\n", run.CreatedAt.Format(time.RFC3339))
	fmt.Printf("🕒 Updated: %s\n", run.UpdatedAt.Format(time.RFC3339))

	return nil
}

func runWorkflowCancel(cmd *cobra.Command, args []string) error {
	if err := checkGitRepo(); err != nil {
		return err
	}

	client, owner, repo, err := getGitHubClient()
	if err != nil {
		return err
	}

	runID, err := strconv.ParseInt(args[0], 10, 64)
	if err != nil {
		return fmt.Errorf("invalid run ID: %s", args[0])
	}

	// Confirm action
	fmt.Printf("⚠️  This will cancel workflow run #%d\n", runID)
	if !confirmAction() {
		fmt.Println("❌ Operation cancelled")
		return nil
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	fmt.Printf("🛑 Cancelling workflow run #%d...\n", runID)
	if err := client.CancelWorkflowRun(ctx, owner, repo, runID); err != nil {
		return err
	}

	fmt.Printf("✅ Successfully cancelled workflow run #%d!\n", runID)
	return nil
}

func runWorkflowLogs(cmd *cobra.Command, args []string) error {
	if err := checkGitRepo(); err != nil {
		return err
	}

	client, owner, repo, err := getGitHubClient()
	if err != nil {
		return err
	}

	runID, err := strconv.ParseInt(args[0], 10, 64)
	if err != nil {
		return fmt.Errorf("invalid run ID: %s", args[0])
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	fmt.Printf("📥 Downloading logs for workflow run #%d...\n", runID)
	logs, err := client.GetWorkflowRunLogs(ctx, owner, repo, runID)
	if err != nil {
		return err
	}
	defer logs.Close()

	// Copy logs to stdout
	fmt.Println()
	_, err = io.Copy(os.Stdout, logs)
	if err != nil {
		return fmt.Errorf("failed to display logs: %w", err)
	}

	return nil
}

func runWorkflowApprove(cmd *cobra.Command, args []string) error {
	if err := checkGitRepo(); err != nil {
		return err
	}

	client, owner, repo, err := getGitHubClient()
	if err != nil {
		return err
	}

	runID, err := strconv.ParseInt(args[0], 10, 64)
	if err != nil {
		return fmt.Errorf("invalid run ID: %s", args[0])
	}

	if workflowEnv == "" {
		return fmt.Errorf("environment name required (use --env flag)")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	fmt.Printf("✅ Approving workflow run #%d for environment '%s'...\n", runID, workflowEnv)
	if err := client.ApproveWorkflowRun(ctx, owner, repo, runID, workflowEnv); err != nil {
		return err
	}

	fmt.Printf("✅ Successfully approved workflow run #%d!\n", runID)
	return nil
}

// Helper functions

func getStatusIcon(status, conclusion string) string {
	switch status {
	case "queued":
		return "⏳"
	case "in_progress":
		return "🔄"
	case "completed":
		switch conclusion {
		case "success":
			return "✅"
		case "failure":
			return "❌"
		case "cancelled":
			return "🚫"
		case "skipped":
			return "⏭️"
		default:
			return "⚪"
		}
	default:
		return "❓"
	}
}

