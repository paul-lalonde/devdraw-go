package memdraw

import (
	"fmt"

	"github.com/paul-lalonde/devdraw-go/internal/draw"
)

// AllocMemimage allocates a new Memimage with the given rectangle and channel format.
func AllocMemimage(r draw.Rectangle, chan_ uint32) (*Memimage, error) {
	d := draw.ChanDepth(chan_)
	if d == 0 {
		return nil, fmt.Errorf("bad channel descriptor %#x", chan_)
	}

	l := WordsPerLine(r, d)

	i := &Memimage{
		R:     r,
		Clipr: r,
		Cmap:  memdefcmap,
	}

	if err := setChan(i, chan_); err != nil {
		return nil, err
	}

	i.Width = l

	// Compute zero offset matching C exactly:
	//   i->zero = sizeof(u32int)*l*r.min.y;
	//   if(r.min.x >= 0) i->zero += (r.min.x*d)/8;
	//   else              i->zero -= (-r.min.x*d+7)/8;
	//   i->zero = -i->zero;
	z := 4 * l * r.Min.Y
	if r.Min.X >= 0 {
		z += (r.Min.X * d) / 8
	} else {
		z -= (-r.Min.X*d + 7) / 8
	}
	i.Zero = -z

	// Allocate pixel data.
	nw := l * r.Dy()
	if nw < 0 {
		nw = 0
	}
	ndata := nw * 4
	if ndata == 0 {
		ndata = 1
	}

	data := &Memdata{
		Base:   make([]byte, ndata),
		Ref:    1,
		Allocd: true,
	}
	i.Data = data

	return i, nil
}

// AllocMemimageData allocates a Memimage backed by existing data.
func AllocMemimageData(r draw.Rectangle, chan_ uint32, md *Memdata) (*Memimage, error) {
	d := draw.ChanDepth(chan_)
	if d == 0 {
		return nil, fmt.Errorf("bad channel descriptor %#x", chan_)
	}
	if r.Dx() <= 0 || r.Dy() <= 0 {
		return nil, fmt.Errorf("bad rectangle")
	}

	l := WordsPerLine(r, d)

	i := &Memimage{
		R:     r,
		Clipr: r,
		Data:  md,
		Cmap:  memdefcmap,
	}

	i.Width = l

	z := 4 * l * r.Min.Y
	if r.Min.X >= 0 {
		z += (r.Min.X * d) / 8
	} else {
		z -= (-r.Min.X*d + 7) / 8
	}
	i.Zero = -z

	if err := setChan(i, chan_); err != nil {
		return nil, err
	}
	return i, nil
}

// FreeMemimage releases the resources associated with i.
func FreeMemimage(i *Memimage) {
	if i == nil {
		return
	}
	if i.Data != nil {
		i.Data.Ref--
		if i.Data.Ref == 0 && i.Data.Allocd {
			i.Data.Base = nil
		}
	}
}

// ByteAddr returns the index into Data.Base for the byte containing pixel (p.X, p.Y).
// Matches C byteaddr exactly.
func ByteAddr(i *Memimage, p draw.Point) int {
	// C: a = i->data->bdata + i->zero + (int)(sizeof(u32int)*p.y*i->width);
	a := i.Zero + 4*p.Y*i.Width

	if i.Depth < 8 {
		// For sub-byte depths, we need to always round down (C rounds toward zero).
		np := 8 / i.Depth
		if p.X < 0 {
			return a + (p.X-np+1)/np
		}
		return a + p.X/np
	}
	return a + p.X*(i.Depth/8)
}

// WordsPerLine returns the number of 32-bit words per scan line.
// This matches the C wordsperline function.
func WordsPerLine(r draw.Rectangle, depth int) int {
	return BytesPerLine(r, depth) / 4
}

// BytesPerLine returns bytes per line, rounded up to 4-byte boundary.
// This matches the C bytesperline function.
func BytesPerLine(r draw.Rectangle, depth int) int {
	if depth <= 0 {
		return 0
	}
	dx := r.Dx()
	if dx <= 0 {
		return 0
	}
	// Number of bits per line, accounting for the pixel offset within the first word.
	// C: (dx*depth+7)/8, rounded up to 4 bytes
	bpl := (dx*depth + 7) >> 3
	// Round up to word boundary
	bpl = (bpl + 3) &^ 3
	return bpl
}

// Repl reports whether the image is replicated.
func Repl(i *Memimage) bool {
	return i.Flags&Frepl != 0
}
