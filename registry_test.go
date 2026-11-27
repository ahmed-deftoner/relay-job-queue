package relay

import (
	"context"
	"fmt"
	"sync"
	"testing"
)

func noopHandler() Handler {
	return HandlerFunc(func(context.Context, Job) error { return nil })
}

func TestRegistryRegisterAndLookup(t *testing.T) {
	r := NewRegistry()
	called := false
	h := HandlerFunc(func(context.Context, Job) error { called = true; return nil })

	if err := r.Register("email", h); err != nil {
		t.Fatal(err)
	}
	got, ok := r.Lookup("email")
	if !ok {
		t.Fatal("Lookup(email) not found")
	}
	_ = got.Handle(context.Background(), Job{})
	if !called {
		t.Error("looked-up handler is not the registered one")
	}
	if _, ok := r.Lookup("sms"); ok {
		t.Error("Lookup(sms) found an unregistered type")
	}
}

func TestRegistryRegisterErrors(t *testing.T) {
	r := NewRegistry()
	if err := r.Register("", noopHandler()); err == nil {
		t.Error("empty type: expected error")
	}
	if err := r.Register("t", nil); err == nil {
		t.Error("nil handler: expected error")
	}
	if err := r.Register("t", noopHandler()); err != nil {
		t.Fatal(err)
	}
	if err := r.Register("t", noopHandler()); err == nil {
		t.Error("duplicate type: expected error")
	}
}

func TestRegistryConcurrent(t *testing.T) {
	r := NewRegistry()
	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			typ := fmt.Sprintf("t%d", i)
			_ = r.Register(typ, noopHandler())
			r.Lookup(typ)
		}()
	}
	wg.Wait()
}
