// Package logging sets up NumDeck's local diagnostic log. Logs never contain
// keystrokes, clipboard contents, command lines or typed text.
package logging

import (
	"io"
	"log/slog"
	"os"
	"path/filepath"
)

const maxSize = 1 << 20 // rotate at 1 MiB, keep one previous file

// Setup opens dir/numdeck.log (rotating once) and returns a logger and the
// file path. It falls back to stderr if the file cannot be opened.
func Setup(dir string, debug bool) (*slog.Logger, string, io.Closer) {
	level := slog.LevelInfo
	if debug {
		level = slog.LevelDebug
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: level})), "", io.NopCloser(nil)
	}
	path := filepath.Join(dir, "numdeck.log")
	if st, err := os.Stat(path); err == nil && st.Size() > maxSize {
		_ = os.Rename(path, filepath.Join(dir, "numdeck.1.log"))
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: level})), "", io.NopCloser(nil)
	}
	return slog.New(slog.NewTextHandler(f, &slog.HandlerOptions{Level: level})), path, f
}
