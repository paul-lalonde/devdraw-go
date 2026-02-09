package memdraw

import (
	"github.com/paul-lalonde/devdraw-go/internal/draw"
)

// Global predefined images.
var (
	MemWhite       *Memimage
	MemBlack       *Memimage
	MemOpaque      *Memimage
	MemTransparent *Memimage
)

// Init initializes the memdraw library and creates the global images.
func Init() error {
	r := draw.Rect(0, 0, 1, 1)

	var err error
	MemWhite, err = AllocMemimage(r, draw.GREY1)
	if err != nil {
		return err
	}
	MemWhite.Flags |= Frepl | Fsimple
	MemWhite.Clipr = draw.Rect(-0x3FFFFFF, -0x3FFFFFF, 0x3FFFFFF, 0x3FFFFFF)
	FillColor(MemWhite, draw.DWhite)

	MemBlack, err = AllocMemimage(r, draw.GREY1)
	if err != nil {
		return err
	}
	MemBlack.Flags |= Frepl | Fsimple
	MemBlack.Clipr = draw.Rect(-0x3FFFFFF, -0x3FFFFFF, 0x3FFFFFF, 0x3FFFFFF)
	FillColor(MemBlack, draw.DBlack)

	MemOpaque = MemWhite
	MemTransparent = MemBlack

	return nil
}
