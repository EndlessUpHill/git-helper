package cmd

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/EndlessUphill/git-helper/internal/template"
	"github.com/spf13/cobra"
)

var (
	templateName      string
	templateContent   string
	templateProject   bool
	templateEditor    bool
)

var templateCmd = &cobra.Command{
	Use:   "template",
	Short: "Manage commit message templates",
	Long: `Create, edit, and use commit message templates.

This command helps you manage commit message templates for consistent
commit messages. Templates can be:
- Builtin: Conventional commit templates (feat, fix, docs, etc.)
- User: Custom templates stored in ~/.githelper/templates/
- Project: Templates stored in .githelper/templates/ in your repository

Example:
  githelper template list
  githelper template use feat
  githelper template create my-template
  githelper template edit my-template`,
}

var templateListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all available templates",
	Long: `List all available templates (builtin, user, and project-specific).

Templates are shown with their type:
  [builtin] - Conventional commit templates
  [user]    - Custom templates in ~/.githelper/templates/
  [project] - Project-specific templates in .githelper/templates/

Example:
  githelper template list`,
	RunE: runTemplateList,
}

var templateShowCmd = &cobra.Command{
	Use:   "show [name]",
	Short: "Show template content",
	Long: `Display the content of a specific template.

Example:
  githelper template show feat
  githelper template show my-template`,
	Args: cobra.ExactArgs(1),
	RunE: runTemplateShow,
}

var templateCreateCmd = &cobra.Command{
	Use:   "create [name]",
	Short: "Create a new template",
	Long: `Create a new commit message template.

This command will:
1. Open an editor for you to write the template content
2. Save the template to user templates (or project templates with --project)

Example:
  githelper template create my-template
  githelper template create my-template --project
  githelper template create my-template --content "feat: my feature"`,
	Args: cobra.RangeArgs(0, 1),
	RunE: runTemplateCreate,
}

var templateEditCmd = &cobra.Command{
	Use:   "edit [name]",
	Short: "Edit an existing template",
	Long: `Edit an existing template.

Opens an editor with the current template content.

Example:
  githelper template edit my-template
  githelper template edit my-template --project`,
	Args: cobra.ExactArgs(1),
	RunE: runTemplateEdit,
}

var templateDeleteCmd = &cobra.Command{
	Use:   "delete [name]",
	Short: "Delete a template",
	Long: `Delete a template.

Cannot delete builtin templates. Use --project to delete project templates.

Example:
  githelper template delete my-template
  githelper template delete my-template --project`,
	Args: cobra.ExactArgs(1),
	RunE: runTemplateDelete,
}

var templateUseCmd = &cobra.Command{
	Use:   "use [name]",
	Short: "Use a template to create a commit",
	Long: `Use a template to create a commit message.

This command will:
1. Load the template
2. Open an editor for you to edit the template
3. Create a commit with the edited message

Example:
  githelper template use feat
  githelper template use my-template`,
	Args: cobra.ExactArgs(1),
	RunE: runTemplateUse,
}

func init() {
	rootCmd.AddCommand(templateCmd)
	templateCmd.AddCommand(templateListCmd)
	templateCmd.AddCommand(templateShowCmd)
	templateCmd.AddCommand(templateCreateCmd)
	templateCmd.AddCommand(templateEditCmd)
	templateCmd.AddCommand(templateDeleteCmd)
	templateCmd.AddCommand(templateUseCmd)

	// Flags
	templateCreateCmd.Flags().StringVarP(&templateContent, "content", "c", "", "template content (otherwise opens editor)")
	templateCreateCmd.Flags().BoolVar(&templateProject, "project", false, "save as project template")
	templateEditCmd.Flags().BoolVar(&templateProject, "project", false, "edit project template")
	templateDeleteCmd.Flags().BoolVar(&templateProject, "project", false, "delete project template")
}

func runTemplateList(cmd *cobra.Command, args []string) error {
	manager, err := template.NewManager()
	if err != nil {
		return fmt.Errorf("failed to initialize template manager: %w", err)
	}

	templates, err := manager.ListTemplates()
	if err != nil {
		return fmt.Errorf("failed to list templates: %w", err)
	}

	if len(templates) == 0 {
		fmt.Println("No templates found.")
		fmt.Println("\nCreate your first template with:")
		fmt.Println("  githelper template create <name>")
		return nil
	}

	fmt.Printf("📋 Available Templates (%d):\n\n", len(templates))

	// Group templates by type
	var builtinTemplates, userTemplates, projectTemplates []template.Template
	for _, t := range templates {
		if t.IsBuiltin {
			builtinTemplates = append(builtinTemplates, t)
		} else if t.IsProject {
			projectTemplates = append(projectTemplates, t)
		} else {
			userTemplates = append(userTemplates, t)
		}
	}

	if len(builtinTemplates) > 0 {
		fmt.Println("🔵 Builtin Templates:")
		for _, t := range builtinTemplates {
			preview := getTemplatePreview(t.Content)
			fmt.Printf("  • %s\n", t.Name)
			if preview != "" {
				fmt.Printf("    %s\n", preview)
			}
		}
		fmt.Println()
	}

	if len(userTemplates) > 0 {
		fmt.Println("👤 User Templates:")
		for _, t := range userTemplates {
			preview := getTemplatePreview(t.Content)
			fmt.Printf("  • %s\n", t.Name)
			if preview != "" {
				fmt.Printf("    %s\n", preview)
			}
		}
		fmt.Println()
	}

	if len(projectTemplates) > 0 {
		fmt.Println("📁 Project Templates:")
		for _, t := range projectTemplates {
			preview := getTemplatePreview(t.Content)
			fmt.Printf("  • %s\n", t.Name)
			if preview != "" {
				fmt.Printf("    %s\n", preview)
			}
		}
		fmt.Println()
	}

	return nil
}

func runTemplateShow(cmd *cobra.Command, args []string) error {
	manager, err := template.NewManager()
	if err != nil {
		return fmt.Errorf("failed to initialize template manager: %w", err)
	}

	name := args[0]
	tmpl, err := manager.GetTemplate(name)
	if err != nil {
		return fmt.Errorf("template '%s' not found: %w", name, err)
	}

	fmt.Printf("📋 Template: %s\n", name)
	if tmpl.IsBuiltin {
		fmt.Println("Type: [builtin]")
	} else if tmpl.IsProject {
		fmt.Printf("Type: [project] (%s)\n", tmpl.ProjectPath)
	} else {
		fmt.Println("Type: [user]")
	}
	fmt.Println("\nContent:")
	fmt.Println("────────────────────────────────────────")
	fmt.Println(tmpl.Content)
	fmt.Println("────────────────────────────────────────")

	return nil
}

func runTemplateCreate(cmd *cobra.Command, args []string) error {
	if err := checkGitRepo(); err != nil {
		// Non-fatal: can create user templates outside git repo
		if templateProject {
			return fmt.Errorf("must be in a git repository to create project templates: %w", err)
		}
	}

	manager, err := template.NewManager()
	if err != nil {
		return fmt.Errorf("failed to initialize template manager: %w", err)
	}

	var name string
	if len(args) > 0 {
		name = args[0]
	} else {
		// Prompt for name
		fmt.Print("Template name: ")
		scanner := bufio.NewScanner(os.Stdin)
		if !scanner.Scan() {
			return fmt.Errorf("failed to read template name: %w", scanner.Err())
		}
		name = strings.TrimSpace(scanner.Text())
		if name == "" {
			return fmt.Errorf("template name cannot be empty")
		}
	}

	// Check if template already exists
	_, err = manager.GetTemplate(name)
	if err == nil {
		return fmt.Errorf("template '%s' already exists. Use 'edit' to modify it", name)
	}

	// Get content
	var content string
	if templateContent != "" {
		content = templateContent
	} else {
		// Open editor with default template
		defaultTemplate := fmt.Sprintf("# Commit message template: %s\n# Lines starting with '#' will be ignored.\n\n", name)
		edited, err := editMessageWithEditor(defaultTemplate)
		if err != nil {
			return fmt.Errorf("failed to edit template: %w", err)
		}
		if edited == "" {
			return fmt.Errorf("template content cannot be empty")
		}
		content = edited
	}

	// Save template
	if templateProject {
		if err := manager.SaveProjectTemplate(name, content); err != nil {
			return fmt.Errorf("failed to save project template: %w", err)
		}
		fmt.Printf("✅ Created project template '%s'\n", name)
	} else {
		if err := manager.SaveTemplate(name, content); err != nil {
			return fmt.Errorf("failed to save template: %w", err)
		}
		fmt.Printf("✅ Created template '%s'\n", name)
	}

	return nil
}

func runTemplateEdit(cmd *cobra.Command, args []string) error {
	if err := checkGitRepo(); err != nil {
		// Non-fatal: can edit user templates outside git repo
		if templateProject {
			return fmt.Errorf("must be in a git repository to edit project templates: %w", err)
		}
	}

	manager, err := template.NewManager()
	if err != nil {
		return fmt.Errorf("failed to initialize template manager: %w", err)
	}

	name := args[0]

	// Get existing template
	tmpl, err := manager.GetTemplate(name)
	if err != nil {
		return fmt.Errorf("template '%s' not found: %w", name, err)
	}

	if tmpl.IsBuiltin {
		return fmt.Errorf("cannot edit builtin template '%s'. Create a custom template instead", name)
	}

	// If it's a project template, make sure we're editing the right one
	if templateProject && !tmpl.IsProject {
		return fmt.Errorf("template '%s' is not a project template. Omit --project flag", name)
	}
	if !templateProject && tmpl.IsProject {
		return fmt.Errorf("template '%s' is a project template. Use --project flag", name)
	}

	// Open editor with current content
	edited, err := editMessageWithEditor(tmpl.Content)
	if err != nil {
		return fmt.Errorf("failed to edit template: %w", err)
	}
	if edited == "" {
		return fmt.Errorf("template content cannot be empty")
	}

	// Save template
	if templateProject {
		if err := manager.SaveProjectTemplate(name, edited); err != nil {
			return fmt.Errorf("failed to save project template: %w", err)
		}
		fmt.Printf("✅ Updated project template '%s'\n", name)
	} else {
		if err := manager.SaveTemplate(name, edited); err != nil {
			return fmt.Errorf("failed to save template: %w", err)
		}
		fmt.Printf("✅ Updated template '%s'\n", name)
	}

	return nil
}

func runTemplateDelete(cmd *cobra.Command, args []string) error {
	if err := checkGitRepo(); err != nil {
		// Non-fatal: can delete user templates outside git repo
		if templateProject {
			return fmt.Errorf("must be in a git repository to delete project templates: %w", err)
		}
	}

	manager, err := template.NewManager()
	if err != nil {
		return fmt.Errorf("failed to initialize template manager: %w", err)
	}

	name := args[0]

	// Check if template exists
	tmpl, err := manager.GetTemplate(name)
	if err != nil {
		return fmt.Errorf("template '%s' not found: %w", name, err)
	}

	if tmpl.IsBuiltin {
		return fmt.Errorf("cannot delete builtin template '%s'", name)
	}

	// Confirm deletion
	fmt.Printf("⚠️  Are you sure you want to delete template '%s'? [y/N]: ", name)
	scanner := bufio.NewScanner(os.Stdin)
	if !scanner.Scan() {
		return fmt.Errorf("failed to read confirmation: %w", scanner.Err())
	}
	response := strings.TrimSpace(scanner.Text())
	if response != "y" && response != "Y" {
		fmt.Println("❌ Deletion cancelled")
		return nil
	}

	// Delete template
	if templateProject {
		if err := manager.DeleteProjectTemplate(name); err != nil {
			return fmt.Errorf("failed to delete project template: %w", err)
		}
		fmt.Printf("✅ Deleted project template '%s'\n", name)
	} else {
		if err := manager.DeleteTemplate(name); err != nil {
			return fmt.Errorf("failed to delete template: %w", err)
		}
		fmt.Printf("✅ Deleted template '%s'\n", name)
	}

	return nil
}

func runTemplateUse(cmd *cobra.Command, args []string) error {
	if err := checkGitRepo(); err != nil {
		return err
	}

	manager, err := template.NewManager()
	if err != nil {
		return fmt.Errorf("failed to initialize template manager: %w", err)
	}

	name := args[0]

	// Get template
	tmpl, err := manager.GetTemplate(name)
	if err != nil {
		return fmt.Errorf("template '%s' not found: %w", name, err)
	}

	// Check for uncommitted changes
	hasChanges, err := hasUncommittedChanges()
	if err != nil {
		return err
	}
	if !hasChanges {
		return fmt.Errorf("no changes to commit")
	}

	// Expand template variables
	expandedTemplate := expandTemplateVariables(tmpl.Content)

	// Open editor with template
	message, err := editMessageWithEditor(expandedTemplate)
	if err != nil {
		return fmt.Errorf("failed to edit commit message: %w", err)
	}
	if message == "" {
		return fmt.Errorf("commit message cannot be empty")
	}

	// Create commit
	fmt.Println("📝 Creating commit...")
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	commitCmd := exec.CommandContext(ctx, "git", "commit", "-m", message)
	var stdout, stderr strings.Builder
	commitCmd.Stdout = &stdout
	commitCmd.Stderr = &stderr

	if err := commitCmd.Run(); err != nil {
		return fmt.Errorf("failed to create commit: %w\nstdout: %s\nstderr: %s", err, stdout.String(), stderr.String())
	}

	fmt.Println("✅ Commit created successfully!")
	return nil
}

// Helper functions

func getTemplatePreview(content string) string {
	lines := strings.Split(content, "\n")
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed != "" && !strings.HasPrefix(trimmed, "#") {
			// Limit preview length
			if len(trimmed) > 60 {
				return trimmed[:57] + "..."
			}
			return trimmed
		}
	}
	return ""
}

func expandTemplateVariables(content string) string {
	// Get current branch for potential variable expansion
	currentBranch, err := getCurrentBranch()
	if err != nil {
		currentBranch = "unknown"
	}

	// Replace template variables
	expanded := strings.ReplaceAll(content, "${BRANCH}", currentBranch)
	
	// Add more variable expansions as needed
	// ${DATE}, ${TIME}, ${USER}, etc.

	return expanded
}

