package memdraw

import (
	"github.com/paul-lalonde/devdraw-go/internal/draw"
)

// MemLine draws a line from p0 to p1 with given end styles, radius, and source.
func MemLine(dst *Memimage, p0, p1 draw.Point, end0, end1, radius int,
	src *Memimage, sp draw.Point, op draw.Drawop) {

	MemimageLine(dst, p0, p1, end0, end1, radius, src, sp, dst.Clipr, op)
}

// MemimageLine draws a line with explicit clipping rectangle.
func MemimageLine(dst *Memimage, p0, p1 draw.Point, end0, end1, radius int,
	src *Memimage, sp draw.Point, clipr draw.Rectangle, op draw.Drawop) {

	if dst == nil || src == nil {
		return
	}

	// For thick lines (radius > 0), we draw a filled rectangle along the line.
	// For thin lines (radius == 0), we use Bresenham.
	if radius <= 0 {
		bresenham(dst, p0, p1, src, sp, clipr, op)
		return
	}

	// Thick line: approximate with a rectangle swept along the line.
	// This is a simplification; the full C implementation handles end caps
	// and complex clipping.
	thick := radius*2 + 1
	bresenhamThick(dst, p0, p1, thick, src, sp, clipr, op)
}

// bresenham draws a 1-pixel wide line using Bresenham's algorithm.
func bresenham(dst *Memimage, p0, p1 draw.Point, src *Memimage, sp draw.Point,
	clipr draw.Rectangle, op draw.Drawop) {

	dx := p1.X - p0.X
	dy := p1.Y - p0.Y
	if dx < 0 {
		dx = -dx
	}
	if dy < 0 {
		dy = -dy
	}

	sx := 1
	if p0.X > p1.X {
		sx = -1
	}
	sy := 1
	if p0.Y > p1.Y {
		sy = -1
	}

	err := dx - dy
	x, y := p0.X, p0.Y

	for {
		pt := draw.Pt(x, y)
		if pt.X >= clipr.Min.X && pt.X < clipr.Max.X &&
			pt.Y >= clipr.Min.Y && pt.Y < clipr.Max.Y {
			Draw(dst, draw.Rect(x, y, x+1, y+1), src,
				draw.Pt(sp.X+(x-p0.X), sp.Y+(y-p0.Y)), MemOpaque, draw.ZP, op)
		}

		if x == p1.X && y == p1.Y {
			break
		}
		e2 := 2 * err
		if e2 > -dy {
			err -= dy
			x += sx
		}
		if e2 < dx {
			err += dx
			y += sy
		}
	}
}

// bresenhamThick draws a thick line by drawing a small rectangle at each point.
func bresenhamThick(dst *Memimage, p0, p1 draw.Point, thick int,
	src *Memimage, sp draw.Point, clipr draw.Rectangle, op draw.Drawop) {

	dx := p1.X - p0.X
	dy := p1.Y - p0.Y
	if dx < 0 {
		dx = -dx
	}
	if dy < 0 {
		dy = -dy
	}

	sx := 1
	if p0.X > p1.X {
		sx = -1
	}
	sy := 1
	if p0.Y > p1.Y {
		sy = -1
	}

	half := thick / 2
	err := dx - dy
	x, y := p0.X, p0.Y

	for {
		r := draw.Rect(x-half, y-half, x-half+thick, y-half+thick)
		cr := r
		if draw.RectClip(&cr, clipr) {
			Draw(dst, cr, src,
				draw.Pt(sp.X+(cr.Min.X-p0.X), sp.Y+(cr.Min.Y-p0.Y)),
				MemOpaque, draw.ZP, op)
		}

		if x == p1.X && y == p1.Y {
			break
		}
		e2 := 2 * err
		if e2 > -dy {
			err -= dy
			x += sx
		}
		if e2 < dx {
			err += dx
			y += sy
		}
	}
}

// MemLineBBox returns the bounding box of a line.
func MemLineBBox(p0, p1 draw.Point, end0, end1, radius int) draw.Rectangle {
	r := radius
	if r < 1 {
		r = 1
	}
	extra := r + 1
	if end0&draw.Endmask == draw.Endarrow || end1&draw.Endmask == draw.Endarrow {
		extra += r * 3 // rough arrow size estimate
	}
	minx := p0.X
	if p1.X < minx {
		minx = p1.X
	}
	miny := p0.Y
	if p1.Y < miny {
		miny = p1.Y
	}
	maxx := p0.X
	if p1.X > maxx {
		maxx = p1.X
	}
	maxy := p0.Y
	if p1.Y > maxy {
		maxy = p1.Y
	}
	return draw.Rect(minx-extra, miny-extra, maxx+extra+1, maxy+extra+1)
}
