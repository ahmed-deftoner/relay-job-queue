package relay

import (
	"errors"
	"fmt"
	"testing"
	"time"
)

func TestSentinelErrorsSurviveWrapping(t *testing.T) {
	err := fmt.Errorf("ack job-1: %w", ErrNotFound)
	if !errors.Is(err, ErrNotFound) {
		t.Error("wrapped ErrNotFound not matched by errors.Is")
	}
	if errors.Is(err, ErrQueueClosed) {
		t.Error("ErrNotFound must not match ErrQueueClosed")
	}
}

func TestRetryableError(t *testing.T) {
	cause := errors.New("upstream 503")
	err := fmt.Errorf("handle job-1: %w", Retryable(cause, 5*time.Second))

	var re *RetryableError
	if !errors.As(err, &re) {
		t.Fatal("errors.As did not find *RetryableError")
	}
	if re.RetryAfter != 5*time.Second {
		t.Errorf("RetryAfter = %v, want 5s", re.RetryAfter)
	}
	if !errors.Is(err, cause) {
		t.Error("errors.Is did not reach the cause through RetryableError")
	}

	d, ok := RetryAfter(err)
	if !ok || d != 5*time.Second {
		t.Errorf("RetryAfter(err) = %v, %v; want 5s, true", d, ok)
	}
	if _, ok := RetryAfter(cause); ok {
		t.Error("RetryAfter on a plain error should report ok=false")
	}
}

func TestRetryableErrorMessage(t *testing.T) {
	got := Retryable(errors.New("boom"), time.Second).Error()
	want := "relay: retryable error (retry after 1s): boom"
	if got != want {
		t.Errorf("Error() = %q, want %q", got, want)
	}
}
