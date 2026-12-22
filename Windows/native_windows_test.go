package main

import (
	"runtime"
	"testing"
	"time"
	"unsafe"
)

func TestNativeRestore(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if unsafe.Sizeof(notifyIcon{}) != 976 || unsafe.Sizeof(message{}) != 48 {
		t.Fatal("unexpected Win64 layout")
	}
	h := win("CreateWindowExW", 0, uintptr(unsafe.Pointer(wide("STATIC"))), uintptr(unsafe.Pointer(wide("EdgeHider test"))), 0x10cf0000, 40, 60, 360, 260, 0, 0, 0, 0)
	if h == 0 {
		t.Fatal("test window creation failed")
	}
	defer win("DestroyWindow", h)
	before := bounds(h)
	id := pid(h)
	path := executable(id)
	if path == "" || !normal(h) {
		t.Fatal("ordinary test window not recognized")
	}
	win("ShowWindow", h, 6)
	if win("IsIconic", h) == 0 || normal(h) {
		t.Fatal("minimized state not recognized")
	}
	hidden[h] = &record{id: id, path: path}
	defer delete(hidden, h)
	restoreAll()
	until := time.Now().Add(time.Second)
	var m message
	for win("IsIconic", h) != 0 && time.Now().Before(until) {
		for win("PeekMessageW", uintptr(unsafe.Pointer(&m)), 0, 0, 0, 1) != 0 {
			win("DispatchMessageW", uintptr(unsafe.Pointer(&m)))
		}
		time.Sleep(time.Millisecond * 10)
	}
	if win("IsIconic", h) != 0 || bounds(h) != before {
		t.Fatal("window did not return to its original frame")
	}
}
