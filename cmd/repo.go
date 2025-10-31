package cmd

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/EndlessUphill/git-helper/internal/github"
	"github.com/spf13/cobra"
)

var (
	repoDescription   string
	repoPrivate       bool
	repoPublic        bool
	repoHomepage      string
	repoHasIssues     bool
	repoHasProjects   bool
	repoHasWiki       bool
	repoDefaultBranch string
	repoArchived      bool
	repoTopics        []string
	repoProtectedOnly bool
)

var repoCmd = &cobra.Command{
	Use:   "repo",
	Short: "Manage GitHub repository settings and information",
	Long: `Manage GitHub repository settings, collaborators, topics, webhooks, and branches.

This command provides convenient access to repository management features
without leaving your terminal.`,
}

var repoInfoCmd = &cobra.Command{
	Use:   "info",
	Short: "Display repository information",
	Long: `Display detailed information about the current repository.

Example:
  githelper repo info`,
	RunE: runRepoInfo,
}

var repoUpdateCmd = &cobra.Command{
	Use:   "update",
	Short: "Update repository settings",
	Long: `Update repository settings such as description, visibility, and features.

Example:
  githelper repo update --description "New description"
  githelper repo update --private
  githelper repo update --public`,
	RunE: runRepoUpdate,
}

var repoCollaboratorsCmd = &cobra.Command{
	Use:   "collaborators",
	Short: "List repository collaborators",
	Long: `List all collaborators with access to the repository.

Example:
  githelper repo collaborators`,
	RunE: runRepoCollaborators,
}

var repoTopicsCmd = &cobra.Command{
	Use:   "topics",
	Short: "Manage repository topics",
	Long: `View or update repository topics.

To view topics:
  githelper repo topics

To update topics:
  githelper repo topics --set topic1,topic2,topic3`,
	RunE: runRepoTopics,
}

var repoWebhooksCmd = &cobra.Command{
	Use:   "webhooks",
	Short: "List repository webhooks",
	Long: `List all webhooks configured for the repository.

Example:
  githelper repo webhooks`,
	RunE: runRepoWebhooks,
}

var repoBranchesCmd = &cobra.Command{
	Use:   "branches",
	Short: "List repository branches",
	Long: `List all branches in the repository.

Example:
  githelper repo branches
  githelper repo branches --protected`,
	RunE: runRepoBranches,
}

var repoSettingsCmd = &cobra.Command{
	Use:   "settings",
	Short: "Display repository settings",
	Long: `Display comprehensive repository settings and configuration.

Example:
  githelper repo settings`,
	RunE: runRepoSettings,
}

func init() {
	rootCmd.AddCommand(repoCmd)
	repoCmd.AddCommand(repoInfoCmd)
	repoCmd.AddCommand(repoUpdateCmd)
	repoCmd.AddCommand(repoCollaboratorsCmd)
	repoCmd.AddCommand(repoTopicsCmd)
	repoCmd.AddCommand(repoWebhooksCmd)
	repoCmd.AddCommand(repoBranchesCmd)
	repoCmd.AddCommand(repoSettingsCmd)

	// Update flags
	repoUpdateCmd.Flags().StringVar(&repoDescription, "description", "", "repository description")
	repoUpdateCmd.Flags().BoolVar(&repoPrivate, "private", false, "make repository private")
	repoUpdateCmd.Flags().BoolVar(&repoPublic, "public", false, "make repository public")
	repoUpdateCmd.Flags().StringVar(&repoHomepage, "homepage", "", "repository homepage URL")
	repoUpdateCmd.Flags().BoolVar(&repoHasIssues, "has-issues", false, "enable issues")
	repoUpdateCmd.Flags().BoolVar(&repoHasProjects, "has-projects", false, "enable projects")
	repoUpdateCmd.Flags().BoolVar(&repoHasWiki, "has-wiki", false, "enable wiki")
	repoUpdateCmd.Flags().StringVar(&repoDefaultBranch, "default-branch", "", "set default branch")
	repoUpdateCmd.Flags().BoolVar(&repoArchived, "archived", false, "archive repository")

	// Topics flags
	repoTopicsCmd.Flags().StringSliceVar(&repoTopics, "set", []string{}, "set topics (comma-separated)")

	// Branches flags
	repoBranchesCmd.Flags().BoolVar(&repoProtectedOnly, "protected", false, "show only protected branches")
}

func runRepoInfo(cmd *cobra.Command, args []string) error {
	if err := checkGitRepo(); err != nil {
		return err
	}

	client, owner, repo, err := getGitHubClient()
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	fmt.Printf("📋 Fetching repository information...\n")
	repository, err := client.GetRepository(ctx, owner, repo)
	if err != nil {
		return err
	}

	fmt.Printf("\n📦 Repository: %s/%s\n", owner, repo)
	fmt.Printf("🔗 URL: %s\n", repository.GetHTMLURL())
	if repository.GetDescription() != "" {
		fmt.Printf("📝 Description: %s\n", repository.GetDescription())
	}
	fmt.Printf("🔒 Visibility: %s\n", getVisibility(!repository.GetPrivate()))
	fmt.Printf("⭐ Stars: %d\n", repository.GetStargazersCount())
	fmt.Printf("🍴 Forks: %d\n", repository.GetForksCount())
	fmt.Printf("👁️  Watchers: %d\n", repository.GetWatchersCount())
	fmt.Printf("🌿 Default Branch: %s\n", repository.GetDefaultBranch())
	if repository.GetHomepage() != "" {
		fmt.Printf("🏠 Homepage: %s\n", repository.GetHomepage())
	}
	fmt.Printf("📊 Features:\n")
	fmt.Printf("   Issues: %s\n", getFeatureStatus(repository.GetHasIssues()))
	fmt.Printf("   Projects: %s\n", getFeatureStatus(repository.GetHasProjects()))
	fmt.Printf("   Wiki: %s\n", getFeatureStatus(repository.GetHasWiki()))
	fmt.Printf("   Archived: %s\n", getFeatureStatus(repository.GetArchived()))
	createdAt := repository.GetCreatedAt()
	if !createdAt.IsZero() {
		fmt.Printf("📅 Created: %s\n", createdAt.Format("2006-01-02"))
	}
	updatedAt := repository.GetUpdatedAt()
	if !updatedAt.IsZero() {
		fmt.Printf("🔄 Updated: %s\n", updatedAt.Format("2006-01-02"))
	}

	return nil
}

func runRepoUpdate(cmd *cobra.Command, args []string) error {
	if err := checkGitRepo(); err != nil {
		return err
	}

	client, owner, repo, err := getGitHubClient()
	if err != nil {
		return err
	}

	// Build update config
	config := github.RepoUpdateConfig{}

	if repoDescription != "" {
		config.Description = &repoDescription
	}

	if repoPrivate && repoPublic {
		return fmt.Errorf("cannot set both --private and --public")
	}
	if repoPrivate {
		private := true
		config.Private = &private
	}
	if repoPublic {
		private := false
		config.Private = &private
	}

	if repoHomepage != "" {
		config.Homepage = &repoHomepage
	}

	if cmd.Flags().Changed("has-issues") {
		config.HasIssues = &repoHasIssues
	}
	if cmd.Flags().Changed("has-projects") {
		config.HasProjects = &repoHasProjects
	}
	if cmd.Flags().Changed("has-wiki") {
		config.HasWiki = &repoHasWiki
	}

	if repoDefaultBranch != "" {
		config.DefaultBranch = &repoDefaultBranch
	}

	if cmd.Flags().Changed("archived") {
		config.Archived = &repoArchived
	}

	// Check if any updates are specified
	if config.Private == nil && config.Description == nil && config.Homepage == nil &&
		config.HasIssues == nil && config.HasProjects == nil && config.HasWiki == nil &&
		config.DefaultBranch == nil && config.Archived == nil {
		return fmt.Errorf("no update options specified. Use flags to specify what to update")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	fmt.Printf("🔄 Updating repository settings...\n")
	updated, err := client.UpdateRepository(ctx, owner, repo, config)
	if err != nil {
		return err
	}

	fmt.Printf("✅ Repository updated successfully!\n")
	fmt.Printf("🔗 %s\n", updated.GetHTMLURL())

	return nil
}

func runRepoCollaborators(cmd *cobra.Command, args []string) error {
	if err := checkGitRepo(); err != nil {
		return err
	}

	client, owner, repo, err := getGitHubClient()
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	fmt.Printf("👥 Fetching collaborators...\n")
	collaborators, err := client.ListCollaborators(ctx, owner, repo)
	if err != nil {
		return err
	}

	if len(collaborators) == 0 {
		fmt.Printf("\nNo collaborators found.\n")
		return nil
	}

	fmt.Printf("\n👥 Collaborators (%d):\n\n", len(collaborators))
	for _, collab := range collaborators {
		fmt.Printf("  👤 %s", collab.GetLogin())
		if collab.GetName() != "" {
			fmt.Printf(" (%s)", collab.GetName())
		}
		if collab.GetEmail() != "" {
			fmt.Printf(" - %s", collab.GetEmail())
		}
		fmt.Printf("\n")
		if collab.GetHTMLURL() != "" {
			fmt.Printf("     🔗 %s\n", collab.GetHTMLURL())
		}
		fmt.Println()
	}

	return nil
}

func runRepoTopics(cmd *cobra.Command, args []string) error {
	if err := checkGitRepo(); err != nil {
		return err
	}

	client, owner, repo, err := getGitHubClient()
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// If --set flag is provided, update topics
	if cmd.Flags().Changed("set") {
		topics := parseStringSlice(repoTopics)
		
		fmt.Printf("🏷️  Updating repository topics...\n")
		updatedTopics, err := client.UpdateTopics(ctx, owner, repo, topics)
		if err != nil {
			return err
		}

		fmt.Printf("✅ Topics updated successfully!\n")
		if len(updatedTopics) == 0 {
			fmt.Printf("No topics set.\n")
		} else {
			fmt.Printf("Topics: %s\n", strings.Join(updatedTopics, ", "))
		}
		return nil
	}

	// Otherwise, display current topics
	fmt.Printf("🏷️  Fetching repository topics...\n")
	topics, err := client.GetTopics(ctx, owner, repo)
	if err != nil {
		return err
	}

	if len(topics) == 0 {
		fmt.Printf("\nNo topics set.\n")
		fmt.Printf("To set topics, use: githelper repo topics --set topic1,topic2,topic3\n")
		return nil
	}

	fmt.Printf("\n🏷️  Topics (%d):\n", len(topics))
	for _, topic := range topics {
		fmt.Printf("  • %s\n", topic)
	}

	return nil
}

func runRepoWebhooks(cmd *cobra.Command, args []string) error {
	if err := checkGitRepo(); err != nil {
		return err
	}

	client, owner, repo, err := getGitHubClient()
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	fmt.Printf("🔗 Fetching webhooks...\n")
	webhooks, err := client.ListWebhooks(ctx, owner, repo)
	if err != nil {
		return err
	}

	if len(webhooks) == 0 {
		fmt.Printf("\nNo webhooks configured.\n")
		return nil
	}

	fmt.Printf("\n🔗 Webhooks (%d):\n\n", len(webhooks))
	for i, hook := range webhooks {
		fmt.Printf("%d. %s\n", i+1, hook.GetName())
		fmt.Printf("   URL: %s\n", hook.GetURL())
		if len(hook.Events) > 0 {
			fmt.Printf("   Events: %s\n", strings.Join(hook.Events, ", "))
		}
		fmt.Printf("   Active: %s\n", getFeatureStatus(hook.GetActive()))
		hookUpdatedAt := hook.GetUpdatedAt()
		if !hookUpdatedAt.IsZero() {
			fmt.Printf("   Updated: %s\n", hookUpdatedAt.Format("2006-01-02 15:04:05"))
		}
		fmt.Println()
	}

	return nil
}

func runRepoBranches(cmd *cobra.Command, args []string) error {
	if err := checkGitRepo(); err != nil {
		return err
	}

	client, owner, repo, err := getGitHubClient()
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	branchType := "all"
	if repoProtectedOnly {
		branchType = "protected"
	}

	fmt.Printf("🌿 Fetching %s branches...\n", branchType)
	branches, err := client.ListBranches(ctx, owner, repo, repoProtectedOnly)
	if err != nil {
		return err
	}

	if len(branches) == 0 {
		fmt.Printf("\nNo branches found.\n")
		return nil
	}

	fmt.Printf("\n🌿 Branches (%d):\n\n", len(branches))
	for _, branch := range branches {
		protectedIcon := "🔓"
		if branch.GetProtected() {
			protectedIcon = "🔒"
		}
		fmt.Printf("%s %s\n", protectedIcon, branch.GetName())
		if branch.GetCommit() != nil && branch.GetCommit().GetSHA() != "" {
			sha := branch.GetCommit().GetSHA()
			if len(sha) >= 7 {
				fmt.Printf("   Commit: %s\n", sha[:7])
			} else {
				fmt.Printf("   Commit: %s\n", sha)
			}
		}
		fmt.Println()
	}

	return nil
}

func runRepoSettings(cmd *cobra.Command, args []string) error {
	if err := checkGitRepo(); err != nil {
		return err
	}

	client, owner, repo, err := getGitHubClient()
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	fmt.Printf("⚙️  Fetching repository settings...\n")
	repository, err := client.GetRepository(ctx, owner, repo)
	if err != nil {
		return err
	}

	// Get additional information
	topics, err := client.GetTopics(ctx, owner, repo)
	if err != nil {
		// Log but don't fail
		fmt.Printf("⚠️  Could not fetch topics: %v\n", err)
	}

	collaborators, err := client.ListCollaborators(ctx, owner, repo)
	if err != nil {
		// Log but don't fail
		fmt.Printf("⚠️  Could not fetch collaborators: %v\n", err)
	}

	branches, err := client.ListBranches(ctx, owner, repo, false)
	if err != nil {
		// Log but don't fail
		fmt.Printf("⚠️  Could not fetch branches: %v\n", err)
	}

	fmt.Printf("\n" + strings.Repeat("=", 60) + "\n")
	fmt.Printf("📦 Repository Settings: %s/%s\n", owner, repo)
	fmt.Printf(strings.Repeat("=", 60) + "\n\n")

	// Basic Info
	fmt.Printf("📋 Basic Information:\n")
	fmt.Printf("   Name: %s\n", repository.GetName())
	fmt.Printf("   Full Name: %s\n", repository.GetFullName())
	fmt.Printf("   URL: %s\n", repository.GetHTMLURL())
	if repository.GetDescription() != "" {
		fmt.Printf("   Description: %s\n", repository.GetDescription())
	}
	fmt.Printf("   Visibility: %s\n", getVisibility(!repository.GetPrivate()))
	fmt.Printf("   Default Branch: %s\n", repository.GetDefaultBranch())
	if repository.GetHomepage() != "" {
		fmt.Printf("   Homepage: %s\n", repository.GetHomepage())
	}
	fmt.Println()

	// Statistics
	fmt.Printf("📊 Statistics:\n")
	fmt.Printf("   Stars: %d\n", repository.GetStargazersCount())
	fmt.Printf("   Forks: %d\n", repository.GetForksCount())
	fmt.Printf("   Watchers: %d\n", repository.GetWatchersCount())
	fmt.Printf("   Open Issues: %d\n", repository.GetOpenIssuesCount())
	if branches != nil {
		fmt.Printf("   Branches: %d\n", len(branches))
	}
	if collaborators != nil {
		fmt.Printf("   Collaborators: %d\n", len(collaborators))
	}
	fmt.Println()

	// Features
	fmt.Printf("⚙️  Features:\n")
	fmt.Printf("   Issues: %s\n", getFeatureStatus(repository.GetHasIssues()))
	fmt.Printf("   Projects: %s\n", getFeatureStatus(repository.GetHasProjects()))
	fmt.Printf("   Wiki: %s\n", getFeatureStatus(repository.GetHasWiki()))
	fmt.Printf("   Archived: %s\n", getFeatureStatus(repository.GetArchived()))
	fmt.Println()

	// Topics
	if topics != nil && len(topics) > 0 {
		fmt.Printf("🏷️  Topics (%d):\n", len(topics))
		for _, topic := range topics {
			fmt.Printf("   • %s\n", topic)
		}
		fmt.Println()
	}

	// Dates
	fmt.Printf("📅 Dates:\n")
	createdAt := repository.GetCreatedAt()
	if !createdAt.IsZero() {
		fmt.Printf("   Created: %s\n", createdAt.Format("2006-01-02 15:04:05"))
	}
	updatedAt := repository.GetUpdatedAt()
	if !updatedAt.IsZero() {
		fmt.Printf("   Updated: %s\n", updatedAt.Format("2006-01-02 15:04:05"))
	}
	pushedAt := repository.GetPushedAt()
	if !pushedAt.IsZero() {
		fmt.Printf("   Last Push: %s\n", pushedAt.Format("2006-01-02 15:04:05"))
	}

	return nil
}

// Helper functions

func getFeatureStatus(enabled bool) string {
	if enabled {
		return "✅ Enabled"
	}
	return "❌ Disabled"
}

