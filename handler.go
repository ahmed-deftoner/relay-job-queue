package relay

import "context"

// Handler processes a single Job. Returning a non-nil error reports the job as
// failed so the queue can retry it or mark it Dead.
type Handler interface {
	Handle(ctx context.Context, job Job) error
}

// HandlerFunc adapts an ordinary function to the Handler interface, in the
// same way as http.HandlerFunc.
type HandlerFunc func(ctx context.Context, job Job) error

// Handle calls f(ctx, job).
func (f HandlerFunc) Handle(ctx context.Context, job Job) error {
	return f(ctx, job)
}
