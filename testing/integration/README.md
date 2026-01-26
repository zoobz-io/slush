# Integration Tests

Integration tests for slush that may involve external dependencies or more complex scenarios.

## Running

```bash
make test-integration
```

## Writing Integration Tests

Integration tests should:

1. Test interactions between slush and external systems (sentinel, capitan)
2. Verify behaviour under realistic conditions
3. Use build tags if they require specific infrastructure

Example:

```go
//go:build integration

package integration

import (
    "testing"
    "context"

    "github.com/zoobzio/slush"
    slushtesting "github.com/zoobzio/slush/testing"
)

func TestServiceRegistrationWithSentinel(t *testing.T) {
    slushtesting.ResetRegistry(t)
    // ...
}
```
