package memdraw

import (
	"fmt"

	"github.com/paul-lalonde/devdraw-go/internal/draw"
)

// setChan configures i's Shift/Mask/Nbits arrays from the channel descriptor.
// This matches the C memsetchan exactly: shift accumulates from LSB upward,
// since channels are packed with the first-listed channel in the MSBs of the
// pixel value but the shift values count from the LSB.
func setChan(i *Memimage, chan_ uint32) error {
	d := draw.ChanDepth(chan_)
	if d == 0 {
		return fmt.Errorf("bad channel descriptor %#x", chan_)
	}

	i.Depth = d
	i.Chan = chan_
	i.Flags &^= Fgrey | Falpha | Fcmap | Fbytes

	for j := range i.Shift {
		i.Shift[j] = 0
		i.Mask[j] = 0
		i.Nbits[j] = 0
	}

	bytes := true
	j := 0
	k := 0
	cc := chan_
	for cc != 0 {
		t := draw.TYPE(cc)
		n := draw.NBITS(cc)
		if t < 0 || t >= draw.NChan {
			return fmt.Errorf("bad channel descriptor %#x", chan_)
		}
		if t == draw.CGrey {
			i.Flags |= Fgrey
		}
		if t == draw.CAlpha {
			i.Flags |= Falpha
		}
		if t == draw.CMap {
			if i.Cmap == nil {
				i.Cmap = memdefcmap
			}
			i.Flags |= Fcmap
		}

		i.Shift[t] = j
		i.Mask[t] = (1 << n) - 1
		i.Nbits[t] = n

		if n != 8 {
			bytes = false
		}

		j += n
		cc >>= 8
		k++
	}
	i.NChan = k
	if bytes {
		i.Flags |= Fbytes
	}
	return nil
}
