package ui_test

import (
	"fmt"
	"os"

	"github.com/EndlessUphill/git-helper/pkg/ui"
)

func Example() {
	// Example usage of the color package

	// Print colored messages
	fmt.Println(ui.Success("✅ Operation completed successfully"))
	fmt.Println(ui.Error("❌ Operation failed"))
	fmt.Println(ui.Warning("⚠️  Warning: Please review"))
	fmt.Println(ui.Info("ℹ️  Information message"))

	// Git-specific colors
	fmt.Println(ui.Branch("feature/new-feature"))
	fmt.Println(ui.Commit("abc1234"))
	fmt.Println(ui.Tag("v1.0.0"))
	fmt.Println(ui.Remote("origin"))

	// Diff colors
	fmt.Println(ui.DiffAdd("+ Added line"))
	fmt.Println(ui.DiffDel("- Removed line"))
	fmt.Println(ui.DiffMod("~ Modified line"))

	// Formatting
	fmt.Println(ui.Bold("Bold text"))
	fmt.Println(ui.Dim("Dimmed text"))
	fmt.Println(ui.Highlight("Highlighted text"))
}

func ExampleColorManager() {
	// Create a custom color manager
	cm := ui.NewColorManager()

	// Set theme programmatically
	cm.SetTheme(ui.ThemeDark)

	// Check if colors are enabled
	if cm.Enabled() {
		fmt.Println(cm.Success("Colors are enabled"))
	} else {
		fmt.Println("Colors are disabled")
	}
}

func ExampleSetTheme() {
	// Color theme can be set via environment variable:
	// GITHELPER_COLOR_THEME=light
	// GITHELPER_COLOR_THEME=dark
	// GITHELPER_COLOR_THEME=auto
	// GITHELPER_COLOR_THEME=none

	// Or programmatically:
	ui.SetTheme(ui.ThemeDark)

	// Disable colors (respects NO_COLOR env var)
	os.Setenv("NO_COLOR", "1")
	cm := ui.NewColorManager()
	fmt.Printf("Colors enabled: %v\n", cm.Enabled())
}

