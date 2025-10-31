package cmd

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"sync"
	"time"
)

type ReflogEntry struct {
	Hash        string
	Action      string
	Description string
}
	
var (
	mainBranch string
	force      bool
	dryRun     bool
	useAI      bool
)

func formatSize(bytes int64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}
	div, exp := int64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(bytes)/float64(div), "KMGTPE"[exp])
}

// getEditor returns the preferred editor command, defaulting to nano
func getEditor() string {
	// Check EDITOR environment variable first
	if editor := os.Getenv("EDITOR"); editor != "" {
		// Verify it exists
		if _, err := exec.LookPath(editor); err == nil {
			return editor
		}
	}

	// Try common editors in order of preference
	editors := []string{"nano", "pico", "vi", "vim"}
	for _, editor := range editors {
		if _, err := exec.LookPath(editor); err == nil {
			return editor
		}
	}

	// Final fallback to nano (most user-friendly)
	return "nano"
}

// detectMainBranch detects the main branch (main or master)
func detectMainBranch() (string, error) {
	// Check if main exists
	cmd := exec.Command("git", "rev-parse", "--verify", "main")
	if err := cmd.Run(); err == nil {
		return "main", nil
	}

	// Check if master exists
	cmd = exec.Command("git", "rev-parse", "--verify", "master")
	if err := cmd.Run(); err == nil {
		return "master", nil
	}

	// Try to get default branch from remote
	cmd = exec.Command("git", "symbolic-ref", "refs/remotes/origin/HEAD")
	output, err := cmd.Output()
	if err == nil {
		ref := strings.TrimSpace(string(output))
		if strings.HasPrefix(ref, "refs/remotes/origin/") {
			branch := strings.TrimPrefix(ref, "refs/remotes/origin/")
			return branch, nil
		}
	}

	return "", fmt.Errorf("could not detect main branch (tried main, master, and origin/HEAD)")
}

// getCommitCount returns the number of commits ahead of base branch
func getCommitCount(baseBranch, currentBranch string) (int, error) {
	cmd := exec.Command("git", "rev-list", "--count", fmt.Sprintf("%s..%s", baseBranch, currentBranch))
	output, err := cmd.Output()
	if err != nil {
		return 0, fmt.Errorf("failed to count commits: %w", err)
	}

	var count int
	if _, err := fmt.Sscanf(strings.TrimSpace(string(output)), "%d", &count); err != nil {
		return 0, fmt.Errorf("failed to parse commit count: %w", err)
	}

	return count, nil
}

// editMessageWithEditor opens the user's editor to edit a message template
func editMessageWithEditor(template string) (string, error) {
	// Create temporary file
	tmpfile, err := os.CreateTemp("", "githelper-*")
	if err != nil {
		return "", fmt.Errorf("failed to create temporary file: %w", err)
	}
	defer os.Remove(tmpfile.Name())

	// Write message to file
	if _, err := tmpfile.WriteString(template); err != nil {
		return "", fmt.Errorf("failed to write to temporary file: %w", err)
	}
	tmpfile.Close()

	// Get editor
	editor := getEditor()

	// Open editor
	editCmd := exec.Command(editor, tmpfile.Name())
	editCmd.Stdin = os.Stdin
	editCmd.Stdout = os.Stdout
	editCmd.Stderr = os.Stderr
	if err := editCmd.Run(); err != nil {
		return "", fmt.Errorf("failed to open editor %s: %w", editor, err)
	}

	// Read edited message
	content, err := os.ReadFile(tmpfile.Name())
	if err != nil {
		return "", fmt.Errorf("failed to read edited message: %w", err)
	}

	// Remove comments and empty lines
	var lines []string
	scanner := bufio.NewScanner(strings.NewReader(string(content)))
	for scanner.Scan() {
		line := scanner.Text()
		trimmed := strings.TrimSpace(line)
		if trimmed != "" && !strings.HasPrefix(trimmed, "#") {
			lines = append(lines, line)
		}
	}

	if err := scanner.Err(); err != nil {
		return "", fmt.Errorf("failed to read message: %w", err)
	}

	return strings.Join(lines, "\n"), nil
}

// Spinner provides a simple spinner for long-running operations
type Spinner struct {
	message     string
	spinnerChars []string
	currentIndex int
	stopChan    chan bool
	doneChan    chan bool
	mu          sync.Mutex
	running     bool
}

// NewSpinner creates a new spinner with the given message
func NewSpinner(message string) *Spinner {
	return &Spinner{
		message: message,
		spinnerChars: []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"},
		currentIndex: 0,
		stopChan:     make(chan bool),
		doneChan:     make(chan bool),
		running:      false,
	}
}

// Start starts the spinner animation
func (s *Spinner) Start() {
	s.mu.Lock()
	if s.running {
		s.mu.Unlock()
		return
	}
	s.running = true
	s.mu.Unlock()

	go func() {
		ticker := time.NewTicker(100 * time.Millisecond)
		defer ticker.Stop()

		for {
			select {
			case <-s.stopChan:
				s.mu.Lock()
				s.running = false
				s.mu.Unlock()
				// Clear the line
				fmt.Print("\r\033[K")
				s.doneChan <- true
				return
			case <-ticker.C:
				s.mu.Lock()
				if s.running {
					char := s.spinnerChars[s.currentIndex]
					fmt.Printf("\r%s %s", char, s.message)
					s.currentIndex = (s.currentIndex + 1) % len(s.spinnerChars)
				}
				s.mu.Unlock()
			}
		}
	}()
}

// Stop stops the spinner and clears the line
func (s *Spinner) Stop() {
	s.mu.Lock()
	if !s.running {
		s.mu.Unlock()
		return
	}
	s.mu.Unlock()

	s.stopChan <- true
	<-s.doneChan
}

// UpdateMessage updates the spinner message
func (s *Spinner) UpdateMessage(message string) {
	s.mu.Lock()
	s.message = message
	s.mu.Unlock()
}

// ProgressBar provides a progress bar for file operations
type ProgressBar struct {
	total       int64
	current     int64
	width       int
	message     string
	startTime   time.Time
	mu          sync.Mutex
}

// NewProgressBar creates a new progress bar
func NewProgressBar(total int64, message string) *ProgressBar {
	return &ProgressBar{
		total:     total,
		current:   0,
		width:     50,
		message:   message,
		startTime: time.Now(),
	}
}

// Update updates the progress bar with the current value
func (pb *ProgressBar) Update(current int64) {
	pb.mu.Lock()
	pb.current = current
	if pb.current > pb.total {
		pb.current = pb.total
	}
	pb.mu.Unlock()
	pb.render()
}

// Add increments the progress bar by the given amount
func (pb *ProgressBar) Add(amount int64) {
	pb.mu.Lock()
	pb.current += amount
	if pb.current > pb.total {
		pb.current = pb.total
	}
	pb.mu.Unlock()
	pb.render()
}

// render renders the progress bar
func (pb *ProgressBar) render() {
	pb.mu.Lock()
	defer pb.mu.Unlock()

	if pb.total == 0 {
		return
	}

	percentage := float64(pb.current) / float64(pb.total) * 100
	filled := int(float64(pb.width) * float64(pb.current) / float64(pb.total))
	
	var bar strings.Builder
	bar.WriteString("[")
	for i := 0; i < pb.width; i++ {
		if i < filled {
			bar.WriteString("=")
		} else if i == filled {
			bar.WriteString(">")
		} else {
			bar.WriteString(" ")
		}
	}
	bar.WriteString("]")

	// Calculate elapsed time and estimate remaining
	elapsed := time.Since(pb.startTime)
	var eta time.Duration
	if pb.current > 0 && pb.current < pb.total {
		rate := float64(pb.current) / elapsed.Seconds()
		remaining := float64(pb.total-pb.current) / rate
		eta = time.Duration(remaining) * time.Second
	}

	// Format the output
	var status strings.Builder
	status.WriteString(fmt.Sprintf("\r%s %.1f%% %s", pb.message, percentage, bar.String()))
	if pb.current < pb.total && eta > 0 {
		status.WriteString(fmt.Sprintf(" ETA: %s", formatDuration(eta)))
	} else if pb.current >= pb.total {
		status.WriteString(fmt.Sprintf(" Done in %s", formatDuration(elapsed)))
	}

	fmt.Print(status.String())
}

// Finish finishes the progress bar
func (pb *ProgressBar) Finish() {
	pb.mu.Lock()
	pb.current = pb.total
	pb.mu.Unlock()
	pb.render()
	fmt.Println() // New line after completion
}

// formatDuration formats a duration in a human-readable way
func formatDuration(d time.Duration) string {
	if d < time.Second {
		return fmt.Sprintf("%dms", d.Milliseconds())
	} else if d < time.Minute {
		return fmt.Sprintf("%.1fs", d.Seconds())
	} else if d < time.Hour {
		return fmt.Sprintf("%dm%ds", int(d.Minutes()), int(d.Seconds())%60)
	}
	return fmt.Sprintf("%dh%dm", int(d.Hours()), int(d.Minutes())%60)
}

// RunWithSpinner runs a function with a spinner indicator
func RunWithSpinner(message string, fn func() error) error {
	spinner := NewSpinner(message)
	spinner.Start()
	
	err := fn()
	
	spinner.Stop()
	
	if err != nil {
		return err
	}
	
	fmt.Printf("\r✅ %s\n", message)
	return nil
}

// RunGitWithProgress runs a git command with progress output
func RunGitWithProgress(ctx context.Context, message string, args ...string) error {
	spinner := NewSpinner(message)
	spinner.Start()
	defer spinner.Stop()

	cmd := exec.CommandContext(ctx, "git", args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	if err != nil {
		spinner.Stop()
		return fmt.Errorf("%s failed: %w\nstderr: %s", message, err, stderr.String())
	}

	spinner.Stop()
	fmt.Printf("\r✅ %s\n", message)
	return nil
}

// CopyFileWithProgress copies a file and updates a progress bar
func CopyFileWithProgress(src, dst string, pb *ProgressBar) error {
	sourceFile, err := os.Open(src)
	if err != nil {
		return fmt.Errorf("failed to open source file: %w", err)
	}
	defer sourceFile.Close()

	destFile, err := os.Create(dst)
	if err != nil {
		return fmt.Errorf("failed to create destination file: %w", err)
	}
	defer destFile.Close()

	fileInfo, err := sourceFile.Stat()
	if err != nil {
		return fmt.Errorf("failed to get file info: %w", err)
	}

	// Update progress bar with file size
	if pb != nil {
		pb.Update(fileInfo.Size())
	}

	_, err = io.Copy(destFile, sourceFile)
	return err
} 