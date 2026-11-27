package relay

import (
	"testing"
	"time"
)

func TestNewJobDefaults(t *testing.T) {
	before := time.Now()
	job, err := NewJob("email", map[string]string{"to": "a@example.com"})
	if err != nil {
		t.Fatal(err)
	}
	if job.ID == "" || len(job.ID) != 32 {
		t.Errorf("ID = %q, want 32 hex chars", job.ID)
	}
	if job.Type != "email" {
		t.Errorf("Type = %q", job.Type)
	}
	if string(job.Payload) != `{"to":"a@example.com"}` {
		t.Errorf("Payload = %s", job.Payload)
	}
	if job.Status != Pending {
		t.Errorf("Status = %v, want pending", job.Status)
	}
	if job.Attempts != 0 || job.MaxAttempts != DefaultMaxAttempts {
		t.Errorf("Attempts/MaxAttempts = %d/%d", job.Attempts, job.MaxAttempts)
	}
	if job.CreatedAt.Before(before) || !job.RunAt.Equal(job.CreatedAt) {
		t.Errorf("CreatedAt=%v RunAt=%v", job.CreatedAt, job.RunAt)
	}
}

func TestNewJobOptions(t *testing.T) {
	job, err := NewJob("t", nil, WithMaxAttempts(7), WithDelay(time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	if job.MaxAttempts != 7 {
		t.Errorf("MaxAttempts = %d, want 7", job.MaxAttempts)
	}
	if got := job.RunAt.Sub(job.CreatedAt); got != time.Minute {
		t.Errorf("RunAt-CreatedAt = %v, want 1m", got)
	}
	if string(job.Payload) != "null" {
		t.Errorf("nil payload = %s, want null", job.Payload)
	}
}

func TestNewJobErrors(t *testing.T) {
	tests := []struct {
		name    string
		typ     string
		payload any
		opts    []JobOption
	}{
		{"empty type", "", nil, nil},
		{"zero attempts", "t", nil, []JobOption{WithMaxAttempts(0)}},
		{"negative delay", "t", nil, []JobOption{WithDelay(-time.Second)}},
		{"unmarshalable payload", "t", make(chan int), nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := NewJob(tt.typ, tt.payload, tt.opts...); err == nil {
				t.Error("expected error, got nil")
			}
		})
	}
}

func TestNewJobUniqueIDs(t *testing.T) {
	a, _ := NewJob("t", nil)
	b, _ := NewJob("t", nil)
	if a.ID == b.ID {
		t.Error("two jobs got the same ID")
	}
}
