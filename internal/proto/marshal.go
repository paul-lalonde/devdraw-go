package proto

import (
	"encoding/binary"
	"fmt"
	"io"
)

// Wire format: big-endian for all multi-byte integers.
// Strings: length[4] data[length] (big-endian length).
// Frame: size[4] tag[1] type[1] payload... (size includes itself).

func put4(p []byte, v uint32) {
	p[0] = byte(v >> 24)
	p[1] = byte(v >> 16)
	p[2] = byte(v >> 8)
	p[3] = byte(v)
}

func get4(p []byte) uint32 {
	return uint32(p[0])<<24 | uint32(p[1])<<16 | uint32(p[2])<<8 | uint32(p[3])
}

func put2(p []byte, v uint16) {
	p[0] = byte(v >> 8)
	p[1] = byte(v)
}

func get2(p []byte) uint16 {
	return uint16(p[0])<<8 | uint16(p[1])
}

func putString(p []byte, s string) int {
	n := len(s)
	put4(p, uint32(n))
	copy(p[4:], s)
	return n + 4
}

func getString(p []byte) (string, int) {
	n := int(get4(p))
	return string(p[4 : 4+n]), n + 4
}

func stringSize(s string) int {
	return 4 + len(s)
}

// SizeW2M returns the wire size of m.
func SizeW2M(m *Wsysmsg) int {
	switch m.Type {
	case Trdmouse, Rbouncemouse, Rmoveto, Rcursor, Rcursor2,
		Trdkbd, Trdkbd4, Rlabel, Rctxt, Rinit, Trdsnarf,
		Rwrsnarf, Ttop, Rtop, Rresize:
		return 6
	case Rrdmouse:
		return 6 + 4 + 4 + 4 + 4 + 1 // x, y, buttons, msec, resized
	case Tbouncemouse:
		return 6 + 4 + 4 + 4
	case Tmoveto:
		return 6 + 4 + 4
	case Tcursor:
		return 6 + 4 + 4 + 32 + 32 + 1 // offset.x, offset.y, clr, set, arrowcursor
	case Tcursor2:
		return 6 + 4 + 4 + 32 + 32 + 4 + 4 + 128 + 128 + 1
	case Rerror:
		return 6 + stringSize(m.Error)
	case Rrdkbd:
		return 6 + 2
	case Rrdkbd4:
		return 6 + 4
	case Tlabel:
		return 6 + stringSize(m.Label)
	case Tctxt:
		return 6 + stringSize(m.ID)
	case Tinit:
		return 6 + stringSize(m.Winsize) + stringSize(m.Label)
	case Rrdsnarf, Twrsnarf:
		return 6 + stringSize(m.Snarf)
	case Rrddraw, Twrdraw:
		return 6 + 4 + int(m.Count)
	case Trddraw, Rwrdraw:
		return 6 + 4
	case Tresize:
		return 6 + 4*4
	default:
		return 0
	}
}

// Marshal encodes m into wire format.
func Marshal(m *Wsysmsg) ([]byte, error) {
	nn := SizeW2M(m)
	if nn == 0 {
		return nil, fmt.Errorf("unknown message type %d", m.Type)
	}
	p := make([]byte, nn)
	put4(p, uint32(nn))
	p[4] = m.Tag
	p[5] = m.Type

	switch m.Type {
	case Trdmouse, Rbouncemouse, Rmoveto, Rcursor, Rcursor2,
		Trdkbd, Trdkbd4, Rlabel, Rctxt, Rinit, Trdsnarf,
		Rwrsnarf, Ttop, Rtop, Rresize:
		// no payload

	case Rerror:
		putString(p[6:], m.Error)

	case Rrdmouse:
		put4(p[6:], uint32(m.Mouse.XY.X))
		put4(p[10:], uint32(m.Mouse.XY.Y))
		put4(p[14:], uint32(m.Mouse.Buttons))
		put4(p[18:], m.Mouse.Msec)
		// C puts resized at p[19], overwriting byte 2 of big-endian msec.
		// This is the actual wire format both sides agree on.
		p[19] = byte(m.Resized)

	case Tbouncemouse:
		put4(p[6:], uint32(m.Mouse.XY.X))
		put4(p[10:], uint32(m.Mouse.XY.Y))
		put4(p[14:], uint32(m.Mouse.Buttons))

	case Tmoveto:
		put4(p[6:], uint32(m.Mouse.XY.X))
		put4(p[10:], uint32(m.Mouse.XY.Y))

	case Tcursor:
		put4(p[6:], uint32(m.Cursor.Offset.X))
		put4(p[10:], uint32(m.Cursor.Offset.Y))
		copy(p[14:46], m.Cursor.Clr[:])
		copy(p[46:78], m.Cursor.Set[:])
		p[78] = byte(m.ArrowCursor)

	case Tcursor2:
		put4(p[6:], uint32(m.Cursor.Offset.X))
		put4(p[10:], uint32(m.Cursor.Offset.Y))
		copy(p[14:46], m.Cursor.Clr[:])
		copy(p[46:78], m.Cursor.Set[:])
		put4(p[78:], uint32(m.Cursor2.Offset.X))
		put4(p[82:], uint32(m.Cursor2.Offset.Y))
		copy(p[86:214], m.Cursor2.Clr[:])
		copy(p[214:342], m.Cursor2.Set[:])
		p[342] = byte(m.ArrowCursor)

	case Rrdkbd:
		put2(p[6:], uint16(m.Rune))

	case Rrdkbd4:
		put4(p[6:], uint32(m.Rune))

	case Tlabel:
		putString(p[6:], m.Label)

	case Tctxt:
		putString(p[6:], m.ID)

	case Tinit:
		off := 6
		off += putString(p[off:], m.Winsize)
		putString(p[off:], m.Label)

	case Rrdsnarf, Twrsnarf:
		putString(p[6:], m.Snarf)

	case Rrddraw, Twrdraw:
		put4(p[6:], m.Count)
		copy(p[10:], m.Data[:m.Count])

	case Trddraw, Rwrdraw:
		put4(p[6:], m.Count)

	case Tresize:
		put4(p[6:], uint32(m.Rect.Min.X))
		put4(p[10:], uint32(m.Rect.Min.Y))
		put4(p[14:], uint32(m.Rect.Max.X))
		put4(p[18:], uint32(m.Rect.Max.Y))
	}
	return p, nil
}

// Unmarshal decodes a wire-format message into m.
// p must include the 4-byte size prefix.
func Unmarshal(p []byte, m *Wsysmsg) error {
	if len(p) < 6 {
		return fmt.Errorf("message too short")
	}
	nn := int(get4(p))
	if nn > len(p) {
		return fmt.Errorf("message truncated: need %d, have %d", nn, len(p))
	}
	m.Tag = p[4]
	m.Type = p[5]

	switch m.Type {
	case Trdmouse, Rbouncemouse, Rmoveto, Rcursor, Rcursor2,
		Trdkbd, Trdkbd4, Rlabel, Rctxt, Rinit, Trdsnarf,
		Rwrsnarf, Ttop, Rtop, Rresize:
		// no payload

	case Rerror:
		m.Error, _ = getString(p[6:])

	case Rrdmouse:
		m.Mouse.XY.X = int(int32(get4(p[6:])))
		m.Mouse.XY.Y = int(int32(get4(p[10:])))
		m.Mouse.Buttons = int(int32(get4(p[14:])))
		m.Mouse.Msec = get4(p[18:])
		// C reads resized from p[19] (within msec field).
		m.Resized = int(p[19])

	case Tbouncemouse:
		m.Mouse.XY.X = int(int32(get4(p[6:])))
		m.Mouse.XY.Y = int(int32(get4(p[10:])))
		m.Mouse.Buttons = int(int32(get4(p[14:])))

	case Tmoveto:
		m.Mouse.XY.X = int(int32(get4(p[6:])))
		m.Mouse.XY.Y = int(int32(get4(p[10:])))

	case Tcursor:
		m.Cursor.Offset.X = int(int32(get4(p[6:])))
		m.Cursor.Offset.Y = int(int32(get4(p[10:])))
		copy(m.Cursor.Clr[:], p[14:46])
		copy(m.Cursor.Set[:], p[46:78])
		m.ArrowCursor = int(p[78])

	case Tcursor2:
		m.Cursor.Offset.X = int(int32(get4(p[6:])))
		m.Cursor.Offset.Y = int(int32(get4(p[10:])))
		copy(m.Cursor.Clr[:], p[14:46])
		copy(m.Cursor.Set[:], p[46:78])
		m.Cursor2.Offset.X = int(int32(get4(p[78:])))
		m.Cursor2.Offset.Y = int(int32(get4(p[82:])))
		copy(m.Cursor2.Clr[:], p[86:214])
		copy(m.Cursor2.Set[:], p[214:342])
		m.ArrowCursor = int(p[342])

	case Rrdkbd:
		m.Rune = rune(get2(p[6:]))

	case Rrdkbd4:
		m.Rune = rune(get4(p[6:]))

	case Tlabel:
		m.Label, _ = getString(p[6:])

	case Tctxt:
		m.ID, _ = getString(p[6:])

	case Tinit:
		var n int
		m.Winsize, n = getString(p[6:])
		m.Label, _ = getString(p[6+n:])

	case Rrdsnarf, Twrsnarf:
		m.Snarf, _ = getString(p[6:])

	case Rrddraw, Twrdraw:
		m.Count = get4(p[6:])
		m.Data = p[10 : 10+m.Count]

	case Trddraw, Rwrdraw:
		m.Count = get4(p[6:])

	case Tresize:
		m.Rect.Min.X = int(int32(get4(p[6:])))
		m.Rect.Min.Y = int(int32(get4(p[10:])))
		m.Rect.Max.X = int(int32(get4(p[14:])))
		m.Rect.Max.Y = int(int32(get4(p[18:])))

	default:
		return fmt.Errorf("unknown message type %d", m.Type)
	}
	return nil
}

// ReadMsg reads a single framed message from r.
// It returns the raw bytes including the 4-byte size prefix.
func ReadMsg(r io.Reader) ([]byte, error) {
	var hdr [4]byte
	if _, err := io.ReadFull(r, hdr[:]); err != nil {
		return nil, err
	}
	n := int(binary.BigEndian.Uint32(hdr[:]))
	if n < 6 || n > MAXWMSG {
		return nil, fmt.Errorf("invalid message size %d", n)
	}
	buf := make([]byte, n)
	copy(buf, hdr[:])
	if _, err := io.ReadFull(r, buf[4:]); err != nil {
		return nil, err
	}
	return buf, nil
}

// WriteMsg writes a Wsysmsg to w.
func WriteMsg(w io.Writer, m *Wsysmsg) error {
	data, err := Marshal(m)
	if err != nil {
		return err
	}
	_, err = w.Write(data)
	return err
}
