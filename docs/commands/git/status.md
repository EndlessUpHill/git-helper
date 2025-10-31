# Status Command

Display a comprehensive dashboard showing the current state of your repository.

## Usage

```bash
githelper status
```

## Description

The `status` command provides a complete overview of your repository state, including:

- Uncommitted changes summary
- Unpushed commits
- Diverged branches
- Stash count
- Remote status
- GitHub PR status (if available)
- CI/CD status (if available)

## Output

The command displays a formatted dashboard with sections for each aspect of repository status:

```
📊 Repository Status Dashboard
==================================================

✅ Working directory clean

✅ Branch is up to date with remote

✅ No diverged branches

📦 No stashes

🌐 Remotes (1):
   origin: https://github.com/user/repo.git

🔗 GitHub Pull Requests (1) for 'feature-branch':
   🟢 PR #123: Add new feature
      https://github.com/user/repo/pull/123

⚙️  CI/CD Status: ✅ build-and-test
   Status: completed (success)
   🔗 https://github.com/user/repo/actions/runs/123456
```

## GitHub Integration

If a GitHub token is configured, the command will also show:

- **Pull Requests**: Open PRs for the current branch
- **CI/CD Status**: Latest workflow run status for the current branch

These features are optional and won't fail if GitHub API is unavailable.

## Examples

### Basic Usage

```bash
githelper status
```

### With Debug Output

```bash
githelper --debug status
```

## Use Cases

- **Quick Health Check**: Get a complete picture of repository state
- **Before Pushing**: Check if there are unpushed commits or conflicts
- **CI/CD Monitoring**: See the latest workflow status
- **PR Review**: Quickly see PR status for your branch

## Related Commands

- [Branch](branch.md) - Manage branches
- [Sync](sync.md) - Sync with remote
- [Log](log.md) - View commit history

