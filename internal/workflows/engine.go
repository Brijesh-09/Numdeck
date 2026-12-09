// Package workflows runs key assignments: ordered lists of actions executed
// sequentially with cancellation, timeouts, progress reporting and duplicate
// run prevention.
package workflows

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"sync"
	"time"

	"numdeck/internal/actions"
	"numdeck/internal/storage"
)

// DefaultTimeout bounds a workflow whose TimeoutSec is 0.
const DefaultTimeout = 10 * time.Minute

// Runner executes one action. *actions.Executor satisfies it.
type Runner interface {
	Run(ctx context.Context, inst storage.ActionInstance) actions.Result
}

// Event types.
const (
	EventStarted  = "started"
	EventStep     = "step"
	EventFinished = "finished"
	EventRejected = "rejected"
)

// StepState is the status of one step in a run.
type StepState struct {
	Index  int            `json:"index"`
	Name   string         `json:"name"`
	Type   string         `json:"type"`
	Status string         `json:"status"` // pending | running | completed | launched | failed | cancelled | skipped
	Result actions.Result `json:"result"`
}

// Event is emitted as a run progresses.
type Event struct {
	Kind    string      `json:"kind"`
	RunID   string      `json:"runId"`
	Source  string      `json:"source"` // "key:<profile>:<n>" or "test"
	Key     string      `json:"key,omitempty"`
	Name    string      `json:"name"`
	Steps   []StepState `json:"steps"`
	Current int         `json:"current"`
	Status  string      `json:"status"` // running | completed | failed | cancelled | partial
	Message string      `json:"message,omitempty"`
}

// Engine starts and tracks workflow runs.
type Engine struct {
	runner Runner
	emit   func(Event)

	mu      sync.Mutex
	running map[string]*run // by source
	byID    map[string]*run
	wg      sync.WaitGroup
	closed  bool
}

type run struct {
	id     string
	cancel context.CancelFunc
}

// New creates an engine. emit is called from run goroutines and must not block for long.
func New(runner Runner, emit func(Event)) *Engine {
	if emit == nil {
		emit = func(Event) {}
	}
	return &Engine{runner: runner, emit: emit, running: map[string]*run{}, byID: map[string]*run{}}
}

func newID() string {
	b := make([]byte, 6)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// Start launches a in the background unless the same source is already
// running, in which case it returns ("", false) and emits a rejected event.
func (e *Engine) Start(source, key string, a storage.KeyAssignment) (string, bool) {
	e.mu.Lock()
	if e.closed {
		e.mu.Unlock()
		return "", false
	}
	if _, busy := e.running[source]; busy {
		e.mu.Unlock()
		e.emit(Event{Kind: EventRejected, Source: source, Key: key, Name: a.Name, Status: "running",
			Message: "already running; press again after it finishes or cancel it"})
		return "", false
	}
	timeout := DefaultTimeout
	if a.TimeoutSec > 0 {
		timeout = time.Duration(a.TimeoutSec) * time.Second
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	r := &run{id: newID(), cancel: cancel}
	e.running[source] = r
	e.byID[r.id] = r
	e.wg.Add(1)
	e.mu.Unlock()

	go func() {
		defer e.wg.Done()
		defer func() {
			cancel()
			e.mu.Lock()
			delete(e.running, source)
			delete(e.byID, r.id)
			e.mu.Unlock()
		}()
		e.execute(ctx, r.id, source, key, a)
	}()
	return r.id, true
}

// RunSync executes a without duplicate tracking and returns the final event
// (used by tests and by step testing).
func (e *Engine) RunSync(ctx context.Context, source string, a storage.KeyAssignment) Event {
	return e.execute(ctx, newID(), source, "", a)
}

func (e *Engine) execute(ctx context.Context, id, source, key string, a storage.KeyAssignment) Event {
	ev := Event{RunID: id, Source: source, Key: key, Name: a.Name, Status: "running", Current: -1}
	ev.Steps = make([]StepState, len(a.Steps))
	for i, s := range a.Steps {
		ev.Steps[i] = StepState{Index: i, Name: s.Name, Type: s.Type, Status: "pending"}
	}
	snapshot := func(kind string) {
		c := ev
		c.Kind = kind
		c.Steps = append([]StepState(nil), ev.Steps...)
		e.emit(c)
	}
	snapshot(EventStarted)

	failed := 0
	for i, s := range a.Steps {
		if ctx.Err() != nil {
			for j := i; j < len(a.Steps); j++ {
				ev.Steps[j].Status = string(actions.StatusCancelled)
			}
			break
		}
		ev.Current = i
		ev.Steps[i].Status = "running"
		snapshot(EventStep)

		res := e.runner.Run(ctx, s)
		ev.Steps[i].Result = res
		ev.Steps[i].Status = string(res.Status)
		snapshot(EventStep)

		if res.Status == actions.StatusCancelled {
			for j := i + 1; j < len(a.Steps); j++ {
				ev.Steps[j].Status = string(actions.StatusCancelled)
			}
			break
		}
		if res.Status == actions.StatusFailed {
			failed++
			if !a.ContinueOnError {
				for j := i + 1; j < len(a.Steps); j++ {
					ev.Steps[j].Status = string(actions.StatusSkipped)
				}
				break
			}
		}
	}

	switch {
	case ctx.Err() == context.DeadlineExceeded:
		ev.Status, ev.Message = "failed", "workflow timed out"
	case ctx.Err() != nil:
		ev.Status, ev.Message = "cancelled", "cancelled"
	case failed == 0:
		ev.Status = "completed"
	case failed == len(a.Steps) || !a.ContinueOnError:
		ev.Status = "failed"
		for _, s := range ev.Steps {
			if s.Status == string(actions.StatusFailed) {
				ev.Message = s.Name + ": " + s.Result.Message
				break
			}
		}
	default:
		ev.Status, ev.Message = "partial", "some steps failed"
	}
	ev.Current = -1
	snapshot(EventFinished)
	return ev
}

// Cancel stops a run by id. It returns false if it is not running.
func (e *Engine) Cancel(runID string) bool {
	e.mu.Lock()
	r := e.byID[runID]
	e.mu.Unlock()
	if r == nil {
		return false
	}
	r.cancel()
	return true
}

// Running lists running run IDs by source.
func (e *Engine) Running() map[string]string {
	e.mu.Lock()
	defer e.mu.Unlock()
	out := map[string]string{}
	for src, r := range e.running {
		out[src] = r.id
	}
	return out
}

// Shutdown cancels all runs and waits up to d for them to stop.
func (e *Engine) Shutdown(d time.Duration) {
	e.mu.Lock()
	e.closed = true
	for _, r := range e.running {
		r.cancel()
	}
	e.mu.Unlock()
	done := make(chan struct{})
	go func() { e.wg.Wait(); close(done) }()
	select {
	case <-done:
	case <-time.After(d):
	}
}
