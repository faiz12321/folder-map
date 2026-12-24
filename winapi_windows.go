package main

import (
	"path/filepath"
	"syscall"
	"unsafe"
)

type rect struct{ L, T, R, B int32 }
type point struct{ X, Y int32 }
type wndclass struct {
	Size, Style                        uint32
	Proc                               uintptr
	ClsExtra, WndExtra                 int32
	Instance, Icon, Cursor, Background uintptr
	Menu, Class                        *uint16
	SmallIcon                          uintptr
}
type msg struct {
	Hwnd           uintptr
	Message        uint32
	WParam, LParam uintptr
	Time           uint32
	Point          point
	Private        uint32
}
type paintstruct struct {
	DC              uintptr
	Erase           int32
	Rect            rect
	Restore, Update int32
	Space           [32]byte
}
type drawitem struct {
	Type, CtlID, ItemID, Action, State uint32
	Hwnd, DC                           uintptr
	R                                  rect
	Data                               uintptr
}
type minmaxinfo struct{ Reserved, MaxSize, MaxPos, MinTrack, MaxTrack point }

var getSysDir = systemKernel.NewProc("GetSystemDirectoryW")
var sysDir = func() string {
	b := make([]uint16, 1024)
	n, _, _ := getSysDir.Call(uintptr(unsafe.Pointer(&b[0])), uintptr(len(b)))
	if n == 0 || n >= uintptr(len(b)) {
		panic("Windows System32 directory not found")
	}
	return syscall.UTF16ToString(b[:n])
}()

func systemDLL(name string) *syscall.LazyDLL { return syscall.NewLazyDLL(filepath.Join(sysDir, name)) }

var u32 = systemDLL("user32.dll")
var gd = systemDLL("gdi32.dll")
var dwm = systemDLL("dwmapi.dll")
var (
	register    = u32.NewProc("RegisterClassExW")
	create      = u32.NewProc("CreateWindowExW")
	def         = u32.NewProc("DefWindowProcW")
	setPos      = u32.NewProc("MoveWindow")
	show        = u32.NewProc("ShowWindow")
	update      = u32.NewProc("UpdateWindow")
	post        = u32.NewProc("PostMessageW")
	getMsg      = u32.NewProc("GetMessageW")
	translate   = u32.NewProc("TranslateMessage")
	dispatch    = u32.NewProc("DispatchMessageW")
	dialogKeys  = u32.NewProc("IsDialogMessageW")
	quit        = u32.NewProc("PostQuitMessage")
	loadCursor  = u32.NewProc("LoadCursorW")
	getInstance = systemKernel.NewProc("GetModuleHandleW")
	setText     = u32.NewProc("SetWindowTextW")
	textLen     = u32.NewProc("GetWindowTextLengthW")
	getText     = u32.NewProc("GetWindowTextW")
	send        = u32.NewProc("SendMessageW")
	clientRect  = u32.NewProc("GetClientRect")
	beginPaint  = u32.NewProc("BeginPaint")
	endPaint    = u32.NewProc("EndPaint")
	invalidate  = u32.NewProc("InvalidateRect")
	fillRect    = u32.NewProc("FillRect")
	dtext       = u32.NewProc("DrawTextW")
	showFocus   = u32.NewProc("DrawFocusRect")
	enable      = u32.NewProc("EnableWindow")
	setFocus    = u32.NewProc("SetFocus")
	getDPI      = u32.NewProc("GetDpiForWindow")
	setDPI      = u32.NewProc("SetProcessDpiAwarenessContext")
	alert       = u32.NewProc("MessageBoxW")
	windowTheme = dwm.NewProc("DwmSetWindowAttribute")
	createBrush = gd.NewProc("CreateSolidBrush")
	createFont  = gd.NewProc("CreateFontW")
	createPen   = gd.NewProc("CreatePen")
	selectGDI   = gd.NewProc("SelectObject")
	dispose     = gd.NewProc("DeleteObject")
	textColor   = gd.NewProc("SetTextColor")
	bkColor     = gd.NewProc("SetBkColor")
	bkMode      = gd.NewProc("SetBkMode")
	moveGDI     = gd.NewProc("MoveToEx")
	lineGDI     = gd.NewProc("LineTo")
	setPixel    = gd.NewProc("SetPixelV")
)

func num(i int) uintptr         { return uintptr(i) }
func rgb(r, g, b uint32) uint32 { return r | g<<8 | b<<16 }
func px(v int) uintptr          { return uintptr(v) }
func wide(s string) *uint16     { p, _ := syscall.UTF16PtrFromString(s); return p }
