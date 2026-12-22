package main

import (
	"time"
	"unsafe"
)

type record struct {
	id         uint32
	path       string
	area, work rect
	edge       side
	restoring  bool
	deadline   int64
}

var hidden = map[uintptr]*record{}
var started = time.Now()
var candidate, hold uintptr
var last rect
var leave, hover dwell
var hovering uintptr
var waitForExit bool
var paused, locked, inMenu bool

func now() int64 { return time.Since(started).Milliseconds() }
func same(h uintptr, r *record) bool {
	return win("IsWindow", h) != 0 && pid(h) == r.id && executable(r.id) == r.path
}
func restore(h uintptr, r *record) {
	if !same(h, r) {
		delete(hidden, h)
		return
	}
	if !r.restoring || win("IsIconic", h) != 0 {
		win("ShowWindowAsync", h, 9)
	}
	r.restoring = true
	r.deadline = now() + 1500
	hold = h
}
func restoreAll() {
	for h, r := range hidden {
		restore(h, r)
	}
	candidate = 0
	hovering = 0
	leave = dwell{}
	hover = dwell{}
}
func tick() {
	if locked || inMenu {
		return
	}
	t := now()
	var p point
	if win("GetCursorPos", uintptr(unsafe.Pointer(&p))) == 0 {
		return
	}
	fg := win("GetForegroundWindow")
	dragging := keyDown(1) || keyDown(2)
	var target uintptr
	for h, r := range hidden {
		if pid(h) != r.id || win("IsWindowVisible", h) == 0 {
			delete(hidden, h)
			continue
		}
		if win("IsIconic", h) == 0 {
			if r.restoring || t > r.deadline {
				delete(hidden, h)
				hold = h
			}
			continue
		}
		if r.restoring {
			if t > r.deadline {
				r.restoring = false
			}
			continue
		}
		if paused || monitor(h).Work != r.work {
			restore(h, r)
			continue
		}
		if !dragging && !cloaked(h) && zone(r.area, r.work, r.edge, cfg.Width).contains(p) && (target == 0 || h < target) {
			target = h
		}
	}
	if paused {
		return
	}
	if target == 0 {
		waitForExit = false
	}
	if target != hovering {
		hovering = target
		hover = dwell{}
	}
	if hover.ready(t, 160, target != 0 && !waitForExit && !fullscreen(fg)) {
		waitForExit = true
		restore(target, hidden[target])
		hover = dwell{}
		return
	}
	if fg != candidate || dragging {
		candidate = fg
		leave = dwell{}
	}
	if dragging || fg == 0 || hidden[fg] != nil || len(cfg.Apps) == 0 {
		return
	}
	id := pid(fg)
	path := executable(id)
	preferred, enabled := cfg.Apps[path]
	if !enabled || !normal(fg) {
		leave = dwell{}
		return
	}
	r, m := bounds(fg), monitor(fg)
	s := edge(r, m.Work, preferred)
	if last != r {
		last = r
		leave = dwell{}
	}
	if hold == fg {
		if r.contains(p) || s == automatic {
			hold = 0
		}
		leave = dwell{}
		return
	}
	if !leave.ready(t, cfg.Delay, s != automatic && !r.contains(p) && !zone(r, m.Work, s, cfg.Width).contains(p)) {
		return
	}
	leave = dwell{}
	if win("GetForegroundWindow") != fg || pid(fg) != id || !normal(fg) || bounds(fg) != r {
		return
	}
	if win("ShowWindowAsync", fg, 6) != 0 {
		hidden[fg] = &record{id, path, r, m.Work, s, false, t + 1000}
	}
}
