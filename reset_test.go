//go:build testing

package slush

import (
	"context"
	"errors"
	"testing"
)

func TestResetClearsServices(t *testing.T) {
	Reset()
	defer Reset()

	key := Start()
	Register[testDatabase](key, mockDB{name: "test"})

	// Verify service exists
	_, err := Use[testDatabase](context.Background())
	if err != nil {
		t.Fatalf("service should exist: %v", err)
	}

	Reset()

	// Verify service is gone
	_, err = Use[testDatabase](context.Background())
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("expected ErrNotFound after Reset, got %v", err)
	}
}

func TestResetAllowsRestartingRegistry(t *testing.T) {
	Reset()
	defer Reset()

	// First start
	key1 := Start()
	Register[testDatabase](key1, mockDB{name: "first"})

	Reset()

	// Second start should work
	key2 := Start()
	Register[testDatabase](key2, mockDB{name: "second"})

	db, err := Use[testDatabase](context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if db.Query() != "second" {
		t.Errorf("expected 'second', got %q", db.Query())
	}
}

func TestResetClearsFrozenState(t *testing.T) {
	Reset()
	defer Reset()

	key := Start()
	Freeze(key)

	Reset()

	// Should be able to start and register again
	newKey := Start()
	Register[testDatabase](newKey, mockDB{name: "after-freeze"})

	_, err := Use[testDatabase](context.Background())
	if err != nil {
		t.Errorf("should be able to use service after reset: %v", err)
	}
}

func TestResetInvalidatesOldKey(t *testing.T) {
	Reset()
	defer Reset()

	oldKey := Start()

	Reset()

	_ = Start() // new key

	defer func() {
		if r := recover(); r == nil {
			t.Error("expected panic when using old key after Reset")
		}
	}()

	Register[testDatabase](oldKey, mockDB{})
}

func TestUnregisterRemovesService(t *testing.T) {
	Reset()
	defer Reset()

	key := Start()
	Register[testDatabase](key, mockDB{name: "db"})
	Register[testMailer](key, mockMailer{})

	Unregister[testDatabase]()

	// testDatabase should be gone
	_, err := Use[testDatabase](context.Background())
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("expected ErrNotFound for unregistered service, got %v", err)
	}

	// testMailer should still exist
	_, err = Use[testMailer](context.Background())
	if err != nil {
		t.Errorf("testMailer should still exist: %v", err)
	}
}

func TestUnregisterNonexistentServiceIsNoop(_ *testing.T) {
	Reset()
	defer Reset()

	_ = Start()

	// Should not panic
	Unregister[testDatabase]()
}
