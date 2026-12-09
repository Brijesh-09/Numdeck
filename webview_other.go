//go:build !windows

package main

import "runtime"

func webView2Version() string {
	if runtime.GOOS == "darwin" {
		return "n/a (macOS uses the system WKWebView)"
	}
	return "n/a (not Windows)"
}
