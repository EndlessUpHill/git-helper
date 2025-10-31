.PHONY: build install clean test fmt vet lint build-all release-check release-tag help

# Binary name
BINARY_NAME=githelper

# Build directory
BUILD_DIR=bin

# Go build flags
BUILD_FLAGS=-v -ldflags "-X github.com/EndlessUphill/git-helper/internal/version.Version=${VERSION} \
                        -X github.com/EndlessUphill/git-helper/internal/version.CommitHash=${COMMIT_HASH} \
                        -X github.com/EndlessUphill/git-helper/internal/version.BuildDate=${BUILD_DATE}"

# Installation directory (usually in PATH)
INSTALL_DIR=$(HOME)/.local/bin

# Version information
VERSION=$(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
COMMIT_HASH=$(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")
BUILD_DATE=$(shell date -u '+%Y-%m-%d_%H:%M:%S')

help: ## Show this help message
	@echo 'Usage: make [target]'
	@echo ''
	@echo 'Available targets:'
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-15s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

build: ## Build the binary for current platform
	@echo "Building $(BINARY_NAME)..."
	@echo "Version: $(VERSION)"
	@echo "Commit: $(COMMIT_HASH)"
	@echo "Build Date: $(BUILD_DATE)"
	@mkdir -p $(BUILD_DIR)
	@go build $(BUILD_FLAGS) -o $(BUILD_DIR)/$(BINARY_NAME)
	@echo "Build complete: $(BUILD_DIR)/$(BINARY_NAME)"

build-all: ## Build binaries for all supported platforms
	@echo "Building for all platforms..."
	@mkdir -p $(BUILD_DIR)
	@echo "Building Linux AMD64..."
	@GOOS=linux GOARCH=amd64 go build $(BUILD_FLAGS) -o $(BUILD_DIR)/$(BINARY_NAME)-linux-amd64
	@echo "Building Linux ARM64..."
	@GOOS=linux GOARCH=arm64 go build $(BUILD_FLAGS) -o $(BUILD_DIR)/$(BINARY_NAME)-linux-arm64
	@echo "Building macOS AMD64..."
	@GOOS=darwin GOARCH=amd64 go build $(BUILD_FLAGS) -o $(BUILD_DIR)/$(BINARY_NAME)-darwin-amd64
	@echo "Building macOS ARM64..."
	@GOOS=darwin GOARCH=arm64 go build $(BUILD_FLAGS) -o $(BUILD_DIR)/$(BINARY_NAME)-darwin-arm64
	@echo "Building Windows AMD64..."
	@GOOS=windows GOARCH=amd64 go build $(BUILD_FLAGS) -o $(BUILD_DIR)/$(BINARY_NAME)-windows-amd64.exe
	@echo "Build complete. Binaries are in $(BUILD_DIR)/"

install: build ## Build and install to local bin directory
	@echo "Installing $(BINARY_NAME) to $(INSTALL_DIR)..."
	@mkdir -p $(INSTALL_DIR)
	@cp $(BUILD_DIR)/$(BINARY_NAME) $(INSTALL_DIR)
	@echo "Installation complete. Make sure $(INSTALL_DIR) is in your PATH"

clean: ## Remove build artifacts
	@echo "Cleaning..."
	@rm -rf $(BUILD_DIR)
	@rm -rf dist
	@echo "Clean complete"

test: ## Run tests
	@echo "Running tests..."
	@go test ./... -v

test-coverage: ## Run tests with coverage
	@echo "Running tests with coverage..."
	@go test ./... -v -coverprofile=coverage.out
	@go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

fmt: ## Format code
	@echo "Formatting code..."
	@go fmt ./...
	@echo "Formatting complete"

vet: ## Run go vet
	@echo "Running go vet..."
	@go vet ./...
	@echo "Vet complete"

lint: fmt vet ## Run linter checks
	@echo "Linting complete"

release-check: lint test ## Run all checks before release
	@echo "Release checks complete"
	@echo "Current version: $(VERSION)"
	@echo "Commit hash: $(COMMIT_HASH)"

release-tag: ## Create and push a release tag (usage: make release-tag VERSION=v1.0.0)
	@if [ -z "$(VERSION)" ]; then \
		echo "Error: VERSION is required. Usage: make release-tag VERSION=v1.0.0"; \
		exit 1; \
	fi
	@echo "Creating release tag $(VERSION)..."
	@git tag -a $(VERSION) -m "Release $(VERSION)"
	@echo "Tag created. Push with: git push origin $(VERSION)"

# Documentation targets
docs-install: ## Install documentation dependencies
	@echo "Installing documentation dependencies..."
	@pip install -r docs/requirements.txt
	@echo "Documentation dependencies installed"

docs-serve: ## Serve documentation locally (requires docs-install)
	@echo "Starting documentation server..."
	@mkdocs serve

docs-build: ## Build documentation site
	@echo "Building documentation..."
	@mkdocs build
	@echo "Documentation built in site/ directory"

docs-deploy: ## Deploy documentation to GitHub Pages (requires docs-install)
	@echo "Deploying documentation to GitHub Pages..."
	@mkdocs gh-deploy
	@echo "Documentation deployed" 