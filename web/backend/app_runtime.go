package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"syscall"
	"time"

	"github.com/sipeed/picoclaw/pkg/logger"
	webview "github.com/webview/webview_go"
)

const (
	browserDelay    = 500 * time.Millisecond
	shutdownTimeout = 15 * time.Second
)

// shutdownApp gracefully shuts down all server components and resources.
// It performs the following shutdown sequence:
//   - Shuts down the API handler to close all active SSE (Server-Sent Events) connections
//   - Disables HTTP keep-alive to prevent new connections during shutdown
//   - Attempts graceful HTTP server shutdown with timeout
//   - Logs shutdown status at appropriate log levels
//
// The function handles timeout errors gracefully by logging them at info level
// since context.DeadlineExceeded is expected when there are active long-running
// connections (such as SSE streams).
//
// This function should be called during application termination to ensure
// clean resource cleanup and proper connection closure.
func shutdownApp() {
	// First, shutdown API handler to close all SSE connections
	if apiHandler != nil {
		apiHandler.Shutdown()
	}

	if server != nil {
		// Disable keep-alive to allow graceful shutdown
		server.SetKeepAlivesEnabled(false)

		ctx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
		defer cancel()
		if err := server.Shutdown(ctx); err != nil {
			// Context deadline exceeded is expected if there are active connections
			// This is not necessarily an error, so log it at info level
			if errors.Is(err, context.DeadlineExceeded) {
				logger.Infof("Server shutdown timeout after %v, forcing close", shutdownTimeout)
			} else {
				logger.Errorf("Server shutdown error: %v", err)
			}
		} else {
			logger.Infof("Server shutdown completed successfully")
		}
	}
}

func openBrowser() error {
	target := browserLaunchURL
	if target == "" {
		target = serverAddr
	}
	if target == "" {
		return fmt.Errorf("server address not set")
	}

	// Lấy đường dẫn tới chính file thực thi này
	exe, err := os.Executable()
	if err != nil {
		return err
	}

	if tryBringToFront() {
		return nil
	}

	// Chạy dưới dạng 1 tiến trình tách biệt để không đụng độ với System Tray
	cmd := exec.Command(exe, "-ui-only", target)
	return cmd.Start()
}

// runUIOnly is only called when -ui-only flag is provided
func runUIOnly(target string) {
	w := webview.New(false)
	if w == nil {
		fmt.Println("Failed to create webview")
		os.Exit(1)
	}
	defer w.Destroy()

	w.SetTitle("PicoClaw")
	setWindowIcon(w)
	w.SetSize(1024, 768, webview.HintNone)
	w.Navigate(target)

	// Xử lý phím tắt Ctr+C (SIGINT / SIGTERM)
	go func() {
		sigChan := make(chan os.Signal, 1)
		signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
		<-sigChan
		w.Terminate()
	}()

	w.Run()
	os.Exit(0)
}
