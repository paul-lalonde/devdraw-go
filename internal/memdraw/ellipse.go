package memdraw

import (
	"math"

	"github.com/paul-lalonde/devdraw-go/internal/draw"
)

// MemEllipse draws an ellipse centered at c with semi-axes a and b,
// thickness thick, using src at sp, with compositing op.
func MemEllipse(dst *Memimage, c draw.Point, a, b, thick int,
	src *Memimage, sp draw.Point, op draw.Drawop) {

	MemArc(dst, c, a, b, thick, src, sp, 0, 64*360, op)
}

// MemArc draws an arc of an ellipse.
// alpha and phi are in fixed-point (64ths of a degree): 0 to 64*360.
func MemArc(dst *Memimage, c draw.Point, a, b, thick int,
	src *Memimage, sp draw.Point, alpha, phi int, op draw.Drawop) {

	if dst == nil || src == nil {
		return
	}
	if a < 0 {
		a = -a
	}
	if b < 0 {
		b = -b
	}

	fill := thick < 0
	if fill {
		thick = 0
	}

	if fill {
		fillEllipse(dst, c, a, b, src, sp, op)
	} else {
		strokeEllipse(dst, c, a, b, thick, src, sp, op)
	}
}

// MemFillEllipse fills an ellipse.
func MemFillEllipse(dst *Memimage, c draw.Point, a, b int,
	src *Memimage, sp draw.Point, op draw.Drawop) {
	fillEllipse(dst, c, a, b, src, sp, op)
}

// fillEllipse fills an ellipse using scanline approach.
func fillEllipse(dst *Memimage, c draw.Point, a, b int,
	src *Memimage, sp draw.Point, op draw.Drawop) {

	if a == 0 || b == 0 {
		return
	}

	for y := -b; y <= b; y++ {
		// x^2/a^2 + y^2/b^2 = 1  =>  x = a * sqrt(1 - y^2/b^2)
		t := 1.0 - float64(y)*float64(y)/(float64(b)*float64(b))
		if t < 0 {
			t = 0
		}
		w := int(float64(a)*math.Sqrt(t) + 0.5)
		if w > 0 {
			r := draw.Rect(c.X-w, c.Y+y, c.X+w+1, c.Y+y+1)
			cr := r
			if draw.RectClip(&cr, dst.Clipr) {
				Draw(dst, cr, src,
					draw.Pt(sp.X+(cr.Min.X-c.X), sp.Y+(cr.Min.Y-c.Y)),
					MemOpaque, draw.ZP, op)
			}
		}
	}
}

// strokeEllipse draws an ellipse outline using Bresenham-style midpoint algorithm.
func strokeEllipse(dst *Memimage, c draw.Point, a, b, thick int,
	src *Memimage, sp draw.Point, op draw.Drawop) {

	if a == 0 && b == 0 {
		return
	}

	half := thick / 2
	th := thick
	if th < 1 {
		th = 1
	}

	// Use parametric approach for simplicity
	steps := 4 * (a + b)
	if steps < 64 {
		steps = 64
	}

	for i := 0; i < steps; i++ {
		angle := 2.0 * math.Pi * float64(i) / float64(steps)
		x := int(float64(a)*math.Cos(angle) + 0.5)
		y := int(float64(b)*math.Sin(angle) + 0.5)

		px := c.X + x
		py := c.Y + y

		r := draw.Rect(px-half, py-half, px-half+th, py-half+th)
		cr := r
		if draw.RectClip(&cr, dst.Clipr) {
			Draw(dst, cr, src,
				draw.Pt(sp.X+(cr.Min.X-c.X), sp.Y+(cr.Min.Y-c.Y)),
				MemOpaque, draw.ZP, op)
		}
	}
}
