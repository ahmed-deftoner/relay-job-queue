package relay

import (
	"errors"
	"fmt"
	"sync"
)

// Registry maps a job type to the Handler that processes it.
//
// All methods use pointer receivers. Registry holds a sync.RWMutex, which must
// never be copied after first use (go vet's copylocks check enforces this), and
// Register mutates the map, so a value receiver would either mutate a copy or
// copy the lock. Pointer receivers also mean every holder shares one registry.
// Use NewRegistry to create one; the zero value is not ready for use.
type Registry struct {
	mu       sync.RWMutex
	handlers map[string]Handler
}

// NewRegistry returns an empty Registry safe for concurrent use.
func NewRegistry() *Registry {
	return &Registry{handlers: make(map[string]Handler)}
}

// Register associates h with the job type typ. It returns an error if typ is
// empty, h is nil, or typ is already registered; it never replaces a handler.
func (r *Registry) Register(typ string, h Handler) error {
	if typ == "" {
		return errors.New("relay: handler type must not be empty")
	}
	if h == nil {
		return fmt.Errorf("relay: nil handler for type %q", typ)
	}

	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.handlers[typ]; exists {
		return fmt.Errorf("relay: handler already registered for type %q", typ)
	}
	r.handlers[typ] = h
	return nil
}

// Lookup returns the handler registered for typ.
func (r *Registry) Lookup(typ string) (Handler, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	h, ok := r.handlers[typ]
	return h, ok
}
