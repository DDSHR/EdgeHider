package main

import (
	"syscall"
	"unsafe"
)

func outer(h uintptr) (r rect) {
	win("GetWindowRect", h, uintptr(unsafe.Pointer(&r)))
	return
}

// Refuse to park a window on an adjacent display.
var displays []rect
var collectMonitor = syscall.NewCallback(func(m, dc, clip, data uintptr) uintptr {
	var info monitorInfo
	info.Size = uint32(unsafe.Sizeof(info))
	if win("GetMonitorInfoW", m, uintptr(unsafe.Pointer(&info))) != 0 {
		displays = append(displays, info.Screen)
	}
	return 1
})

func canPark(screen, destination rect) bool {
	displays = nil
	if win("EnumDisplayMonitors", 0, 0, collectMonitor, 0) == 0 || len(displays) == 0 {
		return false
	}
	for _, other := range displays {
		if other != screen && destination.overlaps(other) {
			return false
		}
	}
	return true
}

func makeTab(r *record) bool {
	for slot := int32(0); ; slot++ {
		box := labelBox(r.work, r.edge, slot)
		if box.Left < r.work.Left || box.Top < r.work.Top || box.Right > r.work.Right || box.Bottom > r.work.Bottom {
			if slot%2 == 0 {
				return false
			}
			continue
		}
		used := false
		for _, other := range hidden {
			if other.tab != 0 && other.box.overlaps(box) {
				used = true
				break
			}
		}
		if !used {
			r.box = box
			break
		}
	}
	// WS_EX_NOACTIVATE | TOOLWINDOW | TOPMOST, SS_ICON | CENTERIMAGE.
	r.tab = win("CreateWindowExW", 0x08000088, uintptr(unsafe.Pointer(wide("STATIC"))), 0, 0x80000203, uintptr(r.box.Left), uintptr(r.box.Top), 32, 32, 0, 0, 0, 0)
	if r.tab == 0 {
		return false
	}
	shell.NewProc("ExtractIconExW").Call(uintptr(unsafe.Pointer(wide(r.path))), 0, uintptr(unsafe.Pointer(&r.icon)), 0, 1)
	image := r.icon
	if image == 0 {
		image = win("LoadIconW", 0, 32512)
	}
	win("SendMessageW", r.tab, 0x170, image, 0)
	return true
}
func remove(h uintptr, r *record) {
	if r.tab != 0 {
		win("DestroyWindow", r.tab)
		r.tab = 0
	}
	if r.icon != 0 {
		win("DestroyIcon", r.icon)
		r.icon = 0
	}
	delete(hidden, h)
}

func move(h uintptr, x, y int32) bool {
	// ASYNCWINDOWPOS | NOOWNERZORDER | NOACTIVATE | NOZORDER | NOSIZE
	return win("SetWindowPos", h, 0, uintptr(x), uintptr(y), 0, 0, 0x4215) != 0
}

func beginHide(h uintptr, s side, visible rect, m monitorInfo) bool {
	raw := outer(h)
	dest := parked(raw, visible, m.Work, s, cfg.Peek)
	if raw == (rect{}) || !canPark(m.Screen, dest) {
		return false
	}
	id := pid(h)
	r := &record{id: id, path: executable(id), area: raw, work: m.Work, edge: s, dest: dest, start: now(), from: raw}
	if r.path == "" || !makeTab(r) {
		return false
	}
	hidden[h] = r
	return true
}
func reveal(h uintptr, r *record) {
	if !same(h, r) {
		remove(h, r)
		return
	}
	win("ShowWindow", r.tab, 0)
	r.restoring = true
	r.sent = false
	r.from = outer(h)
	r.start = now()
	r.done = false
	win("SetWindowPos", h, 0, 0, 0, 0, 0, 0x4013)
	win("SetForegroundWindow", h)
}

func animate(h uintptr, r *record, t int64) {
	goal := r.dest
	if r.restoring {
		goal = r.area
	}
	elapsed := t - r.start
	if elapsed >= 180 && r.sent {
		actual := outer(h)
		if actual.Left == goal.Left && actual.Top == goal.Top {
			if r.restoring {
				remove(h, r)
				hold = h
				revealed = h
			} else {
				r.done = true
				win("ShowWindow", r.tab, 4)
			}
			return
		}
		if elapsed > 600 {
			restore(h, r)
			return
		}
		return
	}
	u := float64(min(int64(180), elapsed)) / 180
	f := 1 - (1-u)*(1-u)*(1-u)
	pos := func(a, b int32) int32 { return a + int32(float64(b-a)*f) }
	if !move(h, pos(r.from.Left, goal.Left), pos(r.from.Top, goal.Top)) {
		restore(h, r)
		return
	}
	r.sent = elapsed >= 180
}
