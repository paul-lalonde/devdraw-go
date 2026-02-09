// Package proto implements the plan9port devdraw wire protocol.
//
// Messages are framed as: size[4] tag[1] type[1] payload...
// Size is big-endian and includes itself. Tag identifies request/response pairs.
// Type is one of the T/R constants below.
package proto

import (
	"github.com/paul-lalonde/devdraw-go/internal/draw"
)

// Message types. T = request (client→server), R = response (server→client).
const (
	Rerror      = 1
	Trdmouse    = 2
	Rrdmouse    = 3
	Tmoveto     = 4
	Rmoveto     = 5
	Tcursor     = 6
	Rcursor     = 7
	Tbouncemouse = 8
	Rbouncemouse = 9
	Trdkbd      = 10
	Rrdkbd      = 11
	Tlabel      = 12
	Rlabel      = 13
	Tinit       = 14
	Rinit       = 15
	Trdsnarf    = 16
	Rrdsnarf    = 17
	Twrsnarf    = 18
	Rwrsnarf    = 19
	Trddraw     = 20
	Rrddraw     = 21
	Twrdraw     = 22
	Rwrdraw     = 23
	Ttop        = 24
	Rtop        = 25
	Tresize     = 26
	Rresize     = 27
	Tcursor2    = 28
	Rcursor2    = 29
	Tctxt       = 30
	Rctxt       = 31
	Trdkbd4     = 32
	Rrdkbd4     = 33
	Tmax        = 34
)

// MAXWMSG is the maximum message size.
const MAXWMSG = 4 * 1024 * 1024

// Wsysmsg is the devdraw wire protocol message.
type Wsysmsg struct {
	Type        byte
	Tag         byte
	Mouse       draw.Mouse
	Resized     int
	Cursor      draw.Cursor
	Cursor2     draw.Cursor2
	ArrowCursor int
	Rune        rune
	Winsize     string
	Label       string
	Snarf       string
	Error       string
	ID          string
	Data        []byte
	Count       uint32
	Rect        draw.Rectangle
}
