package github

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/go-github/v53/github"
	"golang.org/x/oauth2"
)

var (
	ErrTokenNotFound   = errors.New("github token not found")
	ErrInvalidRepoName = errors.New("invalid repository name format")
	ErrRepoExists      = errors.New("repository already exists")
	ErrUnauthorized    = errors.New("unauthorized: check your GitHub token")
)

type RepoConfig struct {
	Private     bool
	Description string
	Topics      []string
	HasIssues   bool
	HasWiki     bool
}

type RepoUpdateConfig struct {
	Private       *bool
	Description   *string
	Homepage      *string
	HasIssues     *bool
	HasProjects   *bool
	HasWiki       *bool
	DefaultBranch *string
	Archived      *bool
}

type Client struct {
	client *github.Client
}

func NewClient(token string) *Client {
	ts := oauth2.StaticTokenSource(
		&oauth2.Token{AccessToken: token},
	)
	tc := oauth2.NewClient(context.Background(), ts)
	return &Client{
		client: github.NewClient(tc),
	}
}

func (c *Client) CreateRepository(ctx context.Context, name, owner string, isOrg bool, config RepoConfig) error {
	repo := &github.Repository{
		Name:        github.String(name),
		Private:     github.Bool(config.Private),
		Description: github.String(config.Description),
		HasIssues:   github.Bool(config.HasIssues),
		HasWiki:     github.Bool(config.HasWiki),
	}

	var err error
	if isOrg {
		_, _, err = c.client.Repositories.Create(ctx, owner, repo)
	} else {
		_, _, err = c.client.Repositories.Create(ctx, "", repo)
	}

	if err != nil {
		if _, ok := err.(*github.ErrorResponse); ok {
			switch err.(*github.ErrorResponse).Response.StatusCode {
			case 401:
				return ErrUnauthorized
			case 422:
				return ErrRepoExists
			}
		}
		return err
	}

	if len(config.Topics) > 0 {
		_, _, err = c.client.Repositories.ReplaceAllTopics(ctx, owner, name, config.Topics)
	}

	return err
}

// GetRepository retrieves repository information
func (c *Client) GetRepository(ctx context.Context, owner, repo string) (*github.Repository, error) {
	repository, _, err := c.client.Repositories.Get(ctx, owner, repo)
	if err != nil {
		return nil, fmt.Errorf("failed to get repository: %w", err)
	}
	return repository, nil
}

// UpdateRepository updates repository settings
func (c *Client) UpdateRepository(ctx context.Context, owner, repo string, config RepoUpdateConfig) (*github.Repository, error) {
	update := &github.Repository{}

	if config.Private != nil {
		update.Private = config.Private
	}
	if config.Description != nil {
		update.Description = config.Description
	}
	if config.Homepage != nil {
		update.Homepage = config.Homepage
	}
	if config.HasIssues != nil {
		update.HasIssues = config.HasIssues
	}
	if config.HasProjects != nil {
		update.HasProjects = config.HasProjects
	}
	if config.HasWiki != nil {
		update.HasWiki = config.HasWiki
	}
	if config.DefaultBranch != nil {
		update.DefaultBranch = config.DefaultBranch
	}
	if config.Archived != nil {
		update.Archived = config.Archived
	}

	repository, _, err := c.client.Repositories.Edit(ctx, owner, repo, update)
	if err != nil {
		return nil, fmt.Errorf("failed to update repository: %w", err)
	}
	return repository, nil
}

// ListCollaborators lists repository collaborators
func (c *Client) ListCollaborators(ctx context.Context, owner, repo string) ([]*github.User, error) {
	opts := &github.ListCollaboratorsOptions{
		ListOptions: github.ListOptions{
			PerPage: 100,
		},
	}

	var allCollaborators []*github.User
	for {
		collaborators, resp, err := c.client.Repositories.ListCollaborators(ctx, owner, repo, opts)
		if err != nil {
			return nil, fmt.Errorf("failed to list collaborators: %w", err)
		}
		allCollaborators = append(allCollaborators, collaborators...)
		if resp.NextPage == 0 {
			break
		}
		opts.Page = resp.NextPage
	}

	return allCollaborators, nil
}

// GetTopics retrieves repository topics
func (c *Client) GetTopics(ctx context.Context, owner, repo string) ([]string, error) {
	topics, _, err := c.client.Repositories.ListAllTopics(ctx, owner, repo)
	if err != nil {
		return nil, fmt.Errorf("failed to get topics: %w", err)
	}
	return topics, nil
}

// UpdateTopics updates repository topics
func (c *Client) UpdateTopics(ctx context.Context, owner, repo string, topics []string) ([]string, error) {
	updatedTopics, _, err := c.client.Repositories.ReplaceAllTopics(ctx, owner, repo, topics)
	if err != nil {
		return nil, fmt.Errorf("failed to update topics: %w", err)
	}
	return updatedTopics, nil
}

// ListWebhooks lists repository webhooks
func (c *Client) ListWebhooks(ctx context.Context, owner, repo string) ([]*github.Hook, error) {
	opts := &github.ListOptions{
		PerPage: 100,
	}

	var allHooks []*github.Hook
	for {
		hooks, resp, err := c.client.Repositories.ListHooks(ctx, owner, repo, opts)
		if err != nil {
			return nil, fmt.Errorf("failed to list webhooks: %w", err)
		}
		allHooks = append(allHooks, hooks...)
		if resp.NextPage == 0 {
			break
		}
		opts.Page = resp.NextPage
	}

	return allHooks, nil
}

// ListBranches lists repository branches
func (c *Client) ListBranches(ctx context.Context, owner, repo string, protectedOnly bool) ([]*github.Branch, error) {
	opts := &github.BranchListOptions{
		ListOptions: github.ListOptions{
			PerPage: 100,
		},
	}

	var allBranches []*github.Branch
	for {
		branches, resp, err := c.client.Repositories.ListBranches(ctx, owner, repo, opts)
		if err != nil {
			return nil, fmt.Errorf("failed to list branches: %w", err)
		}
		allBranches = append(allBranches, branches...)
		if resp.NextPage == 0 {
			break
		}
		opts.Page = resp.NextPage
	}

	// Filter by protected status if requested
	if protectedOnly {
		var filtered []*github.Branch
		for _, branch := range allBranches {
			if branch.GetProtected() {
				filtered = append(filtered, branch)
			}
		}
		return filtered, nil
	}

	return allBranches, nil
}
