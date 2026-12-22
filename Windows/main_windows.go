package main

import (
	_ "embed"
	"runtime"
	"syscall"
	"unsafe"
)

//go:embed icon.png
var icon []byte

type windowClass struct {
	Style                         uint32
	Proc                          uintptr
	ClassExtra, WindowExtra       int32
	Instance, Icon, Cursor, Brush uintptr
	Menu, Name                    *uint16
}
type message struct {
	H       uintptr
	ID      uint32
	W, L    uintptr
	Time    uint32
	Pt      point
	Private uint32
}
type notifyIcon struct {
	Size                uint32
	H                   uintptr
	ID, Flags, Callback uint32
	Icon                uintptr
	Tip                 [128]uint16
	State, Mask         uint32
	Info                [256]uint16
	Version             uint32
	Title               [64]uint16
	InfoFlags           uint32
	Guid                [16]byte
	Balloon             uintptr
}

var tray notifyIcon
var notify = shell.NewProc("Shell_NotifyIconW")
var taskbar uintptr
var wts = systemDLL("wtsapi32.dll")

func showTray() bool {
	ok, _, _ := notify.Call(0, uintptr(unsafe.Pointer(&tray)))
	return ok != 0
}
func proc(h, msg, w, l uintptr) uintptr {
	switch msg {
	case 0x8001:
		if l == 0x202 || l == 0x205 {
			menu(h)
		}
	case 0x113:
		tick()
	case 0x2e0, 0x7e, 0x1a:
		restoreAll()
	case 0x2b1:
		if w == 7 || w == 8 {
			locked = w == 7
			leave = dwell{}
			hover = dwell{}
		}
	case 0x11:
		restoreAll()
		return 1
	case 2:
		win("KillTimer", h, 1)
		restoreAll()
		notify.Call(2, uintptr(unsafe.Pointer(&tray)))
		wts.NewProc("WTSUnRegisterSessionNotification").Call(h)
		win("PostQuitMessage", 0)
	case taskbar:
		if tray.H != 0 && !showTray() {
			win("DestroyWindow", h)
		}
	default:
		return win("DefWindowProcW", h, msg, w, l)
	}
	return 0
}
func main() {
	runtime.LockOSThread()
	name := wide("EdgeHider.Windows.Tray")
	mutex, _, err := kernel.NewProc("CreateMutexW").Call(0, 0, uintptr(unsafe.Pointer(name)))
	if mutex == 0 || err == syscall.Errno(183) {
		alert("EdgeHider 已运行或无法启动，请查看通知区域。")
		return
	}
	defer syscall.CloseHandle(syscall.Handle(mutex))
	win("SetProcessDpiAwarenessContext", ^uintptr(3))
	load()
	taskbar = win("RegisterWindowMessageW", uintptr(unsafe.Pointer(wide("TaskbarCreated"))))
	instance, _, _ := kernel.NewProc("GetModuleHandleW").Call(0)
	wc := windowClass{Proc: syscall.NewCallback(proc), Instance: instance, Name: name}
	if win("RegisterClassW", uintptr(unsafe.Pointer(&wc))) == 0 {
		alert("无法注册托盘窗口")
		return
	}
	h := win("CreateWindowExW", 0, uintptr(unsafe.Pointer(name)), uintptr(unsafe.Pointer(name)), 0, 0, 0, 0, 0, 0, 0, instance, 0)
	if h == 0 {
		alert("无法创建托盘窗口")
		return
	}
	tray = notifyIcon{Size: uint32(unsafe.Sizeof(tray)), H: h, ID: 1, Flags: 7, Callback: 0x8001}
	tray.Icon = win("CreateIconFromResourceEx", uintptr(unsafe.Pointer(&icon[0])), uintptr(len(icon)), 1, 0x30000, 32, 32, 0)
	if tray.Icon == 0 {
		tray.Icon = win("LoadIconW", 0, 32512)
	}
	copy(tray.Tip[:], syscall.StringToUTF16("EdgeHider 1.2.1 · 点击选择应用"))
	if !showTray() || win("SetTimer", h, 1, 16, 0) == 0 {
		win("DestroyWindow", h)
		alert("无法启动托盘服务")
		return
	}
	wts.NewProc("WTSRegisterSessionNotification").Call(h, 0)
	var m message
	for int32(win("GetMessageW", uintptr(unsafe.Pointer(&m)), 0, 0, 0)) > 0 {
		win("TranslateMessage", uintptr(unsafe.Pointer(&m)))
		win("DispatchMessageW", uintptr(unsafe.Pointer(&m)))
	}
}
