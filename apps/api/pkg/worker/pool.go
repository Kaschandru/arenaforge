// Package worker provides a bounded goroutine pool for CPU-intensive work
// (bracket generation, leaderboard recalculation, score aggregation).
//
// Usage:
//
//	pool := worker.NewPool(worker.Options{Workers: runtime.NumCPU()})
//	pool.Start()
//	defer pool.Stop()
//
//	err := pool.Submit(ctx, func() error {
//	    return generateBracket(tournament)
//	})
package worker

import (
	"context"
	"fmt"
	"runtime"
	"sync"

	"github.com/rs/zerolog/log"
)

// Job is a unit of work submitted to the pool.
type Job struct {
	fn     func() error
	ctx    context.Context
	result chan error
}

// Pool is a fixed-size goroutine pool.
// Submit blocks if all workers are busy (back-pressure).
type Pool struct {
	jobs    chan Job
	wg      sync.WaitGroup
	once    sync.Once
	workers int
}

// Options configures the pool.
type Options struct {
	// Workers is the number of goroutines. Defaults to runtime.NumCPU().
	Workers int
	// QueueSize is the buffered job channel capacity. Defaults to Workers * 4.
	QueueSize int
}

func NewPool(opts Options) *Pool {
	if opts.Workers <= 0 {
		opts.Workers = runtime.NumCPU()
	}
	if opts.QueueSize <= 0 {
		opts.QueueSize = opts.Workers * 4
	}
	return &Pool{
		jobs:    make(chan Job, opts.QueueSize),
		workers: opts.Workers,
	}
}

// Start launches the worker goroutines. Call once at application startup.
func (p *Pool) Start() {
	p.once.Do(func() {
		log.Info().Int("workers", p.workers).Msg("worker pool started")
		for i := 0; i < p.workers; i++ {
			p.wg.Add(1)
			go p.run(i)
		}
	})
}

// Stop drains the job queue and waits for all workers to finish.
func (p *Pool) Stop() {
	close(p.jobs)
	p.wg.Wait()
	log.Info().Msg("worker pool stopped")
}

// Submit enqueues a job and blocks until ctx is cancelled or the job is accepted.
// Returns an error if ctx is cancelled before the job is accepted.
// The caller can await the result with pool.Await if needed, or use SubmitAndForget.
func (p *Pool) Submit(ctx context.Context, fn func() error) error {
	result := make(chan error, 1)
	job := Job{fn: fn, ctx: ctx, result: result}

	select {
	case p.jobs <- job:
		// accepted
	case <-ctx.Done():
		return fmt.Errorf("worker pool: job cancelled before acceptance: %w", ctx.Err())
	}

	select {
	case err := <-result:
		return err
	case <-ctx.Done():
		return fmt.Errorf("worker pool: job cancelled while running: %w", ctx.Err())
	}
}

// SubmitAsync enqueues a job without waiting for the result.
// The callback cb is called with the result when the job finishes.
func (p *Pool) SubmitAsync(ctx context.Context, fn func() error, cb func(error)) {
	go func() {
		cb(p.Submit(ctx, fn))
	}()
}

func (p *Pool) run(id int) {
	defer p.wg.Done()
	for job := range p.jobs {
		// Skip jobs whose context was already cancelled
		if job.ctx.Err() != nil {
			job.result <- job.ctx.Err()
			continue
		}
		func() {
			defer func() {
				if r := recover(); r != nil {
					log.Error().
						Int("worker", id).
						Interface("panic", r).
						Msg("worker recovered from panic")
					job.result <- fmt.Errorf("worker panic: %v", r)
				}
			}()
			job.result <- job.fn()
		}()
	}
}
