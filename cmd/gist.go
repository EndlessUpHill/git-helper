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

	"github.com/EndlessUphill/git-helper/internal/github"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var (
	gistPublic   bool
	gistDescription string
	gistFilename string
)

var gistCmd = &cobra.Command{
	Use:   "gist",
	Short: "Manage GitHub gists",
	Long: `Create, view, list, delete, and clone GitHub gists from the command line.

This command provides a convenient way to interact with GitHub gists
without leaving your terminal.`,
}

var gistCreateCmd = &cobra.Command{
	Use:   "create <file>",
	Short: "Create a new gist",
	Long: `Create a new gist from a file.

You can specify:
- A file path to read from
- "-" to read from stdin
- Multiple files by repeating the command or using --file flag

Example:
  githelper gist create script.sh
  githelper gist create script.sh --public --description "My script"
  echo "content" | githelper gist create - --public
  githelper gist create file1.txt --file file2.txt`,
	Args: cobra.MinimumNArgs(1),
	RunE: runGistCreate,
}

var gistListCmd = &cobra.Command{
	Use:   "list",
	Short: "List your gists",
	Long: `List all gists for the authenticated user.

Example:
  githelper gist list`,
	RunE: runGistList,
}

var gistViewCmd = &cobra.Command{
	Use:   "view <id>",
	Short: "View a gist",
	Long: `View details and content of a specific gist.

The gist ID can be:
- Just the ID: abc123def456
- Full URL: https://gist.github.com/owner/abc123def456
- Owner/ID format: owner/abc123def456

Example:
  githelper gist view abc123def456
  githelper gist view https://gist.github.com/user/abc123def456`,
	Args: cobra.ExactArgs(1),
	RunE: runGistView,
}

var gistDeleteCmd = &cobra.Command{
	Use:   "delete <id>",
	Short: "Delete a gist",
	Long: `Delete a gist by ID.

⚠️  WARNING: This permanently deletes the gist!

Example:
  githelper gist delete abc123def456`,
	Args: cobra.ExactArgs(1),
	RunE: runGistDelete,
}

var gistCloneCmd = &cobra.Command{
	Use:   "clone <id> [directory]",
	Short: "Clone a gist",
	Long: `Clone a gist as a git repository.

This creates a local directory with the gist files cloned from GitHub.

Example:
  githelper gist clone abc123def456
  githelper gist clone abc123def456 my-gist`,
	Args: cobra.RangeArgs(1, 2),
	RunE: runGistClone,
}

func init() {
	rootCmd.AddCommand(gistCmd)
	gistCmd.AddCommand(gistCreateCmd)
	gistCmd.AddCommand(gistListCmd)
	gistCmd.AddCommand(gistViewCmd)
	gistCmd.AddCommand(gistDeleteCmd)
	gistCmd.AddCommand(gistCloneCmd)

	// Gist create flags
	gistCreateCmd.Flags().BoolVarP(&gistPublic, "public", "p", false, "make gist public (default: private)")
	gistCreateCmd.Flags().StringVarP(&gistDescription, "description", "d", "", "gist description")
	gistCreateCmd.Flags().StringVarP(&gistFilename, "file", "f", "", "additional file to include (can be used multiple times)")
}

func runGistCreate(cmd *cobra.Command, args []string) error {
	// Note: Gists don't require a git repo, but we check anyway for consistency
	if err := checkGitRepo(); err != nil {
		// If not in a git repo, that's okay for gists - continue
		fmt.Println("⚠️  Note: Not in a git repository, but continuing with gist creation...")
	}

	// Get GitHub client
	client, err := getGitHubClientForGist()
	if err != nil {
		return err
	}

	// Read files
	files := make(map[string]*github.GistFile)
	
	// Process main file argument
	filePath := args[0]
	content, err := github.ReadFileContent(filePath)
	if err != nil {
		return fmt.Errorf("failed to read file %s: %w", filePath, err)
	}

	// Determine filename
	var filename string
	if filePath == "-" {
		// For stdin, use the provided filename flag or default
		if gistFilename != "" {
			filename = gistFilename
		} else {
			// Prompt for filename
			filename, err = promptForFilename()
			if err != nil {
				return err
			}
		}
	} else {
		filename = filepath.Base(filePath)
	}

	files[filename] = &github.GistFile{Content: content}

	// Process additional files from flag (if specified)
	if gistFilename != "" && filePath != "-" {
		additionalContent, err := github.ReadFileContent(gistFilename)
		if err != nil {
			return fmt.Errorf("failed to read additional file %s: %w", gistFilename, err)
		}
		additionalFilename := filepath.Base(gistFilename)
		files[additionalFilename] = &github.GistFile{Content: additionalContent}
	}

	// Get description
	description := gistDescription
	if description == "" {
		description = fmt.Sprintf("Gist created from %s", filename)
	}

	// Create gist
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	fmt.Printf("📝 Creating gist: %s\n", description)
	gist, err := client.CreateGist(ctx, github.GistConfig{
		Description: description,
		Public:      gistPublic,
		Files:       files,
	})
	if err != nil {
		return err
	}

	fmt.Printf("\n✅ Gist created!\n")
	fmt.Printf("🔗 %s\n", gist.GetHTMLURL())
	fmt.Printf("📋 ID: %s\n", gist.GetID())
	fmt.Printf("🔐 Visibility: %s\n", getVisibility(gist.GetPublic()))

	return nil
}

func runGistList(cmd *cobra.Command, args []string) error {
	if err := checkGitRepo(); err != nil {
		fmt.Println("⚠️  Note: Not in a git repository, but continuing...")
	}

	client, err := getGitHubClientForGist()
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	fmt.Printf("🔍 Fetching your gists...\n")
	gists, err := client.ListGists(ctx)
	if err != nil {
		return err
	}

	if len(gists) == 0 {
		fmt.Printf("No gists found.\n")
		return nil
	}

	fmt.Printf("\n📋 Your Gists (%d):\n\n", len(gists))
	for _, gist := range gists {
		visibility := getVisibility(gist.GetPublic())
		fmt.Printf("%s %s\n", visibility, gist.GetID())
		if gist.GetDescription() != "" {
			fmt.Printf("   📝 %s\n", gist.GetDescription())
		}
		fmt.Printf("   🔗 %s\n", gist.GetHTMLURL())
		
		// List files
		if gist.Files != nil {
			fileNames := make([]string, 0, len(gist.Files))
			for name := range gist.Files {
				fileNames = append(fileNames, string(name))
			}
			if len(fileNames) > 0 {
				fmt.Printf("   📄 Files: %s\n", strings.Join(fileNames, ", "))
			}
		}
		fmt.Println()
	}

	return nil
}

func runGistView(cmd *cobra.Command, args []string) error {
	if err := checkGitRepo(); err != nil {
		fmt.Println("⚠️  Note: Not in a git repository, but continuing...")
	}

	client, err := getGitHubClientForGist()
	if err != nil {
		return err
	}

	// Parse gist ID
	gistID, err := github.ParseGistID(args[0])
	if err != nil {
		return fmt.Errorf("invalid gist ID: %w", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	fmt.Printf("🔍 Fetching gist %s...\n", gistID)
	gist, err := client.GetGist(ctx, gistID)
	if err != nil {
		return err
	}

	fmt.Printf("\n📋 Gist: %s\n", gistID)
	fmt.Printf("🔗 %s\n", gist.GetHTMLURL())
	if gist.GetDescription() != "" {
		fmt.Printf("📝 Description: %s\n", gist.GetDescription())
	}
	fmt.Printf("🔐 Visibility: %s\n", getVisibility(gist.GetPublic()))
	if gist.GetOwner() != nil {
		fmt.Printf("👤 Owner: %s\n", gist.GetOwner().GetLogin())
	}
	fmt.Printf("📅 Created: %s\n", gist.GetCreatedAt().Format(time.RFC3339))
	updatedAt := gist.GetUpdatedAt()
	if !updatedAt.IsZero() {
		fmt.Printf("🔄 Updated: %s\n", updatedAt.Format(time.RFC3339))
	}

	if gist.Files != nil && len(gist.Files) > 0 {
		fmt.Printf("\n📄 Files (%d):\n\n", len(gist.Files))
		for name, file := range gist.Files {
			fmt.Printf("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\n")
			fmt.Printf("📄 %s\n", name)
			if file.GetLanguage() != "" {
				fmt.Printf("🏷️  Language: %s\n", file.GetLanguage())
			}
			if file.GetSize() > 0 {
				fmt.Printf("📊 Size: %s\n", formatSize(int64(file.GetSize())))
			}
			fmt.Printf("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\n")
			if file.Content != nil {
				fmt.Printf("%s\n", *file.Content)
			}
			fmt.Println()
		}
	}

	return nil
}

func runGistDelete(cmd *cobra.Command, args []string) error {
	if err := checkGitRepo(); err != nil {
		fmt.Println("⚠️  Note: Not in a git repository, but continuing...")
	}

	client, err := getGitHubClientForGist()
	if err != nil {
		return err
	}

	// Parse gist ID
	gistID, err := github.ParseGistID(args[0])
	if err != nil {
		return fmt.Errorf("invalid gist ID: %w", err)
	}

	// Get gist info for confirmation
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	gist, err := client.GetGist(ctx, gistID)
	if err != nil {
		return fmt.Errorf("failed to fetch gist: %w", err)
	}

	fmt.Printf("⚠️  You are about to delete:\n")
	fmt.Printf("   ID: %s\n", gist.GetID())
	if gist.GetDescription() != "" {
		fmt.Printf("   Description: %s\n", gist.GetDescription())
	}
	fmt.Printf("   URL: %s\n", gist.GetHTMLURL())
	fmt.Println()

	if !confirmAction() {
		fmt.Println("❌ Deletion cancelled")
		return nil
	}

	fmt.Printf("🗑️  Deleting gist %s...\n", gistID)
	if err := client.DeleteGist(ctx, gistID); err != nil {
		return err
	}

	fmt.Printf("✅ Successfully deleted gist %s!\n", gistID)
	return nil
}

func runGistClone(cmd *cobra.Command, args []string) error {
	if err := checkGitRepo(); err != nil {
		// For clone, we don't need to be in a git repo - we're creating one
	}

	client, err := getGitHubClientForGist()
	if err != nil {
		return err
	}

	// Parse gist ID
	gistID, err := github.ParseGistID(args[0])
	if err != nil {
		return fmt.Errorf("invalid gist ID: %w", err)
	}

	// Determine target directory
	var targetDir string
	if len(args) >= 2 {
		targetDir = args[1]
	} else {
		// Default to gist ID as directory name
		targetDir = gistID
	}

	// Check if directory already exists
	if _, err := os.Stat(targetDir); err == nil {
		return fmt.Errorf("directory %s already exists", targetDir)
	}

	// Get gist info
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	fmt.Printf("🔍 Fetching gist %s...\n", gistID)
	gist, err := client.GetGist(ctx, gistID)
	if err != nil {
		return err
	}

	// Clone the gist
	gistURL := gist.GetGitPullURL()
	if gistURL == "" {
		return fmt.Errorf("gist does not have a git URL")
	}

	fmt.Printf("📥 Cloning gist to %s...\n", targetDir)
	
	cloneCtx, cloneCancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cloneCancel()

	cloneCmd := exec.CommandContext(cloneCtx, "git", "clone", gistURL, targetDir)
	var stdout, stderr bytes.Buffer
	cloneCmd.Stdout = &stdout
	cloneCmd.Stderr = &stderr
	
	if err := cloneCmd.Run(); err != nil {
		return fmt.Errorf("failed to clone gist: %w\nstdout: %s\nstderr: %s", err, stdout.String(), stderr.String())
	}

	fmt.Printf("✅ Successfully cloned gist to %s!\n", targetDir)
	fmt.Printf("🔗 Gist URL: %s\n", gist.GetHTMLURL())
	
	return nil
}

// Helper functions

func getGitHubClientForGist() (*github.Client, error) {
	token := viper.GetString("github_token")
	if token == "" {
		token = os.Getenv("GITHELPER_GITHUB_TOKEN")
		if token == "" {
			return nil, fmt.Errorf("GitHub token not found. Set GITHELPER_GITHUB_TOKEN or add github_token to config")
		}
	}

	return github.NewClient(token), nil
}

func getVisibility(public bool) string {
	if public {
		return "🌐 Public"
	}
	return "🔒 Private"
}

func promptForFilename() (string, error) {
	fmt.Print("Enter filename for stdin content: ")
	scanner := bufio.NewScanner(os.Stdin)
	if !scanner.Scan() {
		return "", fmt.Errorf("failed to read filename: %w", scanner.Err())
	}
	filename := strings.TrimSpace(scanner.Text())
	if filename == "" {
		return "", fmt.Errorf("filename cannot be empty")
	}
	return filename, nil
}

