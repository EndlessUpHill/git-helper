package cmd

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"strings"
	"time"

	"github.com/EndlessUphill/git-helper/internal/github"
	"github.com/spf13/cobra"
)

var (
	tagMessage    string
	tagAnnotate   bool
	tagForce      bool
	tagDeleteRefs bool
)

var tagCmd = &cobra.Command{
	Use:   "tag",
	Short: "Manage git tags",
	Long: `Create, list, delete, and push git tags.

This command provides a convenient way to manage tags without leaving your terminal.
You can also create GitHub releases from tags.`,
}

var tagCreateCmd = &cobra.Command{
	Use:   "create <name>",
	Short: "Create a new tag",
	Long: `Create a new git tag.

This command will:
1. Create a lightweight tag (default) or annotated tag (with --annotate)
2. Optionally add a message (for annotated tags)
3. Tag the current HEAD commit (or specified commit)

Examples:
  githelper tag create v1.0.0
  githelper tag create v1.0.0 --annotate --message "Release version 1.0.0"
  githelper tag create v1.0.0 --annotate              # Opens editor for message`,
	Args: cobra.ExactArgs(1),
	RunE: runTagCreate,
}

var tagListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all tags",
	Long: `List all tags in the repository.

Examples:
  githelper tag list
  githelper tag list --sort version:refname  # Sort by version`,
	RunE: runTagList,
}

var tagDeleteCmd = &cobra.Command{
	Use:   "delete <name>",
	Short: "Delete a tag",
	Long: `Delete a tag locally and optionally on remote.

⚠️  WARNING: Deleting tags can affect others if the tag is already pushed.

Examples:
  githelper tag delete v1.0.0              # Delete locally only
  githelper tag delete v1.0.0 --remote     # Delete locally and on remote`,
	Args: cobra.ExactArgs(1),
	RunE: runTagDelete,
}

var tagPushCmd = &cobra.Command{
	Use:   "push <name>",
	Short: "Push a tag to remote",
	Long: `Push a tag to the remote repository.

Examples:
  githelper tag push v1.0.0
  githelper tag push v1.0.0 --force       # Force push (overwrites remote tag)`,
	Args: cobra.ExactArgs(1),
	RunE: runTagPush,
}

var tagReleaseCmd = &cobra.Command{
	Use:   "release <version>",
	Short: "Create a GitHub release from a tag",
	Long: `Create a GitHub release from an existing tag.

This command will:
1. Verify the tag exists locally
2. Push the tag to remote if not already pushed
3. Create a GitHub release for the tag
4. Open an editor for release name and description (unless provided via flags)

Examples:
  githelper tag release v1.0.0
  githelper tag release v1.0.0 --name "Version 1.0.0" --draft`,
	Args: cobra.ExactArgs(1),
	RunE: runTagRelease,
}

func init() {
	rootCmd.AddCommand(tagCmd)
	tagCmd.AddCommand(tagCreateCmd)
	tagCmd.AddCommand(tagListCmd)
	tagCmd.AddCommand(tagDeleteCmd)
	tagCmd.AddCommand(tagPushCmd)
	tagCmd.AddCommand(tagReleaseCmd)

	// Tag create flags
	tagCreateCmd.Flags().StringVarP(&tagMessage, "message", "m", "", "tag message (required for annotated tags)")
	tagCreateCmd.Flags().BoolVar(&tagAnnotate, "annotate", false, "create an annotated tag")
	tagCreateCmd.Flags().BoolVar(&tagForce, "force", false, "force update if tag already exists")

	// Tag delete flags
	tagDeleteCmd.Flags().BoolVar(&tagDeleteRefs, "remote", false, "also delete tag on remote")

	// Tag push flags
	tagPushCmd.Flags().BoolVar(&tagForce, "force", false, "force push (overwrites remote tag)")

	// Tag release flags (reuse release flags from release.go)
	tagReleaseCmd.Flags().StringVar(&releaseName, "name", "", "release name")
	tagReleaseCmd.Flags().StringVar(&releaseBody, "body", "", "release description")
	tagReleaseCmd.Flags().StringVar(&releaseTarget, "target", "", "target commitish (default: current branch)")
	tagReleaseCmd.Flags().BoolVar(&releaseDraft, "draft", false, "create as draft release")
	tagReleaseCmd.Flags().BoolVar(&releasePrerelease, "prerelease", false, "mark as prerelease")
}

func runTagCreate(cmd *cobra.Command, args []string) error {
	if err := checkGitRepo(); err != nil {
		return err
	}

	tagName := args[0]
	if tagName == "" {
		return fmt.Errorf("tag name cannot be empty")
	}

	// Validate tag name doesn't already exist (unless force)
	if !tagForce {
		if err := validateTagExists(tagName); err == nil {
			return fmt.Errorf("tag '%s' already exists. Use --force to overwrite", tagName)
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	var tagCmd *exec.Cmd
	if tagAnnotate {
		// Annotated tag requires a message
		if tagMessage == "" {
			// Open editor for message
			template := fmt.Sprintf("# Annotated tag message for %s\n# Lines starting with '#' will be ignored\n\n", tagName)
			message, err := editMessageWithEditor(template)
			if err != nil {
				return fmt.Errorf("failed to edit tag message: %w", err)
			}
			if strings.TrimSpace(message) == "" {
				return fmt.Errorf("tag message cannot be empty for annotated tags")
			}
			tagMessage = message
		}

		// Create annotated tag
		tagArgs := []string{"tag", "-a", tagName, "-m", tagMessage}
		if tagForce {
			tagArgs = append(tagArgs, "-f")
		}
		tagCmd = exec.CommandContext(ctx, "git", tagArgs...)
	} else {
		// Lightweight tag
		tagArgs := []string{"tag", tagName}
		if tagForce {
			tagArgs = append(tagArgs, "-f")
		}
		tagCmd = exec.CommandContext(ctx, "git", tagArgs...)
	}

	var stdout, stderr bytes.Buffer
	tagCmd.Stdout = &stdout
	tagCmd.Stderr = &stderr

	if err := tagCmd.Run(); err != nil {
		return fmt.Errorf("failed to create tag: %w\nstdout: %s\nstderr: %s", err, stdout.String(), stderr.String())
	}

	tagType := "lightweight"
	if tagAnnotate {
		tagType = "annotated"
	}
	fmt.Printf("✅ Created %s tag: %s\n", tagType, tagName)
	if tagAnnotate && tagMessage != "" {
		fmt.Printf("📝 Message: %s\n", strings.Split(tagMessage, "\n")[0])
	}

	return nil
}

func runTagList(cmd *cobra.Command, args []string) error {
	if err := checkGitRepo(); err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// List tags
	listCmd := exec.CommandContext(ctx, "git", "tag", "-l", "--sort=-version:refname")
	var stdout, stderr bytes.Buffer
	listCmd.Stdout = &stdout
	listCmd.Stderr = &stderr

	if err := listCmd.Run(); err != nil {
		return fmt.Errorf("failed to list tags: %w\nstderr: %s", err, stderr.String())
	}

	tags := strings.Fields(stdout.String())
	if len(tags) == 0 {
		fmt.Println("No tags found.")
		return nil
	}

	fmt.Printf("📋 Tags (%d):\n\n", len(tags))

	// Show detailed info for each tag
	for _, tag := range tags {
		// Get tag info
		showCmd := exec.CommandContext(ctx, "git", "show", "--no-patch", "--format=%ci|%s", tag)
		var showStdout, showStderr bytes.Buffer
		showCmd.Stdout = &showStdout
		showCmd.Stderr = &showStderr

		fmt.Printf("🏷️  %s\n", tag)
		if err := showCmd.Run(); err == nil {
			output := strings.TrimSpace(showStdout.String())
			if output != "" {
				parts := strings.SplitN(output, "|", 2)
				if len(parts) == 2 {
					fmt.Printf("   📅 %s\n", parts[0])
					if parts[1] != "" {
						message := parts[1]
						if len(message) > 60 {
							message = message[:60] + "..."
						}
						fmt.Printf("   📝 %s\n", message)
					}
				}
			}
		}

		// Check if tag is on remote
		remoteCmd := exec.CommandContext(ctx, "git", "ls-remote", "--tags", "origin", tag)
		var remoteStdout bytes.Buffer
		remoteCmd.Stdout = &remoteStdout
		if remoteCmd.Run() == nil && remoteStdout.Len() > 0 {
			fmt.Printf("   📤 Pushed to remote\n")
		} else {
			fmt.Printf("   📥 Local only\n")
		}
		fmt.Println()
	}

	return nil
}

func runTagDelete(cmd *cobra.Command, args []string) error {
	if err := checkGitRepo(); err != nil {
		return err
	}

	tagName := args[0]
	if tagName == "" {
		return fmt.Errorf("tag name cannot be empty")
	}

	// Validate tag exists
	if err := validateTagExists(tagName); err != nil {
		return fmt.Errorf("tag '%s' does not exist: %w", tagName, err)
	}

	// Confirm deletion
	fmt.Printf("⚠️  You are about to delete tag: %s\n", tagName)
	if tagDeleteRefs {
		fmt.Printf("⚠️  This will delete the tag locally AND on remote.\n\n")
	} else {
		fmt.Printf("⚠️  This will delete the tag locally only.\n\n")
	}
	if !confirmAction() {
		fmt.Println("❌ Operation cancelled")
		return nil
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Delete local tag
	fmt.Printf("🗑️  Deleting local tag %s...\n", tagName)
	deleteCmd := exec.CommandContext(ctx, "git", "tag", "-d", tagName)
	var stdout, stderr bytes.Buffer
	deleteCmd.Stdout = &stdout
	deleteCmd.Stderr = &stderr

	if err := deleteCmd.Run(); err != nil {
		return fmt.Errorf("failed to delete local tag: %w\nstdout: %s\nstderr: %s", err, stdout.String(), stderr.String())
	}

	fmt.Printf("✅ Deleted local tag: %s\n", tagName)

	// Delete remote tag if requested
	if tagDeleteRefs {
		fmt.Printf("🗑️  Deleting remote tag %s...\n", tagName)
		pushCmd := exec.CommandContext(ctx, "git", "push", "origin", "--delete", tagName)
		var pushStdout, pushStderr bytes.Buffer
		pushCmd.Stdout = &pushStdout
		pushCmd.Stderr = &pushStderr

		if err := pushCmd.Run(); err != nil {
			return fmt.Errorf("failed to delete remote tag: %w\nstdout: %s\nstderr: %s", err, pushStdout.String(), pushStderr.String())
		}

		fmt.Printf("✅ Deleted remote tag: %s\n", tagName)
	}

	return nil
}

func runTagPush(cmd *cobra.Command, args []string) error {
	if err := checkGitRepo(); err != nil {
		return err
	}

	tagName := args[0]
	if tagName == "" {
		return fmt.Errorf("tag name cannot be empty")
	}

	// Validate tag exists locally
	if err := validateTagExists(tagName); err != nil {
		return fmt.Errorf("tag '%s' does not exist locally: %w\nPlease create the tag first: githelper tag create %s", tagName, err, tagName)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	// Check if tag already exists on remote
	checkCmd := exec.CommandContext(ctx, "git", "ls-remote", "--tags", "origin", tagName)
	var checkStdout, checkStderr bytes.Buffer
	checkCmd.Stdout = &checkStdout
	checkCmd.Stderr = &checkStderr

	alreadyExists := false
	if err := checkCmd.Run(); err == nil && checkStdout.Len() > 0 {
		alreadyExists = true
		if !tagForce {
			return fmt.Errorf("tag '%s' already exists on remote. Use --force to overwrite", tagName)
		}
	}

	if alreadyExists && tagForce {
		fmt.Printf("⚠️  Tag %s already exists on remote. Force pushing...\n", tagName)
	}

	// Push tag
	fmt.Printf("📤 Pushing tag %s to remote...\n", tagName)
	pushArgs := []string{"push", "origin", tagName}
	if tagForce {
		pushArgs = append(pushArgs, "--force")
	}
	pushCmd := exec.CommandContext(ctx, "git", pushArgs...)
	var pushStdout, pushStderr bytes.Buffer
	pushCmd.Stdout = &pushStdout
	pushCmd.Stderr = &pushStderr

	if err := pushCmd.Run(); err != nil {
		return fmt.Errorf("failed to push tag: %w\nstdout: %s\nstderr: %s", err, pushStdout.String(), pushStderr.String())
	}

	fmt.Printf("✅ Successfully pushed tag %s to remote\n", tagName)
	return nil
}

func runTagRelease(cmd *cobra.Command, args []string) error {
	if err := checkGitRepo(); err != nil {
		return err
	}

	tagName := args[0]
	if tagName == "" {
		return fmt.Errorf("tag name cannot be empty")
	}

	// Get GitHub client
	client, owner, repo, err := getGitHubClient()
	if err != nil {
		return err
	}

	// Validate tag exists locally
	if err := validateTagExists(tagName); err != nil {
		return fmt.Errorf("tag '%s' does not exist locally: %w\nPlease create the tag first: githelper tag create %s", tagName, err, tagName)
	}

	// Check if tag is pushed to remote, push if not
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	checkCmd := exec.CommandContext(ctx, "git", "ls-remote", "--tags", "origin", tagName)
	var checkStdout bytes.Buffer
	checkCmd.Stdout = &checkStdout

	tagPushed := false
	if err := checkCmd.Run(); err == nil && checkStdout.Len() > 0 {
		tagPushed = true
	}

	if !tagPushed {
		fmt.Printf("📤 Tag %s not found on remote. Pushing...\n", tagName)
		pushCmd := exec.CommandContext(ctx, "git", "push", "origin", tagName)
		var pushStdout, pushStderr bytes.Buffer
		pushCmd.Stdout = &pushStdout
		pushCmd.Stderr = &pushStderr

		if err := pushCmd.Run(); err != nil {
			return fmt.Errorf("failed to push tag: %w\nstdout: %s\nstderr: %s", err, pushStdout.String(), pushStderr.String())
		}
		fmt.Printf("✅ Tag pushed to remote\n")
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

	// Get name and body
	var name, body string
	if releaseName == "" || releaseBody == "" {
		edited, err := editReleaseDescription(releaseName, releaseBody, tagName)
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
		name = tagName
	}

	// Create release
	releaseCtx, releaseCancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer releaseCancel()

	fmt.Printf("📦 Creating GitHub release for tag %s...\n", tagName)
	release, err := client.CreateRelease(releaseCtx, owner, repo, github.ReleaseConfig{
		TagName:         tagName,
		TargetCommitish: targetCommitish,
		Name:            name,
		Body:            body,
		Draft:           releaseDraft,
		Prerelease:      releasePrerelease,
	})
	if err != nil {
		return err
	}

	fmt.Printf("\n✅ GitHub release created!\n")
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

