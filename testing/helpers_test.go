//go:build testing

package testing

import (
	"context"
	"errors"
	"testing"

	"github.com/zoobz-io/slush"
)

func TestAllowAllGuard(t *testing.T) {
	guard := AllowAllGuard()
	err := guard(context.Background())
	if err != nil {
		t.Errorf("AllowAllGuard returned error: %v", err)
	}
}

func TestDenyAllGuard(t *testing.T) {
	guard := DenyAllGuard()
	err := guard(context.Background())
	if err == nil {
		t.Error("DenyAllGuard should return error")
	}
}

func TestCountingGuard(t *testing.T) {
	var count int
	guard := CountingGuard(&count)

	ctx := context.Background()
	_ = guard(ctx)
	_ = guard(ctx)
	_ = guard(ctx)

	if count != 3 {
		t.Errorf("expected count 3, got %d", count)
	}
}

func TestResetRegistry(t *testing.T) {
	// Register something
	type testService interface{}
	slush.Reset()
	key := slush.Start()
	slush.Register[testService](key, struct{}{})

	// Reset should clear it
	ResetRegistry(t)

	// Service should not be found
	_, err := slush.Use[testService](context.Background())
	if !errors.Is(err, slush.ErrNotFound) {
		t.Errorf("expected ErrNotFound after reset, got %v", err)
	}
}

func TestStartRegistry(t *testing.T) {
	slush.Reset()

	key := StartRegistry(t)

	// Should be able to register with returned key
	type testService interface{}
	slush.Register[testService](key, struct{}{})

	// Service should be found
	_, err := slush.Use[testService](context.Background())
	if err != nil {
		t.Errorf("expected service to be found, got %v", err)
	}
}
