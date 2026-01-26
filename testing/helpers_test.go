//go:build testing

package testing

import (
	"context"
	"testing"

	"github.com/zoobzio/slush"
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
	slush.Register[testService](struct{}{})

	// Reset should clear it
	ResetRegistry(t)

	// Service should not be found
	_, err := slush.Use[testService](context.Background())
	if err != slush.ErrNotFound {
		t.Errorf("expected ErrNotFound after reset, got %v", err)
	}
}
