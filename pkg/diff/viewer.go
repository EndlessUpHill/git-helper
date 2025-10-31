package diff

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// Options contains configuration for diff viewing
type Options struct {
	IgnoreWhitespace bool
	WordLevel        bool
	SideBySide       bool
	SyntaxHighlight  bool
	Color            bool
}

// Viewer handles diff display operations
type Viewer struct {
	options Options
}

// NewViewer creates a new diff viewer with the given options
func NewViewer(options Options) *Viewer {
	return &Viewer{options: options}
}

// ShowDiff displays a diff between two git references (commits, branches, or files)
func (v *Viewer) ShowDiff(ctx context.Context, ref1, ref2 string, paths []string) error {
	// Build git diff command
	args := []string{"diff"}

	// Add whitespace options
	if v.options.IgnoreWhitespace {
		args = append(args, "--ignore-all-space", "--ignore-blank-lines")
	}

	// Add word-level diff option
	if v.options.WordLevel {
		args = append(args, "--word-diff=color")
	}

	// Add color option
	if v.options.Color {
		args = append(args, "--color=always")
	} else {
		args = append(args, "--color=never")
	}

	// Add references if provided
	if ref1 != "" && ref2 != "" {
		args = append(args, ref1, ref2)
	} else if ref1 != "" {
		args = append(args, ref1)
	}

	// Add paths if specified
	if len(paths) > 0 {
		args = append(args, "--")
		args = append(args, paths...)
	}

	// Execute git diff command
	cmd := exec.CommandContext(ctx, "git", args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		// Git diff returns non-zero exit code when there are differences
		// This is expected, so we check stderr for actual errors
		if stderr.Len() > 0 {
			return fmt.Errorf("git diff failed: %s", stderr.String())
		}
		// Exit code 1 is normal for diffs (indicates differences found)
		if exitErr, ok := err.(*exec.ExitError); ok && exitErr.ExitCode() != 1 {
			return fmt.Errorf("git diff failed: %w", err)
		}
	}

	diffOutput := stdout.Bytes()
	if len(diffOutput) == 0 {
		fmt.Println("No differences found.")
		return nil
	}

	// Process and display the diff
	if v.options.SideBySide {
		return v.displaySideBySide(ctx, diffOutput)
	}

	return v.displayUnified(diffOutput)
}

// displayUnified displays a unified diff format
func (v *Viewer) displayUnified(diff []byte) error {
	scanner := bufio.NewScanner(bytes.NewReader(diff))
	for scanner.Scan() {
		line := scanner.Text()
		v.printDiffLine(line)
	}
	return scanner.Err()
}

// displaySideBySide displays a side-by-side diff
func (v *Viewer) displaySideBySide(ctx context.Context, diff []byte) error {
	// Parse the unified diff into hunks
	hunks, err := parseHunks(diff)
	if err != nil {
		return fmt.Errorf("failed to parse diff: %w", err)
	}

	// Display each hunk side-by-side
	for _, hunk := range hunks {
		if err := v.displayHunkSideBySide(hunk); err != nil {
			return err
		}
	}

	return nil
}

// Hunk represents a diff hunk with context
type Hunk struct {
	Header    string   // File header line
	OldFile   string   // Old file path
	NewFile   string   // New file path
	OldStart  int      // Starting line in old file
	OldCount  int      // Number of lines in old file
	NewStart  int      // Starting line in new file
	NewCount  int      // Number of lines in new file
	Lines     []HunkLine
}

// HunkLine represents a single line in a diff hunk
type HunkLine struct {
	Type     string // "+", "-", " ", or "\\"
	OldLine  string // Line content for old file (empty if added)
	NewLine  string // Line content for new file (empty if removed)
	OldNum   int    // Line number in old file (0 if added only)
	NewNum   int    // Line number in new file (0 if removed only)
}

// parseHunks parses a unified diff into hunks
func parseHunks(diff []byte) ([]Hunk, error) {
	var hunks []Hunk
	scanner := bufio.NewScanner(bytes.NewReader(diff))

	var currentHunk *Hunk
	var hunkLines []HunkLine
	oldLineNum := 0
	newLineNum := 0

	for scanner.Scan() {
		line := scanner.Text()
		if len(line) == 0 {
			continue
		}

		// File header (diff --git a/file b/file)
		if strings.HasPrefix(line, "diff --git") {
			// Save previous hunk if exists
			if currentHunk != nil {
				currentHunk.Lines = hunkLines
				hunks = append(hunks, *currentHunk)
			}

			// Parse file paths
			parts := strings.Fields(line)
			var oldFile, newFile string
			if len(parts) >= 4 {
				oldFile = strings.TrimPrefix(parts[2], "a/")
				newFile = strings.TrimPrefix(parts[3], "b/")
			}

			currentHunk = &Hunk{
				Header:  line,
				OldFile:  oldFile,
				NewFile:  newFile,
				Lines:    []HunkLine{},
			}
			hunkLines = []HunkLine{}
			oldLineNum = 0
			newLineNum = 0
			continue
		}

		// Hunk header (@@ -oldStart,oldCount +newStart,newCount @@)
		if strings.HasPrefix(line, "@@") {
			if currentHunk == nil {
				return nil, fmt.Errorf("hunk header without file header")
			}

			// Parse hunk header
			parts := strings.Fields(line)
			if len(parts) >= 2 {
				// Parse @@ -oldStart,oldCount +newStart,newCount @@
				oldPart := strings.TrimPrefix(parts[1], "-")
				newPart := strings.TrimPrefix(parts[2], "+")
				if strings.Contains(oldPart, ",") {
					fmt.Sscanf(oldPart, "%d,%d", &currentHunk.OldStart, &currentHunk.OldCount)
				} else {
					fmt.Sscanf(oldPart, "%d", &currentHunk.OldStart)
					currentHunk.OldCount = 1
				}
				if strings.Contains(newPart, ",") {
					fmt.Sscanf(newPart, "%d,%d", &currentHunk.NewStart, &currentHunk.NewCount)
				} else {
					fmt.Sscanf(newPart, "%d", &currentHunk.NewStart)
					currentHunk.NewCount = 1
				}
			}

			oldLineNum = currentHunk.OldStart
			newLineNum = currentHunk.NewStart
			continue
		}

		// Diff line
		if currentHunk == nil {
			continue
		}

		lineType := line[0:1]
		lineContent := ""
		if len(line) > 1 {
			lineContent = line[1:]
		}

		hunkLine := HunkLine{
			Type: lineType,
		}

		switch lineType {
		case " ":
			// Context line (unchanged)
			hunkLine.OldLine = lineContent
			hunkLine.NewLine = lineContent
			hunkLine.OldNum = oldLineNum
			hunkLine.NewNum = newLineNum
			oldLineNum++
			newLineNum++
		case "-":
			// Removed line
			hunkLine.OldLine = lineContent
			hunkLine.OldNum = oldLineNum
			hunkLine.NewNum = 0
			oldLineNum++
		case "+":
			// Added line
			hunkLine.NewLine = lineContent
			hunkLine.OldNum = 0
			hunkLine.NewNum = newLineNum
			newLineNum++
		case "\\":
			// No newline at end of file
			hunkLine.OldLine = ""
			hunkLine.NewLine = ""
			hunkLine.OldNum = 0
			hunkLine.NewNum = 0
		}

		hunkLines = append(hunkLines, hunkLine)
	}

	// Save last hunk
	if currentHunk != nil {
		currentHunk.Lines = hunkLines
		hunks = append(hunks, *currentHunk)
	}

	return hunks, scanner.Err()
}

// displayHunkSideBySide displays a hunk in side-by-side format
func (v *Viewer) displayHunkSideBySide(hunk Hunk) error {
	if hunk.Header != "" {
		fmt.Printf("\n%s\n", hunk.Header)
		fmt.Printf("--- %s\n", hunk.OldFile)
		fmt.Printf("+++ %s\n", hunk.NewFile)
	}

	// Determine terminal width (default to 80 if not available)
	width := 80
	if w, err := getTerminalWidth(); err == nil && w > 0 {
		width = w
	}

	// Calculate column widths (leave space for line numbers and separators)
	lineNumWidth := 6
	separatorWidth := 3
	availableWidth := width - (lineNumWidth * 2) - separatorWidth
	columnWidth := availableWidth / 2

	fmt.Printf("\n")

	// Display header
	fmt.Printf("%*s │ %*s\n", lineNumWidth, "OLD", lineNumWidth, "NEW")
	fmt.Printf("%s─┼─%s\n", strings.Repeat("─", lineNumWidth), strings.Repeat("─", lineNumWidth))

	// Process lines to pair removed and added lines
	var oldLines []HunkLine
	var newLines []HunkLine

	for _, line := range hunk.Lines {
		switch line.Type {
		case " ":
			// Context: flush any accumulated changes first
			if len(oldLines) > 0 || len(newLines) > 0 {
				v.printSideBySidePair(oldLines, newLines, lineNumWidth, columnWidth)
				oldLines = []HunkLine{}
				newLines = []HunkLine{}
			}
			// Show context on both sides
			v.printSideBySideLine(line, lineNumWidth, columnWidth)
		case "-":
			// Removed line
			oldLines = append(oldLines, line)
		case "+":
			// Added line - flush old lines if we have them
			if len(oldLines) > 0 {
				v.printSideBySidePair(oldLines, []HunkLine{}, lineNumWidth, columnWidth)
				oldLines = []HunkLine{}
			}
			newLines = append(newLines, line)
		case "\\":
			// No newline marker
			continue
		}
	}

	// Flush any remaining changes
	if len(oldLines) > 0 || len(newLines) > 0 {
		v.printSideBySidePair(oldLines, newLines, lineNumWidth, columnWidth)
	}

	return nil
}

// printSideBySideLine prints a context line (unchanged) in side-by-side format
func (v *Viewer) printSideBySideLine(line HunkLine, lineNumWidth, columnWidth int) {
	oldNum := fmt.Sprintf("%d", line.OldNum)
	newNum := fmt.Sprintf("%d", line.NewNum)

	content := truncate(line.OldLine, columnWidth)
	highlighted := v.applySyntaxHighlighting(content, getFileExtension(line.OldLine))
	if !v.options.Color {
		highlighted = stripANSI(highlighted)
	}

	fmt.Printf("%*s │ %*s %s\n", lineNumWidth, oldNum, lineNumWidth, newNum, highlighted)
}

// printSideBySidePair prints paired old and new lines side-by-side
func (v *Viewer) printSideBySidePair(oldLines, newLines []HunkLine, lineNumWidth, columnWidth int) {
	maxLines := len(oldLines)
	if len(newLines) > maxLines {
		maxLines = len(newLines)
	}

	for i := 0; i < maxLines; i++ {
		var oldNum, newNum string
		var oldContent, newContent string

		if i < len(oldLines) {
			oldNum = fmt.Sprintf("%d", oldLines[i].OldNum)
			content := truncate(oldLines[i].OldLine, columnWidth)
			highlighted := v.applySyntaxHighlighting(content, getFileExtension(oldLines[i].OldLine))
			if v.options.Color {
				highlighted = fmt.Sprintf("\033[31m%s\033[0m", highlighted) // Red for removed
			}
			oldContent = highlighted
		}

		if i < len(newLines) {
			newNum = fmt.Sprintf("%d", newLines[i].NewNum)
			content := truncate(newLines[i].NewLine, columnWidth)
			highlighted := v.applySyntaxHighlighting(content, getFileExtension(newLines[i].NewLine))
			if v.options.Color {
				highlighted = fmt.Sprintf("\033[32m%s\033[0m", highlighted) // Green for added
			}
			newContent = highlighted
		}

		// Format: oldNum oldContent │ newNum newContent
		// Pad oldContent to columnWidth for alignment (accounting for ANSI codes)
		oldPadded := oldContent
		oldContentLen := len([]rune(stripANSI(oldContent)))
		if oldContentLen < columnWidth {
			oldPadded = oldContent + strings.Repeat(" ", columnWidth-oldContentLen)
		} else if oldContentLen > columnWidth {
			// Truncate while preserving ANS relation
			if v.options.Color {
				// Simple truncation - could be improved
				oldPadded = truncate(oldContent, columnWidth)
			} else {
				oldPadded = truncate(oldContent, columnWidth)
			}
		}
		fmt.Printf("%*s %s │ %*s %s\n", lineNumWidth, oldNum, oldPadded, lineNumWidth, newNum, newContent)
	}
}

// printDiffLine prints a single line with appropriate formatting
func (v *Viewer) printDiffLine(line string) {
	if len(line) == 0 {
		fmt.Println()
		return
	}

	lineType := line[0:1]

	var output string
	switch lineType {
	case "+":
		if v.options.Color {
			output = fmt.Sprintf("\033[32m%s\033[0m", line) // Green for additions
		} else {
			output = line
		}
	case "-":
		if v.options.Color {
			output = fmt.Sprintf("\033[31m%s\033[0m", line) // Red for deletions
		} else {
			output = line
		}
	case "@":
		if v.options.Color {
			output = fmt.Sprintf("\033[36m%s\033[0m", line) // Cyan for hunk headers
		} else {
			output = line
		}
	default:
		// Apply syntax highlighting if enabled
		if v.options.SyntaxHighlight && (lineType == " " || strings.HasPrefix(line, "diff") || strings.HasPrefix(line, "---") || strings.HasPrefix(line, "+++")) {
			output = v.applySyntaxHighlighting(line, "")
		} else {
			output = line
		}
	}

	fmt.Println(output)
}

// applySyntaxHighlighting applies basic syntax highlighting based on file extension
func (v *Viewer) applySyntaxHighlighting(content, ext string) string {
	if !v.options.SyntaxHighlight || !v.options.Color {
		return content
	}

	// Basic keyword highlighting for common languages
	keywords := map[string][]string{
		".go":   {"func", "var", "const", "type", "package", "import", "if", "else", "for", "return", "go", "defer"},
		".js":   {"function", "var", "const", "let", "if", "else", "for", "return", "async", "await"},
		".ts":   {"function", "var", "const", "let", "if", "else", "for", "return", "async", "await", "interface", "type"},
		".py":   {"def", "class", "if", "else", "for", "return", "import", "from", "async", "await"},
		".java": {"public", "private", "class", "interface", "if", "else", "for", "return", "import"},
		".rs":   {"fn", "let", "mut", "if", "else", "for", "return", "use", "pub", "struct", "impl"},
		".cpp":  {"int", "void", "class", "if", "else", "for", "return", "#include", "namespace"},
		".c":    {"int", "void", "if", "else", "for", "return", "#include"},
	}

	kwList, hasKeywords := keywords[ext]
	if !hasKeywords {
		return content
	}

	result := content
	for _, keyword := range kwList {
		// Simple word replacement (full regex with word boundaries would be better)
		highlighted := fmt.Sprintf("\033[33m%s\033[0m", keyword) // Yellow for keywords
		result = strings.ReplaceAll(result, keyword, highlighted)
	}

	return result
}

// Helper functions

func getFileExtension(filename string) string {
	parts := strings.Split(filename, ".")
	if len(parts) > 1 {
		return "." + parts[len(parts)-1]
	}
	return ""
}

func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	if maxLen <= 3 {
		return s[:maxLen]
	}
	return s[:maxLen-3] + "..."
}

func stripANSI(s string) string {
	// Remove ANSI escape sequences
	var result strings.Builder
	inEscape := false
	for _, r := range s {
		if r == '\033' {
			inEscape = true
			continue
		}
		if inEscape {
			if r == 'm' {
				inEscape = false
			}
			continue
		}
		result.WriteRune(r)
	}
	return result.String()
}

func getTerminalWidth() (int, error) {
	cmd := exec.Command("stty", "size")
	cmd.Stdin = os.Stdin
	output, err := cmd.Output()
	if err != nil {
		return 0, err
	}

	var rows, cols int
	_, err = fmt.Sscanf(string(output), "%d %d", &rows, &cols)
	if err != nil {
		return 0, err
	}

	return cols, nil
}

