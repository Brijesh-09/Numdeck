// Package actions defines NumDeck's extensible action system: action types
// (metadata, schema, validation, execution) registered in a Registry, and
// presets that pre-configure those types.
package actions

import (
	"context"
	"fmt"
	"log/slog"
	"strconv"
	"strings"

	"numdeck/internal/platform"
)

// Categories shown in the action library.
const (
	CatProductivity = "Productivity"
	CatAI           = "AI"
	CatSystem       = "System"
	CatMedia        = "Media"
	CatDeveloper    = "Developer"
	CatCustom       = "Custom"
)

// FieldType tells the UI which control to render.
type FieldType string

const (
	FieldText     FieldType = "text"
	FieldTextarea FieldType = "textarea"
	FieldNumber   FieldType = "number"
	FieldBool     FieldType = "bool"
	FieldSelect   FieldType = "select"
	FieldHotkey   FieldType = "hotkey"
	FieldURL      FieldType = "url"
	FieldFile     FieldType = "file"
	FieldFolder   FieldType = "folder"
	FieldApp      FieldType = "app"
)

// Option is a select choice. OS, when set, limits the choice to one system
// in the UI; validation accepts every option so profiles load on both.
type Option struct {
	Value string `json:"value"`
	Label string `json:"label"`
	OS    string `json:"os,omitempty"`
}

// Field describes one configuration value.
type Field struct {
	Key         string    `json:"key"`
	Label       string    `json:"label"`
	Type        FieldType `json:"type"`
	Required    bool      `json:"required"`
	Placeholder string    `json:"placeholder,omitempty"`
	Help        string    `json:"help,omitempty"`
	Options     []Option  `json:"options,omitempty"`
	Default     any       `json:"default,omitempty"`
	Min         *float64  `json:"min,omitempty"`
	Max         *float64  `json:"max,omitempty"`
	// OS, when set, shows the field only on that system.
	OS string `json:"os,omitempty"`
}

// Meta describes an action type to the UI.
type Meta struct {
	Type        string  `json:"type"`
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Category    string  `json:"category"`
	Icon        string  `json:"icon"`
	Fields      []Field `json:"fields"`
	// Dangerous actions run commands or scripts. They are labelled in the UI
	// and imported instances need explicit review before they can run.
	Dangerous bool `json:"dangerous"`
}

// Status is the outcome of one action.
type Status string

const (
	// StatusCompleted: the action finished and its effect is known.
	StatusCompleted Status = "completed"
	// StatusLaunched: a process/URL was started successfully, but NumDeck
	// cannot verify what happened afterwards.
	StatusLaunched  Status = "launched"
	StatusFailed    Status = "failed"
	StatusCancelled Status = "cancelled"
	StatusSkipped   Status = "skipped"
)

// Result describes an execution.
type Result struct {
	Status     Status `json:"status"`
	Message    string `json:"message"`
	Output     string `json:"output,omitempty"`
	DurationMs int64  `json:"durationMs"`
}

// Env carries services to handlers.
type Env struct {
	Platform platform.Platform
	Log      *slog.Logger
}

// Handler is one action type. Implementations must be safe for concurrent use.
type Handler interface {
	Meta() Meta
	// Validate checks type-specific rules beyond the field schema.
	Validate(cfg Cfg) error
	// Available returns an error if the action cannot run on this system
	// right now (missing application, unsupported OS version...).
	Available(env *Env, cfg Cfg) error
	Execute(ctx context.Context, cfg Cfg, env *Env) (Result, error)
}

// Cfg is an action instance's configuration with typed accessors.
type Cfg map[string]any

// Str returns a trimmed string value.
func (c Cfg) Str(k string) string {
	switch v := c[k].(type) {
	case string:
		return strings.TrimSpace(v)
	case nil:
		return ""
	default:
		return strings.TrimSpace(fmt.Sprint(v))
	}
}

// Raw returns an untrimmed string value (for text to type).
func (c Cfg) Raw(k string) string {
	if v, ok := c[k].(string); ok {
		return v
	}
	return ""
}

// Int returns an integer value or def.
func (c Cfg) Int(k string, def int) int {
	switch v := c[k].(type) {
	case float64:
		return int(v)
	case int:
		return v
	case int64:
		return int(v)
	case string:
		if n, err := strconv.Atoi(strings.TrimSpace(v)); err == nil {
			return n
		}
	}
	return def
}

// Bool returns a boolean value or def.
func (c Cfg) Bool(k string, def bool) bool {
	switch v := c[k].(type) {
	case bool:
		return v
	case string:
		if b, err := strconv.ParseBool(v); err == nil {
			return b
		}
	}
	return def
}

func f(v float64) *float64 { return &v }
