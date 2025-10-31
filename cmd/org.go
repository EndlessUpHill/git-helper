package cmd

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/EndlessUphill/git-helper/internal/github"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var (
	orgName string
)

var orgCmd = &cobra.Command{
	Use:   "org",
	Short: "Manage GitHub organizations",
	Long: `Manage and view GitHub organization information including repositories,
members, teams, and permissions.

Examples:
  githelper org repos --org myorg
  githelper org members --org myorg
  githelper org teams --org myorg
  githelper org permissions --org myorg`,
}

var orgReposCmd = &cobra.Command{
	Use:   "repos",
	Short: "List organization repositories",
	Long: `List all repositories in a GitHub organization.

Example:
  githelper org repos --org myorg`,
	RunE: runOrgRepos,
}

var orgMembersCmd = &cobra.Command{
	Use:   "members",
	Short: "List organization members",
	Long: `List all members of a GitHub organization.

Example:
  githelper org members --org myorg`,
	RunE: runOrgMembers,
}

var orgTeamsCmd = &cobra.Command{
	Use:   "teams",
	Short: "List organization teams",
	Long: `List all teams in a GitHub organization.

Example:
  githelper org teams --org myorg`,
	RunE: runOrgTeams,
}

var orgPermissionsCmd = &cobra.Command{
	Use:   "permissions",
	Short: "View organization membership permissions",
	Long: `View the authenticated user's membership permissions in a GitHub organization.

Example:
  githelper org permissions --org myorg`,
	RunE: runOrgPermissions,
}

func init() {
	rootCmd.AddCommand(orgCmd)
	orgCmd.AddCommand(orgReposCmd)
	orgCmd.AddCommand(orgMembersCmd)
	orgCmd.AddCommand(orgTeamsCmd)
	orgCmd.AddCommand(orgPermissionsCmd)

	// Common flags for all org subcommands
	orgReposCmd.Flags().StringVarP(&orgName, "org", "o", "", "organization name (optional if in org repo)")
	orgMembersCmd.Flags().StringVarP(&orgName, "org", "o", "", "organization name (optional if in org repo)")
	orgTeamsCmd.Flags().StringVarP(&orgName, "org", "o", "", "organization name (optional if in org repo)")
	orgPermissionsCmd.Flags().StringVarP(&orgName, "org", "o", "", "organization name (optional if in org repo)")
}

func runOrgRepos(cmd *cobra.Command, args []string) error {
	if err := checkGitRepo(); err != nil {
		return err
	}

	org, err := getOrgName()
	if err != nil {
		return err
	}

	client, err := getOrgGitHubClient()
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	fmt.Printf("🔍 Fetching repositories for organization '%s'...\n", org)
	repos, err := client.ListOrgRepos(ctx, org)
	if err != nil {
		return err
	}

	if len(repos) == 0 {
		fmt.Printf("No repositories found in organization '%s'.\n", org)
		return nil
	}

	fmt.Printf("\n📦 Repositories (%d):\n\n", len(repos))
	for _, repo := range repos {
		visibility := "🔓"
		if repo.GetPrivate() {
			visibility = "🔒"
		}
		fmt.Printf("%s %s\n", visibility, repo.GetFullName())
		if repo.GetDescription() != "" {
			fmt.Printf("   %s\n", repo.GetDescription())
		}
		fmt.Printf("   🌐 %s\n", repo.GetHTMLURL())
		if repo.GetLanguage() != "" {
			fmt.Printf("   💻 %s\n", repo.GetLanguage())
		}
		fmt.Println()
	}

	return nil
}

func runOrgMembers(cmd *cobra.Command, args []string) error {
	if err := checkGitRepo(); err != nil {
		return err
	}

	org, err := getOrgName()
	if err != nil {
		return err
	}

	client, err := getOrgGitHubClient()
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	fmt.Printf("🔍 Fetching members for organization '%s'...\n", org)
	members, err := client.ListOrgMembers(ctx, org)
	if err != nil {
		return err
	}

	if len(members) == 0 {
		fmt.Printf("No members found in organization '%s'.\n", org)
		return nil
	}

	fmt.Printf("\n👥 Members (%d):\n\n", len(members))
	for _, member := range members {
		fmt.Printf("👤 %s\n", member.GetLogin())
		if member.GetName() != "" {
			fmt.Printf("   %s\n", member.GetName())
		}
		fmt.Printf("   🌐 %s\n", member.GetHTMLURL())
		fmt.Println()
	}

	return nil
}

func runOrgTeams(cmd *cobra.Command, args []string) error {
	if err := checkGitRepo(); err != nil {
		return err
	}

	org, err := getOrgName()
	if err != nil {
		return err
	}

	client, err := getOrgGitHubClient()
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	fmt.Printf("🔍 Fetching teams for organization '%s'...\n", org)
	teams, err := client.ListOrgTeams(ctx, org)
	if err != nil {
		return err
	}

	if len(teams) == 0 {
		fmt.Printf("No teams found in organization '%s'.\n", org)
		return nil
	}

	fmt.Printf("\n👥 Teams (%d):\n\n", len(teams))
	for _, team := range teams {
		privacy := "🌐 Public"
		if team.GetPrivacy() == "secret" {
			privacy = "🔒 Secret"
		}
		fmt.Printf("👥 %s\n", team.GetName())
		if team.GetDescription() != "" {
			fmt.Printf("   %s\n", team.GetDescription())
		}
		fmt.Printf("   %s\n", privacy)
		if team.GetSlug() != "" {
			fmt.Printf("   📝 Slug: %s\n", team.GetSlug())
		}
		fmt.Println()
	}

	return nil
}

func runOrgPermissions(cmd *cobra.Command, args []string) error {
	if err := checkGitRepo(); err != nil {
		return err
	}

	org, err := getOrgName()
	if err != nil {
		return err
	}

	client, err := getOrgGitHubClient()
	if err != nil {
		return err
	}

	// Get current user from GitHub API
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	currentUser, err := client.GetCurrentUser(ctx)
	if err != nil {
		return fmt.Errorf("failed to get current user: %w", err)
	}

	username := currentUser.GetLogin()
	if username == "" {
		return fmt.Errorf("could not determine current user")
	}

	fmt.Printf("🔍 Fetching membership permissions for '%s' in organization '%s'...\n", username, org)
	membership, err := client.GetOrgMembership(ctx, org, username)
	if err != nil {
		return err
	}

	fmt.Printf("\n📋 Membership Information:\n\n")
	fmt.Printf("👤 User: %s\n", username)
	fmt.Printf("🏢 Organization: %s\n", org)
	fmt.Printf("📊 Role: %s\n", membership.GetRole())
	fmt.Printf("🔐 State: %s\n", membership.GetState())

	return nil
}

// getOrgName gets the organization name from flag or detects it from git remote
func getOrgName() (string, error) {
	if orgName != "" {
		return orgName, nil
	}

	// Try to detect from git remote
	owner, _, err := getOrgRepoFromRemote()
	if err != nil {
		return "", fmt.Errorf("organization name is required. Use --org flag or run from within an organization repository")
	}

	// Check if owner is an organization (this is a heuristic - we'll try the API call)
	// For now, we'll assume owner is the org if no flag is provided
	return owner, nil
}

// getOrgRepoFromRemote extracts owner/repo from git remote URL
func getOrgRepoFromRemote() (string, string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, "git", "remote", "get-url", "origin")
	output, err := cmd.Output()
	if err != nil {
		return "", "", fmt.Errorf("failed to get remote URL: %w", err)
	}

	url := strings.TrimSpace(string(output))
	// Handle git@github.com:owner/repo.git
	if strings.HasPrefix(url, "git@github.com:") {
		path := strings.TrimPrefix(url, "git@github.com:")
		path = strings.TrimSuffix(path, ".git")
		parts := strings.Split(path, "/")
		if len(parts) < 2 {
			return "", "", fmt.Errorf("invalid remote URL format")
		}
		return parts[0], parts[1], nil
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

// getOrgGitHubClient returns a GitHub client for organization operations
func getOrgGitHubClient() (*github.Client, error) {
	token := viper.GetString("github_token")
	if token == "" {
		token = os.Getenv("GITHELPER_GITHUB_TOKEN")
		if token == "" {
			return nil, fmt.Errorf("GitHub token not found. Set GITHELPER_GITHUB_TOKEN or add github_token to config")
		}
	}

	return github.NewClient(token), nil
}

