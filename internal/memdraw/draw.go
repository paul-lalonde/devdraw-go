package memdraw

import (
	"github.com/paul-lalonde/devdraw-go/internal/draw"
)

// DrawClip clips drawing parameters to valid ranges.
// Returns false if the result is empty.
func DrawClip(dst *Memimage, r *draw.Rectangle, src *Memimage, sp *draw.Point,
	mask *Memimage, mp *draw.Point, sr, mr *draw.Rectangle) bool {

	if r.Min.X >= r.Max.X || r.Min.Y >= r.Max.Y {
		return false
	}

	// Clip to dst
	if !draw.RectClip(r, dst.Clipr) {
		return false
	}

	// Adjust source and mask points
	sp.X += r.Min.X - sr.Min.X
	sp.Y += r.Min.Y - sr.Min.Y
	mp.X += r.Min.X - mr.Min.X
	mp.Y += r.Min.Y - mr.Min.Y

	*sr = *r
	sr.Min = *sp
	sr.Max = sp.Add(draw.Pt(r.Dx(), r.Dy()))
	*mr = *r
	mr.Min = *mp
	mr.Max = mp.Add(draw.Pt(r.Dx(), r.Dy()))

	// Clip to src
	if src != nil && !Repl(src) {
		if !draw.RectClip(sr, src.Clipr) {
			return false
		}
		dx := sr.Min.X - sp.X
		dy := sr.Min.Y - sp.Y
		r.Min.X += dx
		r.Min.Y += dy
		mr.Min.X += dx
		mr.Min.Y += dy
		dx = r.Dx() - sr.Dx()
		dy = r.Dy() - sr.Dy()
		if dx > 0 {
			r.Max.X -= dx
			mr.Max.X -= dx
		}
		if dy > 0 {
			r.Max.Y -= dy
			mr.Max.Y -= dy
		}
	}

	// Clip to mask
	if mask != nil && !Repl(mask) {
		if !draw.RectClip(mr, mask.Clipr) {
			return false
		}
		dx := mr.Min.X - mp.X
		dy := mr.Min.Y - mp.Y
		r.Min.X += dx
		r.Min.Y += dy
		sr.Min.X += dx
		sr.Min.Y += dy
		dx = r.Dx() - mr.Dx()
		dy = r.Dy() - mr.Dy()
		if dx > 0 {
			r.Max.X -= dx
			sr.Max.X -= dx
		}
		if dy > 0 {
			r.Max.Y -= dy
			sr.Max.Y -= dy
		}
	}

	return r.Min.X < r.Max.X && r.Min.Y < r.Max.Y
}

// Draw performs the Plan 9 draw operation: dst(r) = (src(sp) SRC mask(mp)) OP dst(r)
// This is the main Porter-Duff compositor entry point.
func Draw(dst *Memimage, r draw.Rectangle, src *Memimage, sp draw.Point,
	mask *Memimage, mp draw.Point, op draw.Drawop) {

	if dst == nil || src == nil || mask == nil {
		return
	}
	if dst.Layer != nil {
		// TODO: layer-aware draw
		return
	}

	par := setupDraw(dst, r, src, sp, mask, mp, op)
	if par == nil {
		return
	}

	drawImpl(par)
}

// MemimageDraw is an alias matching the C function name.
func MemimageDraw(dst *Memimage, r draw.Rectangle, src *Memimage, sp draw.Point,
	mask *Memimage, mp draw.Point, op draw.Drawop) {
	Draw(dst, r, src, sp, mask, mp, op)
}

// setupDraw prepares draw parameters and clips.
func setupDraw(dst *Memimage, r draw.Rectangle, src *Memimage, sp draw.Point,
	mask *Memimage, mp draw.Point, op draw.Drawop) *Memdrawparam {

	sr := r
	sr.Min = sp
	sr.Max = sp.Add(draw.Pt(r.Dx(), r.Dy()))
	mr := r
	mr.Min = mp
	mr.Max = mp.Add(draw.Pt(r.Dx(), r.Dy()))

	origR := r
	if !DrawClip(dst, &r, src, &sp, mask, &mp, &sr, &mr) {
		return nil
	}
	_ = origR

	par := &Memdrawparam{
		Dst:  dst,
		R:    r,
		Src:  src,
		SR:   sr,
		Mask: mask,
		MR:   mr,
		Op:   op,
	}

	// Classify source and mask
	if Repl(src) && src.R.Dx() == 1 && src.R.Dy() == 1 {
		par.State |= Simplesrc | Fullsrc
		par.Sval = pixelAt(src, src.R.Min)
		par.Srgba = ImgToRGBA(src, par.Sval)
		par.Sdval = RGBAToImg(dst, par.Srgba)
	}
	if Repl(src) && draw.RectInRect(r, sr) {
		par.State |= Fullsrc
	}
	if Repl(src) {
		par.State |= Replsrc
	}

	if Repl(mask) && mask.R.Dx() == 1 && mask.R.Dy() == 1 {
		par.State |= Simplemask | Fullmask
		par.Mval = pixelAt(mask, mask.R.Min)
		par.Mrgba = ImgToRGBA(mask, par.Mval)
	}
	if Repl(mask) && draw.RectInRect(r, mr) {
		par.State |= Fullmask
	}
	if Repl(mask) {
		par.State |= Replmask
	}

	return par
}

// pixelAt reads a pixel from an image at the given point.
func pixelAt(i *Memimage, p draw.Point) uint32 {
	if i.Depth >= 8 {
		addr := ByteAddr(i, p)
		nbytes := i.Depth / 8
		var v uint32
		// Pixels are stored in little-endian byte order in memory.
		for j := nbytes - 1; j >= 0; j-- {
			v = v<<8 | uint32(i.Data.Base[addr+j])
		}
		return v
	}
	// Sub-byte pixels
	addr := ByteAddr(i, p)
	ppb := 8 / i.Depth
	shift := uint((ppb - 1 - (p.X % ppb)) * i.Depth)
	mask := uint32((1 << i.Depth) - 1)
	return (uint32(i.Data.Base[addr]) >> shift) & mask
}

// setPixel writes a pixel to an image at the given point.
func setPixel(i *Memimage, p draw.Point, val uint32) {
	if i.Depth >= 8 {
		addr := ByteAddr(i, p)
		nbytes := i.Depth / 8
		for j := 0; j < nbytes; j++ {
			i.Data.Base[addr+j] = byte(val)
			val >>= 8
		}
		return
	}
	// Sub-byte pixels
	addr := ByteAddr(i, p)
	ppb := 8 / i.Depth
	shift := uint((ppb - 1 - (p.X % ppb)) * i.Depth)
	mask := byte((1 << i.Depth) - 1)
	i.Data.Base[addr] = (i.Data.Base[addr] &^ (mask << shift)) | byte(val&uint32(mask))<<shift
}

// drawImpl is the general pixel-by-pixel compositor.
// For production, this should be optimized with the memoptdraw fast paths from C.
func drawImpl(par *Memdrawparam) {
	dst := par.Dst
	src := par.Src
	mask := par.Mask
	r := par.R
	op := par.Op

	// Fast path: opaque mask + simple source + SoverD or S
	if par.State&(Simplesrc|Simplemask|Fullmask) == (Simplesrc|Simplemask|Fullmask) &&
		(par.Mrgba&0xFF) == 0xFF &&
		(op == draw.S || op == draw.SoverD) {

		if (par.Srgba & 0xFF) == 0xFF { // opaque source
			v := par.Sdval
			for y := r.Min.Y; y < r.Max.Y; y++ {
				for x := r.Min.X; x < r.Max.X; x++ {
					setPixel(dst, draw.Pt(x, y), v)
				}
			}
			return
		}
	}

	// General case: pixel-by-pixel compositing
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			dp := draw.Pt(x, y)

			// Compute source pixel
			var srgba uint32
			if par.State&Simplesrc != 0 {
				srgba = par.Srgba
			} else {
				sx := par.SR.Min.X + (x - r.Min.X)
				sy := par.SR.Min.Y + (y - r.Min.Y)
				if Repl(src) {
					sx = src.R.Min.X + mod(sx-src.R.Min.X, src.R.Dx())
					sy = src.R.Min.Y + mod(sy-src.R.Min.Y, src.R.Dy())
				}
				sv := pixelAt(src, draw.Pt(sx, sy))
				srgba = ImgToRGBA(src, sv)
			}

			// Compute mask pixel
			var ma uint8
			if par.State&Simplemask != 0 {
				ma = uint8(par.Mrgba)
			} else {
				mx := par.MR.Min.X + (x - r.Min.X)
				my := par.MR.Min.Y + (y - r.Min.Y)
				if Repl(mask) {
					mx = mask.R.Min.X + mod(mx-mask.R.Min.X, mask.R.Dx())
					my = mask.R.Min.Y + mod(my-mask.R.Min.Y, mask.R.Dy())
				}
				mv := pixelAt(mask, draw.Pt(mx, my))
				mrgba := ImgToRGBA(mask, mv)
				ma = uint8(mrgba) // alpha channel
			}

			if ma == 0 && (op == draw.SoverD || op == draw.S) {
				continue
			}

			// Get dst pixel
			drgba := ImgToRGBA(dst, pixelAt(dst, dp))

			// Apply mask to source alpha
			sr := uint8(srgba >> 24)
			sg := uint8(srgba >> 16)
			sb := uint8(srgba >> 8)
			sa := uint8(srgba)

			dr := uint8(drgba >> 24)
			dg := uint8(drgba >> 16)
			db := uint8(drgba >> 8)
			da := uint8(drgba)

			// Premultiply source by mask
			if ma != 0xFF {
				sr = uint8(uint32(sr) * uint32(ma) / 255)
				sg = uint8(uint32(sg) * uint32(ma) / 255)
				sb = uint8(uint32(sb) * uint32(ma) / 255)
				sa = uint8(uint32(sa) * uint32(ma) / 255)
			}

			// Porter-Duff compositing
			var rr, rg, rb, ra uint8
			switch op {
			case draw.Clear:
				rr, rg, rb, ra = 0, 0, 0, 0
			case draw.S:
				rr, rg, rb, ra = sr, sg, sb, sa
			case draw.SoverD:
				t := 255 - sa
				rr = sr + uint8(uint32(dr)*uint32(t)/255)
				rg = sg + uint8(uint32(dg)*uint32(t)/255)
				rb = sb + uint8(uint32(db)*uint32(t)/255)
				ra = sa + uint8(uint32(da)*uint32(t)/255)
			case draw.SinD:
				rr = uint8(uint32(sr) * uint32(da) / 255)
				rg = uint8(uint32(sg) * uint32(da) / 255)
				rb = uint8(uint32(sb) * uint32(da) / 255)
				ra = uint8(uint32(sa) * uint32(da) / 255)
			case draw.SoutD:
				t := 255 - da
				rr = uint8(uint32(sr) * uint32(t) / 255)
				rg = uint8(uint32(sg) * uint32(t) / 255)
				rb = uint8(uint32(sb) * uint32(t) / 255)
				ra = uint8(uint32(sa) * uint32(t) / 255)
			case draw.SatopD:
				rr = uint8((uint32(sr)*uint32(da) + uint32(dr)*(255-uint32(sa))) / 255)
				rg = uint8((uint32(sg)*uint32(da) + uint32(dg)*(255-uint32(sa))) / 255)
				rb = uint8((uint32(sb)*uint32(da) + uint32(db)*(255-uint32(sa))) / 255)
				ra = uint8((uint32(sa)*uint32(da) + uint32(da)*(255-uint32(sa))) / 255)
			case draw.SxorD:
				rr = uint8((uint32(sr)*(255-uint32(da)) + uint32(dr)*(255-uint32(sa))) / 255)
				rg = uint8((uint32(sg)*(255-uint32(da)) + uint32(dg)*(255-uint32(sa))) / 255)
				rb = uint8((uint32(sb)*(255-uint32(da)) + uint32(db)*(255-uint32(sa))) / 255)
				ra = uint8((uint32(sa)*(255-uint32(da)) + uint32(da)*(255-uint32(sa))) / 255)
			case draw.D:
				rr, rg, rb, ra = dr, dg, db, da
			case draw.DoverS:
				t := 255 - da
				rr = dr + uint8(uint32(sr)*uint32(t)/255)
				rg = dg + uint8(uint32(sg)*uint32(t)/255)
				rb = db + uint8(uint32(sb)*uint32(t)/255)
				ra = da + uint8(uint32(sa)*uint32(t)/255)
			case draw.DinS:
				rr = uint8(uint32(dr) * uint32(sa) / 255)
				rg = uint8(uint32(dg) * uint32(sa) / 255)
				rb = uint8(uint32(db) * uint32(sa) / 255)
				ra = uint8(uint32(da) * uint32(sa) / 255)
			case draw.DoutS:
				t := 255 - sa
				rr = uint8(uint32(dr) * uint32(t) / 255)
				rg = uint8(uint32(dg) * uint32(t) / 255)
				rb = uint8(uint32(db) * uint32(t) / 255)
				ra = uint8(uint32(da) * uint32(t) / 255)
			case draw.DatopS:
				rr = uint8((uint32(dr)*uint32(sa) + uint32(sr)*(255-uint32(da))) / 255)
				rg = uint8((uint32(dg)*uint32(sa) + uint32(sg)*(255-uint32(da))) / 255)
				rb = uint8((uint32(db)*uint32(sa) + uint32(sb)*(255-uint32(da))) / 255)
				ra = uint8((uint32(da)*uint32(sa) + uint32(sa)*(255-uint32(da))) / 255)
			default:
				rr, rg, rb, ra = sr, sg, sb, sa
			}

			result := uint32(rr)<<24 | uint32(rg)<<16 | uint32(rb)<<8 | uint32(ra)
			setPixel(dst, dp, RGBAToImg(dst, result))
		}
	}
}

// mod returns a%b but always positive (mathematical modulo).
func mod(a, b int) int {
	if b <= 0 {
		return 0
	}
	r := a % b
	if r < 0 {
		r += b
	}
	return r
}
