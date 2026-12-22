package main

import "testing"

func TestDetection(t *testing.T) {
	work := rect{-1920, -100, 0, 940}
	for _, c := range []struct {
		r    rect
		want side
	}{
		{rect{-1000, 640, -600, 940}, automatic},
		{rect{-1918, 640, -1518, 940}, left},
		{rect{-400, 640, 0, 940}, right},
		{rect{-800, -99, -300, 400}, top},
	} {
		if got := edge(c.r, work, automatic); got != c.want {
			t.Errorf("%v: got %d", c.r, got)
		}
	}
	if edge(rect{-400, 640, 0, 940}, work, left) != automatic {
		t.Fatal("fixed direction ignored")
	}
	if !(rect{-2000, -110, 4, 1100}).covers(work) {
		t.Fatal("capture overlay")
	}
}
func TestHotZone(t *testing.T) {
	work := rect{0, 0, 1200, 800}
	z := zone(rect{890, 100, 1195, 500}, work, right, 6)
	if !z.contains(point{1199, 120}) || z.contains(point{1193, 120}) || z.contains(point{1199, 510}) {
		t.Fatal(z)
	}
}
func TestDwell(t *testing.T) {
	var d dwell
	if d.ready(0, 500, true) || d.ready(499, 500, true) || d.ready(600, 500, false) || d.ready(700, 500, true) || !d.ready(1200, 500, true) {
		t.Fatal("delay or cancellation")
	}
}

func TestEdgeStripAndSharedBoundary(t *testing.T) {
	w := rect{-1280, 0, 0, 900}
	raw := rect{-1288, 92, -872, 508}
	visible := rect{-1280, 100, -880, 500}
	if got := parked(raw, visible, w, left, 5); got.Right-8 != w.Left+5 || got.Top != raw.Top {
		t.Fatal(got)
	}
	if got := parked(raw, visible, w, right, 0); got.Left+8 != 0 || !got.overlaps(rect{0, 0, 1920, 1080}) {
		t.Fatal(got)
	}
	if got := parked(raw, visible, w, top, 10); got.Bottom-8 != 10 || got.Left != raw.Left {
		t.Fatal(got)
	}
	for _, s := range []side{left, right, top} {
		if labelBox(w, s, 0).overlaps(labelBox(w, s, 1)) {
			t.Fatal("overlapping tabs")
		}
	}
}
