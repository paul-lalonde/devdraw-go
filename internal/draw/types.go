// Package draw provides core Plan 9 graphics types.
package draw

// Point is a location in the integer plane.
type Point struct {
	X, Y int
}

// Pt constructs a Point.
func Pt(x, y int) Point {
	return Point{x, y}
}

func (p Point) Add(q Point) Point {
	return Point{p.X + q.X, p.Y + q.Y}
}

func (p Point) Sub(q Point) Point {
	return Point{p.X - q.X, p.Y - q.Y}
}

func (p Point) Mul(k int) Point {
	return Point{p.X * k, p.Y * k}
}

func (p Point) Div(k int) Point {
	return Point{p.X / k, p.Y / k}
}

func (p Point) Eq(q Point) bool {
	return p.X == q.X && p.Y == q.Y
}

// Rectangle is a region of the integer plane.
// Min is inclusive, Max is exclusive.
type Rectangle struct {
	Min, Max Point
}

// Rect constructs a Rectangle.
func Rect(x0, y0, x1, y1 int) Rectangle {
	return Rectangle{Point{x0, y0}, Point{x1, y1}}
}

// ZR is the zero rectangle.
var ZR Rectangle

// ZP is the zero point.
var ZP Point

func (r Rectangle) Dx() int { return r.Max.X - r.Min.X }
func (r Rectangle) Dy() int { return r.Max.Y - r.Min.Y }

func (r Rectangle) Canon() Rectangle {
	if r.Max.X < r.Min.X {
		r.Min.X, r.Max.X = r.Max.X, r.Min.X
	}
	if r.Max.Y < r.Min.Y {
		r.Min.Y, r.Max.Y = r.Max.Y, r.Min.Y
	}
	return r
}

func (r Rectangle) Add(p Point) Rectangle {
	return Rectangle{r.Min.Add(p), r.Max.Add(p)}
}

func (r Rectangle) Sub(p Point) Rectangle {
	return Rectangle{r.Min.Sub(p), r.Max.Sub(p)}
}

func (r Rectangle) Inset(n int) Rectangle {
	return Rectangle{
		Point{r.Min.X + n, r.Min.Y + n},
		Point{r.Max.X - n, r.Max.Y - n},
	}
}

// RectClip clips r to be within b. Returns the clipped rectangle and
// whether any area remains.
func RectClip(r *Rectangle, b Rectangle) bool {
	if r.Min.X < b.Min.X {
		r.Min.X = b.Min.X
	}
	if r.Min.Y < b.Min.Y {
		r.Min.Y = b.Min.Y
	}
	if r.Max.X > b.Max.X {
		r.Max.X = b.Max.X
	}
	if r.Max.Y > b.Max.Y {
		r.Max.Y = b.Max.Y
	}
	return r.Max.X > r.Min.X && r.Max.Y > r.Min.Y
}

// RectInRect reports whether r is entirely within s.
func RectInRect(r, s Rectangle) bool {
	return r.Min.X >= s.Min.X && r.Max.X <= s.Max.X &&
		r.Min.Y >= s.Min.Y && r.Max.Y <= s.Max.Y
}

// RectXRect reports whether r and s overlap.
func RectXRect(r, s Rectangle) bool {
	return r.Min.X < s.Max.X && s.Min.X < r.Max.X &&
		r.Min.Y < s.Max.Y && s.Min.Y < r.Max.Y
}

// CombineRect expands r to include s.
func CombineRect(r *Rectangle, s Rectangle) {
	if r.Min.X > s.Min.X {
		r.Min.X = s.Min.X
	}
	if r.Min.Y > s.Min.Y {
		r.Min.Y = s.Min.Y
	}
	if r.Max.X < s.Max.X {
		r.Max.X = s.Max.X
	}
	if r.Max.Y < s.Max.Y {
		r.Max.Y = s.Max.Y
	}
}

// Mouse represents a mouse event.
type Mouse struct {
	Buttons int
	XY      Point
	Msec    uint32
}

// Cursor is a 16x16 cursor image (1x resolution).
type Cursor struct {
	Offset Point
	Clr    [2 * 16]byte
	Set    [2 * 16]byte
}

// Cursor2 is a 32x32 cursor image (2x resolution).
type Cursor2 struct {
	Offset Point
	Clr    [4 * 32]byte
	Set    [4 * 32]byte
}

// Drawop is a Porter-Duff compositing operator.
type Drawop int

const (
	Clear  Drawop = 0
	SinD   Drawop = 8
	DinS   Drawop = 4
	SoutD  Drawop = 2
	DoutS  Drawop = 1
	S      Drawop = SinD | SoutD         // 10
	SoverD Drawop = SinD | SoutD | DoutS // 11
	SatopD Drawop = SinD | DoutS         // 9
	SxorD  Drawop = SoutD | DoutS        // 3
	D      Drawop = DinS | DoutS         // 5
	DoverS Drawop = DinS | DoutS | SoutD // 7
	DatopS Drawop = DinS | SoutD         // 6
	DxorS  Drawop = DoutS | SoutD        // 3 (== SxorD)
	Ncomp  Drawop = 12
)

// Refresh methods.
const (
	Refbackup = 0
	Refnone   = 1
	Refmesg   = 2
)

// Line end styles.
const (
	Endsquare = 0
	Enddisc   = 1
	Endarrow  = 2
	Endmask   = 0x1F
)

// Arrow returns an arrow end-style encoding.
func Arrow(a, b, c int) int {
	return Endarrow | (a << 5) | (b << 14) | (c << 23)
}

// Predefined colors (RGBA).
const (
	DOpaque        = 0xFFFFFFFF
	DTransparent   = 0x00000000
	DBlack         = 0x000000FF
	DWhite         = 0xFFFFFFFF
	DRed           = 0xFF0000FF
	DGreen         = 0x00FF00FF
	DBlue          = 0x0000FFFF
	DCyan          = 0x00FFFFFF
	DMagenta       = 0xFF00FFFF
	DYellow        = 0xFFFF00FF
	DPaleyellow    = 0xFFFFAAFF
	DDarkyellow    = 0xEEEE9EFF
	DDarkgreen     = 0x448844FF
	DPalegreen     = 0xAAFFAAFF
	DMedgreen      = 0x88CC88FF
	DDarkblue      = 0x000055FF
	DPalebluegreen = 0xAAFFFFFF
	DPaleblue      = 0x0000BBFF
	DBluegreen     = 0x008888FF
	DGreygreen     = 0x55AAAAFF
	DPalegreygreen = 0x9EEEEEFF
	DYellowgreen   = 0x99994CFF
	DMedblue       = 0x000099FF
	DGreyblue      = 0x005DBBFF
	DPalegreyblue  = 0x4993DDFF
	DPurpleblue    = 0x8888CCFF
	DNotacolor     = 0xFFFFFF00
	DNofill        = DNotacolor
)

// Display constants.
const (
	Displaybufsize = 8000
	ICOSSCALE      = 1024
	Borderwidth    = 4
	DefaultDPI     = 133
)

// Keyboard constants.
const (
	KF    = 0xF000
	Khome = KF | 0x0D
	Kup   = KF | 0x0E
	Kpgup = KF | 0x0F
	Kleft = KF | 0x11
	Kright = KF | 0x12
	Kdown  = 0x80
	Kpgdown = KF | 0x13
	Kins   = KF | 0x14
	Kend   = KF | 0x18
	Kesc   = 0x1b
	Kdel   = 0x7f
	Kbs    = 0x08
	Kalt   = 0xF100
	Kcmd   = 0xF200
)

// Snarf buffer size.
const SnarfSize = 64 * 1024
