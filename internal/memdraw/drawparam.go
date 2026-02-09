package memdraw

import (
	"github.com/paul-lalonde/devdraw-go/internal/draw"
)

// Memdrawparam state flags.
const (
	Simplesrc  = 1 << 0
	Simplemask = 1 << 1
	Replsrc    = 1 << 2
	Replmask   = 1 << 3
	Fullsrc    = 1 << 4
	Fullmask   = 1 << 5
)

// Memdrawparam encapsulates parameters for the compositor.
type Memdrawparam struct {
	Dst  *Memimage
	R    draw.Rectangle
	Src  *Memimage
	SR   draw.Rectangle
	Mask *Memimage
	MR   draw.Rectangle
	Op   draw.Drawop

	State uint32
	Mval  uint32 // if Simplemask, the mask pixel in mask format
	Mrgba uint32 // mval in RGBA
	Sval  uint32 // if Simplesrc, the source pixel in src format
	Srgba uint32 // sval in RGBA
	Sdval uint32 // sval in dst format
}
