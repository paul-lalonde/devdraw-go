package memdraw

import (
	"github.com/paul-lalonde/devdraw-go/internal/draw"
)

// MemImageString draws a string using a subfont.
// Returns the point where drawing ended (for the next character).
func MemImageString(dst *Memimage, p draw.Point, src *Memimage, sp draw.Point,
	f *Memsubfont, s string) draw.Point {

	if dst == nil || src == nil || f == nil {
		return p
	}

	for i := 0; i < len(s); i++ {
		c := int(s[i])
		if c < 0 || c >= f.N {
			continue
		}
		ci := f.Info[c]
		cw := f.Info[c+1].X - ci.X

		if cw > 0 {
			r := draw.Rect(p.X+int(ci.Left), p.Y+int(ci.Top),
				p.X+int(ci.Left)+cw, p.Y+int(ci.Bottom))

			// Use the subfont bits as mask
			sr := draw.Rect(ci.X, int(ci.Top), ci.X+cw, int(ci.Bottom))
			_ = sr

			Draw(dst, r, src, sp, f.Bits,
				draw.Pt(ci.X, int(ci.Top)), draw.SoverD)
		}

		p.X += int(ci.Width)
	}
	return p
}
