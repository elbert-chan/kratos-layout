// Package worker adapts blocking background loops to Kratos'
// transport.Server lifecycle. It contains no business logic and imports only
// the standard library and Kratos transport.
package worker

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"

	"github.com/go-kratos/kratos/v2/transport"
)

// Run blocks until ctx is canceled or it fails. A returned error stops the App;
// any goroutines it started must finish before it returns.
type Run func(context.Context) error

// Server implements transport.Server for a Run.
type Server struct {
	name string
	run  Run

	stop     chan struct{}
	stopOnce sync.Once

	done     chan struct{}
	doneOnce sync.Once

	stopping atomic.Bool
}

var _ transport.Server = (*Server)(nil)

// New returns a Server that runs run under the App lifecycle.
func New(name string, run Run) *Server {
	if name == "" {
		panic("worker: empty name")
	}
	if run == nil {
		panic("worker: nil run function")
	}
	return &Server{
		name: name,
		run:  run,
		stop: make(chan struct{}),
		done: make(chan struct{}),
	}
}

// Start runs the worker and blocks until it returns or Stop is called.
func (s *Server) Start(ctx context.Context) error {
	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	// Kratos passes the app context to Start and does not cancel it on Stop, so
	// Stop's channel is what cancels the worker.
	watcherDone := make(chan struct{})
	go func() {
		defer close(watcherDone)
		select {
		case <-runCtx.Done():
		case <-s.stop:
			cancel()
		}
	}()

	err := s.run(runCtx)
	cancel()
	<-watcherDone
	s.doneOnce.Do(func() { close(s.done) })

	if errors.Is(err, context.Canceled) && s.stopping.Load() {
		err = nil
	}
	if err != nil {
		return fmt.Errorf("worker %q: %w", s.name, err)
	}
	if !s.stopping.Load() && ctx.Err() == nil {
		return fmt.Errorf("worker %q exited unexpectedly", s.name)
	}
	return nil
}

// Stop cancels the worker and waits for it, or for ctx to expire. Safe to call
// more than once.
func (s *Server) Stop(ctx context.Context) error {
	s.stopping.Store(true)
	s.stopOnce.Do(func() { close(s.stop) })
	select {
	case <-s.done:
		return nil
	case <-ctx.Done():
		return fmt.Errorf("worker %q: stop: %w", s.name, ctx.Err())
	}
}
