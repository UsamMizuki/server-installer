//go:build windows

package ui

import (
	"fmt"
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver"
	"golang.org/x/sys/windows"
	"path/filepath"
	"runtime"
	"unsafe"
)

func showAttachmentPicker(parent fyne.Window, done func([]string, error)) {
	launch := func(owner uintptr) {
		go func() {
			paths, err := chooseFiles(owner)
			fyne.Do(func() { done(paths, err) })
		}()
	}
	if native, ok := parent.(driver.NativeWindow); ok {
		native.RunNative(func(value any) {
			if ctx, ok := value.(driver.WindowsWindowContext); ok {
				launch(ctx.HWND)
			} else {
				launch(0)
			}
		})
	} else {
		launch(0)
	}
}

// Native Windows multi-select, without requiring another runtime or application.
func chooseFiles(owner uintptr) ([]string, error) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	dll := windows.NewLazySystemDLL("comdlg32.dll")
	open := dll.NewProc("GetOpenFileNameW")
	type openFileName struct {
		Size                         uint32
		Owner, Instance              uintptr
		Filter, CustomFilter         *uint16
		MaxCustomFilter, FilterIndex uint32
		File                         *uint16
		MaxFile                      uint32
		FileTitle                    *uint16
		MaxFileTitle                 uint32
		InitialDir, Title            *uint16
		Flags                        uint32
		FileOffset, FileExtension    uint16
		DefaultExtension             *uint16
		CustomData, Hook             uintptr
		TemplateName                 *uint16
		Reserved                     uintptr
		ReservedWord, FlagsEx        uint32
	}
	buffer := make([]uint16, 65536)
	title, _ := windows.UTF16PtrFromString("选择附件（按住 Ctrl 或 Shift 可多选）")
	filter := append([]uint16{'所', '有', '文', '件', 0}, []uint16{'*', '.', '*', 0, 0}...)
	ofn := openFileName{Owner: owner, File: &buffer[0], MaxFile: uint32(len(buffer)), Title: title, Filter: &filter[0], Flags: 0x80000 | 0x200 | 0x1000 | 0x800 | 0x8 | 0x800000}
	ofn.Size = uint32(unsafe.Sizeof(ofn))
	ok, _, _ := open.Call(uintptr(unsafe.Pointer(&ofn)))
	if ok == 0 {
		code, _, _ := dll.NewProc("CommDlgExtendedError").Call()
		if code != 0 {
			return nil, fmt.Errorf("选择文件失败：Windows 错误 0x%x", code)
		}
		return nil, nil
	}
	return decodeFileSelection(buffer), nil
}

func decodeFileSelection(buffer []uint16) []string {
	var parts []string
	start := 0
	for i, v := range buffer {
		if v == 0 {
			if i == start {
				break
			}
			parts = append(parts, windows.UTF16ToString(buffer[start:i]))
			start = i + 1
		}
	}
	if len(parts) <= 1 {
		return parts
	}
	paths := make([]string, 0, len(parts)-1)
	for _, name := range parts[1:] {
		paths = append(paths, filepath.Join(parts[0], name))
	}
	return paths
}
