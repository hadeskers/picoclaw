//go:build windows
package main

import (
	"unsafe"

	webview "github.com/webview/webview_go"
	"golang.org/x/sys/windows"
)

const (
	wmSetIcon = 0x0080
	iconSmall = 0
	iconBig   = 1
)

var (
	user32                 = windows.NewLazySystemDLL("user32.dll")
	kernel32               = windows.NewLazySystemDLL("kernel32.dll")
	sendMessagePtr         = user32.NewProc("SendMessageW")
	loadIconPtr            = user32.NewProc("LoadIconW")
	getModulePtr           = kernel32.NewProc("GetModuleHandleW")
	findWindowWPtr         = user32.NewProc("FindWindowW")
	showWindowPtr          = user32.NewProc("ShowWindow")
	setForegroundWindowPtr = user32.NewProc("SetForegroundWindow")
)

func tryBringToFront() bool {
	windowName, _ := windows.UTF16PtrFromString("PicoClaw")
	hwnd, _, _ := findWindowWPtr.Call(0, uintptr(unsafe.Pointer(windowName)))
	if hwnd != 0 {
		const swRestore = 9
		showWindowPtr.Call(hwnd, uintptr(swRestore))
		setForegroundWindowPtr.Call(hwnd)
		return true
	}
	return false
}

func setWindowIcon(w webview.WebView) {
	hwnd := w.Window()
	if hwnd == nil {
		return
	}

	// Load the icon from the executable's resources.
	module, _, _ := getModulePtr.Call(0)

	// In winres.json, RT_GROUP_ICON is named "APP"
	iconName, _ := windows.UTF16PtrFromString("APP")
	hIcon, _, _ := loadIconPtr.Call(module, uintptr(unsafe.Pointer(iconName)))

	if hIcon == 0 {
		// Fallback to integer ID 1
		hIcon, _, _ = loadIconPtr.Call(module, uintptr(1))
	}
	if hIcon == 0 {
		// Fallback to default application icon
		hIcon, _, _ = loadIconPtr.Call(0, uintptr(32512)) // IDI_APPLICATION
	}

	if hIcon != 0 {
		sendMessagePtr.Call(uintptr(hwnd), wmSetIcon, iconSmall, hIcon)
		sendMessagePtr.Call(uintptr(hwnd), wmSetIcon, iconBig, hIcon)
	}
}
