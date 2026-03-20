//go:build integration

package integration

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/zoobz-io/capitan"
	"github.com/zoobz-io/slush"
)

type testService interface {
	Name() string
}

type impl struct{ name string }

func (i impl) Name() string { return i.name }

// waitForEvent waits for an event on the channel with timeout.
func waitForEvent(t *testing.T, ch <-chan *capitan.Event) *capitan.Event {
	t.Helper()
	select {
	case e := <-ch:
		return e
	case <-time.After(100 * time.Millisecond):
		t.Fatal("timed out waiting for event")
		return nil
	}
}

func TestEmitsRegisteredEvent(t *testing.T) {
	slush.Reset()
	defer slush.Reset()

	ch := make(chan *capitan.Event, 1)
	listener := capitan.Hook(slush.SignalRegistered, func(_ context.Context, e *capitan.Event) {
		ch <- e
	})
	defer listener.Close()

	key := slush.Start()
	slush.Register[testService](key, impl{name: "test"})

	captured := waitForEvent(t, ch)

	iface, ok := slush.KeyInterface.From(captured)
	if !ok {
		t.Error("missing interface field")
	}
	if !strings.HasSuffix(iface, "testService") {
		t.Errorf("unexpected interface FQDN: %s", iface)
	}

	implFQDN, ok := slush.KeyImpl.From(captured)
	if !ok {
		t.Error("missing impl field")
	}
	if !strings.HasSuffix(implFQDN, "impl") {
		t.Errorf("unexpected impl FQDN: %s", implFQDN)
	}
}

func TestEmitsAccessedEvent(t *testing.T) {
	slush.Reset()
	defer slush.Reset()

	key := slush.Start()
	slush.Register[testService](key, impl{name: "accessed"})

	ch := make(chan *capitan.Event, 1)
	listener := capitan.Hook(slush.SignalAccessed, func(_ context.Context, e *capitan.Event) {
		ch <- e
	})
	defer listener.Close()

	_, err := slush.Use[testService](context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	captured := waitForEvent(t, ch)

	iface, ok := slush.KeyInterface.From(captured)
	if !ok || !strings.HasSuffix(iface, "testService") {
		t.Errorf("unexpected interface: %s", iface)
	}
}

func TestEmitsDeniedEvent(t *testing.T) {
	slush.Reset()
	defer slush.Reset()

	key := slush.Start()
	guardErr := errors.New("no permission")
	slush.Register[testService](key, impl{}).
		Guard(func(_ context.Context) error { return guardErr })

	ch := make(chan *capitan.Event, 1)
	listener := capitan.Hook(slush.SignalDenied, func(_ context.Context, e *capitan.Event) {
		ch <- e
	})
	defer listener.Close()

	_, err := slush.Use[testService](context.Background())
	if !errors.Is(err, slush.ErrAccessDenied) {
		t.Fatalf("expected ErrAccessDenied, got %v", err)
	}

	captured := waitForEvent(t, ch)

	errField, ok := slush.KeyError.From(captured)
	if !ok {
		t.Error("missing error field")
	}
	if errField != "no permission" {
		t.Errorf("unexpected error field: %s", errField)
	}
}

func TestEmitsNotFoundEvent(t *testing.T) {
	slush.Reset()
	defer slush.Reset()

	_ = slush.Start()

	ch := make(chan *capitan.Event, 1)
	listener := capitan.Hook(slush.SignalNotFound, func(_ context.Context, e *capitan.Event) {
		ch <- e
	})
	defer listener.Close()

	_, err := slush.Use[testService](context.Background())
	if !errors.Is(err, slush.ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}

	captured := waitForEvent(t, ch)

	iface, ok := slush.KeyInterface.From(captured)
	if !ok || !strings.HasSuffix(iface, "testService") {
		t.Errorf("unexpected interface: %s", iface)
	}
}
