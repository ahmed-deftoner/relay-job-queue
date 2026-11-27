package relay

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"time"
)

// DefaultMaxAttempts is used when WithMaxAttempts is not given.
const DefaultMaxAttempts = 3

type jobConfig struct {
	maxAttempts int
	delay       time.Duration
}

// JobOption customizes a Job built by NewJob.
type JobOption func(*jobConfig)

// WithMaxAttempts sets how many times the job may be attempted before it is
// marked Dead. NewJob returns an error if n < 1.
func WithMaxAttempts(n int) JobOption {
	return func(c *jobConfig) { c.maxAttempts = n }
}

// WithDelay postpones the job's first run by d. NewJob returns an error if
// d is negative.
func WithDelay(d time.Duration) JobOption {
	return func(c *jobConfig) { c.delay = d }
}

// NewJob builds a Pending Job of the given type with a fresh random ID.
// payload is encoded with encoding/json; a nil payload becomes JSON null.
func NewJob(typ string, payload any, opts ...JobOption) (Job, error) {
	if typ == "" {
		return Job{}, errors.New("relay: job type must not be empty")
	}

	cfg := jobConfig{maxAttempts: DefaultMaxAttempts}
	for _, opt := range opts {
		opt(&cfg)
	}
	if cfg.maxAttempts < 1 {
		return Job{}, fmt.Errorf("relay: max attempts must be at least 1, got %d", cfg.maxAttempts)
	}
	if cfg.delay < 0 {
		return Job{}, fmt.Errorf("relay: delay must not be negative, got %v", cfg.delay)
	}

	raw, err := json.Marshal(payload)
	if err != nil {
		return Job{}, fmt.Errorf("relay: encode payload: %w", err)
	}

	id, err := newID()
	if err != nil {
		return Job{}, fmt.Errorf("relay: generate job id: %w", err)
	}

	now := time.Now()
	return Job{
		ID:          id,
		Type:        typ,
		Payload:     raw,
		Status:      Pending,
		MaxAttempts: cfg.maxAttempts,
		RunAt:       now.Add(cfg.delay),
		CreatedAt:   now,
	}, nil
}

func newID() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(b[:]), nil
}
