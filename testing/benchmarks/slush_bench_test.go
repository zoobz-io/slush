//go:build testing

package benchmarks

import (
	"context"
	"testing"

	"github.com/zoobz-io/slush"
)

type benchService interface {
	Do()
}

type benchImpl struct{}

func (benchImpl) Do() {}

func BenchmarkRegister(b *testing.B) {
	for i := 0; i < b.N; i++ {
		slush.Reset()
		key := slush.Start()
		slush.Register[benchService](key, benchImpl{})
	}
}

func BenchmarkUse(b *testing.B) {
	slush.Reset()
	key := slush.Start()
	slush.Register[benchService](key, benchImpl{})
	ctx := context.Background()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = slush.Use[benchService](ctx)
	}
}

func BenchmarkUseWithGuard(b *testing.B) {
	slush.Reset()
	key := slush.Start()
	slush.Register[benchService](key, benchImpl{}).
		Guard(func(_ context.Context) error { return nil })
	ctx := context.Background()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = slush.Use[benchService](ctx)
	}
}

func BenchmarkUseWithMultipleGuards(b *testing.B) {
	slush.Reset()
	key := slush.Start()
	slush.Register[benchService](key, benchImpl{}).
		Guard(func(_ context.Context) error { return nil }).
		Guard(func(_ context.Context) error { return nil }).
		Guard(func(_ context.Context) error { return nil })
	ctx := context.Background()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = slush.Use[benchService](ctx)
	}
}

func BenchmarkConcurrentUse(b *testing.B) {
	slush.Reset()
	key := slush.Start()
	slush.Register[benchService](key, benchImpl{})
	ctx := context.Background()

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			_, _ = slush.Use[benchService](ctx)
		}
	})
}
