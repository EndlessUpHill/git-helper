package cmd

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
	"time"

	ghub "github.com/google/go-github/v53/github"
	"github.com/spf13/cobra"
)

var statusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show comprehensive repository status dashboard",
	Long: `Display a comprehensive dashboard showing the current state of your repository.

This command shows:
- Uncommitted changes summary
- Unpushed commits
- Diverged branches
- Stash count
- Remote status
- GitHub PR status (if available)
- CI/CD status (if available)

Example:
  githelper status`,
	RunE: runStatus,
}

func init() {
	rootCmd.AddCommand(statusCmd)
}

func runStatus(cmd *cobra.Command, args []string) error {
	if err := checkGitRepo(); err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	fmt.Println("📊 Repository Status Dashboard")
	fmt.Println(strings.Repeat("=", 50))
	fmt.Println()

	// Get current branch
	currentBranch, err := getCurrentBranch()
	if err != nil {
		return fmt.Errorf("failed to get current branch: %w", err)
	}

	// 1. Uncommitted changes summary
	if err := showUncommittedChanges(ctx); err != nil {
		return fmt.Errorf("failed to get uncommitted changes: %w", err)
	}

	// 2. Unpushed commits
	if err := showUnpushedCommits(ctx, currentBranch); err != nil {
		return fmt.Errorf("failed to get unpushed commits: %w", err)
	}

	// 3. Diverged branches
	if err := showDivergedBranches(ctx, currentBranch); err != nil {
		return fmt.Errorf("failed to get diverged branches: %w", err)
	}

	// 4. Stash count
	if err := showStashCount(ctx); err != nil {
		return fmt.Errorf("failed to get stash count: %w", err)
	}

	// 5. Remote status
	if err := showRemoteStatus(ctx); err != nil {
		return fmt.Errorf("failed to get remote status: %w", err)
	}

	// 6. GitHub PR status (optional, won't fail if GitHub API unavailable)
	showGitHubPRStatus(ctx, currentBranch)

	// 7. CI/CD status (optional, won't fail if GitHub API unavailable)
	showCICDStatus(ctx, currentBranch)

	return nil
}

func showUncommittedChanges(ctx context.Context) error {
	var stdout, stderr bytes.Buffer
	cmd := exec.CommandContext(ctx, "git", "status", "--short")
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("git status failed: %w\nstderr: %s", err, stderr.String())
	}

	output := strings.TrimSpace(stdout.String())
	if output == "" {
		fmt.Println("✅ Working directory clean")
	} else {
		lines := strings.Split(output, "\n")
		fmt.Printf("📝 Uncommitted changes (%d file(s)):\n", len(lines))
		for _, line := range lines {
			if strings.TrimSpace(line) != "" {
				fmt.Printf("   %s\n", line)
			}
		}
	}
	fmt.Println()
	return nil
}

func showUnpushedCommits(ctx context.Context, currentBranch string) error {
	// Check if branch exists on remote
	var stdout, stderr bytes.Buffer
	checkCmd := exec.CommandContext(ctx, "git", "ls-remote", "--heads", "origin", currentBranch)
	checkCmd.Stdout = &stdout
	checkCmd.Stderr = &stderr

	if err := checkCmd.Run(); err != nil {
		// Branch doesn't exist on remote, check if there are any commits
		var localStdout, localStderr bytes.Buffer
		localCmd := exec.CommandContext(ctx, "git", "rev-list", "--count", "HEAD")
		localCmd.Stdout = &localStdout
		localCmd.Stderr = &localStderr

		if err := localCmd.Run(); err != nil {
			return fmt.Errorf("failed to count local commits: %w\nstderr: %s", err, localStderr.String())
		}

		countStr := strings.TrimSpace(localStdout.String())
		if countStr != "" && countStr != "0" {
			count, err := strconv.Atoi(countStr)
			if err == nil && count > 0 {
				fmt.Printf("📤 Branch '%s' not on remote (%d local commit(s))\n", currentBranch, count)
				fmt.Println()
				return nil
			}
		}
		// No commits, skip
		fmt.Println("✅ No unpushed commits")
		fmt.Println()
		return nil
	}

	// Branch exists on remote, check ahead/behind
	var aheadStdout, aheadStderr bytes.Buffer
	aheadCmd := exec.CommandContext(ctx, "git", "rev-list", "--count", fmt.Sprintf("origin/%s..HEAD", currentBranch))
	aheadCmd.Stdout = &aheadStdout
	aheadCmd.Stderr = &aheadStderr

	var behindStdout, behindStderr bytes.Buffer
	behindCmd := exec.CommandContext(ctx, "git", "rev-list", "--count", fmt.Sprintf("HEAD..origin/%s", currentBranch))
	behindCmd.Stdout = &behindStdout
	behindCmd.Stderr = &behindStderr

	aheadErr := aheadCmd.Run()
	behindErr := behindCmd.Run()

	if aheadErr != nil && behindErr != nil {
		// Both failed, assume up to date
		fmt.Println("✅ Branch is up to date with remote")
		fmt.Println()
		return nil
	}

	var ahead, behind int
	if aheadErr == nil {
		aheadStr := strings.TrimSpace(aheadStdout.String())
		if aheadStr != "" {
			if val, err := strconv.Atoi(aheadStr); err == nil {
				ahead = val
			}
		}
	}

	if behindErr == nil {
		behindStr := strings.TrimSpace(behindStdout.String())
		if behindStr != "" {
			if val, err := strconv.Atoi(behindStr); err == nil {
				behind = val
			}
		}
	}

	if ahead > 0 && behind > 0 {
		fmt.Printf("⚠️  Branch diverged: %d ahead, %d behind origin/%s\n", ahead, behind, currentBranch)
	} else if ahead > 0 {
		fmt.Printf("📤 %d unpushed commit(s) on '%s'\n", ahead, currentBranch)
	} else if behind > 0 {
		fmt.Printf("📥 %d commit(s) behind origin/%s\n", behind, currentBranch)
	} else {
		fmt.Println("✅ Branch is up to date with remote")
	}
	fmt.Println()
	return nil
}

func showDivergedBranches(ctx context.Context, currentBranch string) error {
	// Get all branches
	var stdout, stderr bytes.Buffer
	cmd := exec.CommandContext(ctx, "git", "branch", "-vv")
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to list branches: %w\nstderr: %s", err, stderr.String())
	}

	output := strings.TrimSpace(stdout.String())
	if output == "" {
		fmt.Println("✅ No branches found")
		fmt.Println()
		return nil
	}

	lines := strings.Split(output, "\n")
	diverged := []string{}

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		// Parse branch line: * branch-name tracking info [ahead/behind]
		// Example: * main abc1234 [origin/main: ahead 2, behind 1]
		if strings.Contains(line, "[") && strings.Contains(line, "]") {
			// Extract the tracking info part
			start := strings.Index(line, "[")
			end := strings.Index(line, "]")
			if start >= 0 && end > start {
				trackingInfo := line[start+1 : end]
				if strings.Contains(trackingInfo, "ahead") && strings.Contains(trackingInfo, "behind") {
					// Extract branch name (skip the * marker)
					branchLine := strings.TrimSpace(line)
					if strings.HasPrefix(branchLine, "*") {
						branchLine = strings.TrimSpace(branchLine[1:])
					}
					// Branch name is first word
					parts := strings.Fields(branchLine)
					if len(parts) > 0 {
						diverged = append(diverged, parts[0])
					}
				}
			}
		}
	}

	if len(diverged) > 0 {
		fmt.Printf("⚠️  Diverged branches (%d):\n", len(diverged))
		for _, branch := range diverged {
			fmt.Printf("   - %s\n", branch)
		}
	} else {
		fmt.Println("✅ No diverged branches")
	}
	fmt.Println()
	return nil
}

func showStashCount(ctx context.Context) error {
	var stdout, stderr bytes.Buffer
	cmd := exec.CommandContext(ctx, "git", "stash", "list")
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		// Stash list can fail if no stashes exist, but that's okay
		fmt.Println("📦 No stashes")
		fmt.Println()
		return nil
	}

	output := strings.TrimSpace(stdout.String())
	if output == "" {
		fmt.Println("📦 No stashes")
	} else {
		lines := strings.Split(output, "\n")
		count := 0
		for _, line := range lines {
			if strings.TrimSpace(line) != "" {
				count++
			}
		}
		fmt.Printf("📦 %d stash(es)\n", count)
	}
	fmt.Println()
	return nil
}

func showRemoteStatus(ctx context.Context) error {
	var stdout, stderr bytes.Buffer
	cmd := exec.CommandContext(ctx, "git", "remote", "-v")
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to list remotes: %w\nstderr: %s", err, stderr.String())
	}

	output := strings.TrimSpace(stdout.String())
	if output == "" {
		fmt.Println("⚠️  No remotes configured")
		fmt.Println()
		return nil
	}

	lines := strings.Split(output, "\n")
	remotes := make(map[string]string)

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		parts := strings.Fields(line)
		if len(parts) >= 2 {
			remoteName := parts[0]
			remoteURL := parts[1]
			remotes[remoteName] = remoteURL
		}
	}

	if len(remotes) > 0 {
		fmt.Printf("🌐 Remotes (%d):\n", len(remotes))
		for name, url := range remotes {
			fmt.Printf("   %s: %s\n", name, url)
		}
	} else {
		fmt.Println("⚠️  No remotes configured")
	}
	fmt.Println()
	return nil
}

func showGitHubPRStatus(ctx context.Context, currentBranch string) {
	client, owner, repo, err := getGitHubClient()
	if err != nil {
		// GitHub API not available, skip silently
		return
	}

	// Get PRs for current branch
	prs, err := client.ListPullRequests(ctx, owner, repo, "open")
	if err != nil {
		// Failed to get PRs, skip silently
		return
	}

	// Find PRs for current branch
	branchPRs := []*ghub.PullRequest{}
	for _, pr := range prs {
		if pr.GetHead().GetRef() == currentBranch {
			branchPRs = append(branchPRs, pr)
		}
	}

	if len(branchPRs) > 0 {
		fmt.Printf("🔗 GitHub Pull Requests (%d) for '%s':\n", len(branchPRs), currentBranch)
		for _, pr := range branchPRs {
			stateIcon := "🟢"
			if pr.GetState() == "closed" {
				stateIcon = "🔴"
			}
			fmt.Printf("   %s PR #%d: %s\n", stateIcon, pr.GetNumber(), pr.GetTitle())
			fmt.Printf("      %s\n", pr.GetHTMLURL())
		}
	} else {
		fmt.Println("🔗 No open PRs for current branch")
	}
	fmt.Println()
}

func showCICDStatus(ctx context.Context, currentBranch string) {
	client, owner, repo, err := getGitHubClient()
	if err != nil {
		// GitHub API not available, skip silently
		return
	}

	// Get workflow runs for current branch
	runs, err := client.ListWorkflowRuns(ctx, owner, repo, currentBranch)
	if err != nil {
		// Failed to get workflow runs, skip silently
		return
	}

	if len(runs) == 0 {
		fmt.Println("⚙️  No CI/CD runs found for current branch")
		fmt.Println()
		return
	}

	// Show most recent run
	latestRun := runs[0]
	statusIcon := getWorkflowStatusIcon(latestRun.Status, latestRun.Conclusion)
	fmt.Printf("⚙️  CI/CD Status: %s %s\n", statusIcon, latestRun.Name)
	fmt.Printf("   Status: %s", latestRun.Status)
	if latestRun.Conclusion != "" {
		fmt.Printf(" (%s)", latestRun.Conclusion)
	}
	fmt.Println()
	fmt.Printf("   🔗 %s\n", latestRun.HTMLURL)
	fmt.Println()
}

// getWorkflowStatusIcon returns an emoji icon for workflow status
func getWorkflowStatusIcon(status, conclusion string) string {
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
