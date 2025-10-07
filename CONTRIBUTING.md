# Contributing to aap-insight

Thank you for contributing to aap-insight! This document provides guidelines for development and contribution.

## Development Setup

### Prerequisites

- Go 1.22 or later
- Git

### Setting Up Your Development Environment

1. Clone the repository:
   ```bash
   git clone https://github.com/castawayegr/aap-insight
   cd aap-insight
   ```

2. Install development tools:
   ```bash
   ./scripts/install-dev-tools.sh
   ```

3. Verify setup:
   ```bash
   make test
   make lint
   ```

## Pre-commit Hook

This repository includes a pre-commit hook that runs automatically before each commit. The hook:

- Checks code formatting with `go fmt`
- Runs `go vet` for static analysis
- Executes all tests
- Verifies Go modules
- Runs linting (if golangci-lint is installed)
- Runs security checks (if gosec is installed)

### Pre-commit Hook Location

The pre-commit hook is located at `.git/hooks/pre-commit` and is automatically executable.

### Bypassing the Pre-commit Hook

In exceptional cases, you can bypass the pre-commit hook with:
```bash
git commit --no-verify -m "your message"
```

**Note:** Use this sparingly and ensure CI checks pass.

## Development Workflow

### Running Tests

```bash
# Run all tests
make test

# Run tests with coverage
make test-coverage

# Run specific package tests
go test ./pkg/analysis/...
go test ./pkg/extraction/...
go test ./pkg/grouping/...
```

### Code Quality Checks

```bash
# Format code
go fmt ./...

# Run linting
make lint

# Run security checks
make sec

# Run all quality checks
make quality
```

### Building

```bash
# Build for current platform
make build

# Build for all supported platforms
make build-all

# Create release build
make release
```

## Code Style Guidelines

- Follow standard Go formatting (`go fmt`)
- Write meaningful commit messages
- Add tests for new functionality
- Document exported functions and types
- Keep functions focused and small
- Use meaningful variable and function names

## Testing Guidelines

- Write unit tests for all new functionality
- Include table-driven tests for multiple scenarios
- Test error conditions and edge cases
- Add benchmarks for performance-critical code
- Ensure tests are deterministic and don't depend on external resources

## Commit Message Format

Use conventional commit format:

```
type(scope): description

[optional body]

[optional footer]
```

Types:
- `feat`: New feature
- `fix`: Bug fix
- `docs`: Documentation changes
- `style`: Code style changes (formatting, etc.)
- `refactor`: Code refactoring
- `test`: Adding or updating tests
- `chore`: Maintenance tasks

Examples:
```
feat(analysis): add support for custom rule patterns
feat(extraction): add traceback frequency filtering
fix(rules): handle malformed YAML configurations
docs: update installation instructions
test(grouping): add tests for job ID grouping
```

## Pull Request Process

1. Fork the repository
2. Create a feature branch from `main`
3. Make your changes following the guidelines above
4. Ensure all tests pass and code is properly formatted
5. Update documentation if needed
6. Submit a pull request with a clear description

## Continuous Integration

The project uses GitHub Actions for CI/CD:

- **CI Pipeline** (`.github/workflows/ci.yml`):
  - Tests with Go 1.22
  - Linting with golangci-lint (v1.60.3)
  - Unit tests with coverage reporting
  - Code coverage uploaded to Codecov

All pull requests must pass CI checks before merging.

## Getting Help

- Check existing issues and discussions
- Create a new issue for bugs or feature requests
- Ask questions in discussions or issues

## License

By contributing, you agree that your contributions will be licensed under the same license as the project.