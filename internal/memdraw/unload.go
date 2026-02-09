package memdraw

import (
	"fmt"

	"github.com/paul-lalonde/devdraw-go/internal/draw"
)

// Unload copies pixel data from a rectangular region of i into data.
// Matches C _unloadmemimage exactly.
func Unload(i *Memimage, r draw.Rectangle, data []byte) (int, error) {
	if !draw.RectInRect(r, i.R) {
		return -1, fmt.Errorf("unload: rectangle not in image")
	}
	l := bytesPerLineLoad(r, i.Depth)
	ndata := len(data)
	if ndata < l*r.Dy() {
		return -1, fmt.Errorf("unload: data buffer too small")
	}
	ndata = l * r.Dy()

	q := ByteAddr(i, r.Min)
	di := 0
	for y := r.Min.Y; y < r.Max.Y; y++ {
		copy(data[di:di+l], i.Data.Base[q:q+l])
		q += i.Width * 4
		di += l
	}
	return ndata, nil
}
