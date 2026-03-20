// Package slush provides a guarded service locator with cryptographic access control.
//
// Services are registered by interface type and retrieved via context-aware lookups.
// Guards control access to services, enabling cryptographic validation through
// external packages like sctx.
//
// Basic usage:
//
//	// Register a service
//	slush.Register[Database](db).
//	    Guard(sctx.RequireClaim("db:access"))
//
//	// Retrieve in handler
//	db, err := slush.Use[Database](ctx)
package slush

import (
	"context"
	"errors"
	"reflect"
	"sync"

	"github.com/zoobz-io/capitan"
	"github.com/zoobz-io/sentinel"
)

// Sentinel errors.
var (
	ErrNotFound     = errors.New("slush: service not registered")
	ErrAccessDenied = errors.New("slush: access denied")
)

// Capitan signals for service lifecycle events.
var (
	SignalRegistered = capitan.NewSignal("slush.registered", "Service registered")
	SignalAccessed   = capitan.NewSignal("slush.accessed", "Service accessed")
	SignalDenied     = capitan.NewSignal("slush.denied", "Service access denied")
	SignalNotFound   = capitan.NewSignal("slush.not_found", "Service not found")
)

// Capitan keys for event fields.
var (
	KeyInterface = capitan.NewStringKey("interface")
	KeyImpl      = capitan.NewStringKey("impl")
	KeyError     = capitan.NewStringKey("error")
)

// Guard validates context before service access.
// Return nil to permit access, or an error to deny.
type Guard func(ctx context.Context) error

// ServiceInfo describes a registered service for enumeration.
type ServiceInfo struct {
	Interface  string            // Interface FQDN (the lookup key)
	Impl       string            // Implementation FQDN
	Metadata   sentinel.Metadata // Sentinel metadata from cache
	GuardCount int               // Number of guards configured
}

// --- Internal interface for type-erased storage ---

// service is the non-generic interface that handle[T] satisfies.
// Enables heterogeneous storage in the registry while preserving type safety internally.
type service interface {
	fqdns() (iface, impl string)
	guards() []Guard
	guardCount() int
}

// --- Key type for registration control ---

// Key grants the capability to register services.
// Only obtainable via Start(); the unexported inner pointer prevents forgery.
type Key struct {
	k *key
}

type key struct {
	id uint64 // ensures unique pointer addresses (zero-sized structs may share addresses)
}

var keyCounter uint64

// --- Internal storage ---

var (
	mu       sync.RWMutex
	services = make(map[reflect.Type]service)
	started  bool
	frozen   bool
	validKey *key
)

// --- Generic handle implementation ---

// handle stores a service implementation with its guards and metadata.
// Generic over T to preserve type safety; satisfies the service interface for storage.
//
//nolint:govet // fieldalignment: T's size varies, optimal order depends on instantiation.
type handle[T any] struct {
	g             []Guard
	interfaceFQDN string
	implFQDN      string
	impl          T
}

func (h *handle[T]) fqdns() (string, string) { return h.interfaceFQDN, h.implFQDN }
func (h *handle[T]) guards() []Guard         { return h.g }
func (h *handle[T]) guardCount() int         { return len(h.g) }

// --- Handle: the configuration object returned to users ---

// Handle configures access control for a registered service.
type Handle[T any] struct {
	h *handle[T]
}

// Guard adds an access control check. Chainable.
// Guards are evaluated in order; first error stops evaluation.
// Safe to call concurrently with Use.
func (h *Handle[T]) Guard(g Guard) *Handle[T] {
	mu.Lock()
	defer mu.Unlock()
	// Copy-on-write: allocate new slice to avoid race with concurrent readers.
	newGuards := make([]Guard, len(h.h.g)+1)
	copy(newGuards, h.h.g)
	newGuards[len(h.h.g)] = g
	h.h.g = newGuards
	return h
}

// --- Initialization API ---

// Start initializes the service registry and returns a Key for registration.
// Panics if called more than once.
func Start() Key {
	mu.Lock()
	defer mu.Unlock()

	if started {
		panic("slush: Start called twice")
	}

	started = true
	frozen = false
	keyCounter++
	validKey = &key{id: keyCounter}
	return Key{k: validKey}
}

// Freeze prevents further service registration.
// Panics if key is invalid.
func Freeze(k Key) {
	mu.Lock()
	defer mu.Unlock()

	if k.k != validKey || validKey == nil {
		panic("slush: invalid key")
	}

	frozen = true
}

// --- Core API ---

// Register stores impl keyed by interface type T and returns a Handle for configuration.
// The same type can be registered multiple times; subsequent calls overwrite previous registrations.
// Panics if Start has not been called, key is invalid, or registry is frozen.
func Register[T any](k Key, impl T) *Handle[T] {
	mu.Lock()
	if !started {
		mu.Unlock()
		panic("slush: Register called before Start")
	}
	if k.k != validKey || validKey == nil {
		mu.Unlock()
		panic("slush: invalid key")
	}
	if frozen {
		mu.Unlock()
		panic("slush: registry is frozen")
	}
	mu.Unlock()
	interfaceType := reflect.TypeFor[T]()

	// Pre-compute FQDNs once at registration.
	interfaceFQDN := fqdnFromType(interfaceType)
	implFQDN := fqdnFromReflect(impl)

	h := &handle[T]{
		impl:          impl,
		interfaceFQDN: interfaceFQDN,
		implFQDN:      implFQDN,
	}

	mu.Lock()
	services[interfaceType] = h
	mu.Unlock()

	// Emit registration event.
	capitan.Info(context.Background(), SignalRegistered,
		KeyInterface.Field(interfaceFQDN),
		KeyImpl.Field(implFQDN),
	)

	return &Handle[T]{h: h}
}

// Use retrieves service T, running all guards first.
// Returns ErrNotFound if the service is not registered.
// Returns ErrAccessDenied (joined with guard error) if any guard fails.
func Use[T any](ctx context.Context) (T, error) {
	key := reflect.TypeFor[T]()

	mu.RLock()
	svc, ok := services[key]
	mu.RUnlock()

	var zero T
	if !ok {
		capitan.Warn(ctx, SignalNotFound,
			KeyInterface.Field(fqdnFromType(key)),
		)
		return zero, ErrNotFound
	}

	// Type-assert to *handle[T] - safe because we keyed by reflect.TypeFor[T]().
	h, _ := svc.(*handle[T])

	// Snapshot guards under lock, evaluate outside lock.
	mu.RLock()
	guards := h.g
	mu.RUnlock()

	for _, g := range guards {
		if err := g(ctx); err != nil {
			capitan.Warn(ctx, SignalDenied,
				KeyInterface.Field(h.interfaceFQDN),
				KeyImpl.Field(h.implFQDN),
				KeyError.Field(err.Error()),
			)
			return zero, errors.Join(ErrAccessDenied, err)
		}
	}

	capitan.Debug(ctx, SignalAccessed,
		KeyInterface.Field(h.interfaceFQDN),
		KeyImpl.Field(h.implFQDN),
	)

	return h.impl, nil
}

// MustUse is Use that panics on error. For bootstrap/init code only.
func MustUse[T any](ctx context.Context) T {
	svc, err := Use[T](ctx)
	if err != nil {
		panic(err)
	}
	return svc
}

// --- Enumeration API ---

// ErrInvalidKey is returned when an invalid key is provided.
var ErrInvalidKey = errors.New("slush: invalid key")

// Services returns information about all registered services.
// Metadata is populated from sentinel's cache via Lookup.
// Returns ErrInvalidKey if the key is invalid.
func Services(k Key) ([]ServiceInfo, error) {
	mu.RLock()
	defer mu.RUnlock()

	if k.k != validKey || validKey == nil {
		return nil, ErrInvalidKey
	}

	result := make([]ServiceInfo, 0, len(services))
	for _, svc := range services {
		ifaceFQDN, implFQDN := svc.fqdns()
		meta, _ := sentinel.Lookup(implFQDN)
		result = append(result, ServiceInfo{
			Interface:  ifaceFQDN,
			Impl:       implFQDN,
			Metadata:   meta,
			GuardCount: svc.guardCount(),
		})
	}
	return result, nil
}

// --- Helpers ---

// fqdnFromType builds a FQDN from a reflect.Type.
func fqdnFromType(t reflect.Type) string {
	for t.Kind() == reflect.Ptr {
		t = t.Elem()
	}
	pkg := t.PkgPath()
	if pkg == "" {
		return t.Name()
	}
	return pkg + "." + t.Name()
}

// fqdnFromReflect builds a FQDN from a value using reflection.
// Called once at registration time.
func fqdnFromReflect(v any) string {
	return fqdnFromType(reflect.TypeOf(v))
}
