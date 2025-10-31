package github

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/go-github/v53/github"
)

// PRConfig holds configuration for creating a pull request
type PRConfig struct {
	Title       string
	Body        string
	Base        string
	Head        string
	Draft       bool
	Labels      []string
	Assignees   []string
	Reviewers   []string
}

// CreatePullRequest creates a new pull request
func (c *Client) CreatePullRequest(ctx context.Context, owner, repo string, config PRConfig) (*github.PullRequest, error) {
	pr := &github.NewPullRequest{
		Title:               github.String(config.Title),
		Head:                github.String(config.Head),
		Base:                github.String(config.Base),
		Body:                github.String(config.Body),
		Draft:               github.Bool(config.Draft),
		MaintainerCanModify: github.Bool(true),
	}

	result, _, err := c.client.PullRequests.Create(ctx, owner, repo, pr)
	if err != nil {
		return nil, fmt.Errorf("failed to create pull request: %w", err)
	}

	// Add labels if specified
	if len(config.Labels) > 0 {
		_, _, err = c.client.Issues.AddLabelsToIssue(ctx, owner, repo, result.GetNumber(), config.Labels)
		if err != nil {
			// Log but don't fail - PR was created
			fmt.Printf("Warning: failed to add labels: %v\n", err)
		}
	}

	// Request reviewers if specified
	if len(config.Reviewers) > 0 {
		_, _, err = c.client.PullRequests.RequestReviewers(ctx, owner, repo, result.GetNumber(), github.ReviewersRequest{
			Reviewers: config.Reviewers,
		})
		if err != nil {
			fmt.Printf("Warning: failed to request reviewers: %v\n", err)
		}
	}

	// Add assignees if specified
	if len(config.Assignees) > 0 {
		_, _, err = c.client.Issues.AddAssignees(ctx, owner, repo, result.GetNumber(), config.Assignees)
		if err != nil {
			fmt.Printf("Warning: failed to add assignees: %v\n", err)
		}
	}

	return result, nil
}

// ListPullRequests lists pull requests for a repository
func (c *Client) ListPullRequests(ctx context.Context, owner, repo string, state string) ([]*github.PullRequest, error) {
	opts := &github.PullRequestListOptions{
		State: state,
		ListOptions: github.ListOptions{
			PerPage: 30,
		},
	}

	var allPRs []*github.PullRequest
	for {
		prs, resp, err := c.client.PullRequests.List(ctx, owner, repo, opts)
		if err != nil {
			return nil, fmt.Errorf("failed to list pull requests: %w", err)
		}
		allPRs = append(allPRs, prs...)
		if resp.NextPage == 0 {
			break
		}
		opts.Page = resp.NextPage
	}

	return allPRs, nil
}

// GetPullRequest gets a single pull request by number
func (c *Client) GetPullRequest(ctx context.Context, owner, repo string, number int) (*github.PullRequest, error) {
	pr, _, err := c.client.PullRequests.Get(ctx, owner, repo, number)
	if err != nil {
		return nil, fmt.Errorf("failed to get pull request: %w", err)
	}
	return pr, nil
}

// MergePullRequest merges a pull request
func (c *Client) MergePullRequest(ctx context.Context, owner, repo string, number int, method string, commitTitle string) error {
	opts := &github.PullRequestOptions{
		MergeMethod: method,
	}

	if commitTitle != "" {
		opts.CommitTitle = commitTitle
	}

	_, _, err := c.client.PullRequests.Merge(ctx, owner, repo, number, "", opts)
	if err != nil {
		return fmt.Errorf("failed to merge pull request: %w", err)
	}
	return nil
}

// ClosePullRequest closes a pull request
func (c *Client) ClosePullRequest(ctx context.Context, owner, repo string, number int) error {
	_, _, err := c.client.Issues.Edit(ctx, owner, repo, number, &github.IssueRequest{
		State: github.String("closed"),
	})
	if err != nil {
		return fmt.Errorf("failed to close pull request: %w", err)
	}
	return nil
}

// AddCommentToPR adds a comment to a pull request
func (c *Client) AddCommentToPR(ctx context.Context, owner, repo string, number int, comment string) error {
	_, _, err := c.client.Issues.CreateComment(ctx, owner, repo, number, &github.IssueComment{
		Body: github.String(comment),
	})
	if err != nil {
		return fmt.Errorf("failed to add comment: %w", err)
	}
	return nil
}

// ParseRepo parses owner/repo from a string
func ParseRepo(repoString string) (owner, repo string, err error) {
	parts := strings.Split(repoString, "/")
	if len(parts) != 2 {
		return "", "", fmt.Errorf("invalid repo format: expected owner/repo")
	}
	return parts[0], parts[1], nil
}

