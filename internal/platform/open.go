package platform

import (
	"bytes"
	"errors"
	"os/exec"
	"strings"
)

// RunOpen runs macOS /usr/bin/open and turns its stderr into the error message.
func RunOpen(dir string, argv ...string) error {
	cmd := exec.Command("/usr/bin/open", argv...)
	cmd.Dir = dir
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			return err
		}
		// "Unable to find application named 'Foo'" and similar.
		if i := strings.LastIndex(msg, "\n"); i >= 0 {
			msg = msg[i+1:]
		}
		return errors.New(msg)
	}
	return nil
}
