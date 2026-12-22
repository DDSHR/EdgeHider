package main

type point struct{ X, Y int32 }
type rect struct{ Left, Top, Right, Bottom int32 }
type side int

const (
	automatic side = iota
	left
	right
	top
)

var directions = []string{"自动", "左侧", "右侧", "顶部"}

func (r rect) contains(p point) bool {
	return p.X >= r.Left && p.X < r.Right && p.Y >= r.Top && p.Y < r.Bottom
}
func (r rect) covers(b rect) bool {
	return r.Left <= b.Left+2 && r.Top <= b.Top+2 && r.Right >= b.Right-2 && r.Bottom >= b.Bottom-2
}
func edge(r, work rect, preferred side) side {
	best, distance := automatic, int32(13)
	for i, d := range []int32{r.Left - work.Left, work.Right - r.Right, r.Top - work.Top} {
		s := side(i + 1)
		if d < 0 {
			d = -d
		}
		if (preferred == automatic || preferred == s) && d < distance {
			best, distance = s, d
		}
	}
	return best
}
func zone(r, work rect, s side, width int32) rect {
	z := rect{max(r.Left, work.Left), max(r.Top, work.Top), min(r.Right, work.Right), min(r.Bottom, work.Bottom)}
	switch s {
	case left:
		z.Left = work.Left
		z.Right = z.Left + width
	case right:
		z.Right = work.Right
		z.Left = z.Right - width
	case top:
		z.Top = work.Top
		z.Bottom = z.Top + width
	default:
		return rect{}
	}
	return z
}

type dwell struct {
	since  int64
	active bool
}

func (d *dwell) ready(now, delay int64, condition bool) bool {
	if !condition {
		d.active = false
		return false
	}
	if !d.active {
		d.since = now
		d.active = true
	}
	return now-d.since >= delay
}

// Move the outer Win32 rectangle by the visible DWM frame's displacement.
func parked(raw, visible, work rect, s side, peek int32) rect {
	var dx, dy int32
	switch s {
	case left:
		dx = work.Left + peek - visible.Right
	case right:
		dx = work.Right - peek - visible.Left
	case top:
		dy = work.Top + peek - visible.Bottom
	}
	return rect{raw.Left + dx, raw.Top + dy, raw.Right + dx, raw.Bottom + dy}
}

func (r rect) overlaps(b rect) bool {
	return r.Left < b.Right && r.Right > b.Left && r.Top < b.Bottom && r.Bottom > b.Top
}

func labelBox(work rect, s side, slot int32) rect {
	offset := int32(0)
	if slot%2 == 0 {
		offset = -slot / 2 * 36
	} else {
		offset = (slot + 1) / 2 * 36
	}
	x, y := (work.Left+work.Right)/2-16, (work.Top+work.Bottom)/2-16
	switch s {
	case left:
		x = work.Left
		y += offset
	case right:
		x = work.Right - 32
		y += offset
	case top:
		y = work.Top
		x += offset
	}
	return rect{x, y, x + 32, y + 32}
}
