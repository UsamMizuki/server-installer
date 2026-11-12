//go:build windows

package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver"
	"fyne.io/fyne/v2/theme"
	"golang.org/x/sys/windows"
	"sync/atomic"
	"syscall"
	"unsafe"
)

type imeLocation struct{ x, y, height, w, h float32 }

var imeLocationCache atomic.Pointer[imeLocation]
var imeWindow atomic.Uintptr
var imeOldProc atomic.Uintptr
var imeUser = windows.NewLazySystemDLL("user32.dll")
var imeImm = windows.NewLazySystemDLL("imm32.dll")

const imeUpdateMessage = 0x8000 + 91

var imeCallback = syscall.NewCallback(func(hwnd, msg, wparam, lparam uintptr) uintptr {
	if msg == imeUpdateMessage || msg == 0x10d || msg == 0x10f {
		applyIME(hwnd)
		if msg == imeUpdateMessage {
			return 0
		}
	}
	old := imeOldProc.Load()
	if old != 0 {
		ret, _, _ := imeUser.NewProc("CallWindowProcW").Call(old, hwnd, msg, wparam, lparam)
		return ret
	}
	ret, _, _ := imeUser.NewProc("DefWindowProcW").Call(hwnd, msg, wparam, lparam)
	return ret
})

// Read Fyne state only on its UI goroutine; perform IMM calls on the window's
// owning OS thread via a private message handled by our window procedure.
func updateIME(w fyne.Window) {
	canvas := w.Canvas()
	focused := canvas.Focused()
	cursor, ok := focused.(interface {
		fyne.CanvasObject
		CursorPosition() fyne.Position
	})
	if !ok {
		previous := imeLocationCache.Swap(nil)
		if hwnd := imeWindow.Load(); hwnd != 0 && previous != nil {
			imeUser.NewProc("PostMessageW").Call(hwnd, imeUpdateMessage, 0, 0)
		}
		return
	}
	position := fyne.CurrentApp().Driver().AbsolutePositionForObject(cursor)
	caret := cursor.CursorPosition()
	height := theme.Size(theme.SizeNameText) * 1.5
	size := cursor.Size()
	caret.X = max(0, min(caret.X, size.Width-2))
	caret.Y = max(0, min(caret.Y, size.Height-height))
	canvasSize := canvas.Size()
	location := imeLocation{position.X + caret.X, position.Y + caret.Y, height, canvasSize.Width, canvasSize.Height}
	if previous := imeLocationCache.Load(); previous != nil && *previous == location && imeWindow.Load() != 0 {
		return
	}
	imeLocationCache.Store(&location)
	native, ok := w.(driver.NativeWindow)
	if !ok {
		return
	}
	native.RunNative(func(value any) {
		context, ok := value.(driver.WindowsWindowContext)
		if !ok || context.HWND == 0 {
			return
		}
		hwnd := context.HWND
		if imeWindow.Load() != hwnd {
			old, _, _ := imeUser.NewProc("SetWindowLongPtrW").Call(hwnd, ^uintptr(3), imeCallback)
			if old == 0 {
				return
			}
			imeOldProc.Store(old)
			imeWindow.Store(hwnd)
		}
		imeUser.NewProc("PostMessageW").Call(hwnd, imeUpdateMessage, 0, 0)
	})
}

var imeCaretHeight int32 // accessed only by the OS window thread
func applyIME(hwnd uintptr) {
	location := imeLocationCache.Load()
	if location == nil {
		if imeCaretHeight != 0 {
			imeUser.NewProc("DestroyCaret").Call()
			imeCaretHeight = 0
		}
		return
	}
	foreground, _, _ := imeUser.NewProc("GetForegroundWindow").Call()
	if foreground != hwnd {
		return
	}
	type rect struct{ Left, Top, Right, Bottom int32 }
	var client rect
	ok, _, _ := imeUser.NewProc("GetClientRect").Call(hwnd, uintptr(unsafe.Pointer(&client)))
	if ok == 0 {
		return
	}
	x, y, h := imePixelPosition(location.x, location.y, location.height, location.w, location.h, int(client.Right), int(client.Bottom))
	if imeCaretHeight != h {
		imeUser.NewProc("DestroyCaret").Call()
		imeUser.NewProc("CreateCaret").Call(hwnd, 0, 1, uintptr(h))
		imeCaretHeight = h
	}
	imeUser.NewProc("SetCaretPos").Call(uintptr(x), uintptr(y))
	context, _, _ := imeImm.NewProc("ImmGetContext").Call(hwnd)
	if context == 0 {
		return
	}
	defer imeImm.NewProc("ImmReleaseContext").Call(hwnd, context)
	type point struct{ X, Y int32 }
	composition := struct {
		Style uint32
		Point point
		Area  rect
	}{Style: 2, Point: point{x, y}}
	candidate := struct {
		Index, Style uint32
		Point        point
		Area         rect
	}{Style: 0x80, Point: point{x, y + h}, Area: rect{x, y, x + 2, y + h}}
	imeImm.NewProc("ImmSetCompositionWindow").Call(context, uintptr(unsafe.Pointer(&composition)))
	imeImm.NewProc("ImmSetCandidateWindow").Call(context, uintptr(unsafe.Pointer(&candidate)))
}
