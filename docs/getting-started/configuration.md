# Configuration

GitHelper can be configured using a configuration file or environment variables.

## Configuration File

Create a configuration file at `~/.githelper.yaml`:

```yaml
# GitHub API token (required for GitHub operations)
github_token: "ghp_your_token_here"

# OpenAI API key (required for AI commit messages)
openai_api_key: "sk-your-key-here"

# Default organization (optional)
default_org: "your-org"

# Debug mode (optional, default: false)
debug: false
```

### Custom Config File Location

You can specify a custom config file location:

```bash
githelper --config /path/to/config.yaml <command>
```

## Environment Variables

Alternatively, you can use environment variables:

```bash
export GITHELPER_GITHUB_TOKEN="ghp_your_token_here"
export GITHELPER_OPENAI_API_KEY="sk-your-key-here"
export GITHELPER_DEFAULT_ORG="your-org"
export GITHELPER_DEBUG="false"
```

Environment variables take precedence over the configuration file.

## Getting Your GitHub Token

1. Go to GitHub Settings → Developer settings → Personal access tokens → Tokens (classic)
2. Click "Generate new token (classic)"
3. Select the required scopes:
   - `repo` - Full control of private repositories
   - `workflow` - Update GitHub Action workflows
   - `admin:org` - Full control of orgs and teams (if needed)
   - `gist` - Create gists
   - `notifications` - Access notifications
4. Copy the token and add it to your configuration

## Getting Your OpenAI API Key

1. Go to [OpenAI API Keys](https://platform.openai.com/api-keys)
2. Sign in or create an account
3. Click "Create new secret key"
4. Copy the key and add it to your configuration

!!! warning "Security Note"
    Never commit your API keys or tokens to version control. Use environment variables or a config file that's excluded from git.

## Debug Mode

Enable debug mode to see detailed logging:

```bash
# Via command line
githelper --debug <command>

# Via config file
debug: true

# Via environment variable
export GITHELPER_DEBUG="true"
```

## Configuration Priority

GitHelper reads configuration in this order (highest to lowest priority):

1. Command-line flags (`--config`, `--debug`)
2. Environment variables (`GITHELPER_*`)
3. Configuration file (`~/.githelper.yaml`)

## Verifying Configuration

Check if your configuration is loaded correctly:

```bash
githelper --debug status
```

This will show:
- Config file location
- Whether tokens/keys are present (not the actual values)
- All configuration values

## Example Configuration

Here's a complete example configuration:

```yaml
# ~/.githelper.yaml

# Required for GitHub operations
github_token: "ghp_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx"

# Required for AI commit messages
openai_api_key: "sk-xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx"

# Optional: Default organization for operations
default_org: "my-organization"

# Optional: Enable debug logging
debug: false
```

## Troubleshooting

### Configuration Not Found

If GitHelper can't find your configuration:

1. Check the file exists: `ls ~/.githelper.yaml`
2. Verify file permissions: `chmod 600 ~/.githelper.yaml`
3. Use `--debug` flag to see where GitHelper is looking

### Invalid Token

If you get authentication errors:

1. Verify your GitHub token is valid and not expired
2. Check token has required scopes
3. Regenerate token if needed

### AI Features Not Working

If AI commit messages don't work:

1. Verify OpenAI API key is correct
2. Check you have API credits/quota
3. Ensure your API key has access to the required models

