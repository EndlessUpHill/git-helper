package github

import (
	"context"
	"fmt"

	"github.com/google/go-github/v53/github"
)

// ListNotifications lists notifications for the authenticated user
func (c *Client) ListNotifications(ctx context.Context, all bool, participating bool) ([]*github.Notification, error) {
	opts := &github.NotificationListOptions{
		All:           all,
		Participating: participating,
		ListOptions: github.ListOptions{
			PerPage: 50,
		},
	}

	var allNotifications []*github.Notification
	for {
		notifications, resp, err := c.client.Activity.ListNotifications(ctx, opts)
		if err != nil {
			return nil, fmt.Errorf("failed to list notifications: %w", err)
		}
		allNotifications = append(allNotifications, notifications...)
		if resp.NextPage == 0 {
			break
		}
		opts.Page = resp.NextPage
	}

	return allNotifications, nil
}

// MarkNotificationRead marks a notification thread as read
func (c *Client) MarkNotificationRead(ctx context.Context, threadID string) error {
	_, err := c.client.Activity.MarkThreadRead(ctx, threadID)
	if err != nil {
		return fmt.Errorf("failed to mark notification as read: %w", err)
	}
	return nil
}

// SubscribeToRepo subscribes to notifications for a repository
func (c *Client) SubscribeToRepo(ctx context.Context, owner, repo string, subscribed, ignored bool) (*github.Subscription, error) {
	sub := &github.Subscription{
		Subscribed: github.Bool(subscribed),
		Ignored:    github.Bool(ignored),
	}

	result, _, err := c.client.Activity.SetRepositorySubscription(ctx, owner, repo, sub)
	if err != nil {
		return nil, fmt.Errorf("failed to subscribe to repository: %w", err)
	}
	return result, nil
}

// UnsubscribeFromRepo unsubscribes from notifications for a repository
func (c *Client) UnsubscribeFromRepo(ctx context.Context, owner, repo string) error {
	_, err := c.client.Activity.DeleteRepositorySubscription(ctx, owner, repo)
	if err != nil {
		return fmt.Errorf("failed to unsubscribe from repository: %w", err)
	}
	return nil
}

