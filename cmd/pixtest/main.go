package main

import (
	"fmt"

	"github.com/paul-lalonde/devdraw-go/internal/draw"
	"github.com/paul-lalonde/devdraw-go/internal/memdraw"
)

func main() {
	img, err := memdraw.AllocMemimage(draw.Rect(0, 0, 4, 4), draw.XRGB32)
	if err != nil {
		panic(err)
	}
	fmt.Printf("XRGB32 = %08x = %s\n", draw.XRGB32, draw.ChanToString(draw.XRGB32))
	fmt.Printf("Depth=%d Width=%d Zero=%d\n", img.Depth, img.Width, img.Zero)

	rgba := uint32(0xFFFFAAFF)
	fmt.Printf("\nColor: 0x%08X (R=%02X G=%02X B=%02X A=%02X)\n",
		rgba, rgba>>24, (rgba>>16)&0xFF, (rgba>>8)&0xFF, rgba&0xFF)

	pv := memdraw.RGBAToImg(img, rgba)
	fmt.Printf("RGBAToImg pixel value: 0x%08X\n", pv)

	memdraw.FillColor(img, rgba)
	off := memdraw.ByteAddr(img, draw.Pt(0, 0))
	fmt.Printf("Bytes at (0,0): [%02X %02X %02X %02X]\n",
		img.Data.Base[off], img.Data.Base[off+1], img.Data.Base[off+2], img.Data.Base[off+3])
	fmt.Printf("Metal BGRA8Unorm: B=%02X G=%02X R=%02X A=%02X\n",
		img.Data.Base[off], img.Data.Base[off+1], img.Data.Base[off+2], img.Data.Base[off+3])

	rgba2 := uint32(0xAAFFFFFF)
	fmt.Printf("\nColor: 0x%08X (R=%02X G=%02X B=%02X A=%02X)\n",
		rgba2, rgba2>>24, (rgba2>>16)&0xFF, (rgba2>>8)&0xFF, rgba2&0xFF)
	memdraw.FillColor(img, rgba2)
	fmt.Printf("Bytes at (0,0): [%02X %02X %02X %02X]\n",
		img.Data.Base[off], img.Data.Base[off+1], img.Data.Base[off+2], img.Data.Base[off+3])
	fmt.Printf("Metal BGRA8Unorm: B=%02X G=%02X R=%02X A=%02X\n",
		img.Data.Base[off], img.Data.Base[off+1], img.Data.Base[off+2], img.Data.Base[off+3])
}
