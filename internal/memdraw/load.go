package memdraw

import (
	"fmt"

	"github.com/paul-lalonde/devdraw-go/internal/draw"
)

// Load copies raw pixel data into a rectangular region of i.
// Matches C _loadmemimage exactly.
func Load(i *Memimage, r draw.Rectangle, data []byte) (int, error) {
	if !draw.RectInRect(r, i.R) {
		return -1, fmt.Errorf("load: rectangle not in image")
	}
	l := bytesPerLineLoad(r, i.Depth)
	ndata := len(data)
	if ndata < l*r.Dy() {
		return -1, fmt.Errorf("load: data too short")
	}
	ndata = l * r.Dy()

	q := ByteAddr(i, r.Min)
	mx := 7 / i.Depth
	lpart := (r.Min.X & mx) * i.Depth
	rpart := (r.Max.X & mx) * i.Depth
	m := byte(0xFF >> uint(lpart))

	di := 0 // index into data

	if l == 1 {
		// All in one byte
		if rpart != 0 {
			m ^= 0xFF >> uint(rpart)
		}
		for y := r.Min.Y; y < r.Max.Y; y++ {
			i.Data.Base[q] ^= (data[di] ^ i.Data.Base[q]) & m
			q += i.Width * 4
			di++
		}
		return ndata, nil
	}

	if lpart == 0 && rpart == 0 {
		// Easy case: byte-aligned on both sides
		for y := r.Min.Y; y < r.Max.Y; y++ {
			copy(i.Data.Base[q:q+l], data[di:di+l])
			q += i.Width * 4
			di += l
		}
		return ndata, nil
	}

	mr := byte(0xFF ^ (0xFF >> uint(rpart)))

	if lpart != 0 && rpart == 0 {
		for y := r.Min.Y; y < r.Max.Y; y++ {
			i.Data.Base[q] ^= (data[di] ^ i.Data.Base[q]) & m
			if l > 1 {
				copy(i.Data.Base[q+1:q+l], data[di+1:di+l])
			}
			q += i.Width * 4
			di += l
		}
		return ndata, nil
	}

	if lpart == 0 && rpart != 0 {
		for y := r.Min.Y; y < r.Max.Y; y++ {
			if l > 1 {
				copy(i.Data.Base[q:q+l-1], data[di:di+l-1])
			}
			i.Data.Base[q+l-1] ^= (data[di+l-1] ^ i.Data.Base[q+l-1]) & mr
			q += i.Width * 4
			di += l
		}
		return ndata, nil
	}

	// Both edges partial
	for y := r.Min.Y; y < r.Max.Y; y++ {
		i.Data.Base[q] ^= (data[di] ^ i.Data.Base[q]) & m
		if l > 2 {
			copy(i.Data.Base[q+1:q+l-1], data[di+1:di+l-1])
		}
		i.Data.Base[q+l-1] ^= (data[di+l-1] ^ i.Data.Base[q+l-1]) & mr
		q += i.Width * 4
		di += l
	}
	return ndata, nil
}

// bytesPerLineLoad is like BytesPerLine but does NOT round up to 4-byte boundary.
// Used by load/unload which work with exact byte counts per line.
func bytesPerLineLoad(r draw.Rectangle, depth int) int {
	if depth <= 0 {
		return 0
	}
	dx := r.Dx()
	if dx <= 0 {
		return 0
	}
	return (dx*depth + 7) >> 3
}
