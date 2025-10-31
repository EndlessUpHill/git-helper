package template

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// Template represents a commit message template
type Template struct {
	Name        string
	Content     string
	IsBuiltin   bool
	IsProject   bool
	ProjectPath string
}

// Manager handles template operations
type Manager struct {
	userTemplatesDir   string
	projectTemplatesDir string
}

// NewManager creates a new template manager
func NewManager() (*Manager, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("failed to get home directory: %w", err)
	}

	userTemplatesDir := filepath.Join(homeDir, ".githelper", "templates")
	projectTemplatesDir := ".githelper/templates"

	return &Manager{
		userTemplatesDir:    userTemplatesDir,
		projectTemplatesDir: projectTemplatesDir,
	}, nil
}

// GetTemplatesDir returns the user templates directory
func (m *Manager) GetTemplatesDir() string {
	return m.userTemplatesDir
}

// GetProjectTemplatesDir returns the project templates directory path
func (m *Manager) GetProjectTemplatesDir() string {
	return m.projectTemplatesDir
}

// EnsureTemplatesDir creates the templates directory if it doesn't exist
func (m *Manager) EnsureTemplatesDir() error {
	if err := os.MkdirAll(m.userTemplatesDir, 0755); err != nil {
		return fmt.Errorf("failed to create templates directory: %w", err)
	}
	return nil
}

// ListTemplates returns all available templates (builtin, user, and project)
func (m *Manager) ListTemplates() ([]Template, error) {
	var templates []Template

	// Add builtin templates
	builtinTemplates := getBuiltinTemplates()
	templates = append(templates, builtinTemplates...)

	// Add user templates
	userTemplates, err := m.loadUserTemplates()
	if err != nil {
		// Non-fatal: directory might not exist yet
	}
	templates = append(templates, userTemplates...)

	// Add project templates
	projectTemplates, err := m.loadProjectTemplates()
	if err != nil {
		// Non-fatal: project might not have templates
	}
	templates = append(templates, projectTemplates...)

	return templates, nil
}

// GetTemplate retrieves a template by name
func (m *Manager) GetTemplate(name string) (*Template, error) {
	// Check builtin templates first
	if builtin := getBuiltinTemplate(name); builtin != nil {
		return builtin, nil
	}

	// Check user templates
	if userTemplate, err := m.loadUserTemplate(name); err == nil {
		return userTemplate, nil
	}

	// Check project templates
	if projectTemplate, err := m.loadProjectTemplate(name); err == nil {
		return projectTemplate, nil
	}

	return nil, fmt.Errorf("template '%s' not found", name)
}

// SaveTemplate saves a template to the user templates directory
func (m *Manager) SaveTemplate(name string, content string) error {
	if err := m.EnsureTemplatesDir(); err != nil {
		return err
	}

	// Validate template name
	if err := validateTemplateName(name); err != nil {
		return err
	}

	// Check if it's a builtin template
	if getBuiltinTemplate(name) != nil {
		return fmt.Errorf("cannot overwrite builtin template '%s'", name)
	}

	filePath := filepath.Join(m.userTemplatesDir, name)
	if err := os.WriteFile(filePath, []byte(content), 0644); err != nil {
		return fmt.Errorf("failed to save template: %w", err)
	}

	return nil
}

// DeleteTemplate deletes a user template
func (m *Manager) DeleteTemplate(name string) error {
	// Check if it's a builtin template
	if getBuiltinTemplate(name) != nil {
		return fmt.Errorf("cannot delete builtin template '%s'", name)
	}

	filePath := filepath.Join(m.userTemplatesDir, name)
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		return fmt.Errorf("template '%s' not found", name)
	}

	if err := os.Remove(filePath); err != nil {
		return fmt.Errorf("failed to delete template: %w", err)
	}

	return nil
}

// SaveProjectTemplate saves a template to the project templates directory
func (m *Manager) SaveProjectTemplate(name string, content string) error {
	// Check if we're in a git repo
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	cmd := m.execCommand(ctx, "git", "rev-parse", "--git-dir")
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("not a git repository")
	}

	// Validate template name
	if err := validateTemplateName(name); err != nil {
		return err
	}

	// Check if it's a builtin template
	if getBuiltinTemplate(name) != nil {
		return fmt.Errorf("cannot overwrite builtin template '%s'", name)
	}

	// Get project root
	cmd = m.execCommand(ctx, "git", "rev-parse", "--show-toplevel")
	output, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("failed to get project root: %w", err)
	}

	projectRoot := strings.TrimSpace(string(output))
	templatesDir := filepath.Join(projectRoot, m.projectTemplatesDir)

	if err := os.MkdirAll(templatesDir, 0755); err != nil {
		return fmt.Errorf("failed to create project templates directory: %w", err)
	}

	filePath := filepath.Join(templatesDir, name)
	if err := os.WriteFile(filePath, []byte(content), 0644); err != nil {
		return fmt.Errorf("failed to save template: %w", err)
	}

	return nil
}

// DeleteProjectTemplate deletes a project template
func (m *Manager) DeleteProjectTemplate(name string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	cmd := m.execCommand(ctx, "git", "rev-parse", "--show-toplevel")
	output, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("not a git repository: %w", err)
	}

	projectRoot := strings.TrimSpace(string(output))
	filePath := filepath.Join(projectRoot, m.projectTemplatesDir, name)

	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		return fmt.Errorf("template '%s' not found in project", name)
	}

	if err := os.Remove(filePath); err != nil {
		return fmt.Errorf("failed to delete template: %w", err)
	}

	return nil
}

// Helper functions

func (m *Manager) loadUserTemplates() ([]Template, error) {
	var templates []Template

	if _, err := os.Stat(m.userTemplatesDir); os.IsNotExist(err) {
		return templates, nil
	}

	entries, err := os.ReadDir(m.userTemplatesDir)
	if err != nil {
		return nil, err
	}

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		filePath := filepath.Join(m.userTemplatesDir, entry.Name())
		content, err := os.ReadFile(filePath)
		if err != nil {
			continue
		}

		templates = append(templates, Template{
			Name:      entry.Name(),
			Content:   string(content),
			IsBuiltin: false,
			IsProject: false,
		})
	}

	return templates, nil
}

func (m *Manager) loadProjectTemplates() ([]Template, error) {
	var templates []Template

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	cmd := m.execCommand(ctx, "git", "rev-parse", "--show-toplevel")
	output, err := cmd.Output()
	if err != nil {
		return templates, nil // Not a git repo or no project templates
	}

	projectRoot := strings.TrimSpace(string(output))
	templatesDir := filepath.Join(projectRoot, m.projectTemplatesDir)

	if _, err := os.Stat(templatesDir); os.IsNotExist(err) {
		return templates, nil
	}

	entries, err := os.ReadDir(templatesDir)
	if err != nil {
		return templates, nil
	}

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		filePath := filepath.Join(templatesDir, entry.Name())
		content, err := os.ReadFile(filePath)
		if err != nil {
			continue
		}

		templates = append(templates, Template{
			Name:        entry.Name(),
			Content:     string(content),
			IsBuiltin:   false,
			IsProject:   true,
			ProjectPath: projectRoot,
		})
	}

	return templates, nil
}

func (m *Manager) loadUserTemplate(name string) (*Template, error) {
	filePath := filepath.Join(m.userTemplatesDir, name)
	content, err := os.ReadFile(filePath)
	if err != nil {
		return nil, err
	}

	return &Template{
		Name:      name,
		Content:   string(content),
		IsBuiltin: false,
		IsProject: false,
	}, nil
}

func (m *Manager) loadProjectTemplate(name string) (*Template, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	cmd := m.execCommand(ctx, "git", "rev-parse", "--show-toplevel")
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("not a git repository")
	}

	projectRoot := strings.TrimSpace(string(output))
	filePath := filepath.Join(projectRoot, m.projectTemplatesDir, name)

	content, err := os.ReadFile(filePath)
	if err != nil {
		return nil, err
	}

	return &Template{
		Name:        name,
		Content:     string(content),
		IsBuiltin:   false,
		IsProject:   true,
		ProjectPath: projectRoot,
	}, nil
}

func (m *Manager) execCommand(ctx context.Context, name string, args ...string) *exec.Cmd {
	return exec.CommandContext(ctx, name, args...)
}

// validateTemplateName validates that a template name is safe
func validateTemplateName(name string) error {
	if name == "" {
		return fmt.Errorf("template name cannot be empty")
	}

	if strings.Contains(name, "/") || strings.Contains(name, "\\") {
		return fmt.Errorf("template name cannot contain path separators")
	}

	if strings.HasPrefix(name, ".") {
		return fmt.Errorf("template name cannot start with a dot")
	}

	return nil
}

// getBuiltinTemplates returns all builtin conventional commit templates
func getBuiltinTemplates() []Template {
	return []Template{
		{
			Name:      "feat",
			Content:   getFeatTemplate(),
			IsBuiltin: true,
		},
		{
			Name:      "fix",
			Content:   getFixTemplate(),
			IsBuiltin: true,
		},
		{
			Name:      "docs",
			Content:   getDocsTemplate(),
			IsBuiltin: true,
		},
		{
			Name:      "style",
			Content:   getStyleTemplate(),
			IsBuiltin: true,
		},
		{
			Name:      "refactor",
			Content:   getRefactorTemplate(),
			IsBuiltin: true,
		},
		{
			Name:      "test",
			Content:   getTestTemplate(),
			IsBuiltin: true,
		},
		{
			Name:      "chore",
			Content:   getChoreTemplate(),
			IsBuiltin: true,
		},
	}
}

// getBuiltinTemplate returns a specific builtin template
func getBuiltinTemplate(name string) *Template {
	templates := getBuiltinTemplates()
	for _, t := range templates {
		if t.Name == name {
			return &t
		}
	}
	return nil
}

// Builtin template content functions

func getFeatTemplate() string {
	return `feat: <description>

# Add a detailed description of your feature
# Lines starting with '#' will be ignored.

## What
- 

## Why
- 

## How
- 
`
}

func getFixTemplate() string {
	return `fix: <description>

# Add a detailed description of your bug fix
# Lines starting with '#' will be ignored.

## Problem
- 

## Solution
- 

## Testing
- 
`
}

func getDocsTemplate() string {
	return `docs: <description>

# Add a detailed description of your documentation changes
# Lines starting with '#' will be ignored.

## Changes
- 
`
}

func getStyleTemplate() string {
	return `style: <description>

# Add a detailed description of your formatting changes
# Lines starting with '#' will be ignored.

## Changes
- 
`
}

func getRefactorTemplate() string {
	return `refactor: <description>

# Add a detailed description of your refactoring
# Lines starting with '#' will be ignored.

## What
- 

## Why
- 
`
}

func getTestTemplate() string {
	return `test: <description>

# Add a detailed description of your test changes
# Lines starting with '#' will be ignored.

## What
- 

## Coverage
- 
`
}

func getChoreTemplate() string {
	return `chore: <description>

# Add a detailed description of your maintenance changes
# Lines starting with '#' will be ignored.

## Changes
- 
`
}

