package actions

import (
	"context"
	"errors"
	"fmt"
	"time"

	"numdeck/internal/storage"
)

// Executor runs configured action instances.
type Executor struct {
	Registry *Registry
	Env      *Env
}

// NewExecutor creates an executor.
func NewExecutor(r *Registry, env *Env) *Executor { return &Executor{Registry: r, Env: env} }

// Run validates and executes one action. It never panics and always returns
// a Result; err-derived failures are folded into Result.Message.
func (x *Executor) Run(ctx context.Context, inst storage.ActionInstance) (res Result) {
	start := time.Now()
	defer func() {
		if p := recover(); p != nil {
			res = Result{Status: StatusFailed, Message: fmt.Sprintf("internal error: %v", p)}
			x.Env.Log.Error("action panicked", "type", inst.Type, "panic", p)
		}
		res.DurationMs = time.Since(start).Milliseconds()
	}()

	if inst.NeedsReview {
		return Result{Status: StatusFailed, Message: "this imported action runs a command or script and must be reviewed and approved before it can run"}
	}
	h, ok := x.Registry.Get(inst.Type)
	if !ok {
		return Result{Status: StatusFailed, Message: fmt.Sprintf("unknown action type %q", inst.Type)}
	}
	cfg := Cfg(inst.Config)
	if err := x.Registry.Validate(inst.Type, cfg); err != nil {
		return Result{Status: StatusFailed, Message: "configuration: " + err.Error()}
	}
	if err := h.Available(x.Env, cfg); err != nil {
		return Result{Status: StatusFailed, Message: err.Error()}
	}
	if err := ctx.Err(); err != nil {
		return Result{Status: StatusCancelled, Message: "cancelled"}
	}
	// Log the type only: configuration may contain commands, paths or text
	// the user would not want in a log file.
	x.Env.Log.Debug("action start", "type", inst.Type)
	r, err := h.Execute(ctx, cfg, x.Env)
	if err != nil {
		if errors.Is(err, context.Canceled) || errors.Is(ctx.Err(), context.Canceled) {
			return Result{Status: StatusCancelled, Message: "cancelled"}
		}
		if errors.Is(err, context.DeadlineExceeded) {
			return Result{Status: StatusFailed, Message: "timed out"}
		}
		if r.Message == "" {
			r.Message = err.Error()
		}
		r.Status = StatusFailed
		x.Env.Log.Info("action failed", "type", inst.Type, "err", err)
		return r
	}
	if r.Status == "" {
		r.Status = StatusCompleted
	}
	return r
}
