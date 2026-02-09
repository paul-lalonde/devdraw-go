// Package memdraw implements Plan 9's software rasterizer.
package memdraw

import (
	"github.com/paul-lalonde/devdraw-go/internal/draw"
)

// Memdata holds the backing pixel data for one or more Memimages.
type Memdata struct {
	Base  []byte // allocated data (word-aligned)
	Ref   int    // number of Memimages using this data
	Allocd bool  // was this malloc'd?
}

// Memimage is an in-memory image with pixel data.
type Memimage struct {
	R     draw.Rectangle // rectangle in data area, local coords
	Clipr draw.Rectangle // clipping region
	Depth int            // bits per pixel
	NChan int            // number of channels
	Chan  uint32         // channel descriptor
	Cmap  *Memcmap
	Data  *Memdata

	// Zero: Data.Base[zero] is the byte containing pixel (0,0).
	// Width: number of 32-bit words per scan line.
	Zero  int
	Width int

	// Layer is typed as interface{} to break the memdraw↔memlayer cycle.
	// The memlayer package type-asserts it to *memlayer.Memlayer.
	Layer interface{}

	Flags     uint32
	ScreenRef int
	X         interface{} // backend-specific data

	// Per-channel shift, mask, and nbits, indexed by channel type.
	Shift [draw.NChan]int
	Mask  [draw.NChan]int
	Nbits [draw.NChan]int
}

// Memimage flags.
const (
	Frepl   = 1 << 0 // is replicated
	Fsimple = 1 << 1 // is 1x1
	Fgrey   = 1 << 2 // is grey
	Falpha  = 1 << 3 // has explicit alpha
	Fcmap   = 1 << 4 // has cmap channel
	Fbytes  = 1 << 5 // has only 8-bit channels
)

// Memcmap is the Plan 9 color map.
type Memcmap struct {
	Cmap2rgb [3 * 256]byte
	Rgb2cmap [16 * 16 * 16]byte
}

// Memscreen represents a screen for layered windows.
// Defined in memlayer.h in C; placed here to avoid import cycles.
type Memscreen struct {
	Frontmost *Memimage // frontmost layer on screen
	Rearmost  *Memimage // rearmost layer on screen
	Image     *Memimage // backing image for all layers
	Fill      *Memimage // picture to use when repainting
}

// Memsubfont represents a loaded subfont.
type Memsubfont struct {
	Name   string
	N      int // number of characters
	Height int
	Ascent int
	Info   []Fontchar
	Bits   *Memimage
}

// Fontchar describes a single character in a subfont.
type Fontchar struct {
	X      int    // left edge of bits
	Top    uint8  // first non-zero scan-line
	Bottom uint8  // last non-zero scan-line + 1
	Left   int8   // offset of baseline
	Width  uint8  // width of baseline
}
