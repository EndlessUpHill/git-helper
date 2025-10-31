# Commands Overview

GitHelper provides a comprehensive set of commands for Git and GitHub operations.

## Command Categories

### Git Operations

Core Git commands to simplify common workflows:

- **[Status](git/status.md)** - Comprehensive repository status dashboard
- **[Commit](git/commit.md)** - Create commits with AI or conventional format
- **[Branch](git/branch.md)** - Manage branches
- **[Stash](git/stash.md)** - Manage stashes
- **[Tag](git/tag.md)** - Manage tags
- **[Log](git/log.md)** - View commit history
- **[Diff](git/diff.md)** - View differences
- **[Blame](git/blame.md)** - Track line history
- **[Clean](git/clean.md)** - Clean untracked files
- **[Clone](git/clone.md)** - Clone repositories
- **[Switch](git/switch.md)** - Interactive branch switching
- **[Worktree](git/worktree.md)** - Manage worktrees
- **[Squash](git/squash.md)** - Squash commits
- **[Rebase](git/rebase.md)** - Interactive rebase
- **[Cherry Pick](git/cherry-pick.md)** - Cherry-pick commits
- **[Sync](git/sync.md)** - Sync with remote
- **[Sync Fork](git/sync-fork.md)** - Sync fork with upstream
- **[Prune](git/prune.md)** - Prune branches
- **[Undo](git/undo.md)** - Undo operations
- **[Restore](git/restore.md)** - Restore files
- **[Recover](git/recover.md)** - Recover lost commits
- **[Rescue](git/rescue.md)** - Rescue from detached HEAD
- **[Refresh](git/refresh.md)** - Refresh repository
- **[Resolve](git/resolve.md)** - Resolve conflicts
- **[Bisect](git/bisect.md)** - Run git bisect
- **[Copy](git/copy.md)** - Copy repositories

### GitHub Operations

GitHub API integration commands:

- **[Issue](github/issue.md)** - Manage GitHub issues
- **[Pull Request](github/pr.md)** - Manage pull requests
- **[Release](github/release.md)** - Manage releases
- **[Workflow](github/workflow.md)** - Manage GitHub Actions workflows
- **[Gist](github/gist.md)** - Manage gists
- **[Notification](github/notification.md)** - Manage notifications
- **[Organization](github/org.md)** - Manage organizations
- **[Repository](github/repo.md)** - Manage repositories

## Getting Help

For any command, use `--help` to see detailed usage:

```bash
githelper <command> --help
```

## Common Patterns

### Interactive Mode

Many commands support interactive mode when `fzf` is installed:

```bash
githelper switch      # Interactive branch selection
githelper prune       # Interactive branch cleanup
```

### Flag Conventions

- `--debug` - Enable debug logging (global flag)
- `--config` - Specify config file (global flag)
- `--help` - Show help (available on all commands)
- `--no-edit` - Skip editor (for commit operations)
- `--force` - Skip confirmations (use with caution)

## Examples

See the [Examples](../reference/examples.md) page for real-world usage patterns.

