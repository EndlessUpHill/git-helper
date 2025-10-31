package github

import (
	"context"
	"fmt"

	"github.com/google/go-github/v53/github"
)

// IssueConfig holds configuration for creating an issue
type IssueConfig struct {
	Title     string
	Body      string
	Labels    []string
	Assignees []string
}

// CreateIssue creates a new issue
func (c *Client) CreateIssue(ctx context.Context, owner, repo string, config IssueConfig) (*github.Issue, error) {
	issue := &github.IssueRequest{
		Title:     github.String(config.Title),
		Body:      github.String(config.Body),
		Labels:    &config.Labels,
		Assignees: &config.Assignees,
	}

	result, _, err := c.client.Issues.Create(ctx, owner, repo, issue)
	if err != nil {
		return nil, fmt.Errorf("failed to create issue: %w", err)
	}

	return result, nil
}

// ListIssues lists issues for a repository
func (c *Client) ListIssues(ctx context.Context, owner, repo string, state string) ([]*github.Issue, error) {
	opts := &github.IssueListByRepoOptions{
		State: state,
		ListOptions: github.ListOptions{
			PerPage: 30,
		},
	}

	var allIssues []*github.Issue
	for {
		issues, resp, err := c.client.Issues.ListByRepo(ctx, owner, repo, opts)
		if err != nil {
			return nil, fmt.Errorf("failed to list issues: %w", err)
		}
		allIssues = append(allIssues, issues...)
		if resp.NextPage == 0 {
			break
		}
		opts.Page = resp.NextPage
	}

	return allIssues, nil
}

// GetIssue gets a single issue by number
func (c *Client) GetIssue(ctx context.Context, owner, repo string, number int) (*github.Issue, error) {
	issue, _, err := c.client.Issues.Get(ctx, owner, repo, number)
	if err != nil {
		return nil, fmt.Errorf("failed to get issue: %w", err)
	}
	return issue, nil
}

// CloseIssue closes an issue
func (c *Client) CloseIssue(ctx context.Context, owner, repo string, number int) error {
	_, _, err := c.client.Issues.Edit(ctx, owner, repo, number, &github.IssueRequest{
		State: github.String("closed"),
	})
	if err != nil {
		return fmt.Errorf("failed to close issue: %w", err)
	}
	return nil
}

// ReopenIssue reopens a closed issue
func (c *Client) ReopenIssue(ctx context.Context, owner, repo string, number int) error {
	_, _, err := c.client.Issues.Edit(ctx, owner, repo, number, &github.IssueRequest{
		State: github.String("open"),
	})
	if err != nil {
		return fmt.Errorf("failed to reopen issue: %w", err)
	}
	return nil
}

// AddCommentToIssue adds a comment to an issue
func (c *Client) AddCommentToIssue(ctx context.Context, owner, repo string, number int, comment string) error {
	_, _, err := c.client.Issues.CreateComment(ctx, owner, repo, number, &github.IssueComment{
		Body: github.String(comment),
	})
	if err != nil {
		return fmt.Errorf("failed to add comment: %w", err)
	}
	return nil
}

// AssignIssue assigns users to an issue
func (c *Client) AssignIssue(ctx context.Context, owner, repo string, number int, assignees []string) error {
	_, _, err := c.client.Issues.AddAssignees(ctx, owner, repo, number, assignees)
	if err != nil {
		return fmt.Errorf("failed to assign issue: %w", err)
	}
	return nil
}

// AddLabelsToIssue adds labels to an issue
func (c *Client) AddLabelsToIssue(ctx context.Context, owner, repo string, number int, labels []string) error {
	_, _, err := c.client.Issues.AddLabelsToIssue(ctx, owner, repo, number, labels)
	if err != nil {
		return fmt.Errorf("failed to add labels: %w", err)
	}
	return nil
}

// UpdateIssue updates an issue's title and/or body
func (c *Client) UpdateIssue(ctx context.Context, owner, repo string, number int, title, body string) (*github.Issue, error) {
	update := &github.IssueRequest{}
	if title != "" {
		update.Title = github.String(title)
	}
	if body != "" {
		update.Body = github.String(body)
	}

	result, _, err := c.client.Issues.Edit(ctx, owner, repo, number, update)
	if err != nil {
		return nil, fmt.Errorf("failed to update issue: %w", err)
	}
	return result, nil
}

