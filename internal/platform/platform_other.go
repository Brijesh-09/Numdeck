//go:build !windows && !darwin

package platform

import (
	"os"
	"os/exec"
	"runtime"
)

type stubPlatform struct{}

// New returns a stub platform for unsupported OSes (development and tests).
func New(owner func() uintptr) Platform { return stubPlatform{} }

func (stubPlatform) ShellOpen(target, args, dir string) error              { return ErrUnsupported }
func (stubPlatform) SendChord(c Chord) error                               { return ErrUnsupported }
func (stubPlatform) TypeText(text string) error                            { return ErrUnsupported }
func (stubPlatform) SetClipboardText(text string) error                    { return ErrUnsupported }
func (stubPlatform) LockWorkstation() error                                { return ErrUnsupported }
func (stubPlatform) PrepareCmd(cmd *exec.Cmd, showWindow bool, raw string) {}
func (stubPlatform) OSBuild() uint32                                       { return 0 }
func (stubPlatform) ListApps() ([]App, error)                              { return nil, ErrUnsupported }
func (stubPlatform) ExpandEnv(s string) string                             { return os.ExpandEnv(s) }
func (stubPlatform) OS() string                                            { return runtime.GOOS }
