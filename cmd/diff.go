package cmd

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/EndlessUphill/git-helper/pkg/diff"
	"github.com/spf13/cobra"
)

var (
	diffIgnoreWhitespace bool
	diffWordLevel        bool
	diffSideBySide       bool
	diffSyntaxHighlight  bool
	diffNoColor          bool
)

var diffCmd = &cobra.Command{
	Use:   "diff [ref1] [ref2] [paths...]",
	Short: "Enhanced diff viewer with side-by-side view and syntax highlighting",
	Long: `Display differences between commits, branches, or files with enhanced viewing options.

This command provides an improved diff viewing experience with:
- Side-by-side diff view for easy comparison
- Syntax highlighting for better readability
- Ignore whitespace options
- Word-level diffs

Examples:
  githelper diff                           # Show unstaged changes
  githelper diff HEAD                       # Show changes since HEAD
  githelper diff HEAD~1 HEAD               # Show changes between two commits
  githelper diff main feature               # Show differences between branches
  githelper diff -- path/to/file.go        # Show diff for specific file
  githelper diff --side-by-side            # Side-by-side view
  githelper diff --ignore-whitespace        # Ignore whitespace changes
  githelper diff --word-level              # Word-level diff
  githelper diff --syntax-highlight        # Enable syntax highlighting`,
	RunE: runDiff,
}

func init() {
	rootCmd.AddCommand(diffCmd)

	diffCmd.Flags().BoolVar(&diffIgnoreWhitespace, "ignore-whitespace", false, "ignore whitespace changes")
	diffCmd.Flags().BoolVar(&diffWordLevel, "word-level", false, "show word-level differences")
	diffCmd.Flags().BoolVar(&diffSideBySide, "side-by-side", false, "show side-by-side diff view")
	diffCmd.Flags().BoolVar(&diffSyntaxHighlight, "syntax-highlight", false, "enable syntax highlighting")
	diffCmd.Flags().BoolVar(&diffNoColor, "no-color", false, "disable colored output")
}

func runDiff(cmd *cobra.Command, args []string) error {
	if err := checkGitRepo(); err != nil {
		return err
	}

	// Check if git is available
	if _, err := exec.LookPath("git"); err != nil {
		return fmt.Errorf("git not found in PATH: %w", err)
	}

	// Parse arguments
	var ref1, ref2 string
	var paths []string

	// Check for -- separator (indicates paths follow)
	separatorIndex := -1
	for i, arg := range args {
		if arg == "--" {
			separatorIndex = i
			break
		}
	}

	if separatorIndex >= 0 {
		// Paths are specified after --
		if separatorIndex > 0 {
			ref1 = args[0]
		}
		if separatorIndex > 1 {
			ref2 = args[1]
		}
		paths = args[separatorIndex+1:]
	} else {
		// No separator, parse refs
		if len(args) > 0 {
			ref1 = args[0]
		}
		if len(args) > 1 {
			ref2 = args[1]
		}
		if len(args) > 2 {
			paths = args[2:]
		}
	}

	// Validate paths exist if specified
	for _, path := range paths {
		if _, err := os.Stat(path); err != nil {
			// Path might be a git path pattern, so don't fail hard
			// Just warn if it's clearly not a valid path
			if !strings.Contains(path, "*") && !strings.Contains(path, "/") {
				fmt.Printf("⚠️  Warning: path '%s' may not exist\n", path)
			}
		}
	}

	// Build diff options
	options := diff.Options{
		IgnoreWhitespace: diffIgnoreWhitespace,
		WordLevel:        diffWordLevel,
		SideBySide:       diffSideBySide,
		SyntaxHighlight:  diffSyntaxHighlight,
		Color:            !diffNoColor && isTerminal(os.Stdout),
	}

	// Create viewer
	viewer := diff.NewViewer(options)

	// Show diff with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	if err := viewer.ShowDiff(ctx, ref1, ref2, paths); err != nil {
		return fmt.Errorf("failed to show diff: %w", err)
	}

	return nil
}

// isTerminal checks if the file descriptor is a terminal
func isTerminal(f *os.File) bool {
	stat, err := f.Stat()
	if err != nil {
		return false
	}
	return (stat.Mode() & os.ModeCharDevice) != 0
}

