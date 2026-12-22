package main

import (
	"time"
	"unsafe"
)

type record struct {
	id                    uint32
	path                  string
	area, work            rect
	edge                  side
	restoring, done, sent bool
	start                 int64
	dest, from, box       rect
	tab, icon             uintptr
}

var hidden = map[uintptr]*record{}
var started = time.Now()
var candidate, hold, revealed uintptr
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
	if same(h, r) {
		if win("IsIconic", h) != 0 || win("IsZoomed", h) != 0 {
			win("ShowWindowAsync", h, 9)
		}
		move(h, r.area.Left, r.area.Top)
		hold = h
	}
	remove(h, r)
}
func restoreAll() {
	revealed = 0
	for h, r := range hidden {
		restore(h, r)
	}
	candidate = 0
	hovering = 0
	leave = dwell{}
	hover = dwell{}
}

var nextScan int64

func tick() {
	if locked || inMenu {
		return
	}
	t := now()
	if t < nextScan {
		for h, r := range hidden {
			if !r.done && pid(h) == r.id {
				animate(h, r, t)
			}
		}
		return
	}
	nextScan = t + 90
	var p point
	if win("GetCursorPos", uintptr(unsafe.Pointer(&p))) == 0 {
		return
	}
	fg := win("GetForegroundWindow")
	if revealed != 0 && hidden[revealed] == nil && !fullscreen(fg) {
		fg = revealed
	}
	dragging := keyDown(1) || keyDown(2)
	var target uintptr
	for h, r := range hidden {
		if pid(h) != r.id {
			remove(h, r)
			continue
		}
		if paused || win("IsWindowVisible", h) == 0 || win("IsIconic", h) != 0 || win("IsZoomed", h) != 0 {
			restore(h, r)
			continue
		}
		if !r.done {
			animate(h, r, t)
			continue
		}
		if cloaked(h) {
			win("ShowWindow", r.tab, 0)
			continue
		}
		if win("IsWindowVisible", r.tab) == 0 {
			win("ShowWindow", r.tab, 4)
		}
		if !dragging && (r.box.contains(p) || zone(r.box, r.work, r.edge, cfg.Width).contains(p)) {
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
		reveal(target, hidden[target])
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
		if fg == revealed {
			revealed = 0
		}
		leave = dwell{}
		return
	}
	r, m := bounds(fg), monitor(fg)
	s := edge(r, m.Work, preferred)
	if s == automatic && fg == revealed {
		revealed = 0
	}
	if last != r {
		last = r
		leave = dwell{}
	}
	if hold == fg {
		if r.contains(p) || s == automatic || !zone(r, m.Work, s, cfg.Width).contains(p) {
			hold = 0
		}
		leave = dwell{}
		return
	}
	if !leave.ready(t, cfg.Delay, s != automatic && !r.contains(p) && !zone(r, m.Work, s, cfg.Width).contains(p)) {
		return
	}
	leave = dwell{}
	if (fg != revealed && win("GetForegroundWindow") != fg) || pid(fg) != id || !normal(fg) || bounds(fg) != r {
		return
	}
	if beginHide(fg, s, r, m) && fg == revealed {
		revealed = 0
	}
}
