package relay

import (
	"context"
	"errors"
	"testing"
)

func TestHandlerFunc(t *testing.T) {
	wantErr := errors.New("boom")
	var gotID string

	var h Handler = HandlerFunc(func(ctx context.Context, job Job) error {
		gotID = job.ID
		return wantErr
	})

	err := h.Handle(context.Background(), Job{ID: "job-1"})
	if gotID != "job-1" {
		t.Errorf("handler got job ID %q, want %q", gotID, "job-1")
	}
	if !errors.Is(err, wantErr) {
		t.Errorf("Handle returned %v, want %v", err, wantErr)
	}
}
