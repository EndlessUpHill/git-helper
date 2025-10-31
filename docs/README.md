# GitHelper Documentation

This directory contains the source files for the GitHelper documentation website.

## Quick Start

### Install Dependencies

```bash
make docs-install
# or
pip install -r docs/requirements.txt
```

### Serve Locally

```bash
make docs-serve
# or
mkdocs serve
```

Then open http://127.0.0.1:8000 in your browser.

### Build Documentation

```bash
make docs-build
# or
mkdocs build
```

The static site will be generated in the `site/` directory.

### Deploy to GitHub Pages

```bash
make docs-deploy
# or
mkdocs gh-deploy
```

## Structure

- `index.md` - Homepage
- `getting-started/` - Installation and setup guides
- `commands/` - Command documentation
  - `git/` - Git operation commands
  - `github/` - GitHub API commands
- `features/` - Feature documentation
- `development/` - Development guides
- `reference/` - Reference material
- `faq.md` - Frequently asked questions

## Writing Documentation

See [DOCUMENTATION_STANDARDS.md](DOCUMENTATION_STANDARDS.md) for guidelines on writing documentation.

## Configuration

The documentation is configured in `mkdocs.yml` at the repository root.

## Tools Used

- [MkDocs](https://www.mkdocs.org/) - Documentation generator
- [Material for MkDocs](https://squidfunk.github.io/mkdocs-material/) - Theme
- [pymdown-extensions](https://facelessuser.github.io/pymdown-extensions/) - Markdown extensions

## Contributing

When adding or updating documentation:

1. Follow the [documentation standards](DOCUMENTATION_STANDARDS.md)
2. Test locally with `mkdocs serve`
3. Build to check for errors: `mkdocs build --strict`
4. Submit a pull request

## Resources

- [MkDocs User Guide](https://www.mkdocs.org/user-guide/)
- [Material for MkDocs Reference](https://squidfunk.github.io/mkdocs-material/reference/)
- [Markdown Guide](https://www.markdownguide.org/)

