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
