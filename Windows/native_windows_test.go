package main

import (
	"runtime"
	"testing"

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
	if !normal(h) {
		t.Fatal("not recognized")
	}
	m := monitor(h)
	for _, s := range []side{left, right, top} {
		before := outer(h)
		if !beginHide(h, s, bounds(h), m) {
			t.Fatal("cannot start", s)
		}
		r := hidden[h]
		animate(h, r, r.start+90)
		if outer(h) == before || outer(h) == r.dest {
			t.Fatal("missing slide")
		}
		animate(h, r, r.start+180)
		animate(h, r, r.start+200)
		if !r.done || win("IsIconic", h) != 0 || win("IsWindowVisible", r.tab) == 0 || bounds(h).overlaps(m.Work) {
			t.Fatalf("side %d: frame %+v work %+v state %+v", s, bounds(h), m.Work, r)
		}
		reveal(h, r)
		animate(h, r, r.start+180)
		animate(h, r, r.start+200)
		if outer(h) != before || hidden[h] != nil {
			t.Fatal("restore failed", s)
		}
	}
	before := outer(h)
	if !beginHide(h, left, bounds(h), m) {
		t.Fatal("hide failed")
	}
	animate(h, hidden[h], hidden[h].start+90)
	restoreAll()
	if outer(h) != before || len(hidden) != 0 {
		t.Fatal("interrupted slide not restored")
	}
}
