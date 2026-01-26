package slush

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"sync"
	"testing"
)

// Test interfaces.
type (
	testDatabase interface {
		Query() string
	}
	testMailer interface {
		Send() error
	}
)

// Mock implementations.
type mockDB struct{ name string }

func (m mockDB) Query() string { return m.name }

type mockMailer struct{}

func (m mockMailer) Send() error { return nil }

func TestRegisterAndUse(t *testing.T) {
	Reset()
	defer Reset()

	db := mockDB{name: "test-db"}
	Register[testDatabase](db)

	ctx := context.Background()
	got, err := Use[testDatabase](ctx)
	if err != nil {
		t.Fatalf("Use returned error: %v", err)
	}
	if got.Query() != "test-db" {
		t.Errorf("expected query 'test-db', got %q", got.Query())
	}
}

func TestUseNotFound(t *testing.T) {
	Reset()
	defer Reset()

	ctx := context.Background()
	_, err := Use[testDatabase](ctx)
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}

func TestGuardAllowsAccess(t *testing.T) {
	Reset()
	defer Reset()

	Register[testDatabase](mockDB{}).
		Guard(func(_ context.Context) error { return nil })

	ctx := context.Background()
	_, err := Use[testDatabase](ctx)
	if err != nil {
		t.Errorf("expected access, got error: %v", err)
	}
}

func TestGuardDeniesAccess(t *testing.T) {
	Reset()
	defer Reset()

	guardErr := errors.New("no permission")
	Register[testDatabase](mockDB{}).
		Guard(func(_ context.Context) error { return guardErr })

	ctx := context.Background()
	_, err := Use[testDatabase](ctx)
	if !errors.Is(err, ErrAccessDenied) {
		t.Errorf("expected ErrAccessDenied, got %v", err)
	}
	if !errors.Is(err, guardErr) {
		t.Errorf("expected joined guard error, got %v", err)
	}
}

func TestMultipleGuardsEvaluatedInOrder(t *testing.T) {
	Reset()
	defer Reset()

	var order []int
	Register[testDatabase](mockDB{}).
		Guard(func(_ context.Context) error {
			order = append(order, 1)
			return nil
		}).
		Guard(func(_ context.Context) error {
			order = append(order, 2)
			return nil
		}).
		Guard(func(_ context.Context) error {
			order = append(order, 3)
			return nil
		})

	ctx := context.Background()
	_, err := Use[testDatabase](ctx)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(order) != 3 || order[0] != 1 || order[1] != 2 || order[2] != 3 {
		t.Errorf("guards not evaluated in order: %v", order)
	}
}

func TestGuardChainStopsOnFirstError(t *testing.T) {
	Reset()
	defer Reset()

	var called []int
	Register[testDatabase](mockDB{}).
		Guard(func(_ context.Context) error {
			called = append(called, 1)
			return nil
		}).
		Guard(func(_ context.Context) error {
			called = append(called, 2)
			return errors.New("denied")
		}).
		Guard(func(_ context.Context) error {
			called = append(called, 3)
			return nil
		})

	ctx := context.Background()
	_, _ = Use[testDatabase](ctx)

	if len(called) != 2 || called[0] != 1 || called[1] != 2 {
		t.Errorf("expected guards 1,2 called, got %v", called)
	}
}

func TestMustUsePanicsOnError(t *testing.T) {
	Reset()
	defer Reset()

	defer func() {
		if r := recover(); r == nil {
			t.Error("expected panic, got none")
		}
	}()

	MustUse[testDatabase](context.Background())
}

func TestUnregister(t *testing.T) {
	Reset()
	defer Reset()

	Register[testDatabase](mockDB{})
	Unregister[testDatabase]()

	_, err := Use[testDatabase](context.Background())
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("expected ErrNotFound after unregister, got %v", err)
	}
}

func TestMultipleServiceTypes(t *testing.T) {
	Reset()
	defer Reset()

	Register[testDatabase](mockDB{name: "db"})
	Register[testMailer](mockMailer{})

	ctx := context.Background()

	db, err := Use[testDatabase](ctx)
	if err != nil {
		t.Fatalf("database: %v", err)
	}
	if db.Query() != "db" {
		t.Errorf("wrong database")
	}

	_, err = Use[testMailer](ctx)
	if err != nil {
		t.Fatalf("mailer: %v", err)
	}
}

func TestRegisterOverwrites(t *testing.T) {
	Reset()
	defer Reset()

	Register[testDatabase](mockDB{name: "first"})
	Register[testDatabase](mockDB{name: "second"})

	db, err := Use[testDatabase](context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if db.Query() != "second" {
		t.Errorf("expected second registration to overwrite, got %q", db.Query())
	}
}

func TestServices(t *testing.T) {
	Reset()
	defer Reset()

	Register[testDatabase](mockDB{name: "db"}).
		Guard(func(_ context.Context) error { return nil }).
		Guard(func(_ context.Context) error { return nil })
	Register[testMailer](mockMailer{})

	svcs := Services()
	if len(svcs) != 2 {
		t.Fatalf("expected 2 services, got %d", len(svcs))
	}

	// Find the database service by interface FQDN.
	var dbInfo *ServiceInfo
	for i := range svcs {
		if strings.HasSuffix(svcs[i].Interface, "testDatabase") {
			dbInfo = &svcs[i]
			break
		}
	}
	if dbInfo == nil {
		t.Fatal("database service not found in Services()")
	}
	if dbInfo.GuardCount != 2 {
		t.Errorf("expected 2 guards, got %d", dbInfo.GuardCount)
	}
	if dbInfo.Impl != "github.com/zoobzio/slush.mockDB" {
		t.Errorf("unexpected impl FQDN: %s", dbInfo.Impl)
	}
}

func TestFqdnFromType(t *testing.T) {
	tests := []struct {
		name     string
		input    any
		expected string
	}{
		{"struct", mockDB{}, "github.com/zoobzio/slush.mockDB"},
		{"pointer", &mockDB{}, "github.com/zoobzio/slush.mockDB"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := fqdnFromType(reflect.TypeOf(tt.input))
			if got != tt.expected {
				t.Errorf("fqdnFromType() = %q, want %q", got, tt.expected)
			}
		})
	}
}

func TestConcurrentGuardAndUse(t *testing.T) {
	Reset()
	defer Reset()

	h := Register[testDatabase](mockDB{})
	ctx := context.Background()

	var wg sync.WaitGroup

	// Concurrent Use calls
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 100; j++ {
				_, _ = Use[testDatabase](ctx)
			}
		}()
	}

	// Concurrent Guard additions
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			h.Guard(func(_ context.Context) error { return nil })
		}()
	}

	wg.Wait()

	// Verify guards were added.
	if h.h.guardCount() != 10 {
		t.Errorf("expected 10 guards, got %d", h.h.guardCount())
	}
}
