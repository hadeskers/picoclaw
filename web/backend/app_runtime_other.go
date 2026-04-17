//go:build !windows
package main

import (
	webview "github.com/webview/webview_go"
)

func setWindowIcon(w webview.WebView) {
	// No-op for non-Windows platforms
}

func tryBringToFront() bool {
	return false
}
