# Benchmarks

Performance benchmarks for slush.

## Running

```bash
make test-bench
```

## Key Benchmarks

| Benchmark | Description |
|-----------|-------------|
| BenchmarkRegister | Service registration overhead |
| BenchmarkUse | Service lookup performance |
| BenchmarkUseWithGuards | Lookup with guard chain |
| BenchmarkConcurrentUse | Parallel lookup contention |

## Writing Benchmarks

Follow Go benchmark conventions:

```go
//go:build testing

package benchmarks

import (
    "context"
    "testing"

    "github.com/zoobzio/slush"
)

func BenchmarkUse(b *testing.B) {
    type svc interface{}
    slush.Register[svc](struct{}{})
    ctx := context.Background()

    b.ResetTimer()
    for i := 0; i < b.N; i++ {
        _, _ = slush.Use[svc](ctx)
    }
}
```
