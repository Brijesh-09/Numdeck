package platform

import (
	"fmt"
	"strings"
)

// SplitArgs splits a command-line style string into arguments, honouring
// double quotes ("C:\Program Files\x" stays one argument). Arguments are then
// passed to processes separately, never through a shell.
func SplitArgs(s string) ([]string, error) {
	var args []string
	var cur strings.Builder
	inQuote, have := false, false
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c == '\\' && i+1 < len(s) && s[i+1] == '"':
			cur.WriteByte('"')
			have = true
			i++
		case c == '"':
			inQuote = !inQuote
			have = true
		case (c == ' ' || c == '\t' || c == '\n' || c == '\r') && !inQuote:
			if have {
				args = append(args, cur.String())
				cur.Reset()
				have = false
			}
		default:
			cur.WriteByte(c)
			have = true
		}
	}
	if inQuote {
		return nil, fmt.Errorf("unclosed quote in arguments")
	}
	if have {
		args = append(args, cur.String())
	}
	return args, nil
}
