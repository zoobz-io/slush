# Contributing to slush

Thank you for your interest in contributing to slush.

## Development Setup

```bash
# Clone the repository
git clone https://github.com/zoobzio/slush.git
cd slush

# Install development tools
make install-tools

# Install git hooks
make install-hooks

# Run checks
make check
```

## Available Commands

Run `make help` to see all available commands:

```bash
make help
```

## Workflow

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/my-feature`)
3. Make your changes
4. Run `make check` to ensure tests and linting pass
5. Commit your changes with a descriptive message
6. Push to your fork and submit a pull request

## Code Standards

- All code must pass `make lint`
- All code must have tests (`make test`)
- Coverage should not decrease significantly
- Follow existing code style and patterns

## Testing

```bash
make test          # Run all tests
make test-unit     # Run unit tests only
make coverage      # Generate coverage report
```

## Questions?

Open an issue for discussion before making large changes.
