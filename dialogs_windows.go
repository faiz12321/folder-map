package main

import (
	"errors"
	"fmt"
	"syscall"
	"unsafe"
)

type guid struct {
	A    uint32
	B, C uint16
	D    [8]byte
}

var fileOpenClass = guid{0xDC1C5A9C, 0xE88A, 0x4DDE, [8]byte{0xA5, 0xA1, 0x60, 0xF8, 0x2A, 0x20, 0xAE, 0xF7}}
var fileSaveClass = guid{0xC0B4E2F3, 0xBA21, 0x4773, [8]byte{0x8D, 0xBA, 0x33, 0x5E, 0xC9, 0x46, 0xEB, 0x8B}}
var dialogIID = guid{0x42F85136, 0xDB7E, 0x439C, [8]byte{0x85, 0xF1, 0xE4, 0x07, 0x5D, 0x13, 0x5F, 0xC8}}
var coInit = systemDLL("ole32.dll").NewProc("CoInitializeEx")
var coUninit = systemDLL("ole32.dll").NewProc("CoUninitialize")
var coCreate = systemDLL("ole32.dll").NewProc("CoCreateInstance")
var coFree = systemDLL("ole32.dll").NewProc("CoTaskMemFree")
var shellOpen = systemDLL("shell32.dll").NewProc("ShellExecuteW")

// COM pointers are supplied by Windows on this STA thread and released below.
//
//go:nocheckptr
//go:uintptrescapes
func com(index int, this uintptr, args ...uintptr) uintptr {
	table := *(*uintptr)(unsafe.Pointer(this))
	call := *(*uintptr)(unsafe.Pointer(table + uintptr(index)*unsafe.Sizeof(uintptr(0))))
	a := append([]uintptr{this}, args...)
	r, _, _ := syscall.SyscallN(call, a...)
	return r
}
func hrFail(r uintptr) bool { return int32(r) < 0 }

//go:nocheckptr
func dialog(parent uintptr, save bool) (string, error) {
	cls := &fileOpenClass
	if save {
		cls = &fileSaveClass
	}
	var d uintptr
	hr, _, _ := coCreate.Call(uintptr(unsafe.Pointer(cls)), 0, 1, uintptr(unsafe.Pointer(&dialogIID)), uintptr(unsafe.Pointer(&d)))
	if hrFail(hr) || d == 0 {
		return "", fmt.Errorf("Windows could not start the dialog (%08x).", uint32(hr))
	}
	defer com(2, d)
	opts := uintptr(0x40 | 0x800 | 0x8 | 0x02000000)
	if !save {
		opts |= 0x20
	}
	if hr = com(9, d, opts); hrFail(hr) {
		return "", errors.New("Windows could not prepare the dialog.")
	}
	if save {
		com(15, d, uintptr(unsafe.Pointer(wide("Folder guide.html"))))
		com(22, d, uintptr(unsafe.Pointer(wide("html"))))
		com(17, d, uintptr(unsafe.Pointer(wide("Save folder guide"))))
	} else {
		com(17, d, uintptr(unsafe.Pointer(wide("Choose a local folder"))))
	}
	hr = com(3, d, parent)
	if uint32(hr) == 0x800704c7 {
		return "", nil
	}
	if hrFail(hr) {
		return "", fmt.Errorf("Windows could not open the dialog (%08x).", uint32(hr))
	}
	var item, ptr uintptr
	if hr = com(20, d, uintptr(unsafe.Pointer(&item))); hrFail(hr) || item == 0 {
		return "", errors.New("The dialog did not return a local path.")
	}
	defer com(2, item)
	if hr = com(5, item, 0x80058000, uintptr(unsafe.Pointer(&ptr))); hrFail(hr) || ptr == 0 {
		return "", errors.New("The selection has no local path.")
	}
	defer coFree.Call(ptr)
	u := (*[32768]uint16)(unsafe.Pointer(ptr))
	n := 0
	for n < len(u) && u[n] != 0 {
		n++
	}
	return syscall.UTF16ToString(u[:n]), nil
}
func openOriginal(win uintptr, p string) error {
	r, _, _ := shellOpen.Call(win, uintptr(unsafe.Pointer(wide("open"))), uintptr(unsafe.Pointer(wide(p))), 0, 0, 1)
	if r <= 32 {
		return fmt.Errorf("Windows did not open this file (%d).", r)
	}
	return nil
}
