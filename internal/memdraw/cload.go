package memdraw

import (
	"fmt"

	"github.com/paul-lalonde/devdraw-go/internal/draw"
)

// Compressed image constants matching C defines.
const (
	NMATCH = 3    // shortest match possible
	NRUN   = NMATCH + 31 // longest match possible
	NMEM   = 1024 // window size
)

// CLoad decompresses compressed pixel data into a rectangular region of i.
// Matches C _cloadmemimage exactly.
func CLoad(i *Memimage, r draw.Rectangle, data []byte) (int, error) {
	if !draw.RectInRect(r, i.R) {
		return -1, fmt.Errorf("cload: rectangle not in image")
	}
	bpl := bytesPerLineLoad(r, i.Depth)

	var mem [NMEM]byte
	memp := 0
	u := 0
	eu := len(data)

	y := r.Min.Y
	linep := ByteAddr(i, draw.Pt(r.Min.X, y))
	elinep := linep + bpl

	for {
		if linep == elinep {
			y++
			if y == r.Max.Y {
				break
			}
			linep = ByteAddr(i, draw.Pt(r.Min.X, y))
			elinep = linep + bpl
		}
		if u == eu {
			return -1, fmt.Errorf("cload: data too short")
		}
		c := int(data[u])
		u++

		if c >= 128 {
			// Literal run: c-128+1 bytes
			cnt := c - 128 + 1
			for ; cnt != 0; cnt-- {
				if u == eu {
					return -1, fmt.Errorf("cload: data too short in literal")
				}
				if linep == elinep {
					return -1, fmt.Errorf("cload: phase error in literal")
				}
				i.Data.Base[linep] = data[u]
				mem[memp] = data[u]
				memp++
				if memp == NMEM {
					memp = 0
				}
				u++
				linep++
			}
		} else {
			// Copy from window
			if u == eu {
				return -1, fmt.Errorf("cload: data too short in copy")
			}
			offs := int(data[u]) + (c&3)<<8 + 1
			u++

			var omemp int
			if memp < offs {
				omemp = memp + (NMEM - offs)
			} else {
				omemp = memp - offs
			}

			cnt := (c >> 2) + NMATCH
			for ; cnt != 0; cnt-- {
				if linep == elinep {
					return -1, fmt.Errorf("cload: phase error in copy")
				}
				i.Data.Base[linep] = mem[omemp]
				mem[memp] = mem[omemp]
				memp++
				if memp == NMEM {
					memp = 0
				}
				omemp++
				if omemp == NMEM {
					omemp = 0
				}
				linep++
			}
		}
	}
	return u, nil
}
