package github

import (
	"context"
	"fmt"

	"github.com/google/go-github/v53/github"
)

// ReleaseConfig holds configuration for creating or updating a release
type ReleaseConfig struct {
	TagName         string
	TargetCommitish string
	Name            string
	Body            string
	Draft           bool
	Prerelease      bool
}

// CreateRelease creates a new GitHub release
func (c *Client) CreateRelease(ctx context.Context, owner, repo string, config ReleaseConfig) (*github.RepositoryRelease, error) {
	release := &github.RepositoryRelease{
		TagName:         github.String(config.TagName),
		TargetCommitish: github.String(config.TargetCommitish),
		Name:            github.String(config.Name),
		Body:            github.String(config.Body),
		Draft:           github.Bool(config.Draft),
		Prerelease:      github.Bool(config.Prerelease),
	}

	result, _, err := c.client.Repositories.CreateRelease(ctx, owner, repo, release)
	if err != nil {
		return nil, fmt.Errorf("failed to create release: %w", err)
	}

	return result, nil
}

// ListReleases lists all releases for a repository
func (c *Client) ListReleases(ctx context.Context, owner, repo string) ([]*github.RepositoryRelease, error) {
	opts := &github.ListOptions{
		PerPage: 30,
	}

	var allReleases []*github.RepositoryRelease
	for {
		releases, resp, err := c.client.Repositories.ListReleases(ctx, owner, repo, opts)
		if err != nil {
			return nil, fmt.Errorf("failed to list releases: %w", err)
		}
		allReleases = append(allReleases, releases...)
		if resp.NextPage == 0 {
			break
		}
		opts.Page = resp.NextPage
	}

	return allReleases, nil
}

// GetReleaseByTag gets a release by tag name
func (c *Client) GetReleaseByTag(ctx context.Context, owner, repo, tag string) (*github.RepositoryRelease, error) {
	release, _, err := c.client.Repositories.GetReleaseByTag(ctx, owner, repo, tag)
	if err != nil {
		return nil, fmt.Errorf("failed to get release by tag %s: %w", tag, err)
	}
	return release, nil
}

// GetRelease gets a release by ID
func (c *Client) GetRelease(ctx context.Context, owner, repo string, releaseID int64) (*github.RepositoryRelease, error) {
	release, _, err := c.client.Repositories.GetRelease(ctx, owner, repo, releaseID)
	if err != nil {
		return nil, fmt.Errorf("failed to get release %d: %w", releaseID, err)
	}
	return release, nil
}

// UpdateRelease updates an existing release
func (c *Client) UpdateRelease(ctx context.Context, owner, repo string, releaseID int64, config ReleaseConfig) (*github.RepositoryRelease, error) {
	release := &github.RepositoryRelease{
		TagName:         github.String(config.TagName),
		TargetCommitish: github.String(config.TargetCommitish),
		Name:            github.String(config.Name),
		Body:            github.String(config.Body),
		Draft:           github.Bool(config.Draft),
		Prerelease:      github.Bool(config.Prerelease),
	}

	result, _, err := c.client.Repositories.EditRelease(ctx, owner, repo, releaseID, release)
	if err != nil {
		return nil, fmt.Errorf("failed to update release: %w", err)
	}

	return result, nil
}

// DeleteRelease deletes a release
func (c *Client) DeleteRelease(ctx context.Context, owner, repo string, releaseID int64) error {
	_, err := c.client.Repositories.DeleteRelease(ctx, owner, repo, releaseID)
	if err != nil {
		return fmt.Errorf("failed to delete release: %w", err)
	}
	return nil
}

// PublishRelease publishes a draft release
func (c *Client) PublishRelease(ctx context.Context, owner, repo string, releaseID int64) (*github.RepositoryRelease, error) {
	release := &github.RepositoryRelease{
		Draft: github.Bool(false),
	}

	result, _, err := c.client.Repositories.EditRelease(ctx, owner, repo, releaseID, release)
	if err != nil {
		return nil, fmt.Errorf("failed to publish release: %w", err)
	}

	return result, nil
}

// DraftRelease converts a published release to draft
func (c *Client) DraftRelease(ctx context.Context, owner, repo string, releaseID int64) (*github.RepositoryRelease, error) {
	release := &github.RepositoryRelease{
		Draft: github.Bool(true),
	}

	result, _, err := c.client.Repositories.EditRelease(ctx, owner, repo, releaseID, release)
	if err != nil {
		return nil, fmt.Errorf("failed to convert release to draft: %w", err)
	}

	return result, nil
}

