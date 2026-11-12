//go:build windows

package ui

import (
	"golang.org/x/sys/windows"
	"os"
	"syscall"
	"unsafe"
)

// Clamp the real native window against the monitor's work area after Fyne has
// applied DPI scaling. This includes the title bar and excludes the taskbar.
func fitNativeWindow() {
	user := windows.NewLazySystemDLL("user32.dll")
	enum := user.NewProc("EnumWindows")
	pidProc := user.NewProc("GetWindowThreadProcessId")
	var hwnd uintptr
	callback := syscall.NewCallback(func(w, param uintptr) uintptr {
		var pid uint32
		pidProc.Call(w, uintptr(unsafe.Pointer(&pid)))
		visible, _, _ := user.NewProc("IsWindowVisible").Call(w)
		if pid == uint32(os.Getpid()) && visible != 0 {
			hwnd = w
			return 0
		}
		return 1
	})
	enum.Call(callback, 0)
	if hwnd == 0 {
		return
	}
	type rect struct{ Left, Top, Right, Bottom int32 }
	type monitorInfo struct {
		Size          uint32
		Monitor, Work rect
		Flags         uint32
	}
	monitor, _, _ := user.NewProc("MonitorFromWindow").Call(hwnd, 2)
	info := monitorInfo{}
	info.Size = uint32(unsafe.Sizeof(info))
	ok, _, _ := user.NewProc("GetMonitorInfoW").Call(monitor, uintptr(unsafe.Pointer(&info)))
	if ok == 0 {
		return
	}
	var r rect
	ok, _, _ = user.NewProc("GetWindowRect").Call(hwnd, uintptr(unsafe.Pointer(&r)))
	if ok == 0 {
		return
	}
	x, y, w, h := fitBounds(int(r.Right-r.Left), int(r.Bottom-r.Top), int(info.Work.Left), int(info.Work.Top), int(info.Work.Right), int(info.Work.Bottom))
	user.NewProc("SetWindowPos").Call(hwnd, 0, uintptr(x), uintptr(y), uintptr(w), uintptr(h), 0x14)
}
