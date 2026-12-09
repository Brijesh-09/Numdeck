//go:build windows

package main

import "github.com/wailsapp/go-webview2/webviewloader"

func webView2Version() string {
	v, err := webviewloader.GetAvailableCoreWebView2BrowserVersionString("")
	if err != nil || v == "" {
		return "not installed"
	}
	return v
}
