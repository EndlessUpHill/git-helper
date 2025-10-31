package cmd

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/EndlessUphill/git-helper/internal/github"
	"github.com/spf13/cobra"
)

var (
	releaseName       string
	releaseBody       string
	releaseTarget     string
	releaseDraft      bool
	releasePrerelease bool
)

var releaseCmd = &cobra.Command{
	Use:   "release",
	Short: "Manage GitHub releases",
	Long: `Create, view, edit, and manage GitHub releases from the command line.

This command provides a convenient way to interact with GitHub releases
without leaving your terminal.`,
}

var releaseCreateCmd = &cobra.Command{
	Use:   "create <tag>",
	Short: "Create a new release",
	Long: `Create a new GitHub release for the specified tag.

This command will:
1. Create a release on GitHub for the specified tag
2. Open an editor for release name and description (unless provided via flags)
3. Optionally mark as draft or prerelease

Example:
  githelper release create v1.0.0
  githelper release create v1.0.0 --name "Version 1.0.0" --draft
  githelper release create v1.0.0 --prerelease`,
	Args: cobra.ExactArgs(1),
	RunE: runReleaseCreate,
}

var releaseListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all releases",
	Long: `List all releases for the current repository.

Example:
  githelper release list`,
	RunE: runReleaseList,
}

var releaseViewCmd = &cobra.Command{
	Use:   "view <tag>",
	Short: "View a release",
	Long: `View details of a specific release by tag name.

Example:
  githelper release view v1.0.0`,
	Args: cobra.ExactArgs(1),
	RunE: runReleaseView,
}

var releaseEditCmd = &cobra.Command{
	Use:   "edit <tag>",
	Short: "Edit a release",
	Long: `Edit an existing release by tag name.

This command will:
1. Fetch the current release details
2. Open an editor to modify the release name and description
3. Update the release on GitHub

Example:
  githelper release edit v1.0.0`,
	Args: cobra.ExactArgs(1),
	RunE: runReleaseEdit,
}

var releaseDeleteCmd = &cobra.Command{
	Use:   "delete <tag>",
	Short: "Delete a release",
	Long: `Delete a release by tag name.

⚠️  WARNING: This will delete the release from GitHub (but not the tag itself).

Example:
  githelper release delete v1.0.0`,
	Args: cobra.ExactArgs(1),
	RunE: runReleaseDelete,
}

var releasePublishCmd = &cobra.Command{
	Use:   "publish <tag>",
	Short: "Publish a draft release",
	Long: `Publish a draft release, making it visible to everyone.

Example:
  githelper release publish v1.0.0`,
	Args: cobra.ExactArgs(1),
	RunE: runReleasePublish,
}

var releaseDraftCmd = &cobra.Command{
	Use:   "draft <tag>",
	Short: "Convert a release to draft",
	Long: `Convert a published release to draft status.

Example:
  githelper release draft v1.0.0`,
	Args: cobra.ExactArgs(1),
	RunE: runReleaseDraft,
}

func init() {
	rootCmd.AddCommand(releaseCmd)
	releaseCmd.AddCommand(releaseCreateCmd)
	releaseCmd.AddCommand(releaseListCmd)
	releaseCmd.AddCommand(releaseViewCmd)
	releaseCmd.AddCommand(releaseEditCmd)
	releaseCmd.AddCommand(releaseDeleteCmd)
	releaseCmd.AddCommand(releasePublishCmd)
	releaseCmd.AddCommand(releaseDraftCmd)

	// Release create flags
	releaseCreateCmd.Flags().StringVarP(&releaseName, "name", "n", "", "release name (defaults to tag)")
	releaseCreateCmd.Flags().StringVarP(&releaseBody, "body", "b", "", "release description")
	releaseCreateCmd.Flags().StringVar(&releaseTarget, "target", "", "target commitish (default: current branch)")
	releaseCreateCmd.Flags().BoolVar(&releaseDraft, "draft", false, "create as draft release")
	releaseCreateCmd.Flags().BoolVar(&releasePrerelease, "prerelease", false, "mark as prerelease")

	// Release edit flags
	releaseEditCmd.Flags().StringVarP(&releaseName, "name", "n", "", "release name")
	releaseEditCmd.Flags().StringVarP(&releaseBody, "body", "b", "", "release description")
	releaseEditCmd.Flags().BoolVar(&releaseDraft, "draft", false, "mark as draft")
	releaseEditCmd.Flags().BoolVar(&releasePrerelease, "prerelease", false, "mark as prerelease")
}

func runReleaseCreate(cmd *cobra.Command, args []string) error {
	if err := checkGitRepo(); err != nil {
		return err
	}

	tag := args[0]
	if tag == "" {
		return fmt.Errorf("tag cannot be empty")
	}

	// Get GitHub client
	client, owner, repo, err := getGitHubClient()
	if err != nil {
		return err
	}

	// Get target commitish
	var targetCommitish string
	if releaseTarget != "" {
		targetCommitish = releaseTarget
	} else {
		currentBranch, err := getCurrentBranch()
		if err != nil {
			return fmt.Errorf("failed to get current branch: %w", err)
		}
		targetCommitish = currentBranch
	}

	// Validate tag exists locally
	if err := validateTagExists(tag); err != nil {
		return fmt.Errorf("tag '%s' does not exist locally: %w\nPlease create the tag first: git tag %s", tag, err, tag)
	}

	// Get name and body
	var name, body string
	if releaseName == "" || releaseBody == "" {
		edited, err := editReleaseDescription(releaseName, releaseBody, tag)
		if err != nil {
			return err
		}
		name = edited.Name
		body = edited.Body
	} else {
		name = releaseName
		body = releaseBody
	}

	// Default name to tag if empty
	if name == "" {
		name = tag
	}

	// Create release
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	fmt.Printf("📦 Creating release %s...\n", tag)
	release, err := client.CreateRelease(ctx, owner, repo, github.ReleaseConfig{
		TagName:         tag,
		TargetCommitish: targetCommitish,
		Name:            name,
		Body:            body,
		Draft:           releaseDraft,
		Prerelease:      releasePrerelease,
	})
	if err != nil {
		return err
	}

	fmt.Printf("\n✅ Release created!\n")
	fmt.Printf("🔗 %s\n", release.GetHTMLURL())
	fmt.Printf("📋 %s: %s\n", release.GetTagName(), release.GetName())
	if release.GetDraft() {
		fmt.Printf("📝 Status: Draft\n")
	} else if release.GetPrerelease() {
		fmt.Printf("📝 Status: Prerelease\n")
	} else {
		fmt.Printf("📝 Status: Published\n")
	}

	return nil
}

func runReleaseList(cmd *cobra.Command, args []string) error {
	if err := checkGitRepo(); err != nil {
		return err
	}

	client, owner, repo, err := getGitHubClient()
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	fmt.Printf("🔍 Fetching releases...\n")
	releases, err := client.ListReleases(ctx, owner, repo)
	if err != nil {
		return err
	}

	if len(releases) == 0 {
		fmt.Printf("No releases found.\n")
		return nil
	}

	fmt.Printf("\n📦 Releases (%d):\n\n", len(releases))
	for _, release := range releases {
		statusIcon := "🟢"
		if release.GetDraft() {
			statusIcon = "📝"
		} else if release.GetPrerelease() {
			statusIcon = "🔶"
		}
		fmt.Printf("%s %s: %s\n", statusIcon, release.GetTagName(), release.GetName())
		fmt.Printf("   %s\n", release.GetHTMLURL())
		if release.GetBody() != "" {
			body := release.GetBody()
			if len(body) > 100 {
				body = body[:100] + "..."
			}
			fmt.Printf("   %s\n", strings.ReplaceAll(body, "\n", " "))
		}
		fmt.Println()
	}

	return nil
}

func runReleaseView(cmd *cobra.Command, args []string) error {
	if err := checkGitRepo(); err != nil {
		return err
	}

	tag := args[0]
	if tag == "" {
		return fmt.Errorf("tag cannot be empty")
	}

	client, owner, repo, err := getGitHubClient()
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	release, err := client.GetReleaseByTag(ctx, owner, repo, tag)
	if err != nil {
		return err
	}

	fmt.Printf("📦 Release: %s\n", release.GetTagName())
	fmt.Printf("🔗 %s\n", release.GetHTMLURL())
	fmt.Printf("📋 Name: %s\n", release.GetName())
	fmt.Printf("📊 Status: ")
	if release.GetDraft() {
		fmt.Printf("Draft\n")
	} else if release.GetPrerelease() {
		fmt.Printf("Prerelease\n")
	} else {
		fmt.Printf("Published\n")
	}
	if release.GetTargetCommitish() != "" {
		fmt.Printf("🎯 Target: %s\n", release.GetTargetCommitish())
	}
	if release.GetAuthor() != nil {
		fmt.Printf("👤 Author: %s\n", release.GetAuthor().GetLogin())
	}
	createdAt := release.GetCreatedAt()
	if !createdAt.IsZero() {
		fmt.Printf("📅 Created: %s\n", createdAt.Format("2006-01-02 15:04:05"))
	}
	publishedAt := release.GetPublishedAt()
	if !publishedAt.IsZero() {
		fmt.Printf("📅 Published: %s\n", publishedAt.Format("2006-01-02 15:04:05"))
	}
	if release.GetBody() != "" {
		fmt.Printf("\n📝 Description:\n%s\n", release.GetBody())
	}

	return nil
}

func runReleaseEdit(cmd *cobra.Command, args []string) error {
	if err := checkGitRepo(); err != nil {
		return err
	}

	tag := args[0]
	if tag == "" {
		return fmt.Errorf("tag cannot be empty")
	}

	client, owner, repo, err := getGitHubClient()
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Get current release
	release, err := client.GetReleaseByTag(ctx, owner, repo, tag)
	if err != nil {
		return err
	}

	// Get updated values
	var name, body string
	var isDraft, isPrerelease bool

	if releaseName == "" && releaseBody == "" && !cmd.Flags().Changed("draft") && !cmd.Flags().Changed("prerelease") {
		// Open editor if no flags provided
		edited, err := editReleaseDescription(release.GetName(), release.GetBody(), tag)
		if err != nil {
			return err
		}
		name = edited.Name
		body = edited.Body
		isDraft = release.GetDraft()
		isPrerelease = release.GetPrerelease()
	} else {
		// Use flags or current values
		if releaseName != "" {
			name = releaseName
		} else {
			name = release.GetName()
		}
		if releaseBody != "" {
			body = releaseBody
		} else {
			body = release.GetBody()
		}
		if cmd.Flags().Changed("draft") {
			isDraft = releaseDraft
		} else {
			isDraft = release.GetDraft()
		}
		if cmd.Flags().Changed("prerelease") {
			isPrerelease = releasePrerelease
		} else {
			isPrerelease = release.GetPrerelease()
		}
	}

	// Default name to tag if empty
	if name == "" {
		name = tag
	}

	fmt.Printf("📝 Updating release %s...\n", tag)
	updated, err := client.UpdateRelease(ctx, owner, repo, release.GetID(), github.ReleaseConfig{
		TagName:         release.GetTagName(),
		TargetCommitish: release.GetTargetCommitish(),
		Name:            name,
		Body:            body,
		Draft:           isDraft,
		Prerelease:      isPrerelease,
	})
	if err != nil {
		return err
	}

	fmt.Printf("\n✅ Release updated!\n")
	fmt.Printf("🔗 %s\n", updated.GetHTMLURL())
	fmt.Printf("📋 %s: %s\n", updated.GetTagName(), updated.GetName())

	return nil
}

func runReleaseDelete(cmd *cobra.Command, args []string) error {
	if err := checkGitRepo(); err != nil {
		return err
	}

	tag := args[0]
	if tag == "" {
		return fmt.Errorf("tag cannot be empty")
	}

	client, owner, repo, err := getGitHubClient()
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Get release to confirm it exists
	release, err := client.GetReleaseByTag(ctx, owner, repo, tag)
	if err != nil {
		return err
	}

	// Confirm deletion
	fmt.Printf("⚠️  You are about to delete release %s\n", tag)
	fmt.Printf("   Name: %s\n", release.GetName())
	fmt.Printf("   URL: %s\n", release.GetHTMLURL())
	fmt.Printf("\n⚠️  Note: This will delete the release, but NOT the tag itself.\n\n")
	if !confirmAction() {
		fmt.Println("❌ Operation cancelled")
		return nil
	}

	fmt.Printf("🗑️  Deleting release %s...\n", tag)
	if err := client.DeleteRelease(ctx, owner, repo, release.GetID()); err != nil {
		return err
	}

	fmt.Printf("✅ Successfully deleted release %s!\n", tag)
	return nil
}

func runReleasePublish(cmd *cobra.Command, args []string) error {
	if err := checkGitRepo(); err != nil {
		return err
	}

	tag := args[0]
	if tag == "" {
		return fmt.Errorf("tag cannot be empty")
	}

	client, owner, repo, err := getGitHubClient()
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Get release
	release, err := client.GetReleaseByTag(ctx, owner, repo, tag)
	if err != nil {
		return err
	}

	if !release.GetDraft() {
		fmt.Printf("ℹ️  Release %s is already published.\n", tag)
		return nil
	}

	fmt.Printf("📤 Publishing release %s...\n", tag)
	updated, err := client.PublishRelease(ctx, owner, repo, release.GetID())
	if err != nil {
		return err
	}

	fmt.Printf("✅ Successfully published release %s!\n", tag)
	fmt.Printf("🔗 %s\n", updated.GetHTMLURL())

	return nil
}

func runReleaseDraft(cmd *cobra.Command, args []string) error {
	if err := checkGitRepo(); err != nil {
		return err
	}

	tag := args[0]
	if tag == "" {
		return fmt.Errorf("tag cannot be empty")
	}

	client, owner, repo, err := getGitHubClient()
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Get release
	release, err := client.GetReleaseByTag(ctx, owner, repo, tag)
	if err != nil {
		return err
	}

	if release.GetDraft() {
		fmt.Printf("ℹ️  Release %s is already a draft.\n", tag)
		return nil
	}

	fmt.Printf("📝 Converting release %s to draft...\n", tag)
	updated, err := client.DraftRelease(ctx, owner, repo, release.GetID())
	if err != nil {
		return err
	}

	fmt.Printf("✅ Successfully converted release %s to draft!\n", tag)
	fmt.Printf("🔗 %s\n", updated.GetHTMLURL())

	return nil
}

// Helper functions

type ReleaseDescription struct {
	Name string
	Body string
}

func editReleaseDescription(name, body, tag string) (ReleaseDescription, error) {
	var template strings.Builder
	template.WriteString("# Release Name and Description\n")
	template.WriteString("# Lines starting with '#' will be ignored\n")
	template.WriteString("# Leave a blank line between name and body\n\n")

	if name != "" {
		template.WriteString(name)
	} else {
		template.WriteString(tag)
	}
	template.WriteString("\n")
	if body != "" {
		template.WriteString(body)
	} else {
		template.WriteString("## What's Changed\n\n")
		template.WriteString("- \n")
	}

	// Create temp file
	tmpfile, err := os.CreateTemp("", "githelper-release-*")
	if err != nil {
		return ReleaseDescription{}, err
	}
	defer os.Remove(tmpfile.Name())

	if _, err := tmpfile.WriteString(template.String()); err != nil {
		return ReleaseDescription{}, err
	}
	tmpfile.Close()

	// Open editor
	editor := getEditor()
	editCmd := exec.Command(editor, tmpfile.Name())
	editCmd.Stdin = os.Stdin
	editCmd.Stdout = os.Stdout
	editCmd.Stderr = os.Stderr
	if err := editCmd.Run(); err != nil {
		return ReleaseDescription{}, fmt.Errorf("failed to open editor: %w", err)
	}

	// Read result
	content, err := os.ReadFile(tmpfile.Name())
	if err != nil {
		return ReleaseDescription{}, err
	}

	// Parse name and body
	lines := strings.Split(string(content), "\n")
	var nameLines, bodyLines []string
	inBody := false

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			if !inBody && len(nameLines) > 0 {
				inBody = true
			}
			continue
		}

		if !inBody {
			nameLines = append(nameLines, line)
		} else {
			bodyLines = append(bodyLines, line)
		}
	}

	result := ReleaseDescription{
		Name: strings.Join(nameLines, " "),
		Body:  strings.Join(bodyLines, "\n"),
	}

	// Default name to tag if empty
	if result.Name == "" {
		result.Name = tag
	}

	return result, nil
}

func validateTagExists(tag string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, "git", "rev-parse", "--verify", fmt.Sprintf("refs/tags/%s", tag))
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("tag verification failed: %s", strings.TrimSpace(stderr.String()))
	}
	return nil
}

