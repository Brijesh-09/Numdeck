package actions

import (
	"context"
	"fmt"
	"sort"
	"sync"
)

// Registry maps action type names to handlers. New action types are added by
// registering a Handler; the keyboard engine and workflow runner never need to
// change.
type Registry struct {
	mu       sync.RWMutex
	handlers map[string]Handler
	order    []string
}

// NewRegistry creates an empty registry.
func NewRegistry() *Registry { return &Registry{handlers: map[string]Handler{}} }

// Register adds a handler. Type names must be unique.
func (r *Registry) Register(h Handler) error {
	m := h.Meta()
	if m.Type == "" {
		return fmt.Errorf("action type has no name")
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, dup := r.handlers[m.Type]; dup {
		return fmt.Errorf("action type %q already registered", m.Type)
	}
	r.handlers[m.Type] = h
	r.order = append(r.order, m.Type)
	return nil
}

// MustRegister panics on error (for built-ins).
func (r *Registry) MustRegister(hs ...Handler) {
	for _, h := range hs {
		if err := r.Register(h); err != nil {
			panic(err)
		}
	}
}

// Get returns a handler.
func (r *Registry) Get(t string) (Handler, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	h, ok := r.handlers[t]
	return h, ok
}

// List returns metadata for every type, in registration order.
func (r *Registry) List() []Meta {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]Meta, 0, len(r.order))
	for _, t := range r.order {
		out = append(out, r.handlers[t].Meta())
	}
	return out
}

// Dangerous reports whether the type executes commands or scripts.
func (r *Registry) Dangerous(t string) bool {
	h, ok := r.Get(t)
	return ok && h.Meta().Dangerous
}

// Validate checks a configuration against the type's schema and rules.
func (r *Registry) Validate(t string, cfg Cfg) error {
	h, ok := r.Get(t)
	if !ok {
		return fmt.Errorf("unknown action type %q", t)
	}
	if err := validateFields(h.Meta(), cfg); err != nil {
		return err
	}
	return h.Validate(cfg)
}

// validateFields enforces required fields, types, select options and ranges
// generically from metadata, so handlers only implement special rules.
func validateFields(m Meta, cfg Cfg) error {
	known := map[string]bool{}
	for _, fd := range m.Fields {
		known[fd.Key] = true
		v, present := cfg[fd.Key]
		empty := !present || v == nil || (fd.Type != FieldBool && fd.Type != FieldNumber && cfg.Str(fd.Key) == "")
		if empty {
			if fd.Required {
				return fmt.Errorf("%s is required", fd.Label)
			}
			continue
		}
		switch fd.Type {
		case FieldBool:
			if _, ok := v.(bool); !ok {
				return fmt.Errorf("%s must be true or false", fd.Label)
			}
		case FieldNumber:
			n, ok := v.(float64)
			if !ok {
				if i, isInt := v.(int); isInt {
					n, ok = float64(i), true
				}
			}
			if !ok {
				return fmt.Errorf("%s must be a number", fd.Label)
			}
			if fd.Min != nil && n < *fd.Min || fd.Max != nil && n > *fd.Max {
				return fmt.Errorf("%s must be between %v and %v", fd.Label, deref(fd.Min), deref(fd.Max))
			}
		case FieldSelect:
			s := cfg.Str(fd.Key)
			ok := false
			for _, o := range fd.Options {
				if o.Value == s {
					ok = true
				}
			}
			if !ok {
				return fmt.Errorf("%s: %q is not a valid choice", fd.Label, s)
			}
		default:
			if _, ok := v.(string); !ok {
				return fmt.Errorf("%s must be text", fd.Label)
			}
			if len(cfg.Raw(fd.Key)) > 20000 {
				return fmt.Errorf("%s is too long", fd.Label)
			}
		}
	}
	var extra []string
	for k := range cfg {
		if !known[k] {
			extra = append(extra, k)
		}
	}
	if len(extra) > 0 {
		sort.Strings(extra)
		return fmt.Errorf("unknown settings: %v", extra)
	}
	return nil
}

func deref(p *float64) any {
	if p == nil {
		return "∞"
	}
	return *p
}

// fn adapts closures to Handler.
type fn struct {
	meta      Meta
	validate  func(Cfg) error
	available func(*Env, Cfg) error
	exec      func(context.Context, Cfg, *Env) (Result, error)
}

func (h *fn) Meta() Meta { return h.meta }
func (h *fn) Validate(c Cfg) error {
	if h.validate == nil {
		return nil
	}
	return h.validate(c)
}
func (h *fn) Available(e *Env, c Cfg) error {
	if h.available == nil {
		return nil
	}
	return h.available(e, c)
}
func (h *fn) Execute(ctx context.Context, c Cfg, e *Env) (Result, error) { return h.exec(ctx, c, e) }
