// Package ui provides color output utilities for the git-helper CLI tool.
//
// Features:
//   - Automatic color support detection (checks terminal capabilities, NO_COLOR, FORCE_COLOR)
//   - Multiple color themes (light, dark, auto, none)
//   - Consistent color scheme for different output types (success, error, warning, info)
//   - Git-specific colors (branch, commit, tag, remote, file, diff)
//   - Theme configuration via environment variable (GITHELPER_COLOR_THEME)
//
// Usage:
//
//	import "github.com/EndlessUphill/git-helper/pkg/ui"
//
//	// Simple usage with package-level functions
//	fmt.Println(ui.Success("Operation completed"))
//	fmt.Println(ui.Error("Operation failed"))
//	fmt.Println(ui.Branch("feature/new-feature"))
//
//	// Or use Print* convenience functions
//	ui.PrintSuccessln("Operation completed")
//	ui.PrintErrorln("Operation failed")
//
//	// Configure theme programmatically
//	ui.SetTheme(ui.ThemeDark)
//
//	// Or via environment variable
//	// GITHELPER_COLOR_THEME=light
//	// GITHELPER_COLOR_THEME=dark
//	// GITHELPER_COLOR_THEME=auto (default)
//	// GITHELPER_COLOR_THEME=none
//
// Color Detection:
//
// The package automatically detects color support by:
//   - Checking NO_COLOR environment variable (disables colors if set)
//   - Checking FORCE_COLOR environment variable (0 = disable, 1+ = enable)
//   - Checking if stdout is a terminal (not piped/redirected)
//   - Checking TERM environment variable for color-capable terminals
//
// The package respects the NO_COLOR standard (https://no-color.org/).
package ui

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

// ColorTheme represents available color themes
type ColorTheme string

const (
	ThemeAuto   ColorTheme = "auto"
	ThemeLight  ColorTheme = "light"
	ThemeDark   ColorTheme = "dark"
	ThemeNone   ColorTheme = "none"
)

// ANSI color codes
const (
	reset     = "\033[0m"
	bold      = "\033[1m"
	dim       = "\033[2m"
	italic    = "\033[3m"
	underline = "\033[4m"

	// Standard colors
	black   = "\033[30m"
	red     = "\033[31m"
	green   = "\033[32m"
	yellow  = "\033[33m"
	blue    = "\033[34m"
	magenta = "\033[35m"
	cyan    = "\033[36m"
	white   = "\033[37m"

	// Bright colors
	brightBlack   = "\033[90m"
	brightRed     = "\033[91m"
	brightGreen   = "\033[92m"
	brightYellow  = "\033[93m"
	brightBlue    = "\033[94m"
	brightMagenta = "\033[95m"
	brightCyan    = "\033[96m"
	brightWhite   = "\033[97m"

	// Background colors
	bgBlack   = "\033[40m"
	bgRed     = "\033[41m"
	bgGreen   = "\033[42m"
	bgYellow  = "\033[43m"
	bgBlue    = "\033[44m"
	bgMagenta = "\033[45m"
	bgCyan    = "\033[46m"
	bgWhite   = "\033[47m"
)

// ColorScheme defines the color scheme for different themes
type ColorScheme struct {
	Success   string
	Error     string
	Warning   string
	Info      string
	Dim       string
	Bold      string
	Highlight string
	Branch    string
	Commit    string
	Tag       string
	Remote    string
	File      string
	DiffAdd   string
	DiffDel   string
	DiffMod   string
}

// ColorManager manages color output and theme
type ColorManager struct {
	enabled    bool
	theme      ColorTheme
	lightTheme ColorScheme
	darkTheme  ColorScheme
	current    ColorScheme
}

var globalColorManager *ColorManager

func init() {
	globalColorManager = NewColorManager()
}

// NewColorManager creates a new color manager with automatic detection
func NewColorManager() *ColorManager {
	cm := &ColorManager{
		theme: detectTheme(),
	}

	// Initialize color schemes
	cm.lightTheme = ColorScheme{
		Success:   green,
		Error:     red,
		Warning:   yellow,
		Info:      blue,
		Dim:       dim,
		Bold:      bold,
		Highlight: brightBlue,
		Branch:    brightMagenta,
		Commit:    brightCyan,
		Tag:       brightYellow,
		Remote:    brightGreen,
		File:      brightWhite,
		DiffAdd:   green,
		DiffDel:   red,
		DiffMod:   yellow,
	}

	cm.darkTheme = ColorScheme{
		Success:   brightGreen,
		Error:     brightRed,
		Warning:   brightYellow,
		Info:      brightBlue,
		Dim:       dim,
		Bold:      bold,
		Highlight: brightCyan,
		Branch:    brightMagenta,
		Commit:    brightCyan,
		Tag:       brightYellow,
		Remote:    brightGreen,
		File:      brightWhite,
		DiffAdd:   brightGreen,
		DiffDel:   brightRed,
		DiffMod:   brightYellow,
	}

	// Set current scheme based on theme
	cm.updateScheme()

	return cm
}

// detectTheme detects the appropriate color theme
func detectTheme() ColorTheme {
	// Check NO_COLOR environment variable
	if noColor := os.Getenv("NO_COLOR"); noColor != "" && noColor != "0" {
		return ThemeNone
	}

	// Check FORCE_COLOR (if set to 0, disable colors)
	if forceColor := os.Getenv("FORCE_COLOR"); forceColor == "0" {
		return ThemeNone
	}

	// Check GITHELPER_COLOR_THEME environment variable
	if theme := os.Getenv("GITHELPER_COLOR_THEME"); theme != "" {
		switch strings.ToLower(theme) {
		case "light", "dark", "auto", "none":
			return ColorTheme(strings.ToLower(theme))
		}
	}

	// Auto-detect based on terminal
	return ThemeAuto
}

// updateScheme updates the current color scheme based on theme
func (cm *ColorManager) updateScheme() {
	switch cm.theme {
	case ThemeLight:
		cm.enabled = detectColorSupport()
		if cm.enabled {
			cm.current = cm.lightTheme
		} else {
			cm.current = ColorScheme{}
		}
	case ThemeDark:
		cm.enabled = detectColorSupport()
		if cm.enabled {
			cm.current = cm.darkTheme
		} else {
			cm.current = ColorScheme{}
		}
	case ThemeNone:
		cm.enabled = false
		cm.current = ColorScheme{} // Empty scheme
	case ThemeAuto:
		// Detect if terminal supports colors
		cm.enabled = detectColorSupport()
		if cm.enabled {
			// Default to dark theme for auto (most terminals use dark backgrounds)
			cm.current = cm.darkTheme
		} else {
			cm.current = ColorScheme{}
		}
	default:
		cm.enabled = detectColorSupport()
		if cm.enabled {
			cm.current = cm.darkTheme
		} else {
			cm.current = ColorScheme{}
		}
	}
}

// detectColorSupport detects if the terminal supports colors
func detectColorSupport() bool {
	// Check FORCE_COLOR (if set to 1 or higher, force colors)
	if forceColor := os.Getenv("FORCE_COLOR"); forceColor != "" {
		if val, err := strconv.Atoi(forceColor); err == nil && val > 0 {
			return true
		}
	}

	// Check if stdout is a terminal
	if fileInfo, err := os.Stdout.Stat(); err == nil {
		mode := fileInfo.Mode()
		if mode&os.ModeCharDevice == 0 {
			// Not a terminal (piped or redirected)
			return false
		}
	} else {
		return false
	}

	// Check TERM environment variable
	term := os.Getenv("TERM")
	if term == "" {
		return false
	}

	// Common terminal types that support colors
	colorTerms := []string{
		"xterm", "xterm-256color", "xterm-color",
		"screen", "screen-256color",
		"tmux", "tmux-256color",
		"rxvt", "rxvt-256color",
		"linux", "cygwin",
		"vt100", "vt220",
		"ansi", "color",
	}

	termLower := strings.ToLower(term)
	for _, colorTerm := range colorTerms {
		if strings.Contains(termLower, colorTerm) {
			return true
		}
	}

	// Check if TERM contains "color" or "256"
	if strings.Contains(termLower, "color") || strings.Contains(termLower, "256") {
		return true
	}

	return false
}

// SetTheme sets the color theme
func (cm *ColorManager) SetTheme(theme ColorTheme) {
	cm.theme = theme
	cm.updateScheme()
}

// Theme returns the current theme
func (cm *ColorManager) Theme() ColorTheme {
	return cm.theme
}

// Enabled returns whether colors are enabled
func (cm *ColorManager) Enabled() bool {
	return cm.enabled && cm.theme != ThemeNone
}

// Colorize applies color to text if colors are enabled
func (cm *ColorManager) Colorize(color, text string) string {
	if !cm.Enabled() {
		return text
	}
	return color + text + reset
}

// Success returns success-colored text
func (cm *ColorManager) Success(text string) string {
	return cm.Colorize(cm.current.Success, text)
}

// Error returns error-colored text
func (cm *ColorManager) Error(text string) string {
	return cm.Colorize(cm.current.Error, text)
}

// Warning returns warning-colored text
func (cm *ColorManager) Warning(text string) string {
	return cm.Colorize(cm.current.Warning, text)
}

// Info returns info-colored text
func (cm *ColorManager) Info(text string) string {
	return cm.Colorize(cm.current.Info, text)
}

// Dim returns dimmed text
func (cm *ColorManager) Dim(text string) string {
	return cm.Colorize(cm.current.Dim, text)
}

// Bold returns bold text
func (cm *ColorManager) Bold(text string) string {
	return cm.Colorize(cm.current.Bold, text)
}

// Highlight returns highlighted text
func (cm *ColorManager) Highlight(text string) string {
	return cm.Colorize(cm.current.Highlight, text)
}

// Branch returns branch-colored text
func (cm *ColorManager) Branch(text string) string {
	return cm.Colorize(cm.current.Branch, text)
}

// Commit returns commit-colored text
func (cm *ColorManager) Commit(text string) string {
	return cm.Colorize(cm.current.Commit, text)
}

// Tag returns tag-colored text
func (cm *ColorManager) Tag(text string) string {
	return cm.Colorize(cm.current.Tag, text)
}

// Remote returns remote-colored text
func (cm *ColorManager) Remote(text string) string {
	return cm.Colorize(cm.current.Remote, text)
}

// File returns file-colored text
func (cm *ColorManager) File(text string) string {
	return cm.Colorize(cm.current.File, text)
}

// DiffAdd returns diff addition-colored text
func (cm *ColorManager) DiffAdd(text string) string {
	return cm.Colorize(cm.current.DiffAdd, text)
}

// DiffDel returns diff deletion-colored text
func (cm *ColorManager) DiffDel(text string) string {
	return cm.Colorize(cm.current.DiffDel, text)
}

// DiffMod returns diff modification-colored text
func (cm *ColorManager) DiffMod(text string) string {
	return cm.Colorize(cm.current.DiffMod, text)
}

// Package-level convenience functions using global color manager

// SetTheme sets the global color theme
func SetTheme(theme ColorTheme) {
	globalColorManager.SetTheme(theme)
}

// Theme returns the global color theme
func Theme() ColorTheme {
	return globalColorManager.Theme()
}

// Enabled returns whether colors are enabled globally
func Enabled() bool {
	return globalColorManager.Enabled()
}

// Success returns success-colored text
func Success(text string) string {
	return globalColorManager.Success(text)
}

// Error returns error-colored text
func Error(text string) string {
	return globalColorManager.Error(text)
}

// Warning returns warning-colored text
func Warning(text string) string {
	return globalColorManager.Warning(text)
}

// Info returns info-colored text
func Info(text string) string {
	return globalColorManager.Info(text)
}

// Dim returns dimmed text
func Dim(text string) string {
	return globalColorManager.Dim(text)
}

// Bold returns bold text
func Bold(text string) string {
	return globalColorManager.Bold(text)
}

// Highlight returns highlighted text
func Highlight(text string) string {
	return globalColorManager.Highlight(text)
}

// Branch returns branch-colored text
func Branch(text string) string {
	return globalColorManager.Branch(text)
}

// Commit returns commit-colored text
func Commit(text string) string {
	return globalColorManager.Commit(text)
}

// Tag returns tag-colored text
func Tag(text string) string {
	return globalColorManager.Tag(text)
}

// Remote returns remote-colored text
func Remote(text string) string {
	return globalColorManager.Remote(text)
}

// File returns file-colored text
func File(text string) string {
	return globalColorManager.File(text)
}

// DiffAdd returns diff addition-colored text
func DiffAdd(text string) string {
	return globalColorManager.DiffAdd(text)
}

// DiffDel returns diff deletion-colored text
func DiffDel(text string) string {
	return globalColorManager.DiffDel(text)
}

// DiffMod returns diff modification-colored text
func DiffMod(text string) string {
	return globalColorManager.DiffMod(text)
}

// PrintSuccess prints success-colored text
func PrintSuccess(format string, args ...interface{}) {
	fmt.Print(Success(fmt.Sprintf(format, args...)))
}

// PrintError prints error-colored text
func PrintError(format string, args ...interface{}) {
	fmt.Print(Error(fmt.Sprintf(format, args...)))
}

// PrintWarning prints warning-colored text
func PrintWarning(format string, args ...interface{}) {
	fmt.Print(Warning(fmt.Sprintf(format, args...)))
}

// PrintInfo prints info-colored text
func PrintInfo(format string, args ...interface{}) {
	fmt.Print(Info(fmt.Sprintf(format, args...)))
}

// PrintSuccessln prints success-colored text with newline
func PrintSuccessln(format string, args ...interface{}) {
	fmt.Println(Success(fmt.Sprintf(format, args...)))
}

// PrintErrorln prints error-colored text with newline
func PrintErrorln(format string, args ...interface{}) {
	fmt.Println(Error(fmt.Sprintf(format, args...)))
}

// PrintWarningln prints warning-colored text with newline
func PrintWarningln(format string, args ...interface{}) {
	fmt.Println(Warning(fmt.Sprintf(format, args...)))
}

// PrintInfoln prints info-colored text with newline
func PrintInfoln(format string, args ...interface{}) {
	fmt.Println(Info(fmt.Sprintf(format, args...)))
}

