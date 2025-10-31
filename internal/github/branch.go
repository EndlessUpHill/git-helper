package github

import (
	"context"
	"fmt"

	"github.com/google/go-github/v53/github"
)

// BranchProtectionConfig holds configuration for branch protection
type BranchProtectionConfig struct {
	RequiredStatusChecks       *RequiredStatusChecks       `json:"required_status_checks,omitempty"`
	EnforceAdmins              bool                        `json:"enforce_admins,omitempty"`
	RequiredPullRequestReviews *RequiredPullRequestReviews `json:"required_pull_request_reviews,omitempty"`
	Restrictions               *BranchRestrictions         `json:"restrictions,omitempty"`
	AllowForcePushes           bool                        `json:"allow_force_pushes,omitempty"`
	AllowDeletions             bool                        `json:"allow_deletions,omitempty"`
	AllowForkSyncing           bool                        `json:"allow_fork_syncing,omitempty"`
}

// RequiredStatusChecks configures required status checks
type RequiredStatusChecks struct {
	Strict   bool     `json:"strict"`
	Contexts []string `json:"contexts"`
}

// RequiredPullRequestReviews configures required PR reviews
type RequiredPullRequestReviews struct {
	RequiredApprovingReviewCount int  `json:"required_approving_review_count"`
	DismissStaleReviews          bool `json:"dismiss_stale_reviews"`
	RequireCodeOwnerReviews      bool `json:"require_code_owner_reviews"`
	RequireLastPushApproval      bool `json:"require_last_push_approval"`
}

// BranchRestrictions configures branch restrictions
type BranchRestrictions struct {
	Users []string `json:"users"`
	Teams []string `json:"teams"`
	Apps  []string `json:"apps"`
}

// ProtectBranch applies branch protection rules to a branch
func (c *Client) ProtectBranch(ctx context.Context, owner, repo, branch string) error {
	// Default protection settings - require PR reviews and status checks
	protection := &github.ProtectionRequest{
		RequiredStatusChecks: &github.RequiredStatusChecks{
			Strict:   true,
			Contexts: []string{},
		},
		EnforceAdmins: false,
		RequiredPullRequestReviews: &github.PullRequestReviewsEnforcementRequest{
			RequiredApprovingReviewCount: 1,
			DismissStaleReviews:          true,
			RequireCodeOwnerReviews:      false,
			RequireLastPushApproval:      github.Bool(false),
		},
		AllowForcePushes: github.Bool(false),
		AllowDeletions:   github.Bool(false),
		AllowForkSyncing: github.Bool(true),
	}

	_, _, err := c.client.Repositories.UpdateBranchProtection(ctx, owner, repo, branch, protection)
	if err != nil {
		return fmt.Errorf("failed to protect branch: %w", err)
	}

	return nil
}

// ProtectBranchWithConfig applies custom branch protection rules
func (c *Client) ProtectBranchWithConfig(ctx context.Context, owner, repo, branch string, config BranchProtectionConfig) error {
	protection := &github.ProtectionRequest{}

	// Set required status checks
	if config.RequiredStatusChecks != nil {
		protection.RequiredStatusChecks = &github.RequiredStatusChecks{
			Strict:   config.RequiredStatusChecks.Strict,
			Contexts: config.RequiredStatusChecks.Contexts,
		}
	}

	// Set enforce admins
	protection.EnforceAdmins = config.EnforceAdmins

	// Set required PR reviews
	if config.RequiredPullRequestReviews != nil {
		protection.RequiredPullRequestReviews = &github.PullRequestReviewsEnforcementRequest{
			RequiredApprovingReviewCount: config.RequiredPullRequestReviews.RequiredApprovingReviewCount,
			DismissStaleReviews:          config.RequiredPullRequestReviews.DismissStaleReviews,
			RequireCodeOwnerReviews:      config.RequiredPullRequestReviews.RequireCodeOwnerReviews,
			RequireLastPushApproval:      github.Bool(config.RequiredPullRequestReviews.RequireLastPushApproval),
		}
	}

	// Set restrictions
	if config.Restrictions != nil {
		protection.Restrictions = &github.BranchRestrictionsRequest{
			Users: config.Restrictions.Users,
			Teams: config.Restrictions.Teams,
			Apps:  config.Restrictions.Apps,
		}
	}

	protection.AllowForcePushes = github.Bool(config.AllowForcePushes)
	protection.AllowDeletions = github.Bool(config.AllowDeletions)
	protection.AllowForkSyncing = github.Bool(config.AllowForkSyncing)

	_, _, err := c.client.Repositories.UpdateBranchProtection(ctx, owner, repo, branch, protection)
	if err != nil {
		return fmt.Errorf("failed to protect branch with custom config: %w", err)
	}

	return nil
}

// GetBranchProtection retrieves branch protection rules
func (c *Client) GetBranchProtection(ctx context.Context, owner, repo, branch string) (*github.Protection, error) {
	protection, _, err := c.client.Repositories.GetBranchProtection(ctx, owner, repo, branch)
	if err != nil {
		return nil, fmt.Errorf("failed to get branch protection: %w", err)
	}
	return protection, nil
}

// RemoveBranchProtection removes branch protection rules
func (c *Client) RemoveBranchProtection(ctx context.Context, owner, repo, branch string) error {
	_, err := c.client.Repositories.RemoveBranchProtection(ctx, owner, repo, branch)
	if err != nil {
		return fmt.Errorf("failed to remove branch protection: %w", err)
	}
	return nil
}

