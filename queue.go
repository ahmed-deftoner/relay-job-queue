package relay

import "context"

// Queue is the storage a worker needs to pull jobs and report their outcome.
// Implementations (in-memory, SQL, ...) live outside this package and satisfy
// it implicitly.
type Queue interface {
	// Enqueue adds a job to the queue.
	Enqueue(ctx context.Context, job Job) error

	// Dequeue returns the next job that is ready to run and marks it Running.
	// It blocks until a job is available or ctx is done.
	Dequeue(ctx context.Context) (Job, error)

	// Ack marks the job with the given id as Succeeded.
	Ack(ctx context.Context, id string) error

	// Nack reports that processing the job with the given id failed with err,
	// so the queue can schedule a retry or mark the job Dead.
	Nack(ctx context.Context, id string, err error) error
}
