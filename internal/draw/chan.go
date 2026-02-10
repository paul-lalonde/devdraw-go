package draw

import "fmt"

// Channel type constants.
const (
	CRed    = 0
	CGreen  = 1
	CBlue   = 2
	CGrey   = 3
	CAlpha  = 4
	CMap    = 5
	CIgnore = 6
	NChan   = 7
)

// dc packs a channel type and bit count into a nibble pair.
func dc(typ, nbits int) uint32 {
	return uint32((typ&15)<<4 | (nbits & 15))
}

// CHAN1 through CHAN4 construct channel descriptors matching the C macros.
func CHAN1(a, b int) uint32 {
	return dc(a, b)
}

func CHAN2(a, b, c, d int) uint32 {
	return CHAN1(a, b)<<8 | dc(c, d)
}

func CHAN3(a, b, c, d, e, f int) uint32 {
	return CHAN2(a, b, c, d)<<8 | dc(e, f)
}

func CHAN4(a, b, c, d, e, f, g, h int) uint32 {
	return CHAN3(a, b, c, d, e, f)<<8 | dc(g, h)
}

// NBITS extracts the bit count from a channel nibble pair.
func NBITS(c uint32) int {
	return int(c & 15)
}

// TYPE extracts the channel type from a channel nibble pair.
func TYPE(c uint32) int {
	return int((c >> 4) & 15)
}

// Predefined channel formats.
var (
	GREY1  = CHAN1(CGrey, 1)
	GREY2  = CHAN1(CGrey, 2)
	GREY4  = CHAN1(CGrey, 4)
	GREY8  = CHAN1(CGrey, 8)
	CMAP8  = CHAN1(CMap, 8)
	RGB15  = CHAN4(CIgnore, 1, CRed, 5, CGreen, 5, CBlue, 5)
	RGB16  = CHAN3(CRed, 5, CGreen, 6, CBlue, 5)
	RGB24  = CHAN3(CRed, 8, CGreen, 8, CBlue, 8)
	BGR24  = CHAN3(CBlue, 8, CGreen, 8, CRed, 8)
	RGBA32 = CHAN4(CRed, 8, CGreen, 8, CBlue, 8, CAlpha, 8)
	ARGB32 = CHAN4(CAlpha, 8, CRed, 8, CGreen, 8, CBlue, 8)
	ABGR32 = CHAN4(CAlpha, 8, CBlue, 8, CGreen, 8, CRed, 8)
	XRGB32 = CHAN4(CIgnore, 8, CRed, 8, CGreen, 8, CBlue, 8)
	XBGR32 = CHAN4(CIgnore, 8, CBlue, 8, CGreen, 8, CRed, 8)
)

// ChanDepth returns the total bits per pixel for a channel descriptor.
func ChanDepth(c uint32) int {
	n := 0
	for c != 0 {
		n += NBITS(c)
		c >>= 8
	}
	return n
}

// ChanNChan returns the number of channels in a channel descriptor.
func ChanNChan(c uint32) int {
	n := 0
	for c != 0 {
		n++
		c >>= 8
	}
	return n
}

// ChanToString converts a channel descriptor to its string representation
// (e.g., "x8r8g8b8" for XRGB32). Channels are stored MSB-first in the
// uint32, so we reverse the byte order before iterating, matching the
// C chantostr implementation.
func ChanToString(c uint32) string {
	typeChar := [NChan]byte{'r', 'g', 'b', 'k', 'a', 'm', 'x'}
	// Reverse byte order so we can iterate LSB-first and print MSB-first.
	var rc uint32
	for tmp := c; tmp != 0; tmp >>= 8 {
		rc = rc<<8 | (tmp & 0xFF)
	}
	buf := make([]byte, 0, 16)
	for rc != 0 {
		t := TYPE(rc)
		n := NBITS(rc)
		if t < 0 || t >= NChan {
			return ""
		}
		buf = append(buf, typeChar[t])
		buf = append(buf, fmt.Sprintf("%d", n)...)
		rc >>= 8
	}
	return string(buf)
}

// StringToChan converts a channel string (e.g., "r8g8b8a8") to its descriptor.
// Returns 0 on error.
func StringToChan(s string) uint32 {
	var c uint32
	i := 0
	for i < len(s) {
		var t int
		switch s[i] {
		case 'r':
			t = CRed
		case 'g':
			t = CGreen
		case 'b':
			t = CBlue
		case 'k':
			t = CGrey
		case 'a':
			t = CAlpha
		case 'm':
			t = CMap
		case 'x':
			t = CIgnore
		default:
			return 0
		}
		i++
		if i >= len(s) || s[i] < '0' || s[i] > '9' {
			return 0
		}
		n := 0
		for i < len(s) && s[i] >= '0' && s[i] <= '9' {
			n = n*10 + int(s[i]-'0')
			i++
		}
		c = c<<8 | dc(t, n)
	}
	return c
}
