// Package devdraw implements the draw protocol server logic.
package devdraw

import (
	"os"
	"sync"

	"github.com/paul-lalonde/devdraw-go/internal/backend"
	"github.com/paul-lalonde/devdraw-go/internal/draw"
	"github.com/paul-lalonde/devdraw-go/internal/memdraw"
)

var _ backend.EventSink = (*Client)(nil)

const NHASH = 1 << 5
const HASHMASK = NHASH - 1

// Client represents a connected draw protocol client.
type Client struct {
	rfd *os.File
	wfd *os.File

	// writeMu protects writes to wfd.
	writeMu sync.Mutex

	wsysID string

	// drawMu protects the draw data structures for all clients.
	drawMu sync.Mutex

	dimage     [NHASH]*DImage
	cscreen    *CScreen
	readdata   []byte
	busy       bool
	clientID   int
	slot       int
	refreshMe  bool
	infoID     int
	op         draw.Drawop
	displayDPI int
	forceDPI   int
	waste      int
	flushRect  draw.Rectangle

	screenImage *memdraw.Memimage
	dscreen     *DScreen

	name     []DName
	nameVers int

	trace     int
	drawDebug int

	backend backend.Backend

	// eventMu protects the keyboard and mouse event buffers.
	eventMu   sync.Mutex
	kbd       Kbdbuf
	mouse     Mousebuf
	kbdTags   Tagbuf
	mouseTags Tagbuf
	mouseRect draw.Rectangle
}

// DImage is a server-side image with reference counting and optional font data.
type DImage struct {
	ID       int
	Ref      int
	Name     string
	Vers     int
	Image    *memdraw.Memimage
	Ascent   int
	NFchar   int
	Fchar    []FChar
	DScreen  *DScreen
	FromName *DImage // image this one is derived from, by name
	Next     *DImage
}

// DScreen is a server-side screen.
type DScreen struct {
	ID     int
	Public bool
	Ref    int
	DImage *DImage
	DFill  *DImage
	Screen *memdraw.Memscreen
	Owner  *Client
	Next   *DScreen
}

// CScreen links a client to screens it has allocated.
type CScreen struct {
	DScreen *DScreen
	Next    *CScreen
}

// DName maps a name to an image.
type DName struct {
	Name   string
	Client *Client
	DImage *DImage
	Vers   int
}

// FChar describes a single character in a font image.
type FChar struct {
	MinX  int
	MaxX  int
	MinY  uint8
	MaxY  uint8
	Left  int8
	Width uint8
}

// Kbdbuf is the keyboard event circular buffer.
type Kbdbuf struct {
	r     [256]rune
	ri    int
	wi    int
	stall bool

	alting bool
	k      [10]rune
	nk     int
}

// Mousebuf is the mouse event circular buffer.
type Mousebuf struct {
	m       [256]draw.Mouse
	last    draw.Mouse
	ri      int
	wi      int
	stall   bool
	resized bool
}

// Tagbuf is a tag circular buffer for matching reads to events.
type Tagbuf struct {
	t  [256]int
	ri int
	wi int
}

// NewClient creates a new Client for the given file descriptors.
func NewClient(rfd, wfd *os.File, dpi, trace int, be backend.Backend) *Client {
	return &Client{
		rfd:        rfd,
		wfd:        wfd,
		displayDPI: dpi,
		trace:      trace,
		backend:    be,
	}
}
