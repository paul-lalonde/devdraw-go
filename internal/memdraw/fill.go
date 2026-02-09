package memdraw

import (
	"encoding/binary"

	"github.com/paul-lalonde/devdraw-go/internal/draw"
)

// RGB2K converts RGB to greyscale using the standard luminance formula.
// Matches C: #define RGB2K(r,g,b) ((156763*(r)+307758*(g)+59769*(b))>>19)
func RGB2K(r, g, b uint8) uint8 {
	return uint8((156763*uint32(r) + 307758*uint32(g) + 59769*uint32(b)) >> 19)
}

// ImgToRGBA converts a pixel value in image format to RGBA (r<<24|g<<16|b<<8|a).
// Matches C _imgtorgba exactly.
func ImgToRGBA(img *Memimage, val uint32) uint32 {
	var r, g, b, a uint8
	a = 0xFF
	for chan_ := img.Chan; chan_ != 0; chan_ >>= 8 {
		nb := draw.NBITS(chan_)
		ov := int(val & ((1 << nb) - 1))
		cv := ov
		val >>= nb

		// Replicate bits upward to fill 8 bits, then shift to top 8.
		nbx := nb
		for nbx < 8 {
			cv |= cv << nbx
			nbx *= 2
		}
		cv >>= (nbx - 8)

		switch draw.TYPE(chan_) {
		case draw.CRed:
			r = uint8(cv)
		case draw.CGreen:
			g = uint8(cv)
		case draw.CBlue:
			b = uint8(cv)
		case draw.CAlpha:
			a = uint8(cv)
		case draw.CGrey:
			r, g, b = uint8(cv), uint8(cv), uint8(cv)
		case draw.CMap:
			if img.Cmap != nil {
				p := img.Cmap.Cmap2rgb[3*ov:]
				r, g, b = p[0], p[1], p[2]
			}
		}
	}
	return uint32(r)<<24 | uint32(g)<<16 | uint32(b)<<8 | uint32(a)
}

// RGBAToImg converts an RGBA value (r<<24|g<<16|b<<8|a) to image-format pixel value.
func RGBAToImg(img *Memimage, rgba uint32) uint32 {
	r := uint8(rgba >> 24)
	g := uint8(rgba >> 16)
	b := uint8(rgba >> 8)
	a := uint8(rgba)

	var v uint32
	d := 0
	for chan_ := img.Chan; chan_ != 0; chan_ >>= 8 {
		nb := draw.NBITS(chan_)
		switch draw.TYPE(chan_) {
		case draw.CRed:
			v |= uint32(r>>(8-nb)) << d
		case draw.CGreen:
			v |= uint32(g>>(8-nb)) << d
		case draw.CBlue:
			v |= uint32(b>>(8-nb)) << d
		case draw.CAlpha:
			v |= uint32(a>>(8-nb)) << d
		case draw.CMap:
			if img.Cmap != nil {
				m := img.Cmap.Rgb2cmap[(uint32(r>>4))*256+(uint32(g>>4))*16+uint32(b>>4)]
				v |= uint32(m>>(8-nb)) << d
			}
		case draw.CGrey:
			m := RGB2K(r, g, b)
			v |= uint32(m>>(8-nb)) << d
		}
		d += nb
	}
	return v
}

// FillColor fills an image with a solid RGBA color value.
func FillColor(i *Memimage, val uint32) {
	if val == draw.DNofill {
		return
	}

	bits := RGBAToImg(i, val)

	if i.Depth == 24 {
		// 24-bit images: fill byte by byte
		p := [3]byte{byte(bits), byte(bits >> 8), byte(bits >> 16)}
		for y := i.R.Min.Y; y < i.R.Max.Y; y++ {
			addr := ByteAddr(i, draw.Pt(i.R.Min.X, y))
			dx := i.R.Dx()
			for x := 0; x < dx; x++ {
				i.Data.Base[addr+x*3] = p[0]
				i.Data.Base[addr+x*3+1] = p[1]
				i.Data.Base[addr+x*3+2] = p[2]
			}
		}
		return
	}

	// Replicate bits to fill 32 bits
	for d := i.Depth; d < 32; d *= 2 {
		bits = bits<<d | bits
	}

	// Convert to little-endian and fill words
	var le [4]byte
	le[0] = byte(bits)
	le[1] = byte(bits >> 8)
	le[2] = byte(bits >> 16)
	le[3] = byte(bits >> 24)
	bits = binary.LittleEndian.Uint32(le[:])

	// Fill all words in the image
	base := ByteAddr(i, i.R.Min) &^ 3 // word-align
	nwords := i.Width * i.R.Dy()
	for w := 0; w < nwords; w++ {
		off := base + w*4
		if off+4 <= len(i.Data.Base) {
			binary.LittleEndian.PutUint32(i.Data.Base[off:], bits)
		}
	}
}
