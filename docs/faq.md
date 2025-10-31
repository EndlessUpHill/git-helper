# Frequently Asked Questions

## General

### What is GitHelper?

GitHelper is a CLI tool that simplifies complex Git and GitHub workflows. It provides convenient commands for common operations and integrates with GitHub's API for repository management.

### Do I need a GitHub token?

A GitHub token is required for GitHub-related operations (issues, PRs, releases, etc.). Basic Git operations work without a token.

### Do I need an OpenAI API key?

An OpenAI API key is only required for AI-powered commit message generation. All other features work without it.

## Installation

### Command not found after installation

Make sure `~/.local/bin` is in your PATH:

```bash
export PATH="$HOME/.local/bin:$PATH"
```

Add this to your `~/.bashrc` or `~/.zshrc` to make it permanent.

### Permission denied errors

Make the binary executable:

```bash
chmod +x ~/.local/bin/githelper
```

## Configuration

### Where is the config file located?

By default, GitHelper looks for `~/.githelper.yaml`. You can specify a custom location with `--config`.

### How do I verify my configuration?

Use the `--debug` flag:

```bash
githelper --debug status
```

This shows where GitHelper is looking for config and whether tokens are present.

### Environment variables vs config file

Environment variables take precedence over the config file. Use environment variables for sensitive data or CI/CD environments.

## Commands

### Why doesn't interactive mode work?

Interactive mode requires `fzf` to be installed. Install it:

```bash
# macOS
brew install fzf

# Ubuntu/Debian
sudo apt install fzf
```

### How do I cancel an interactive operation?

Press `ESC` or `Ctrl+C` to cancel.

### Can I skip confirmations?

Use the `--force` flag (use with caution):

```bash
githelper prune --force
```

## AI Commit Messages

### Which AI model is used?

GitHelper uses OpenAI's GPT models. The specific model can vary based on availability.

### Can I use other AI providers?

Currently, only OpenAI is supported. Support for other providers may be added in the future.

### How much does AI cost?

Costs depend on your OpenAI API usage. Each commit message generation is a small API call. Check OpenAI's pricing for details.

## GitHub Operations

### Why can't I create issues/PRs?

Make sure:
1. Your GitHub token is valid
2. Token has required scopes (`repo`, `issues`, `pull_requests`)
3. You have permissions on the repository

### How do I get a GitHub token?

1. Go to GitHub Settings → Developer settings → Personal access tokens
2. Generate a new token (classic)
3. Select required scopes
4. Copy and add to your config

### API rate limits

GitHub has rate limits for API calls. GitHelper will show errors if you hit the limit. Wait and try again later.

## Troubleshooting

### Debug mode shows nothing

Make sure you're using `--debug` as a global flag before the command:

```bash
githelper --debug status  # Correct
githelper status --debug  # May not work
```

### Commands fail silently

Check:
1. You're in a Git repository
2. Remote is configured correctly
3. GitHub token is valid (for GitHub operations)
4. Network connectivity

### Worktree operations fail

Make sure:
1. Worktrees are properly initialized
2. Paths are correct
3. No conflicting operations are running

## Contributing

### How can I contribute?

See the [Contributing Guide](development/contributing.md) for details.

### Where do I report bugs?

Open an issue on [GitHub](https://github.com/EndlessUphill/git-helper/issues).

### Can I request features?

Yes! Open a feature request on [GitHub](https://github.com/EndlessUphill/git-helper/issues).

## Still Have Questions?

- Check the [command documentation](commands/index.md)
- See [examples](reference/examples.md)
- Open an issue on [GitHub](https://github.com/EndlessUphill/git-helper/issues)

