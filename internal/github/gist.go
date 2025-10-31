package github

import (
	"context"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/google/go-github/v53/github"
)

// GistFile represents a file in a gist
type GistFile struct {
	Content string
}

// GistConfig holds configuration for creating a gist
type GistConfig struct {
	Description string
	Public      bool
	Files       map[string]*GistFile
}

// CreateGist creates a new gist
func (c *Client) CreateGist(ctx context.Context, config GistConfig) (*github.Gist, error) {
	files := make(map[github.GistFilename]github.GistFile)
	for filename, file := range config.Files {
		files[github.GistFilename(filename)] = github.GistFile{
			Content: github.String(file.Content),
		}
	}

	gist := &github.Gist{
		Description: github.String(config.Description),
		Public:      github.Bool(config.Public),
		Files:       files,
	}

	result, _, err := c.client.Gists.Create(ctx, gist)
	if err != nil {
		return nil, fmt.Errorf("failed to create gist: %w", err)
	}

	return result, nil
}

// ListGists lists gists for the authenticated user
func (c *Client) ListGists(ctx context.Context) ([]*github.Gist, error) {
	opts := &github.GistListOptions{
		ListOptions: github.ListOptions{
			PerPage: 30,
		},
	}

	var allGists []*github.Gist
	for {
		gists, resp, err := c.client.Gists.List(ctx, "", opts)
		if err != nil {
			return nil, fmt.Errorf("failed to list gists: %w", err)
		}
		allGists = append(allGists, gists...)
		if resp.NextPage == 0 {
			break
		}
		opts.Page = resp.NextPage
	}

	return allGists, nil
}

// GetGist gets a single gist by ID
func (c *Client) GetGist(ctx context.Context, gistID string) (*github.Gist, error) {
	gist, _, err := c.client.Gists.Get(ctx, gistID)
	if err != nil {
		return nil, fmt.Errorf("failed to get gist: %w", err)
	}
	return gist, nil
}

// DeleteGist deletes a gist by ID
func (c *Client) DeleteGist(ctx context.Context, gistID string) error {
	_, err := c.client.Gists.Delete(ctx, gistID)
	if err != nil {
		return fmt.Errorf("failed to delete gist: %w", err)
	}
	return nil
}

// EditGist updates an existing gist
func (c *Client) EditGist(ctx context.Context, gistID string, config GistConfig) (*github.Gist, error) {
	files := make(map[github.GistFilename]github.GistFile)
	for filename, file := range config.Files {
		files[github.GistFilename(filename)] = github.GistFile{
			Content: github.String(file.Content),
		}
	}

	gist := &github.Gist{
		Description: github.String(config.Description),
		Files:       files,
	}

	result, _, err := c.client.Gists.Edit(ctx, gistID, gist)
	if err != nil {
		return nil, fmt.Errorf("failed to edit gist: %w", err)
	}

	return result, nil
}

// ReadFileContent reads content from a file or stdin
func ReadFileContent(filePath string) (string, error) {
	var content []byte
	var err error

	if filePath == "-" {
		// Read from stdin
		content, err = io.ReadAll(os.Stdin)
		if err != nil {
			return "", fmt.Errorf("failed to read from stdin: %w", err)
		}
	} else {
		// Read from file
		content, err = os.ReadFile(filePath)
		if err != nil {
			return "", fmt.Errorf("failed to read file %s: %w", filePath, err)
		}
	}

	return string(content), nil
}

// ParseGistID extracts gist ID from various formats
// Handles: full URL, just ID, owner/gistID format
func ParseGistID(input string) (string, error) {
	// If it's a full URL, extract the ID
	if strings.Contains(input, "gist.github.com") {
		parts := strings.Split(input, "/")
		for i, part := range parts {
			if part == "gist.github.com" && i+1 < len(parts) {
				// Get the ID part (might be owner/id or just id)
				idPart := parts[i+1]
				// If there's a second part, it's the actual ID
				if i+2 < len(parts) {
					idPart = parts[i+2]
				}
				// Remove any trailing path or query params
				idPart = strings.Split(idPart, "?")[0]
				idPart = strings.Split(idPart, "#")[0]
				return idPart, nil
			}
		}
		return "", fmt.Errorf("could not parse gist ID from URL: %s", input)
	}

	// If it's owner/id format, extract just the ID
	if strings.Contains(input, "/") {
		parts := strings.Split(input, "/")
		if len(parts) >= 2 {
			return parts[len(parts)-1], nil
		}
	}

	// Otherwise, assume it's just the ID
	return strings.TrimSpace(input), nil
}

