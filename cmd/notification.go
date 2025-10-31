package cmd

import (
	"context"
	"fmt"
	"time"

	"github.com/EndlessUphill/git-helper/internal/github"
	"github.com/spf13/cobra"
)

var (
	notificationAll          bool
	notificationParticipating bool
)

var notificationCmd = &cobra.Command{
	Use:   "notification",
	Short: "Manage GitHub notifications",
	Long: `View and manage GitHub notifications from the command line.

This command provides a convenient way to interact with GitHub notifications
without leaving your terminal.`,
}

var notificationListCmd = &cobra.Command{
	Use:   "list",
	Short: "List notifications",
	Long: `List notifications for the authenticated user.

By default, shows unread notifications. Use flags to filter:
  --all              Show all notifications (read and unread)
  --participating    Show only notifications where you're participating

Example:
  githelper notification list
  githelper notification list --all
  githelper notification list --participating`,
	RunE: runNotificationList,
}

var notificationMarkReadCmd = &cobra.Command{
	Use:   "mark-read <thread-id>",
	Short: "Mark a notification as read",
	Long: `Mark a notification thread as read.

The thread ID can be found in the notification list output.

Example:
  githelper notification mark-read abc123def456`,
	Args: cobra.ExactArgs(1),
	RunE: runNotificationMarkRead,
}

var notificationSubscribeCmd = &cobra.Command{
	Use:   "subscribe <owner/repo>",
	Short: "Subscribe to repository notifications",
	Long: `Subscribe to notifications for a repository.

The repository should be specified as owner/repo (e.g., owner/repo-name).

Example:
  githelper notification subscribe owner/repo-name`,
	Args: cobra.ExactArgs(1),
	RunE: runNotificationSubscribe,
}

var notificationUnsubscribeCmd = &cobra.Command{
	Use:   "unsubscribe <owner/repo>",
	Short: "Unsubscribe from repository notifications",
	Long: `Unsubscribe from notifications for a repository.

The repository should be specified as owner/repo (e.g., owner/repo-name).

Example:
  githelper notification unsubscribe owner/repo-name`,
	Args: cobra.ExactArgs(1),
	RunE: runNotificationUnsubscribe,
}

func init() {
	rootCmd.AddCommand(notificationCmd)
	notificationCmd.AddCommand(notificationListCmd)
	notificationCmd.AddCommand(notificationMarkReadCmd)
	notificationCmd.AddCommand(notificationSubscribeCmd)
	notificationCmd.AddCommand(notificationUnsubscribeCmd)

	// Notification list flags
	notificationListCmd.Flags().BoolVar(&notificationAll, "all", false, "show all notifications (read and unread)")
	notificationListCmd.Flags().BoolVar(&notificationParticipating, "participating", false, "show only participating notifications")
}

func runNotificationList(cmd *cobra.Command, args []string) error {
	if err := checkGitRepo(); err != nil {
		return err
	}

	client, _, _, err := getGitHubClient()
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	fmt.Printf("🔔 Fetching notifications...\n")
	notifications, err := client.ListNotifications(ctx, notificationAll, notificationParticipating)
	if err != nil {
		return err
	}

	if len(notifications) == 0 {
		filter := "unread"
		if notificationAll {
			filter = "all"
		} else if notificationParticipating {
			filter = "participating"
		}
		fmt.Printf("No %s notifications found.\n", filter)
		return nil
	}

	fmt.Printf("\n📋 Notifications (%d):\n\n", len(notifications))
	for _, notif := range notifications {
		readIcon := "🔴"
		if notif.GetUnread() {
			readIcon = "🟢"
		}

		reason := notif.GetReason()
		subject := notif.GetSubject()
		repo := notif.GetRepository()

		fmt.Printf("%s Thread ID: %s\n", readIcon, notif.GetID())
		if subject != nil {
			fmt.Printf("   📝 %s: %s\n", subject.GetType(), subject.GetTitle())
		}
		if reason != "" {
			fmt.Printf("   📌 Reason: %s\n", reason)
		}
		if repo != nil {
			fmt.Printf("   📦 Repository: %s\n", repo.GetFullName())
		}
		updatedAt := notif.GetUpdatedAt()
		if !updatedAt.IsZero() {
			fmt.Printf("   🕐 Updated: %s\n", updatedAt.Format(time.RFC3339))
		}
		fmt.Println()
	}

	return nil
}

func runNotificationMarkRead(cmd *cobra.Command, args []string) error {
	if err := checkGitRepo(); err != nil {
		return err
	}

	client, _, _, err := getGitHubClient()
	if err != nil {
		return err
	}

	threadID := args[0]
	if threadID == "" {
		return fmt.Errorf("thread ID cannot be empty")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	fmt.Printf("✅ Marking notification %s as read...\n", threadID)
	if err := client.MarkNotificationRead(ctx, threadID); err != nil {
		return err
	}

	fmt.Printf("✅ Successfully marked notification as read!\n")
	return nil
}

func runNotificationSubscribe(cmd *cobra.Command, args []string) error {
	if err := checkGitRepo(); err != nil {
		return err
	}

	client, _, _, err := getGitHubClient()
	if err != nil {
		return err
	}

	repoString := args[0]
	if repoString == "" {
		return fmt.Errorf("repository cannot be empty")
	}

	owner, repo, err := github.ParseRepo(repoString)
	if err != nil {
		return fmt.Errorf("invalid repository format: expected owner/repo, got: %s", repoString)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	fmt.Printf("🔔 Subscribing to notifications for %s/%s...\n", owner, repo)
	sub, err := client.SubscribeToRepo(ctx, owner, repo, true, false)
	if err != nil {
		return err
	}

	if sub != nil {
		fmt.Printf("✅ Successfully subscribed to %s/%s!\n", owner, repo)
		if sub.GetSubscribed() {
			fmt.Printf("   Status: Subscribed\n")
		}
	} else {
		fmt.Printf("✅ Successfully subscribed to %s/%s!\n", owner, repo)
	}

	return nil
}

func runNotificationUnsubscribe(cmd *cobra.Command, args []string) error {
	if err := checkGitRepo(); err != nil {
		return err
	}

	client, _, _, err := getGitHubClient()
	if err != nil {
		return err
	}

	repoString := args[0]
	if repoString == "" {
		return fmt.Errorf("repository cannot be empty")
	}

	owner, repo, err := github.ParseRepo(repoString)
	if err != nil {
		return fmt.Errorf("invalid repository format: expected owner/repo, got: %s", repoString)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	fmt.Printf("🔕 Unsubscribing from notifications for %s/%s...\n", owner, repo)
	if err := client.UnsubscribeFromRepo(ctx, owner, repo); err != nil {
		return err
	}

	fmt.Printf("✅ Successfully unsubscribed from %s/%s!\n", owner, repo)
	return nil
}

