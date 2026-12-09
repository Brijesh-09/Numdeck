//go:build darwin

package macos

import (
	"strings"
	"time"
)

func replaceAll(s, old, new string) string { return strings.ReplaceAll(s, old, new) }

func afterMs(ms int) <-chan time.Time { return time.After(time.Duration(ms) * time.Millisecond) }
