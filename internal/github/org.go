package github

import (
	"context"
	"fmt"

	"github.com/google/go-github/v53/github"
)

// ListOrgRepos lists repositories for an organization
func (c *Client) ListOrgRepos(ctx context.Context, org string) ([]*github.Repository, error) {
	opts := &github.RepositoryListByOrgOptions{
		ListOptions: github.ListOptions{
			PerPage: 100,
		},
	}

	var allRepos []*github.Repository
	for {
		repos, resp, err := c.client.Repositories.ListByOrg(ctx, org, opts)
		if err != nil {
			return nil, fmt.Errorf("failed to list organization repositories: %w", err)
		}
		allRepos = append(allRepos, repos...)
		if resp.NextPage == 0 {
			break
		}
		opts.Page = resp.NextPage
	}

	return allRepos, nil
}

// ListOrgMembers lists members of an organization
func (c *Client) ListOrgMembers(ctx context.Context, org string) ([]*github.User, error) {
	opts := &github.ListMembersOptions{
		ListOptions: github.ListOptions{
			PerPage: 100,
		},
	}

	var allMembers []*github.User
	for {
		members, resp, err := c.client.Organizations.ListMembers(ctx, org, opts)
		if err != nil {
			return nil, fmt.Errorf("failed to list organization members: %w", err)
		}
		allMembers = append(allMembers, members...)
		if resp.NextPage == 0 {
			break
		}
		opts.Page = resp.NextPage
	}

	return allMembers, nil
}

// ListOrgTeams lists teams in an organization
func (c *Client) ListOrgTeams(ctx context.Context, org string) ([]*github.Team, error) {
	opts := &github.ListOptions{
		PerPage: 100,
	}

	var allTeams []*github.Team
	for {
		teams, resp, err := c.client.Teams.ListTeams(ctx, org, opts)
		if err != nil {
			return nil, fmt.Errorf("failed to list organization teams: %w", err)
		}
		allTeams = append(allTeams, teams...)
		if resp.NextPage == 0 {
			break
		}
		opts.Page = resp.NextPage
	}

	return allTeams, nil
}

// GetOrgMembership gets the authenticated user's membership in an organization
func (c *Client) GetOrgMembership(ctx context.Context, org, username string) (*github.Membership, error) {
	membership, _, err := c.client.Organizations.GetOrgMembership(ctx, username, org)
	if err != nil {
		return nil, fmt.Errorf("failed to get organization membership: %w", err)
	}
	return membership, nil
}

// GetCurrentUser gets the authenticated user
func (c *Client) GetCurrentUser(ctx context.Context) (*github.User, error) {
	user, _, err := c.client.Users.Get(ctx, "")
	if err != nil {
		return nil, fmt.Errorf("failed to get current user: %w", err)
	}
	return user, nil
}

