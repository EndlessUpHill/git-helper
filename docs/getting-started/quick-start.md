# Quick Start Guide

Get up and running with GitHelper in minutes!

## Step 1: Installation

```bash
git clone https://github.com/EndlessUphill/git-helper.git
cd git-helper
make install
```

See [Installation](installation.md) for detailed instructions.

## Step 2: Configuration

Create `~/.githelper.yaml`:

```yaml
github_token: "your-github-token"
openai_api_key: "your-openai-key"  # Optional, for AI commits
```

See [Configuration](configuration.md) for more details.

## Step 3: Verify Installation

```bash
githelper --version
githelper --help
```

## Common Workflows

### Check Repository Status

Get a comprehensive overview of your repository:

```bash
githelper status
```

This shows:
- Uncommitted changes
- Unpushed commits
- Branch status
- GitHub PRs
- CI/CD status

### Create a Commit with AI

Stage your changes and let AI generate the commit message:

```bash
git add .
githelper commit --ai
```

The AI will analyze your changes and suggest a conventional commit message.

### Sync Your Branch

When your push is rejected due to remote changes:

```bash
githelper sync
```

This will:
1. Stash your changes
2. Pull latest changes
3. Rebase your commits
4. Reapply your stashes

### Create a GitHub Issue

```bash
githelper issue create
```

This opens an interactive editor to create an issue.

### Create a Pull Request

```bash
githelper pr create
```

Follow the prompts to create a PR with your current branch.

### Sync a Fork

Keep your fork up to date with upstream:

```bash
githelper sync-fork
```

## Next Steps

- Explore all [commands](../commands/index.md)
- Learn about [AI commit messages](../features/ai-commit.md)
- See [examples](../reference/examples.md) for advanced usage

