package devdraw

import (
	"github.com/paul-lalonde/devdraw-go/internal/draw"
	"github.com/paul-lalonde/devdraw-go/internal/memdraw"
)

// drawchar draws one glyph from a font and advances the pen position.
// Matches C drawchar exactly.
func drawchar(dst *memdraw.Memimage, p draw.Point, src *memdraw.Memimage, sp *draw.Point,
	font *DImage, index int, op draw.Drawop) draw.Point {

	fc := &font.Fchar[index]
	r := draw.Rectangle{
		Min: draw.Point{X: p.X + int(fc.Left), Y: p.Y - (font.Ascent - int(fc.MinY))},
	}
	r.Max.X = r.Min.X + (fc.MaxX - fc.MinX)
	r.Max.Y = r.Min.Y + (int(fc.MaxY) - int(fc.MinY))
	sp1 := draw.Point{X: sp.X + int(fc.Left), Y: sp.Y + int(fc.MinY)}

	memdraw.Draw(dst, r, src, sp1, font.Image, draw.Pt(fc.MinX, int(fc.MinY)), op)
	p.X += int(fc.Width)
	sp.X += int(fc.Width)
	return p
}
