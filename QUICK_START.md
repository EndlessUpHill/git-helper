# Quick Start Publishing Guide

This is a condensed version of the full [PUBLISHING.md](./PUBLISHING.md) guide. Use this for quick reference.

## Prerequisites

- Go 1.24+ installed
- Git configured
- GitHub repository access
- GitHub Personal Access Token (for releases)

## First Time Setup

1. **Ensure all files are committed:**
   ```bash
   git add .
   git commit -m "chore: prepare for initial release"
   ```

2. **Run pre-release checks:**
   ```bash
   make release-check
   ```

3. **Test the build:**
   ```bash
   make build
   ./bin/githelper version
   ```

## Creating a Release

### Step 1: Update Version

Update `CHANGELOG.md` with your release notes.

### Step 2: Commit Changes

```bash
git add .
git commit -m "chore: prepare for v1.0.0 release"
git push origin main
```

### Step 3: Create and Push Tag

```bash
# Create annotated tag
git tag -a v1.0.0 -m "Release v1.0.0"

# Push tag (this triggers GitHub Actions)
git push origin v1.0.0
```

### Step 4: Verify Release

1. Go to: https://github.com/EndlessUphill/git-helper/releases
2. Check that binaries are uploaded
3. Edit release notes if needed

## Common Commands

```bash
# Build for current platform
make build

# Build for all platforms
make build-all

# Run tests
make test

# Format code
make fmt

# Run all checks
make release-check

# Install locally
make install

# Create release tag
make release-tag VERSION=v1.0.0
```

## Troubleshooting

**Build fails?**
- Check Go version: `go version`
- Run: `go mod tidy`
- Run: `make test`

**Release not created?**
- Check GitHub Actions logs
- Verify tag format: `v1.0.0` (not `1.0.0`)
- Ensure GitHub token has correct permissions

**Need help?**
See the full [PUBLISHING.md](./PUBLISHING.md) guide for detailed instructions.

