package relay

import (
	"errors"
	"time"
)

// Sentinel errors returned by Queue implementations. Compare with errors.Is,
// since they may be wrapped with extra context.
var (
	// ErrNotFound means no job exists with the requested id.
	ErrNotFound = errors.New("relay: job not found")

	// ErrQueueClosed means the queue no longer accepts or hands out jobs.
	ErrQueueClosed = errors.New("relay: queue closed")
)

// RetryableError reports that a job failed but may succeed if retried.
// A Handler returns it to ask for a retry after a specific delay.
type RetryableError struct {
	// Err is the underlying cause.
	Err error
	// RetryAfter is how long to wait before the next attempt.
	RetryAfter time.Duration
}

// Error implements the error interface.
func (e *RetryableError) Error() string {
	if e.Err == nil {
		return "relay: retryable error (retry after " + e.RetryAfter.String() + ")"
	}
	return "relay: retryable error (retry after " + e.RetryAfter.String() + "): " + e.Err.Error()
}

// Unwrap returns the underlying cause so errors.Is and errors.As see through it.
func (e *RetryableError) Unwrap() error { return e.Err }

// Retryable wraps err in a *RetryableError with the given delay.
func Retryable(err error, retryAfter time.Duration) error {
	return &RetryableError{Err: err, RetryAfter: retryAfter}
}

// RetryAfter reports the delay requested by a *RetryableError anywhere in
// err's chain. ok is false if there is none.
func RetryAfter(err error) (d time.Duration, ok bool) {
	var re *RetryableError
	if errors.As(err, &re) {
		return re.RetryAfter, true
	}
	return 0, false
}
