//go:build testing

// Package testing provides test helpers for slush.
package testing

import (
	"context"
	"testing"

	"github.com/zoobz-io/slush"
)

// ResetRegistry clears all registered services and guards.
// Call at the start of tests to ensure clean state.
func ResetRegistry(t *testing.T) {
	t.Helper()
	slush.Reset()
	t.Cleanup(slush.Reset)
}

// StartRegistry resets and starts the registry, returning a key for registration.
// Registers cleanup to reset after test completes.
func StartRegistry(t *testing.T) slush.Key {
	t.Helper()
	slush.Reset()
	t.Cleanup(slush.Reset)
	return slush.Start()
}

// AllowAllGuard returns a guard that always permits access.
func AllowAllGuard() slush.Guard {
	return func(_ context.Context) error {
		return nil
	}
}

// DenyAllGuard returns a guard that always denies access.
func DenyAllGuard() slush.Guard {
	return func(_ context.Context) error {
		return slush.ErrAccessDenied
	}
}

// CountingGuard returns a guard that counts invocations.
func CountingGuard(count *int) slush.Guard {
	return func(_ context.Context) error {
		*count++
		return nil
	}
}
