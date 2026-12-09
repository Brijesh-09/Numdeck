//go:build windows

package tray

import "unsafe"

func unsafePtr(p *uint16) uintptr { return uintptr(unsafe.Pointer(p)) }
