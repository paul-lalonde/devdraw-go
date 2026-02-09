package proto

import (
	"bytes"
	"testing"

	"github.com/paul-lalonde/devdraw-go/internal/draw"
)

func TestRoundTrip(t *testing.T) {
	tests := []struct {
		name string
		msg  Wsysmsg
	}{
		{
			name: "Trdmouse",
			msg:  Wsysmsg{Type: Trdmouse, Tag: 1},
		},
		{
			// C wire format puts resized at p[19], overwriting byte 2 of
			// big-endian msec. A round-trip with resized=1 corrupts msec bits
			// 16-23. Msec 12345 (0x00003039) becomes 0x00013039 = 77881.
			// This matches the C behavior exactly.
			name: "Rrdmouse",
			msg: Wsysmsg{
				Type:    Rrdmouse,
				Tag:     2,
				Mouse:   draw.Mouse{XY: draw.Pt(100, 200), Buttons: 1, Msec: 12345},
				Resized: 1,
			},
		},
		{
			name: "Rerror",
			msg:  Wsysmsg{Type: Rerror, Tag: 3, Error: "something went wrong"},
		},
		{
			name: "Tmoveto",
			msg:  Wsysmsg{Type: Tmoveto, Tag: 4, Mouse: draw.Mouse{XY: draw.Pt(50, 75)}},
		},
		{
			name: "Rmoveto",
			msg:  Wsysmsg{Type: Rmoveto, Tag: 4},
		},
		{
			name: "Tbouncemouse",
			msg:  Wsysmsg{Type: Tbouncemouse, Tag: 5, Mouse: draw.Mouse{XY: draw.Pt(10, 20), Buttons: 4}},
		},
		{
			name: "Rbouncemouse",
			msg:  Wsysmsg{Type: Rbouncemouse, Tag: 5},
		},
		{
			name: "Tcursor",
			msg: Wsysmsg{
				Type: Tcursor, Tag: 6,
				Cursor: draw.Cursor{
					Offset: draw.Pt(1, 2),
					Clr:    [32]byte{0x01, 0x02},
					Set:    [32]byte{0xFF, 0xFE},
				},
				ArrowCursor: 0,
			},
		},
		{
			name: "Tcursor_arrow",
			msg:  Wsysmsg{Type: Tcursor, Tag: 7, ArrowCursor: 1},
		},
		{
			name: "Rcursor",
			msg:  Wsysmsg{Type: Rcursor, Tag: 6},
		},
		{
			name: "Tcursor2",
			msg: Wsysmsg{
				Type: Tcursor2, Tag: 8,
				Cursor: draw.Cursor{
					Offset: draw.Pt(3, 4),
					Clr:    [32]byte{0xAA},
					Set:    [32]byte{0xBB},
				},
				Cursor2: draw.Cursor2{
					Offset: draw.Pt(5, 6),
					Clr:    [128]byte{0xCC},
					Set:    [128]byte{0xDD},
				},
				ArrowCursor: 0,
			},
		},
		{
			name: "Trdkbd",
			msg:  Wsysmsg{Type: Trdkbd, Tag: 9},
		},
		{
			name: "Rrdkbd",
			msg:  Wsysmsg{Type: Rrdkbd, Tag: 9, Rune: 'A'},
		},
		{
			name: "Trdkbd4",
			msg:  Wsysmsg{Type: Trdkbd4, Tag: 10},
		},
		{
			name: "Rrdkbd4",
			msg:  Wsysmsg{Type: Rrdkbd4, Tag: 10, Rune: 0x1F600},
		},
		{
			name: "Tlabel",
			msg:  Wsysmsg{Type: Tlabel, Tag: 11, Label: "test window"},
		},
		{
			name: "Rlabel",
			msg:  Wsysmsg{Type: Rlabel, Tag: 11},
		},
		{
			name: "Tctxt",
			msg:  Wsysmsg{Type: Tctxt, Tag: 12, ID: "wsys.12345"},
		},
		{
			name: "Rctxt",
			msg:  Wsysmsg{Type: Rctxt, Tag: 12},
		},
		{
			name: "Tinit",
			msg:  Wsysmsg{Type: Tinit, Tag: 13, Winsize: "800x600", Label: "acme"},
		},
		{
			name: "Rinit",
			msg:  Wsysmsg{Type: Rinit, Tag: 13},
		},
		{
			name: "Trdsnarf",
			msg:  Wsysmsg{Type: Trdsnarf, Tag: 14},
		},
		{
			name: "Rrdsnarf",
			msg:  Wsysmsg{Type: Rrdsnarf, Tag: 14, Snarf: "clipboard data"},
		},
		{
			name: "Twrsnarf",
			msg:  Wsysmsg{Type: Twrsnarf, Tag: 15, Snarf: "new clipboard"},
		},
		{
			name: "Rwrsnarf",
			msg:  Wsysmsg{Type: Rwrsnarf, Tag: 15},
		},
		{
			name: "Trddraw",
			msg:  Wsysmsg{Type: Trddraw, Tag: 16, Count: 1024},
		},
		{
			name: "Rrddraw",
			msg:  Wsysmsg{Type: Rrddraw, Tag: 16, Count: 3, Data: []byte{0xDE, 0xAD, 0xBE}},
		},
		{
			name: "Twrdraw",
			msg:  Wsysmsg{Type: Twrdraw, Tag: 17, Count: 4, Data: []byte{0x01, 0x02, 0x03, 0x04}},
		},
		{
			name: "Rwrdraw",
			msg:  Wsysmsg{Type: Rwrdraw, Tag: 17, Count: 4},
		},
		{
			name: "Ttop",
			msg:  Wsysmsg{Type: Ttop, Tag: 18},
		},
		{
			name: "Rtop",
			msg:  Wsysmsg{Type: Rtop, Tag: 18},
		},
		{
			name: "Tresize",
			msg:  Wsysmsg{Type: Tresize, Tag: 19, Rect: draw.Rect(0, 0, 1024, 768)},
		},
		{
			name: "Rresize",
			msg:  Wsysmsg{Type: Rresize, Tag: 19},
		},
		{
			name: "Rerror_empty",
			msg:  Wsysmsg{Type: Rerror, Tag: 0, Error: ""},
		},
		{
			name: "Rrdmouse_negative_coords",
			msg: Wsysmsg{
				Type:  Rrdmouse,
				Tag:   20,
				Mouse: draw.Mouse{XY: draw.Pt(-100, -200), Buttons: 7, Msec: 0},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data, err := Marshal(&tt.msg)
			if err != nil {
				t.Fatalf("Marshal: %v", err)
			}

			// Verify size field
			size := int(get4(data))
			if size != len(data) {
				t.Errorf("size field %d != len(data) %d", size, len(data))
			}

			var got Wsysmsg
			if err := Unmarshal(data, &got); err != nil {
				t.Fatalf("Unmarshal: %v", err)
			}

			if got.Type != tt.msg.Type {
				t.Errorf("Type = %d, want %d", got.Type, tt.msg.Type)
			}
			if got.Tag != tt.msg.Tag {
				t.Errorf("Tag = %d, want %d", got.Tag, tt.msg.Tag)
			}

			// Type-specific checks
			switch tt.msg.Type {
			case Rrdmouse:
				// C wire format: resized at p[19] overwrites byte 2 of big-endian msec.
				// Check x, y, buttons match exactly; msec may be corrupted by resized.
				if got.Mouse.XY != tt.msg.Mouse.XY {
					t.Errorf("Mouse.XY = %+v, want %+v", got.Mouse.XY, tt.msg.Mouse.XY)
				}
				if got.Mouse.Buttons != tt.msg.Mouse.Buttons {
					t.Errorf("Mouse.Buttons = %d, want %d", got.Mouse.Buttons, tt.msg.Mouse.Buttons)
				}
				if got.Resized != tt.msg.Resized {
					t.Errorf("Resized = %d, want %d", got.Resized, tt.msg.Resized)
				}
				// When resized==0, msec round-trips perfectly.
				if tt.msg.Resized == 0 && got.Mouse.Msec != tt.msg.Mouse.Msec {
					t.Errorf("Mouse.Msec = %d, want %d", got.Mouse.Msec, tt.msg.Mouse.Msec)
				}
			case Tbouncemouse:
				if got.Mouse.XY != tt.msg.Mouse.XY || got.Mouse.Buttons != tt.msg.Mouse.Buttons {
					t.Errorf("Mouse = %+v, want %+v", got.Mouse, tt.msg.Mouse)
				}
			case Tmoveto:
				if got.Mouse.XY != tt.msg.Mouse.XY {
					t.Errorf("Mouse.XY = %+v, want %+v", got.Mouse.XY, tt.msg.Mouse.XY)
				}
			case Rerror:
				if got.Error != tt.msg.Error {
					t.Errorf("Error = %q, want %q", got.Error, tt.msg.Error)
				}
			case Rrdkbd:
				if got.Rune != tt.msg.Rune {
					t.Errorf("Rune = %d, want %d", got.Rune, tt.msg.Rune)
				}
			case Rrdkbd4:
				if got.Rune != tt.msg.Rune {
					t.Errorf("Rune = %d, want %d", got.Rune, tt.msg.Rune)
				}
			case Tcursor:
				if got.Cursor != tt.msg.Cursor {
					t.Errorf("Cursor mismatch")
				}
				if got.ArrowCursor != tt.msg.ArrowCursor {
					t.Errorf("ArrowCursor = %d, want %d", got.ArrowCursor, tt.msg.ArrowCursor)
				}
			case Tcursor2:
				if got.Cursor != tt.msg.Cursor {
					t.Errorf("Cursor mismatch")
				}
				if got.Cursor2 != tt.msg.Cursor2 {
					t.Errorf("Cursor2 mismatch")
				}
				if got.ArrowCursor != tt.msg.ArrowCursor {
					t.Errorf("ArrowCursor = %d, want %d", got.ArrowCursor, tt.msg.ArrowCursor)
				}
			case Tlabel:
				if got.Label != tt.msg.Label {
					t.Errorf("Label = %q, want %q", got.Label, tt.msg.Label)
				}
			case Tctxt:
				if got.ID != tt.msg.ID {
					t.Errorf("ID = %q, want %q", got.ID, tt.msg.ID)
				}
			case Tinit:
				if got.Winsize != tt.msg.Winsize {
					t.Errorf("Winsize = %q, want %q", got.Winsize, tt.msg.Winsize)
				}
				if got.Label != tt.msg.Label {
					t.Errorf("Label = %q, want %q", got.Label, tt.msg.Label)
				}
			case Rrdsnarf, Twrsnarf:
				if got.Snarf != tt.msg.Snarf {
					t.Errorf("Snarf = %q, want %q", got.Snarf, tt.msg.Snarf)
				}
			case Rrddraw, Twrdraw:
				if got.Count != tt.msg.Count {
					t.Errorf("Count = %d, want %d", got.Count, tt.msg.Count)
				}
				if !bytes.Equal(got.Data, tt.msg.Data[:tt.msg.Count]) {
					t.Errorf("Data mismatch")
				}
			case Trddraw, Rwrdraw:
				if got.Count != tt.msg.Count {
					t.Errorf("Count = %d, want %d", got.Count, tt.msg.Count)
				}
			case Tresize:
				if got.Rect != tt.msg.Rect {
					t.Errorf("Rect = %+v, want %+v", got.Rect, tt.msg.Rect)
				}
			}
		})
	}
}

func TestReadMsg(t *testing.T) {
	msg := Wsysmsg{Type: Tinit, Tag: 1, Winsize: "800x600", Label: "test"}
	data, err := Marshal(&msg)
	if err != nil {
		t.Fatal(err)
	}

	var got Wsysmsg
	buf, err := ReadMsg(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	if err := Unmarshal(buf, &got); err != nil {
		t.Fatal(err)
	}
	if got.Winsize != "800x600" || got.Label != "test" {
		t.Errorf("ReadMsg round-trip failed: got Winsize=%q Label=%q", got.Winsize, got.Label)
	}
}

func TestSizeConsistency(t *testing.T) {
	// Verify SizeW2M matches actual marshaled output for all types
	msgs := []Wsysmsg{
		{Type: Trdmouse, Tag: 1},
		{Type: Rrdmouse, Tag: 1, Mouse: draw.Mouse{XY: draw.Pt(1, 2), Buttons: 3, Msec: 4}},
		{Type: Rerror, Tag: 1, Error: "test"},
		{Type: Tcursor, Tag: 1, Cursor: draw.Cursor{Offset: draw.Pt(1, 2)}},
		{Type: Tcursor2, Tag: 1},
		{Type: Rrdkbd, Tag: 1, Rune: 'x'},
		{Type: Rrdkbd4, Tag: 1, Rune: 0x1234},
		{Type: Tinit, Tag: 1, Winsize: "100x100", Label: "l"},
		{Type: Twrdraw, Tag: 1, Count: 2, Data: []byte{1, 2}},
		{Type: Tresize, Tag: 1, Rect: draw.Rect(0, 0, 100, 100)},
	}
	for _, m := range msgs {
		expected := SizeW2M(&m)
		data, err := Marshal(&m)
		if err != nil {
			t.Errorf("type %d: Marshal error: %v", m.Type, err)
			continue
		}
		if len(data) != expected {
			t.Errorf("type %d: SizeW2M=%d but Marshal produced %d bytes", m.Type, expected, len(data))
		}
	}
}
