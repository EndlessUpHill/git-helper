# Installation

GitHelper can be installed from source or using Go's standard installation methods.

## Prerequisites

- **Go 1.24+**: Required to build from source
- **Git**: For version control operations
- **GitHub Token** (optional): For GitHub API features
- **OpenAI API Key** (optional): For AI commit message generation

## Install from Source

### Step 1: Clone the Repository

```bash
git clone https://github.com/EndlessUphill/git-helper.git
cd git-helper
```

### Step 2: Build and Install

```bash
make install
```

This will build the binary and install it to `~/.local/bin/githelper`.

### Step 3: Add to PATH

Ensure `~/.local/bin` is in your PATH:

```bash
# For bash/zsh
export PATH="$HOME/.local/bin:$PATH"

# Add to ~/.bashrc or ~/.zshrc to make it permanent
echo 'export PATH="$HOME/.local/bin:$PATH"' >> ~/.bashrc
```

### Step 4: Verify Installation

```bash
githelper --version
githelper --help
```

## Alternative Installation Methods

### Using Go Install

```bash
go install github.com/EndlessUphill/git-helper@latest
```

### Manual Build

```bash
# Build the binary
make build

# Binary will be in ./bin/githelper
# Copy it to your desired location
cp ./bin/githelper ~/.local/bin/
```

## Optional Dependencies

### fzf (Fuzzy Finder)

For enhanced interactive mode experience:

```bash
# macOS
brew install fzf

# Ubuntu/Debian
sudo apt install fzf

# Arch Linux
sudo pacman -S fzf
```

### Shell Completions

GitHelper includes shell completion scripts:

```bash
# Bash
source completions/githelper.bash

# Zsh
source completions/githelper.zsh

# Fish
cp completions/githelper.fish ~/.config/fish/completions/
```

## Troubleshooting

### Command Not Found

If `githelper` command is not found:

1. Check if the binary exists:
   ```bash
   ls ~/.local/bin/githelper
   ```

2. Verify PATH includes `~/.local/bin`:
   ```bash
   echo $PATH | grep -q "$HOME/.local/bin" && echo "PATH OK" || echo "PATH missing"
   ```

3. Re-source your shell configuration:
   ```bash
   source ~/.bashrc  # or ~/.zshrc
   ```

### Permission Denied

If you get permission errors:

```bash
chmod +x ~/.local/bin/githelper
```

### Build Errors

If build fails, ensure:

- Go version is 1.24 or higher: `go version`
- Dependencies are downloaded: `go mod download`
- All required packages are available: `go mod tidy`

## Next Steps

After installation:

1. **[Configure GitHelper](configuration.md)** - Set up your GitHub token and API keys
2. **[Quick Start Guide](quick-start.md)** - Learn the basics
3. **[Explore Commands](../commands/index.md)** - See what GitHelper can do

