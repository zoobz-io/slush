# Testing

This directory contains test infrastructure for slush.

## Structure

```
testing/
├── README.md           # This file
├── helpers.go          # Domain-specific test helpers
├── helpers_test.go     # Tests for the helpers themselves
├── integration/        # Integration tests
│   └── README.md
└── benchmarks/         # Performance benchmarks
    └── README.md
```

## Running Tests

```bash
make test              # All tests with race detector
make test-unit         # Unit tests only (short mode)
make test-integration  # Integration tests
make test-bench        # Benchmarks
make coverage          # Generate coverage report
```

## Writing Tests

### Unit Tests

Place unit tests alongside the code they test:

```
slush.go      → slush_test.go
registry.go   → registry_test.go
```

### Test Helpers

Use helpers from this package for common operations:

```go
import "github.com/zoobzio/slush/testing"

func TestSomething(t *testing.T) {
    testing.ResetRegistry(t)  // Clean state
    // ...
}
```

### Integration Tests

Place in `testing/integration/`. These may have external dependencies.

### Benchmarks

Place in `testing/benchmarks/`. Follow Go benchmark conventions.
