package main

import (
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"
)

func systemDLL(name string) *syscall.LazyDLL {
	var dir [260]uint16
	n, _, _ := syscall.NewLazyDLL("kernel32.dll").NewProc("GetSystemDirectoryW").Call(uintptr(unsafe.Pointer(&dir[0])), uintptr(len(dir)))
	if n == 0 || n >= uintptr(len(dir)) {
		panic("Windows system directory unavailable")
	}
	return syscall.NewLazyDLL(filepath.Join(syscall.UTF16ToString(dir[:n]), name))
}

var user = systemDLL("user32.dll")
var kernel = systemDLL("kernel32.dll")
var shell = systemDLL("shell32.dll")
var dwm = systemDLL("dwmapi.dll").NewProc("DwmGetWindowAttribute")
var procedures = map[string]*syscall.LazyProc{}

// All calls and callbacks are confined to the message thread.
//
//go:uintptrescapes
func win(name string, a ...uintptr) uintptr {
	p := procedures[name]
	if p == nil {
		p = user.NewProc(name)
		procedures[name] = p
	}
	result, _, _ := p.Call(a...)
	return result
}
func wide(s string) *uint16 { p, _ := syscall.UTF16PtrFromString(s); return p }
func pid(h uintptr) uint32 {
	var id uint32
	win("GetWindowThreadProcessId", h, uintptr(unsafe.Pointer(&id)))
	return id
}
func executable(id uint32) string {
	if id == 0 {
		return ""
	}
	h, err := syscall.OpenProcess(0x1000, false, id)
	if err != nil {
		return ""
	}
	defer syscall.CloseHandle(h)
	var buf [32768]uint16
	n := uint32(len(buf))
	ok, _, _ := kernel.NewProc("QueryFullProcessImageNameW").Call(uintptr(h), 0, uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&n)))
	if ok == 0 {
		return ""
	}
	return strings.ToLower(syscall.UTF16ToString(buf[:n]))
}

type monitorInfo struct {
	Size         uint32
	Screen, Work rect
	Flags        uint32
}

func monitor(h uintptr) monitorInfo {
	var m monitorInfo
	m.Size = uint32(unsafe.Sizeof(m))
	win("GetMonitorInfoW", win("MonitorFromWindow", h, 2), uintptr(unsafe.Pointer(&m)))
	return m
}
func bounds(h uintptr) rect {
	var r rect
	ok, _, _ := dwm.Call(h, 9, uintptr(unsafe.Pointer(&r)), unsafe.Sizeof(r))
	if ok != 0 {
		win("GetWindowRect", h, uintptr(unsafe.Pointer(&r)))
	}
	return r
}
func cloaked(h uintptr) bool {
	var v uint32
	dwm.Call(h, 14, uintptr(unsafe.Pointer(&v)), 4)
	return v != 0
}
func normal(h uintptr) bool {
	if h == 0 || win("IsWindowVisible", h) == 0 || win("IsWindowEnabled", h) == 0 || win("GetWindow", h, 4) != 0 || win("IsIconic", h) != 0 || win("IsZoomed", h) != 0 {
		return false
	}
	style := win("GetWindowLongW", h, 0xfffffff0)
	ex := win("GetWindowLongW", h, 0xffffffec)
	// Require caption and minimize button. Ignore children, tools, no-activate overlays and dialogs.
	if style&0x40000000 != 0 || style&0xc20000 != 0xc20000 || ex&0x08000080 != 0 || cloaked(h) {
		return false
	}
	var name [128]uint16
	win("GetClassNameW", h, uintptr(unsafe.Pointer(&name[0])), 128)
	if syscall.UTF16ToString(name[:]) == "#32770" {
		return false
	}
	r, m := bounds(h), monitor(h)
	return r.Right-r.Left >= 120 && r.Bottom-r.Top >= 80 && m.Work != (rect{}) && !r.covers(m.Screen) && !r.covers(m.Work)
}
func keyDown(key uintptr) bool { return win("GetAsyncKeyState", key)&0x8000 != 0 }
func fullscreen(h uintptr) bool {
	return h != 0 && h != win("GetShellWindow") && win("IsIconic", h) == 0 && bounds(h).covers(monitor(h).Screen)
}
