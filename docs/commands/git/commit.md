# Commit Command

Generate and create conventional commits with optional AI-powered message generation.

## Usage

```bash
githelper commit [flags]
```

## Description

The `commit` command helps you create conventional commits. It can:

- Generate commit messages using AI (requires OpenAI API key)
- Guide you through creating conventional commits manually
- Open your editor for message review and editing

## Options

| Option | Description |
|--------|-------------|
| `--ai` | Generate commit message using AI |
| `--no-edit` | Skip opening editor (use with `--ai`) |
| `-t, --type` | Specify commit type (feat, fix, docs, etc.) |
| `-m, --message` | Commit message |
| `--scope` | Commit scope (optional) |

## Conventional Commit Types

- `feat` - A new feature
- `fix` - A bug fix
- `docs` - Documentation changes
- `style` - Code style changes (formatting, etc.)
- `refactor` - Code refactoring
- `perf` - Performance improvements
- `test` - Adding or updating tests
- `build` - Build system changes
- `ci` - CI/CD changes
- `chore` - Other changes
- `revert` - Revert a previous commit

## Examples

### AI-Generated Commit

```bash
# Stage your changes first
git add .

# Generate AI commit message
githelper commit --ai
```

The AI will:
1. Analyze your changes
2. Generate a conventional commit message
3. Open your editor for review (unless `--no-edit` is used)

### AI Commit Without Editing

```bash
git add .
githelper commit --ai --no-edit
```

### Manual Conventional Commit

```bash
# Interactive type selection
githelper commit

# Or specify type directly
githelper commit -t feat
```

### Quick Commit

```bash
githelper commit -t fix -m "Fix bug in authentication"
```

## AI Commit Message Generation

When using `--ai`, GitHelper:

1. Analyzes staged changes using `git diff`
2. Sends changes to OpenAI API
3. Generates a conventional commit message
4. Opens your editor for review

The generated message follows the conventional commit format:

```
<type>(<scope>): <subject>

<body>

<footer>
```

## Use Cases

- **AI Assistance**: Let AI generate commit messages from your changes
- **Consistency**: Ensure all commits follow conventional format
- **Quick Commits**: Create commits quickly with type flags
- **Team Standards**: Maintain consistent commit message format

## Requirements

- **OpenAI API Key**: Required for `--ai` flag (configure in `~/.githelper.yaml`)
- **Staged Changes**: Changes must be staged with `git add` before committing

## Related Commands

- [Status](status.md) - Check repository status
- [Log](log.md) - View commit history
- [Squash](squash.md) - Squash multiple commits

