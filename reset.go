//go:build testing || integration

package slush

import "reflect"

// Reset clears all registered services and resets initialization state.
// Only available in test builds.
func Reset() {
	mu.Lock()
	defer mu.Unlock()
	services = make(map[reflect.Type]service)
	started = false
	frozen = false
	validKey = nil
}

// Unregister removes a service by type.
// Only available in test builds.
func Unregister[T any]() {
	mu.Lock()
	defer mu.Unlock()
	delete(services, reflect.TypeFor[T]())
}
