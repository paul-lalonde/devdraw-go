package memdraw

import (
	"sort"

	"github.com/paul-lalonde/devdraw-go/internal/draw"
)

// MemPoly draws a polyline.
func MemPoly(dst *Memimage, pts []draw.Point, end0, end1, radius int,
	src *Memimage, sp draw.Point, op draw.Drawop) {

	if len(pts) < 2 {
		return
	}
	for i := 1; i < len(pts); i++ {
		e0 := draw.Endsquare
		e1 := draw.Endsquare
		if i == 1 {
			e0 = end0
		}
		if i == len(pts)-1 {
			e1 = end1
		}
		MemLine(dst, pts[i-1], pts[i], e0, e1, radius, src,
			draw.Pt(sp.X+(pts[i-1].X-pts[0].X), sp.Y+(pts[i-1].Y-pts[0].Y)), op)
	}
}

// MemFillPoly fills a polygon using scanline rasterization.
func MemFillPoly(dst *Memimage, pts []draw.Point, wind int,
	src *Memimage, sp draw.Point, op draw.Drawop) {

	if dst == nil || src == nil || len(pts) < 3 {
		return
	}

	// Find bounding box
	minY := pts[0].Y
	maxY := pts[0].Y
	for _, p := range pts[1:] {
		if p.Y < minY {
			minY = p.Y
		}
		if p.Y > maxY {
			maxY = p.Y
		}
	}

	// Clip to dst
	if minY < dst.Clipr.Min.Y {
		minY = dst.Clipr.Min.Y
	}
	if maxY > dst.Clipr.Max.Y {
		maxY = dst.Clipr.Max.Y
	}

	// Scanline fill
	n := len(pts)
	for y := minY; y < maxY; y++ {
		var xints []int

		// Find intersections with this scanline
		j := n - 1
		for i := 0; i < n; i++ {
			y1 := pts[i].Y
			y2 := pts[j].Y
			if (y1 <= y && y < y2) || (y2 <= y && y < y1) {
				x := pts[i].X + (y-y1)*(pts[j].X-pts[i].X)/(y2-y1)
				xints = append(xints, x)
			}
			j = i
		}

		sort.Ints(xints)

		// Fill between pairs
		for i := 0; i+1 < len(xints); i += 2 {
			x0 := xints[i]
			x1 := xints[i+1]
			if x0 < dst.Clipr.Min.X {
				x0 = dst.Clipr.Min.X
			}
			if x1 > dst.Clipr.Max.X {
				x1 = dst.Clipr.Max.X
			}
			if x0 < x1 {
				r := draw.Rect(x0, y, x1, y+1)
				Draw(dst, r, src,
					draw.Pt(sp.X+(x0-pts[0].X), sp.Y+(y-pts[0].Y)),
					MemOpaque, draw.ZP, op)
			}
		}
	}
}
