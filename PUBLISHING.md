# Publishing Guide for GitHelper

This guide walks you through the complete process of building, testing, and publishing GitHelper as a professional Go CLI application.

## Table of Contents

1. [Prerequisites](#prerequisites)
2. [Pre-Publishing Checklist](#pre-publishing-checklist)
3. [Local Build and Test](#local-build-and-test)
4. [Setting Up Automated Releases](#setting-up-automated-releases)
5. [Creating Your First Release](#creating-your-first-release)
6. [Distribution Methods](#distribution-methods)
7. [Post-Publishing Tasks](#post-publishing-tasks)

---

## Prerequisites

Before publishing, ensure you have:

- ✅ **Go 1.24+** installed (check with `go version`)
- ✅ **Git** configured with your identity
- ✅ **GitHub account** with access to the repository
- ✅ **GitHub Personal Access Token** with appropriate permissions (for releases)
- ✅ **Make** installed (for build commands)

### Required GitHub Permissions

Your GitHub token needs these scopes:
- `repo` (for private repos) or `public_repo` (for public repos)
- `workflow` (for GitHub Actions)

Generate a token at: https://github.com/settings/tokens

---

## Pre-Publishing Checklist

### 1. Verify Project Structure

Ensure your project has:
- ✅ `go.mod` with correct module path
- ✅ `main.go` entry point
- ✅ All commands properly registered in `cmd/root.go`
- ✅ Version information setup in `internal/version/version.go`

### 2. Code Quality Checks

```bash
# Run all tests
make test

# Format code
go fmt ./...

# Run go vet for static analysis
go vet ./...

# Check for common issues
go install golang.org/x/tools/cmd/goimports@latest
goimports -w .

# Optional: Run linter (golangci-lint)
# Install: https://golangci-lint.run/usage/install/
golangci-lint run
```

### 3. Update Documentation

- ✅ Update `README.md` with installation instructions
- ✅ Add examples and usage documentation
- ✅ Document all configuration options
- ✅ Add contribution guidelines

### 4. Version Management

The project uses semantic versioning (v1.0.0, v1.1.0, etc.). Tags should follow:
- **vMAJOR.MINOR.PATCH** format (e.g., `v1.0.0`)
- Major: Breaking changes
- Minor: New features (backward compatible)
- Patch: Bug fixes

---

## Local Build and Test

### Build for Your Platform

```bash
# Build for current platform
make build

# Binary will be in bin/githelper
./bin/githelper --help
```

### Cross-Platform Builds

```bash
# Build for multiple platforms manually
GOOS=linux GOARCH=amd64 go build -o bin/githelper-linux-amd64
GOOS=darwin GOARCH=amd64 go build -o bin/githelper-darwin-amd64
GOOS=darwin GOARCH=arm64 go build -o bin/githelper-darwin-arm64
GOOS=windows GOARCH=amd64 go build -o bin/githelper-windows-amd64.exe
```

### Test Installation

```bash
# Install locally
make install

# Verify it's in PATH
which githelper
githelper version
```

---

## Setting Up Automated Releases

### Step 1: Create GitHub Actions Workflow

The `.github/workflows/release.yml` file has been created. This workflow will:
- Run tests on push/PR
- Build binaries for multiple platforms
- Create releases when you push a git tag

### Step 2: Configure Goreleaser

The `.goreleaser.yml` file has been created. It will:
- Build binaries for Linux, macOS (Intel & Apple Silicon), and Windows
- Create checksums for verification
- Generate shell completions
- Upload to GitHub Releases

### Step 3: Add GitHub Secrets (if needed)

If you need to access private resources or external APIs during build:
1. Go to your repository → Settings → Secrets and variables → Actions
2. Add required secrets (e.g., `GITHUB_TOKEN` is automatically provided)

---

## Creating Your First Release

### Option A: Automated Release (Recommended)

1. **Commit all changes:**
   ```bash
   git add .
   git commit -m "chore: prepare for v1.0.0 release"
   ```

2. **Create and push a git tag:**
   ```bash
   # Create annotated tag
   git tag -a v1.0.0 -m "Release v1.0.0"
   
   # Push tag to GitHub
   git push origin v1.0.0
   ```

3. **GitHub Actions will automatically:**
   - Build binaries for all platforms
   - Create a GitHub Release
   - Upload all artifacts
   - Generate release notes

4. **Verify the release:**
   - Go to https://github.com/EndlessUphill/git-helper/releases
   - Check that binaries are uploaded
   - Edit release notes if needed

### Option B: Manual Release

1. **Build locally using Goreleaser:**
   ```bash
   # Install goreleaser (one-time)
   go install github.com/goreleaser/goreleaser@latest
   
   # Dry run to test
   goreleaser release --snapshot --skip-publish
   
   # Create actual release (requires GITHUB_TOKEN)
   export GITHUB_TOKEN=your_token_here
   goreleaser release
   ```

2. **Or build manually and upload:**
   ```bash
   # Build all platforms
   make build-all
   
   # Manually create release on GitHub and upload binaries
   ```

---

## Distribution Methods

### 1. GitHub Releases (Primary)

- ✅ Already configured via Goreleaser
- ✅ Binaries are automatically uploaded
- ✅ Users can download from release page

### 2. Homebrew (macOS/Linux)

To distribute via Homebrew:

1. **Create a formula file** (`Formula/githelper.rb`):
   ```ruby
   class Githelper < Formula
     desc "A CLI tool to simplify complex GitHub workflows"
     homepage "https://github.com/EndlessUphill/git-helper"
     url "https://github.com/EndlessUphill/git-helper/archive/v1.0.0.tar.gz"
     sha256 "..." # Get from release
     license "MIT"
   
     depends_on "go" => :build
   
     def install
       system "make", "build"
       bin.install "bin/githelper"
     end
   
     test do
       system "#{bin}/githelper", "version"
     end
   end
   ```

2. **Or use Homebrew tap:**
   ```bash
   # Create a separate tap repository
   # Follow: https://docs.brew.sh/How-to-Create-and-Maintain-a-Tap
 ````

### 3. Go Install

Users can install directly:
```bash
go install github.com/EndlessUphill/git-helper@latest
```

Note: Ensure your module path matches your GitHub repository.

### 4. Package Managers

Consider creating packages for:
- **Snap** (Linux)
- **AUR** (Arch Linux)
- **Chocolatey** (Windows)

---

## Post-Publishing Tasks

### 1. Update README.md

Add installation instructions:

```markdown
## Installation

### Using Go Install
```bash
go install github.com/EndlessUphill/git-helper@latest
```

### Download Binary
Download the latest release from [GitHub Releases](https://github.com/EndlessUphill/git-helper/releases)

### From Source
```bash
git clone https://github.com/EndlessUphill/git-helper.git
cd git-helper
make install
```
```

### 2. Create Release Notes

For each release, document:
- New features
- Bug fixes
- Breaking changes
- Migration guide (if needed)

Update `CHANGELOG.md` with release notes.

### 3. Announce the Release

- Post on GitHub Discussions
- Update social media
- Notify early users/testers

### 4. Monitor Issues

- Watch for bug reports
- Respond to questions
- Track usage patterns

---

## Continuous Integration Workflow

The GitHub Actions workflow (`.github/workflows/release.yml`) runs:

- **On every push/PR:** Runs tests
- **On tag push:** Creates release with binaries

### Manual Workflow Trigger

You can also trigger workflows manually from GitHub Actions tab.

---

## Troubleshooting

### Build Fails

1. Check Go version: `go version` (need 1.24+)
2. Check dependencies: `go mod tidy`
3. Check tests: `make test`

### Release Fails

1. Verify GitHub token has correct permissions
2. Check that tag format is correct (`v1.0.0`, not `1.0.0`)
3. Review GitHub Actions logs

### Binaries Not Generated

1. Check `.goreleaser.yml` configuration
2. Verify `go.mod` module path matches GitHub repo
3. Ensure all build tags are correct

---

## Best Practices

1. **Version Tags:**
   - Always use semantic versioning
   - Create annotated tags: `git tag -a v1.0.0 -m "Release v1.0.0"`
   - Push tags: `git push origin v1.0.0`

2. **Release Notes:**
   - Write clear, user-friendly release notes
   - Highlight breaking changes prominently
   - Link to documentation

3. **Testing:**
   - Test on multiple platforms before release
   - Test installation process
   - Verify all commands work

4. **Security:**
   - Don't commit secrets or tokens
   - Use GitHub Secrets for sensitive data
   - Sign releases if possible (GPG)

---

## Quick Reference Commands

```bash
# Full release process
git add .
git commit -m "chore: prepare for v1.0.0"
git tag -a v1.0.0 -m "Release v1.0.0"
git push origin main
git push origin v1.0.0

# Local testing
make test
make build
./bin/githelper version

# Check release artifacts
gh release view v1.0.0  # If you have GitHub CLI
```

---

## Next Steps

1. ✅ Review and customize `.goreleaser.yml` for your needs
2. ✅ Review `.github/workflows/release.yml` workflow
3. ✅ Test the release process with a pre-release tag (`v0.1.0`)
4. ✅ Create your first official release (`v1.0.0`)
5. ✅ Update README with installation instructions
6. ✅ Share your tool with the community!

---

## Additional Resources

- [Go Release Guide](https://go.dev/doc/modules/release-workflow)
- [Goreleaser Documentation](https://goreleaser.com/)
- [GitHub Actions Documentation](https://docs.github.com/en/actions)
- [Semantic Versioning](https://semver.org/)
- [Go Modules](https://go.dev/blog/using-go-modules)

