package memdraw

import (
	"github.com/paul-lalonde/devdraw-go/internal/draw"
)

// drawreplxy maps x into the range [min, max) for replicated images.
func drawreplxy(min, max, x int) int {
	sx := (x - min) % (max - min)
	if sx < 0 {
		sx += max - min
	}
	return sx + min
}

// drawrepl maps a point into an image's rectangle for replicated images.
func drawrepl(r draw.Rectangle, p draw.Point) draw.Point {
	p.X = drawreplxy(r.Min.X, r.Max.X, p.X)
	p.Y = drawreplxy(r.Min.Y, r.Max.Y, p.Y)
	return p
}

// DrawClip clips drawing parameters to valid ranges.
// Returns false if the result is empty.
// Matches C drawclip exactly.
func DrawClip(dst *Memimage, r *draw.Rectangle, src *Memimage, sp *draw.Point,
	mask *Memimage, mp *draw.Point, sr, mr *draw.Rectangle) bool {

	if r.Min.X >= r.Max.X || r.Min.Y >= r.Max.Y {
		return false
	}

	splitcoords := sp.X != mp.X || sp.Y != mp.Y

	// Clip to destination
	rmin := r.Min
	if !draw.RectClip(r, dst.R) || !draw.RectClip(r, dst.Clipr) {
		return false
	}
	// Move source and mask points by the clipping delta
	sp.X += r.Min.X - rmin.X
	sp.Y += r.Min.Y - rmin.Y
	mp.X += r.Min.X - rmin.X
	mp.Y += r.Min.Y - rmin.Y

	// Map destination rectangle into source coordinates
	sr.Min = *sp
	sr.Max.X = sp.X + r.Dx()
	sr.Max.Y = sp.Y + r.Dy()

	// Clip sr to source
	if !Repl(src) {
		if !draw.RectClip(sr, src.R) {
			return false
		}
	}
	if !draw.RectClip(sr, src.Clipr) {
		return false
	}

	// Compute and clip rectangle in mask
	if splitcoords {
		// Move mask point with source
		mp.X += sr.Min.X - sp.X
		mp.Y += sr.Min.Y - sp.Y
		mr.Min = *mp
		mr.Max.X = mp.X + sr.Dx()
		mr.Max.Y = mp.Y + sr.Dy()
		omr := *mr
		// Clip mr to mask
		if !Repl(mask) {
			if !draw.RectClip(mr, mask.R) {
				return false
			}
		}
		if !draw.RectClip(mr, mask.Clipr) {
			return false
		}
		// Reflect mask clips back to source
		sr.Min.X += mr.Min.X - omr.Min.X
		sr.Min.Y += mr.Min.Y - omr.Min.Y
		sr.Max.X += mr.Max.X - omr.Max.X
		sr.Max.Y += mr.Max.Y - omr.Max.Y
		*mp = mr.Min
	} else {
		if !Repl(mask) {
			if !draw.RectClip(sr, mask.R) {
				return false
			}
		}
		if !draw.RectClip(sr, mask.Clipr) {
			return false
		}
		*mp = sr.Min
	}

	// Move source clipping back to destination
	delta := draw.Pt(r.Min.X-sp.X, r.Min.Y-sp.Y)
	r.Min.X = sr.Min.X + delta.X
	r.Min.Y = sr.Min.Y + delta.Y
	r.Max.X = sr.Max.X + delta.X
	r.Max.Y = sr.Max.Y + delta.Y

	// Move source rectangle so sr.Min is in src.R
	if Repl(src) {
		dx := drawreplxy(src.R.Min.X, src.R.Max.X, sr.Min.X) - sr.Min.X
		dy := drawreplxy(src.R.Min.Y, src.R.Max.Y, sr.Min.Y) - sr.Min.Y
		sr.Min.X += dx
		sr.Min.Y += dy
		sr.Max.X += dx
		sr.Max.Y += dy
	}
	*sp = sr.Min

	// Move mask point so it is in mask.R
	*mp = drawrepl(mask.R, *mp)
	mr.Min = *mp
	mr.Max.X = mp.X + sr.Dx()
	mr.Max.Y = mp.Y + sr.Dy()

	return r.Min.X < r.Max.X && r.Min.Y < r.Max.Y
}

// Draw performs the Plan 9 draw operation: dst(r) = (src(sp) SRC mask(mp)) OP dst(r)
// This is the main Porter-Duff compositor entry point.
func Draw(dst *Memimage, r draw.Rectangle, src *Memimage, sp draw.Point,
	mask *Memimage, mp draw.Point, op draw.Drawop) {

	if dst == nil || src == nil || mask == nil {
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

	// Classify source — matches C _memimagedrawsetup lines 127-141
	if Repl(src) {
		par.State |= Replsrc
		if src.R.Dx() == 1 && src.R.Dy() == 1 {
			par.Sval = pixelAt(src, src.R.Min)
			par.State |= Simplesrc
			par.Srgba = ImgToRGBA(src, par.Sval)
			par.Sdval = RGBAToImg(dst, par.Srgba)
			if (par.Srgba & 0xFF) == 0xFF {
				par.State |= Fullsrc // source is fully opaque
			}
		}
	}

	// Classify mask — matches C _memimagedrawsetup lines 143-156
	// C's pixelbits replicates values to 32 bits, then checks mval == ~0.
	// Our pixelAt does NOT replicate, so we compare against all-ones for the depth.
	if Repl(mask) {
		par.State |= Replmask
		if mask.R.Dx() == 1 && mask.R.Dy() == 1 {
			par.Mval = pixelAt(mask, mask.R.Min)
			par.State |= Simplemask
			allOnes := uint32(1)<<uint(mask.Depth) - 1 // e.g. depth=1→1, depth=8→255, depth=32→0xFFFFFFFF
			if par.Mval == allOnes {
				par.State |= Fullmask // mask is all-ones (fully opaque)
			}
			par.Mrgba = ImgToRGBA(mask, par.Mval)
		}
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

// maskAlpha extracts the effective alpha from a mask pixel's RGBA value.
// For images with an explicit alpha channel (Falpha), returns the alpha byte.
// For greyscale masks (k1, k8) without alpha, returns the grey/red channel
// as the opacity value — matching C's greymaskread which relabels grey as alpha.
func maskAlpha(img *Memimage, rgba uint32) uint8 {
	if img.Flags&Falpha != 0 {
		return uint8(rgba) // explicit alpha channel
	}
	// No alpha channel: grey value is in r (high byte), use it as opacity.
	return uint8(rgba >> 24)
}

// drawImpl is the general pixel-by-pixel compositor.
// Handles overlapping src/dst on the same backing store by:
// 1. Reversing Y iteration direction when dst is below src (matching C's alphadraw)
// 2. Buffering source pixels per row when src.Data == dst.Data (matching C's readbyte needbuf)
func drawImpl(par *Memdrawparam) {
	dst := par.Dst
	src := par.Src
	mask := par.Mask
	r := par.R
	op := par.Op

	// Fast path: opaque mask + simple source + SoverD or S
	// No overlap concern: source is a constant value, not read from backing store.
	if par.State&(Simplesrc|Simplemask|Fullmask) == (Simplesrc|Simplemask|Fullmask) &&
		maskAlpha(mask, par.Mrgba) == 0xFF &&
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

	// Fast path: same-channel copy with opaque mask, no alpha.
	// Matches C memoptdraw lines 2232-2257. Handles overlapping regions
	// by reversing copy direction and using Go's copy() (which is memmove-safe).
	if par.State&(Simplemask|Fullmask) == (Simplemask|Fullmask) &&
		par.State&Replsrc == 0 &&
		src.Depth >= 8 && src.Chan == dst.Chan &&
		src.Flags&Falpha == 0 &&
		(op == draw.S || op == draw.SoverD) {

		nb := (r.Dx() * src.Depth) / 8
		swid := src.Width * 4
		dwid := dst.Width * 4
		sp0 := ByteAddr(src, par.SR.Min)
		dp0 := ByteAddr(dst, r.Min)
		dy := r.Dy()

		dir := 1
		if src.Data == dst.Data && dp0 > sp0 {
			dir = -1
		}
		if dir == -1 {
			sp0 += (dy - 1) * swid
			dp0 += (dy - 1) * dwid
			swid = -swid
			dwid = -dwid
		}
		for y := 0; y < dy; y++ {
			copy(dst.Data.Base[dp0:dp0+nb], src.Data.Base[sp0:sp0+nb])
			sp0 += swid
			dp0 += dwid
		}
		return
	}

	// Detect overlapping src/dst on same backing store.
	// Matches C: needbuf = (src->data == dst->data)
	// Only needed when source is not simple (actual pixel reads from backing store).
	needbuf := src.Data == dst.Data && par.State&Simplesrc == 0

	// Determine Y iteration direction.
	// When dst address > src address, iterate bottom-to-top to avoid clobbering
	// source rows we haven't read yet. Matches C's alphadraw dir logic.
	dir := 1
	if needbuf && ByteAddr(dst, r.Min) > ByteAddr(src, par.SR.Min) {
		dir = -1
	}

	dx := r.Dx()

	// Pre-allocate row buffer for source RGBA values when buffering is needed.
	// This prevents intra-row corruption: we read all source pixels for a row
	// before writing any destination pixels. Matches C's readbyte needbuf path.
	var srcBuf []uint32
	if needbuf {
		srcBuf = make([]uint32, dx)
	}

	starty, endy := r.Min.Y, r.Max.Y
	if dir == -1 {
		starty = r.Max.Y - 1
		endy = r.Min.Y - 1
	}

	// General case: pixel-by-pixel compositing with overlap handling
	for y := starty; y != endy; y += dir {
		// When buffering, pre-read all source pixels for this row
		if needbuf {
			for i := 0; i < dx; i++ {
				x := r.Min.X + i
				sx := par.SR.Min.X + (x - r.Min.X)
				sy := par.SR.Min.Y + (y - r.Min.Y)
				if Repl(src) {
					sx = src.R.Min.X + mod(sx-src.R.Min.X, src.R.Dx())
					sy = src.R.Min.Y + mod(sy-src.R.Min.Y, src.R.Dy())
				}
				sv := pixelAt(src, draw.Pt(sx, sy))
				srcBuf[i] = ImgToRGBA(src, sv)
			}
		}

		for i := 0; i < dx; i++ {
			x := r.Min.X + i
			dp := draw.Pt(x, y)

			// Compute source pixel
			var srgba uint32
			if par.State&Simplesrc != 0 {
				srgba = par.Srgba
			} else if needbuf {
				srgba = srcBuf[i]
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
				ma = maskAlpha(mask, par.Mrgba)
			} else {
				mx := par.MR.Min.X + (x - r.Min.X)
				my := par.MR.Min.Y + (y - r.Min.Y)
				if Repl(mask) {
					mx = mask.R.Min.X + mod(mx-mask.R.Min.X, mask.R.Dx())
					my = mask.R.Min.Y + mod(my-mask.R.Min.Y, mask.R.Dy())
				}
				mv := pixelAt(mask, draw.Pt(mx, my))
				mrgba := ImgToRGBA(mask, mv)
				ma = maskAlpha(mask, mrgba)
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
