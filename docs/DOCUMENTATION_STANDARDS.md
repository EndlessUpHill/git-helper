# Documentation Standards

This document outlines the standards and best practices for GitHelper documentation.

## Overview

GitHelper uses [MkDocs](https://www.mkdocs.org/) with the [Material](https://squidfunk.github.io/mkdocs-material/) theme to generate a modern, accessible documentation website.

## Structure

### Directory Organization

```
docs/
├── index.md                    # Homepage
├── getting-started/           # Getting started guides
│   ├── installation.md
│   ├── configuration.md
│   └── quick-start.md
├── commands/                   # Command documentation
│   ├── index.md
│   ├── git/                   # Git commands
│   └── github/                # GitHub commands
├── features/                   # Feature documentation
├── development/                # Development guides
├── reference/                  # Reference material
└── faq.md                     # Frequently asked questions
```

## Writing Standards

### Markdown Format

- Use standard Markdown syntax
- Follow the [Material for MkDocs](https://squidindocs-material/) formatting guidelines
- Use fenced code blocks with language identifiers
- Include examples in code blocks

### Code Examples

```markdown
```bash
githelper status
```
```

Always:
- Use appropriate language tags (`bash`, `yaml`, `json`, etc.)
- Make examples executable/copyable
- Show both simple and advanced usage
- Include expected output when helpful

### Admonitions

Use Material's admonition blocks for important information:

```markdown
!!! tip "Pro Tip"
    Use `--debug` to see detailed information.

!!! warning "Warning"
    This operation cannot be undone.

!!! note "Note"
    This feature requires a GitHub token.
```

### Links

- Use relative links for internal documentation
- Use descriptive link text
- Link to related sections
- Keep links up to date

### Headings

- Use proper heading hierarchy (H1 → H2 → H3)
- Use descriptive headings
- Keep headings concise
- Use title case for headings

## Content Standards

### Command Documentation

Each command page should include:

1. **Overview** - What the command does
2. **Usage** - Basic syntax
3. **Options** - Available flags and options
4. **Examples** - Common use cases
5. **Use Cases** - When to use this command
6. **Related Commands** - Links to related commands

### Example Structure

```markdown
# Command Name

Brief description of what the command does.

## Usage

```bash
githelper command [options] [arguments]
```

## Options

| Option | Description |
|--------|-------------|
| `--flag` | Description of flag |

## Examples

### Basic Usage

```bash
githelper command
```

### Advanced Usage

```bash
githelper command --flag value
```

## Use Cases

- When you need to...
- For situations where...

## Related Commands

- [Related Command](link.md)
```

## Accessibility

### Images

- Always include alt text
- Use descriptive filenames
- Optimize images for web

### Code Blocks

- Use syntax highlighting
- Keep lines readable (wrap if needed)
- Include comments for complex examples

### Color Contrast

- Material theme handles contrast automatically
- Avoid relying solely on color for information

## SEO and Metadata

### Page Titles

- Use descriptive titles
- Include keywords naturally
- Keep titles concise

### Descriptions

- Write clear meta descriptions
- Include main keywords
- Keep under 160 characters

## Versioning

- Document version-specific features
- Note deprecations
- Include migration guides

## Testing

Before submitting documentation:

1. Build locally: `mkdocs build`
2. Serve locally: `mkdocs serve`
3. Check links: `mkdocs build --strict`
4. Review formatting
5. Test code examples

## Review Checklist

- [ ] Content is accurate and up to date
- [ ] Code examples are tested
- [ ] Links work correctly
- [ ] Images have alt text
- [ ] Formatting is consistent
- [ ] No typos or grammar errors
- [ ] Examples are relevant
- [ ] Related commands are linked

## Resources

- [MkDocs Documentation](https://www.mkdocs.org/)
- [Material for MkDocs](https://squidfunk.github.io/mkdocs-material/)
- [Markdown Guide](https://www.markdownguide.org/)
- [Writing Documentation](https://www.writethedocs.org/guide/)

## Contributing

When contributing documentation:

1. Follow these standards
2. Test locally before submitting
3. Update related pages if needed
4. Add to navigation if creating new sections
5. Include examples
6. Keep language clear and concise

