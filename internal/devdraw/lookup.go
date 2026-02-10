package devdraw

import (
	"errors"

	"github.com/paul-lalonde/devdraw-go/internal/draw"
	"github.com/paul-lalonde/devdraw-go/internal/memdraw"
)

var (
	errNodrawimage  = errors.New("unknown id for draw image")
	errNodrawscreen = errors.New("unknown id for draw screen")
	errShortdraw    = errors.New("short draw message")
	errImageExists  = errors.New("image id in use")
	errScreenExists = errors.New("screen id in use")
	errDrawmem      = errors.New("image memory allocation failed")
	errReadOutside  = errors.New("readimage outside image")
	errWriteOutside = errors.New("writeimage outside image")
	errNotfont      = errors.New("image not a font")
	errIndex        = errors.New("character index out of range")
	errNoname       = errors.New("no image with that name")
	errOldname      = errors.New("named image no longer valid")
	errNamed        = errors.New("image already has name")
	errWrongname    = errors.New("wrong name for image")
	errNomem        = errors.New("out of memory")
	errBadarg       = errors.New("bad argument in draw message")
	errNameInUse    = errors.New("image name in use")
)

// drawlookup finds a DImage by id in the client's hash table.
// If checkname is true, validates that any named image is still current.
func drawlookup(client *Client, id int, checkname bool) *DImage {
	d := client.dimage[id&HASHMASK]
	for d != nil {
		if d.ID == id {
			if checkname && !drawgoodname(client, d) {
				return nil
			}
			return d
		}
		d = d.Next
	}
	return nil
}

// drawinstall inserts a new DImage into the client's hash table.
func drawinstall(client *Client, id int, i *memdraw.Memimage, dscreen *DScreen) *DImage {
	d := &DImage{
		ID:      id,
		Ref:     1,
		Image:   i,
		DScreen: dscreen,
	}
	if i.ScreenRef != 0 {
		i.ScreenRef++
	}
	d.Next = client.dimage[id&HASHMASK]
	client.dimage[id&HASHMASK] = d
	return d
}

// drawuninstall removes and frees a DImage by id.
func drawuninstall(client *Client, id int) error {
	l := &client.dimage[id&HASHMASK]
	for *l != nil {
		d := *l
		if d.ID == id {
			*l = d.Next
			drawfreedimage(client, d)
			return nil
		}
		l = &d.Next
	}
	return errNodrawimage
}

// drawfreedimage decrements the reference count and frees when zero.
func drawfreedimage(client *Client, dimage *DImage) {
	dimage.Ref--
	if dimage.Ref > 0 {
		return
	}

	// Remove any names pointing to this image.
	i := 0
	for i < len(client.name) {
		if client.name[i].DImage == dimage {
			drawdelname(client, i)
		} else {
			i++
		}
	}

	if dimage.FromName != nil {
		drawfreedimage(client, dimage.FromName)
		dimage.Fchar = nil
		return
	}

	ds := dimage.DScreen
	l := dimage.Image
	dimage.DScreen = nil
	dimage.Image = nil

	if ds != nil {
		// Layer case: the image shares pixel data with the screen.
		// FreeMemimage decrements the shared Data.Ref.
		if l != nil {
			memdraw.FreeMemimage(l)
		}
		drawfreedscreen(client, ds)
	} else {
		if l != nil {
			if l.ScreenRef == 0 {
				memdraw.FreeMemimage(l)
			} else {
				l.ScreenRef--
				if l.ScreenRef == 0 {
					memdraw.FreeMemimage(l)
				}
			}
		}
	}
	dimage.Fchar = nil
}

// drawlookupdscreen finds a DScreen by id in the client's screen list.
func drawlookupdscreen(client *Client, id int) *DScreen {
	s := client.dscreen
	for s != nil {
		if s.ID == id {
			return s
		}
		s = s.Next
	}
	return nil
}

// drawlookupscreen finds a DScreen by id via the client's CScreen list.
func drawlookupscreen(client *Client, id int) (*DScreen, *CScreen) {
	s := client.cscreen
	for s != nil {
		if s.DScreen.ID == id {
			return s.DScreen, s
		}
		s = s.Next
	}
	return nil, nil
}

// drawinstallscreen creates and installs a new screen, or adds a reference to an existing one.
func drawinstallscreen(client *Client, d *DScreen, id int, dimage, dfill *DImage, public bool) *memdraw.Memscreen {
	c := &CScreen{}

	if d == nil {
		d = &DScreen{}
		s := &memdraw.Memscreen{}
		d.DImage = dimage
		if dimage != nil {
			s.Image = dimage.Image
			dimage.Ref++
		}
		d.DFill = dfill
		if dfill != nil {
			s.Fill = dfill.Image
			dfill.Ref++
		}
		d.Ref = 0
		d.ID = id
		d.Screen = s
		d.Public = public
		d.Next = client.dscreen
		d.Owner = client
		client.dscreen = d
	}
	c.DScreen = d
	d.Ref++
	c.Next = client.cscreen
	client.cscreen = c
	return d.Screen
}

// drawuninstallscreen removes a CScreen and decrements the DScreen ref.
func drawuninstallscreen(client *Client, this *CScreen) {
	cs := &client.cscreen
	for *cs != nil {
		if *cs == this {
			*cs = this.Next
			drawfreedscreen(client, this.DScreen)
			return
		}
		cs = &(*cs).Next
	}
}

// drawfreedscreen decrements ref on a DScreen; frees when zero.
func drawfreedscreen(client *Client, this *DScreen) {
	this.Ref--
	if this.Ref > 0 {
		return
	}

	// Unlink from client's dscreen list.
	ds := &client.dscreen
	for *ds != nil {
		if *ds == this {
			*ds = this.Next
			break
		}
		ds = &(*ds).Next
	}

	if this.DImage != nil {
		drawfreedimage(client, this.DImage)
	}
	if this.DFill != nil {
		drawfreedimage(client, this.DFill)
	}
}

// drawlookupname finds a DName by name string.
func drawlookupname(client *Client, n int, str []byte) *DName {
	for i := range client.name {
		if client.name[i].Name == string(str[:n]) {
			return &client.name[i]
		}
	}
	return nil
}

// drawaddname registers a name for a DImage.
func drawaddname(client *Client, di *DImage, n int, str []byte) error {
	s := string(str[:n])
	for i := range client.name {
		if client.name[i].Name == s {
			return errNameInUse
		}
	}
	client.nameVers++
	client.name = append(client.name, DName{
		Name:   s,
		DImage: di,
		Client: client,
		Vers:   client.nameVers,
	})
	return nil
}

// drawdelname removes a name by index.
func drawdelname(client *Client, i int) {
	client.name = append(client.name[:i], client.name[i+1:]...)
}

// drawgoodname validates that a named image's version is still current.
func drawgoodname(client *Client, d *DImage) bool {
	if d.DScreen != nil {
		if !drawgoodname(client, d.DScreen.DImage) || !drawgoodname(client, d.DScreen.DFill) {
			return false
		}
	}
	if d.Name == "" {
		return true
	}
	n := drawlookupname(client, len(d.Name), []byte(d.Name))
	if n == nil || n.Vers != d.Vers {
		return false
	}
	return true
}

// drawclientop returns the client's current compositing op and resets it to SoverD.
func drawclientop(client *Client) int {
	op := client.op
	client.op = draw.SoverD
	return int(op)
}

// drawimage looks up an image by id from a draw command byte slice.
func drawimage(client *Client, a []byte) *memdraw.Memimage {
	d := drawlookup(client, bgLong(a), true)
	if d == nil {
		return nil
	}
	return d.Image
}

// drawrectangle reads a rectangle from a draw command byte slice.
func drawrectangle(a []byte) draw.Rectangle {
	return draw.Rect(
		bgLong(a[0:]),
		bgLong(a[4:]),
		bgLong(a[8:]),
		bgLong(a[12:]),
	)
}

// drawpoint reads a point from a draw command byte slice.
func drawpoint(a []byte) draw.Point {
	return draw.Pt(bgLong(a[0:]), bgLong(a[4:]))
}
