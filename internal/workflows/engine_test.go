package workflows

import (
	"context"
	"sync"
	"testing"
	"time"

	"numdeck/internal/actions"
	"numdeck/internal/storage"
)

// fakeRunner records order and returns scripted results; "sleep" steps block
// until cancelled or for ms.
type fakeRunner struct {
	mu    sync.Mutex
	order []string
}

func (f *fakeRunner) Run(ctx context.Context, s storage.ActionInstance) actions.Result {
	f.mu.Lock()
	f.order = append(f.order, s.Name)
	f.mu.Unlock()
	switch s.Type {
	case "fail":
		return actions.Result{Status: actions.StatusFailed, Message: "boom"}
	case "launch":
		return actions.Result{Status: actions.StatusLaunched}
	case "sleep":
		ms := time.Duration(s.Config["ms"].(float64)) * time.Millisecond
		if err := actions.Sleep(ctx, ms); err != nil {
			return actions.Result{Status: actions.StatusCancelled}
		}
	}
	return actions.Result{Status: actions.StatusCompleted}
}

func st(name, typ string) storage.ActionInstance {
	return storage.ActionInstance{Name: name, Type: typ, Config: map[string]any{"ms": 200.0}}
}

func TestSequentialOrder(t *testing.T) {
	r := &fakeRunner{}
	e := New(r, nil)
	ev := e.RunSync(context.Background(), "t", storage.KeyAssignment{Steps: []storage.ActionInstance{
		st("a", "ok"), st("b", "launch"), st("c", "ok")}})
	if ev.Status != "completed" || len(r.order) != 3 || r.order[0] != "a" || r.order[2] != "c" {
		t.Fatalf("status=%s order=%v", ev.Status, r.order)
	}
	if ev.Steps[1].Status != "launched" {
		t.Fatalf("launched step reported as %s", ev.Steps[1].Status)
	}
}

func TestStopOnError(t *testing.T) {
	r := &fakeRunner{}
	e := New(r, nil)
	ev := e.RunSync(context.Background(), "t", storage.KeyAssignment{Steps: []storage.ActionInstance{
		st("a", "ok"), st("b", "fail"), st("c", "ok")}})
	if ev.Status != "failed" || len(r.order) != 2 || ev.Steps[2].Status != "skipped" {
		t.Fatalf("status=%s order=%v steps=%+v", ev.Status, r.order, ev.Steps)
	}
}

func TestContinueOnError(t *testing.T) {
	r := &fakeRunner{}
	e := New(r, nil)
	ev := e.RunSync(context.Background(), "t", storage.KeyAssignment{ContinueOnError: true, Steps: []storage.ActionInstance{
		st("a", "ok"), st("b", "fail"), st("c", "ok")}})
	if ev.Status != "partial" || len(r.order) != 3 {
		t.Fatalf("status=%s order=%v", ev.Status, r.order)
	}
}

func TestDuplicatePreventionAndCancel(t *testing.T) {
	var mu sync.Mutex
	var events []Event
	e := New(&fakeRunner{}, func(ev Event) { mu.Lock(); events = append(events, ev); mu.Unlock() })
	a := storage.KeyAssignment{Steps: []storage.ActionInstance{st("slow", "sleep"), st("after", "ok")}}
	a.Steps[0].Config["ms"] = 5000.0
	id, ok := e.Start("key:p:1", "1", a)
	if !ok {
		t.Fatal("first start rejected")
	}
	if _, ok := e.Start("key:p:1", "1", a); ok {
		t.Fatal("duplicate start allowed")
	}
	if _, ok := e.Start("key:p:2", "2", storage.KeyAssignment{Steps: []storage.ActionInstance{st("x", "ok")}}); !ok {
		t.Fatal("different key should run concurrently")
	}
	time.Sleep(50 * time.Millisecond)
	if !e.Cancel(id) {
		t.Fatal("cancel failed")
	}
	e.Shutdown(2 * time.Second)
	mu.Lock()
	defer mu.Unlock()
	var final *Event
	rejected := false
	for i := range events {
		if events[i].Kind == EventFinished && events[i].RunID == id {
			final = &events[i]
		}
		if events[i].Kind == EventRejected {
			rejected = true
		}
	}
	if final == nil || final.Status != "cancelled" || final.Steps[1].Status != "cancelled" {
		t.Fatalf("final=%+v", final)
	}
	if !rejected {
		t.Fatal("no rejected event")
	}
}

func TestTimeout(t *testing.T) {
	e := New(&fakeRunner{}, nil)
	a := storage.KeyAssignment{Steps: []storage.ActionInstance{st("slow", "sleep")}}
	a.Steps[0].Config["ms"] = 5000.0
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	ev := e.RunSync(ctx, "t", a)
	if ev.Status != "failed" || ev.Message != "workflow timed out" {
		t.Fatalf("status=%s msg=%s", ev.Status, ev.Message)
	}
}

// Integration with the real executor: wait steps and a stub platform.
func TestWithRealExecutorWait(t *testing.T) {
	reg := actions.NewDefaultRegistry()
	x := actions.NewExecutor(reg, &actions.Env{Log: discard()})
	e := New(x, nil)
	start := time.Now()
	ev := e.RunSync(context.Background(), "t", storage.KeyAssignment{Steps: []storage.ActionInstance{
		{Type: actions.TypeWait, Name: "w", Config: map[string]any{"ms": 120.0}},
	}})
	if ev.Status != "completed" || time.Since(start) < 120*time.Millisecond {
		t.Fatalf("status=%s elapsed=%s", ev.Status, time.Since(start))
	}
}
