package devdraw

import (
	"fmt"
	"os"

	"github.com/paul-lalonde/devdraw-go/internal/draw"
	"github.com/paul-lalonde/devdraw-go/internal/memdraw"
	"github.com/paul-lalonde/devdraw-go/internal/proto"
)

// DrawInitDisplayMemimage initializes the display screen image for a client.
func DrawInitDisplayMemimage(c *Client, img *memdraw.Memimage) {
	c.screenImage = img
	img.ScreenRef = 1
	c.slot = 0
	c.clientID = 1
	c.op = draw.SoverD
	c.mouseRect = img.R
}

// DrawDataRead returns previously-prepared readdata.
func DrawDataRead(c *Client, n int) ([]byte, error) {
	c.drawMu.Lock()
	defer c.drawMu.Unlock()

	if c.readdata == nil {
		return nil, fmt.Errorf("no draw data")
	}
	if n < len(c.readdata) {
		return nil, fmt.Errorf("short read")
	}
	data := c.readdata
	c.readdata = nil
	return data, nil
}

// DrawDataWrite processes the draw command buffer.
// This is the main opcode interpreter, translating C devdraw.c draw_datawrite.
func DrawDataWrite(c *Client, data []byte) (int, error) {
	c.drawMu.Lock()
	// drawMu is unlocked at function exit (or by drawflush/addflush temporarily).
	// We must be careful to re-lock after any unlock.

	a := data
	n := len(a)
	oldn := n
	m := 0

	for n > 0 {
		a = a[m:]
		n -= m
		if n <= 0 {
			break
		}

		switch a[0] {
		default:
			c.drawMu.Unlock()
			return -1, fmt.Errorf("bad draw command %d", a[0])

		case proto.CmdAllocImage: // 'b'
			m = 1 + 4 + 4 + 1 + 4 + 1 + 4*4 + 4*4 + 4
			if n < m {
				c.drawMu.Unlock()
				return -1, errShortdraw
			}
			dstid := bgLong(a[1:])
			scrnid := bgLong(a[5:])
			// refresh := a[9]
			chanDesc := uint32(bgLong(a[10:]))
			repl := a[14]
			r := drawrectangle(a[15:])
			clipr := drawrectangle(a[31:])
			value := uint32(bgLong(a[47:]))

			if c.trace != 0 {
				fmt.Fprintf(os.Stderr, "b: id=%d scrn=%d chan=%s repl=%d r=(%d,%d)-(%d,%d) clip=(%d,%d)-(%d,%d) val=%08x\n",
					dstid, scrnid, draw.ChanToString(chanDesc), repl,
					r.Min.X, r.Min.Y, r.Max.X, r.Max.Y,
					clipr.Min.X, clipr.Min.Y, clipr.Max.X, clipr.Max.Y, value)
			}
			if drawlookup(c, dstid, false) != nil {
				c.drawMu.Unlock()
				return -1, errImageExists
			}
			if scrnid != 0 {
				// Layer allocation: create image sharing screen's pixel data.
				_, cs := drawlookupscreen(c, scrnid)
				if cs == nil {
					c.drawMu.Unlock()
					return -1, errNodrawscreen
				}
				dscrn := cs.DScreen
				scrn := dscrn.Screen
				if repl != 0 || chanDesc != scrn.Image.Chan {
					c.drawMu.Unlock()
					return -1, fmt.Errorf("image parameters incompatible with screen")
				}
				screenImg := scrn.Image
				i, err := memdraw.AllocMemimageData(r, chanDesc, screenImg.Data)
				if err != nil {
					c.drawMu.Unlock()
					return -1, errDrawmem
				}
				// Share pixel storage: override zero and width so pixel
				// addresses in the layer map to the same bytes as in the
				// screen image's buffer.
				screenImg.Data.Ref++
				i.Zero = screenImg.Zero
				i.Width = screenImg.Width
				i.Layer = true // mark as layer for flush detection
				i.Clipr = clipr
				draw.RectClip(&i.Clipr, r)
				if drawinstall(c, dstid, i, dscrn) == nil {
					memdraw.FreeMemimage(i)
					c.drawMu.Unlock()
					return -1, errDrawmem
				}
				dscrn.Ref++
				memdraw.FillColor(i, value)
				addflush(c, r)
			} else {
				i, err := memdraw.AllocMemimage(r, chanDesc)
				if err != nil {
					c.drawMu.Unlock()
					return -1, errDrawmem
				}
				if repl != 0 {
					i.Flags |= memdraw.Frepl
				}
				i.Clipr = clipr
				if repl == 0 {
					draw.RectClip(&i.Clipr, r)
				}
				if drawinstall(c, dstid, i, nil) == nil {
					memdraw.FreeMemimage(i)
					c.drawMu.Unlock()
					return -1, errDrawmem
				}
				memdraw.FillColor(i, value)
			}

		case proto.CmdAllocScreen: // 'A'
			m = 1 + 4 + 4 + 4 + 1
			if n < m {
				c.drawMu.Unlock()
				return -1, errShortdraw
			}
			dstid := bgLong(a[1:])
			if dstid == 0 {
				c.drawMu.Unlock()
				return -1, errBadarg
			}
			if drawlookupdscreen(c, dstid) != nil {
				c.drawMu.Unlock()
				return -1, errScreenExists
			}
			ddst := drawlookup(c, bgLong(a[5:]), true)
			dsrc := drawlookup(c, bgLong(a[9:]), true)
			if ddst == nil || dsrc == nil {
				c.drawMu.Unlock()
				return -1, errNodrawimage
			}
			if c.trace != 0 {
				fmt.Fprintf(os.Stderr, "A: screen=%d img=%d fill=%d public=%d\n",
					dstid, bgLong(a[5:]), bgLong(a[9:]), a[13])
			}
			if drawinstallscreen(c, nil, dstid, ddst, dsrc, a[13] != 0) == nil {
				c.drawMu.Unlock()
				return -1, errDrawmem
			}

		case proto.CmdSetClip: // 'c'
			m = 1 + 4 + 1 + 4*4
			if n < m {
				c.drawMu.Unlock()
				return -1, errShortdraw
			}
			ddst := drawlookup(c, bgLong(a[1:]), true)
			if ddst == nil {
				c.drawMu.Unlock()
				return -1, errNodrawimage
			}
			if ddst.Name != "" {
				c.drawMu.Unlock()
				return -1, fmt.Errorf("can't change repl/clipr of shared image")
			}
			dst := ddst.Image
			if a[5] != 0 {
				dst.Flags |= memdraw.Frepl
			}
			dst.Clipr = drawrectangle(a[6:])

		case proto.CmdDraw: // 'd'
			m = 1 + 4 + 4 + 4 + 4*4 + 2*4 + 2*4
			if n < m {
				c.drawMu.Unlock()
				return -1, errShortdraw
			}
			dst := drawimage(c, a[1:])
			dstid := bgLong(a[1:])
			src := drawimage(c, a[5:])
			mask := drawimage(c, a[9:])
			if dst == nil || src == nil || mask == nil {
				c.drawMu.Unlock()
				return -1, errNodrawimage
			}
			r := drawrectangle(a[13:])
			p := drawpoint(a[29:])
			q := drawpoint(a[37:])
			op := draw.Drawop(drawclientop(c))
			if c.trace != 0 {
				di := drawlookup(c, dstid, false)
				layerStr := ""
				if di != nil && di.DScreen != nil {
					layerStr = " [LAYER]"
				}
				fmt.Fprintf(os.Stderr, "d: dst=%d src=%d mask=%d r=(%d,%d)-(%d,%d) p=(%d,%d) q=(%d,%d) op=%d%s\n",
					dstid, bgLong(a[5:]), bgLong(a[9:]),
					r.Min.X, r.Min.Y, r.Max.X, r.Max.Y,
					p.X, p.Y, q.X, q.Y, op, layerStr)
			}
			memdraw.Draw(dst, r, src, p, mask, q, op)
			dstflush(c, dstid, r)

		case proto.CmdDebug: // 'D'
			m = 1 + 1
			if n < m {
				c.drawMu.Unlock()
				return -1, errShortdraw
			}
			// debug = a[1]; ignored in Go

		case proto.CmdEllipse, proto.CmdFillEllipse: // 'e', 'E'
			m = 1 + 4 + 4 + 2*4 + 4 + 4 + 4 + 2*4 + 2*4
			if n < m {
				c.drawMu.Unlock()
				return -1, errShortdraw
			}
			dst := drawimage(c, a[1:])
			dstid := bgLong(a[1:])
			src := drawimage(c, a[5:])
			if dst == nil || src == nil {
				c.drawMu.Unlock()
				return -1, errNodrawimage
			}
			p := drawpoint(a[9:])
			e0 := bgLong(a[17:])
			e1 := bgLong(a[21:])
			if e0 < 0 || e1 < 0 {
				c.drawMu.Unlock()
				return -1, fmt.Errorf("invalid ellipse semidiameter")
			}
			j := bgLong(a[25:])
			if j < 0 {
				c.drawMu.Unlock()
				return -1, fmt.Errorf("negative ellipse thickness")
			}
			sp := drawpoint(a[29:])
			thick := j
			if a[0] == proto.CmdFillEllipse {
				thick = -1
			}
			ox := bgLong(a[37:])
			oy := bgLong(a[41:])
			op := draw.Drawop(drawclientop(c))
			// High bit of ox indicates arc angles are present.
			if ox&(1<<31) != 0 {
				if ox&(1<<30) == 0 {
					ox &^= 1 << 31
				}
				memdraw.MemArc(dst, p, e0, e1, thick, src, sp, ox, oy, op)
			} else {
				if a[0] == proto.CmdFillEllipse {
					memdraw.MemFillEllipse(dst, p, e0, e1, src, sp, op)
				} else {
					memdraw.MemEllipse(dst, p, e0, e1, thick, src, sp, op)
				}
			}
			dstflush(c, dstid, draw.Rect(p.X-e0-j, p.Y-e1-j, p.X+e0+j+1, p.Y+e1+j+1))

		case proto.CmdFree: // 'f'
			m = 1 + 4
			if n < m {
				c.drawMu.Unlock()
				return -1, errShortdraw
			}
			ll := drawlookup(c, bgLong(a[1:]), false)
			if ll != nil && ll.DScreen != nil && ll.DScreen.Owner != c {
				ll.DScreen.Owner.refreshMe = true
			}
			if err := drawuninstall(c, bgLong(a[1:])); err != nil {
				c.drawMu.Unlock()
				return -1, errNodrawimage
			}

		case proto.CmdFreeScreen: // 'F'
			m = 1 + 4
			if n < m {
				c.drawMu.Unlock()
				return -1, errShortdraw
			}
			_, cs := drawlookupscreen(c, bgLong(a[1:]))
			if cs == nil {
				c.drawMu.Unlock()
				return -1, errNodrawscreen
			}
			drawuninstallscreen(c, cs)

		case proto.CmdInitFont: // 'i'
			m = 1 + 4 + 4 + 1
			if n < m {
				c.drawMu.Unlock()
				return -1, errShortdraw
			}
			dstid := bgLong(a[1:])
			if dstid == 0 {
				c.drawMu.Unlock()
				return -1, fmt.Errorf("can't use display as font")
			}
			font := drawlookup(c, dstid, true)
			if font == nil {
				c.drawMu.Unlock()
				return -1, errNodrawimage
			}
			if font.Image.Layer != nil {
				c.drawMu.Unlock()
				return -1, fmt.Errorf("can't use window as font")
			}
			ni := bgLong(a[5:])
			if ni <= 0 || ni > 4096 {
				c.drawMu.Unlock()
				return -1, fmt.Errorf("bad font size (4096 chars max)")
			}
			font.Fchar = make([]FChar, ni)
			font.NFchar = ni
			font.Ascent = int(a[9])
			if c.trace != 0 {
				fmt.Fprintf(os.Stderr, "i: font=%d nchars=%d ascent=%d imgR=(%d,%d)-(%d,%d)\n",
					dstid, ni, font.Ascent,
					font.Image.R.Min.X, font.Image.R.Min.Y,
					font.Image.R.Max.X, font.Image.R.Max.Y)
			}

		case proto.CmdSetImage0: // 'J'
			m = 1
			if n < m {
				c.drawMu.Unlock()
				return -1, errShortdraw
			}
			if drawlookup(c, 0, false) != nil {
				c.drawMu.Unlock()
				return -1, errImageExists
			}
			drawinstall(c, 0, c.screenImage, nil)
			c.infoID = 0
			if c.trace != 0 {
				fmt.Fprintf(os.Stderr, "J: installed screenImage as id=0 data=%p\n", c.screenImage.Data)
			}

		case proto.CmdGetInfo: // 'I'
			m = 1
			if n < m {
				c.drawMu.Unlock()
				return -1, errShortdraw
			}
			if c.infoID < 0 {
				c.drawMu.Unlock()
				return -1, errNodrawimage
			}
			var i *memdraw.Memimage
			if c.infoID == 0 {
				i = c.screenImage
				if i == nil {
					c.drawMu.Unlock()
					return -1, errNodrawimage
				}
			} else {
				di := drawlookup(c, c.infoID, true)
				if di == nil {
					c.drawMu.Unlock()
					return -1, errNodrawimage
				}
				i = di.Image
			}
			chanStr := draw.ChanToString(i.Chan)
			repl := 0
			if i.Flags&memdraw.Frepl != 0 {
				repl = 1
			}
			ibuf := fmt.Sprintf("%11d %11d %11s %11d %11d %11d %11d %11d %11d %11d %11d %11d ",
				c.clientID, c.infoID, chanStr, repl,
				i.R.Min.X, i.R.Min.Y, i.R.Max.X, i.R.Max.Y,
				i.Clipr.Min.X, i.Clipr.Min.Y, i.Clipr.Max.X, i.Clipr.Max.Y)
			c.readdata = []byte(ibuf)
			c.infoID = -1

		case proto.CmdQuery: // 'q'
			if n < 2 {
				c.drawMu.Unlock()
				return -1, errShortdraw
			}
			m = 1 + 1 + int(a[1])
			if n < m {
				c.drawMu.Unlock()
				return -1, errShortdraw
			}
			result := ""
			for j := 0; j < int(a[1]); j++ {
				switch a[2+j] {
				case 'd': // dpi
					dpi := c.displayDPI
					if c.forceDPI != 0 {
						dpi = c.forceDPI
					}
					result += fmt.Sprintf("%11d ", dpi)
				default:
					c.drawMu.Unlock()
					return -1, fmt.Errorf("unknown query")
				}
			}
			c.readdata = []byte(result)

		case proto.CmdLoadChar: // 'l'
			m = 1 + 4 + 4 + 2 + 4*4 + 2*4 + 1 + 1
			if n < m {
				c.drawMu.Unlock()
				return -1, errShortdraw
			}
			font := drawlookup(c, bgLong(a[1:]), true)
			if font == nil {
				c.drawMu.Unlock()
				return -1, errNodrawimage
			}
			if font.NFchar == 0 {
				c.drawMu.Unlock()
				return -1, errNotfont
			}
			src := drawimage(c, a[5:])
			if src == nil {
				c.drawMu.Unlock()
				return -1, errNodrawimage
			}
			ci := bgShort(a[9:])
			if ci >= font.NFchar {
				c.drawMu.Unlock()
				return -1, errIndex
			}
			r := drawrectangle(a[11:])
			p := drawpoint(a[27:])
			if c.trace != 0 {
				fmt.Fprintf(os.Stderr, "l: font=%d src=%d ci=%d r=(%d,%d)-(%d,%d) p=(%d,%d) left=%d width=%d\n",
					bgLong(a[1:]), bgLong(a[5:]), ci,
					r.Min.X, r.Min.Y, r.Max.X, r.Max.Y,
					p.X, p.Y, int8(a[35]), a[36])
			}
			memdraw.Draw(font.Image, r, src, p, memdraw.MemOpaque, p, draw.S)
			fc := &font.Fchar[ci]
			fc.MinX = r.Min.X
			fc.MaxX = r.Max.X
			fc.MinY = uint8(r.Min.Y)
			fc.MaxY = uint8(r.Max.Y)
			fc.Left = int8(a[35])
			fc.Width = a[36]

		case proto.CmdLine: // 'L'
			m = 1 + 4 + 2*4 + 2*4 + 4 + 4 + 4 + 4 + 2*4
			if n < m {
				c.drawMu.Unlock()
				return -1, errShortdraw
			}
			dst := drawimage(c, a[1:])
			dstid := bgLong(a[1:])
			p := drawpoint(a[5:])
			q := drawpoint(a[13:])
			e0 := bgLong(a[21:])
			e1 := bgLong(a[25:])
			j := bgLong(a[29:])
			if j < 0 {
				c.drawMu.Unlock()
				return -1, fmt.Errorf("negative line width")
			}
			src := drawimage(c, a[33:])
			if dst == nil || src == nil {
				c.drawMu.Unlock()
				return -1, errNodrawimage
			}
			sp := drawpoint(a[37:])
			op := draw.Drawop(drawclientop(c))
			memdraw.MemLine(dst, p, q, e0, e1, j, src, sp, op)
			if dstid == 0 || dst.Layer != nil {
				r := memdraw.MemLineBBox(p, q, e0, e1, j)
				dstflush(c, dstid, r.Inset(-(1+1+j)))
			}

		case proto.CmdAttachNamed: // 'n'
			m = 1 + 4 + 1
			if n < m {
				c.drawMu.Unlock()
				return -1, errShortdraw
			}
			j := int(a[5])
			if j == 0 {
				c.drawMu.Unlock()
				return -1, errShortdraw
			}
			m += j
			if n < m {
				c.drawMu.Unlock()
				return -1, errShortdraw
			}
			dstid := bgLong(a[1:])
			if drawlookup(c, dstid, false) != nil {
				c.drawMu.Unlock()
				return -1, errImageExists
			}
			dn := drawlookupname(c, j, a[6:])
			if dn == nil {
				c.drawMu.Unlock()
				return -1, errNoname
			}
			if drawinstall(c, dstid, dn.DImage.Image, nil) == nil {
				c.drawMu.Unlock()
				return -1, errDrawmem
			}
			di := drawlookup(c, dstid, false)
			if di == nil {
				c.drawMu.Unlock()
				return -1, errOldname
			}
			di.Vers = dn.Vers
			di.Name = string(a[6 : 6+j])
			di.FromName = dn.DImage
			di.FromName.Ref++
			c.infoID = dstid

		case proto.CmdNameImage: // 'N'
			m = 1 + 4 + 1 + 1
			if n < m {
				c.drawMu.Unlock()
				return -1, errShortdraw
			}
			inFlag := a[5]
			j := int(a[6])
			if j == 0 {
				c.drawMu.Unlock()
				return -1, errShortdraw
			}
			m += j
			if n < m {
				c.drawMu.Unlock()
				return -1, errShortdraw
			}
			di := drawlookup(c, bgLong(a[1:]), false)
			if di == nil {
				c.drawMu.Unlock()
				return -1, errNodrawimage
			}
			if di.Name != "" {
				c.drawMu.Unlock()
				return -1, errNamed
			}
			if inFlag != 0 {
				if err := drawaddname(c, di, j, a[7:]); err != nil {
					c.drawMu.Unlock()
					return -1, err
				}
			} else {
				dn := drawlookupname(c, j, a[7:])
				if dn == nil {
					c.drawMu.Unlock()
					return -1, errNoname
				}
				if dn.DImage != di {
					c.drawMu.Unlock()
					return -1, errWrongname
				}
				idx := -1
				for k := range c.name {
					if &c.name[k] == dn {
						idx = k
						break
					}
				}
				if idx >= 0 {
					drawdelname(c, idx)
				}
			}

		case proto.CmdOrigin: // 'o'
			m = 1 + 4 + 2*4 + 2*4
			if n < m {
				c.drawMu.Unlock()
				return -1, errShortdraw
			}
			dst := drawimage(c, a[1:])
			if dst == nil {
				c.drawMu.Unlock()
				return -1, errNodrawimage
			}
			// Layer origin change - not yet implemented.
			// Non-layer images just ignore this.

		case proto.CmdSetOp: // 'O'
			m = 1 + 1
			if n < m {
				c.drawMu.Unlock()
				return -1, errShortdraw
			}
			c.op = draw.Drawop(a[1])

		case proto.CmdPoly, proto.CmdFillPoly: // 'p', 'P'
			m = 1 + 4 + 2 + 4 + 4 + 4 + 4 + 2*4
			if n < m {
				c.drawMu.Unlock()
				return -1, errShortdraw
			}
			dstid := bgLong(a[1:])
			dst := drawimage(c, a[1:])
			ni := bgShort(a[5:])
			if ni < 0 {
				c.drawMu.Unlock()
				return -1, fmt.Errorf("negative count in polygon")
			}
			e0 := bgLong(a[7:])
			e1 := bgLong(a[11:])
			j := 0
			if a[0] == proto.CmdPoly {
				j = bgLong(a[15:])
				if j < 0 {
					c.drawMu.Unlock()
					return -1, fmt.Errorf("negative polygon line width")
				}
			}
			src := drawimage(c, a[19:])
			if dst == nil || src == nil {
				c.drawMu.Unlock()
				return -1, errNodrawimage
			}
			sp := drawpoint(a[23:])
			p := drawpoint(a[31:])
			ni++ // ni is count-1 in the protocol

			pp := make([]draw.Point, ni)
			ox, oy := 0, 0
			u := a[m:]
			for y := 0; y < ni; y++ {
				var nbx, nby int
				var okx, oky bool
				p.X, nbx, okx = drawcoord(u, ox)
				if !okx {
					c.drawMu.Unlock()
					return -1, errShortdraw
				}
				u = u[nbx:]
				p.Y, nby, oky = drawcoord(u, oy)
				if !oky {
					c.drawMu.Unlock()
					return -1, errShortdraw
				}
				u = u[nby:]
				ox = p.X
				oy = p.Y
				pp[y] = p
			}
			op := draw.Drawop(drawclientop(c))
			if a[0] == proto.CmdPoly {
				memdraw.MemPoly(dst, pp, e0, e1, j, src, sp, op)
			} else {
				memdraw.MemFillPoly(dst, pp, e0, src, sp, op)
			}
			// Flush bounding box of all points.
			if dstid == 0 || dst.Layer != nil {
				if len(pp) > 0 {
					fr := draw.Rect(pp[0].X, pp[0].Y, pp[0].X+1, pp[0].Y+1)
					for _, pt := range pp[1:] {
						draw.CombineRect(&fr, draw.Rect(pt.X, pt.Y, pt.X+1, pt.Y+1))
					}
					esize := j + 1
					fr = fr.Inset(-esize)
					dstflush(c, dstid, fr)
				}
			}
			m = oldn - n // consumed = initial - remaining
			// Recalculate m as offset from start of current command.
			m = len(data) - n - len(u)
			// Actually, we need m to be the total bytes consumed for this command.
			// a started at data[oldn-n:], u is what's left.
			m = len(a) - len(u)

		case proto.CmdRead: // 'r'
			m = 1 + 4 + 4*4
			if n < m {
				c.drawMu.Unlock()
				return -1, errShortdraw
			}
			i := drawimage(c, a[1:])
			if i == nil {
				c.drawMu.Unlock()
				return -1, errNodrawimage
			}
			r := drawrectangle(a[5:])
			if !draw.RectInRect(r, i.R) {
				c.drawMu.Unlock()
				return -1, errReadOutside
			}
			nb := memdraw.BytesPerLine(r, i.Depth) * r.Dy()
			buf := make([]byte, nb)
			cnt, err := memdraw.Unload(i, r, buf)
			if err != nil || cnt < 0 {
				c.drawMu.Unlock()
				return -1, fmt.Errorf("bad readimage call")
			}
			c.readdata = buf[:cnt]

		case proto.CmdString, proto.CmdStringBg: // 's', 'x'
			m = 1 + 4 + 4 + 4 + 2*4 + 4*4 + 2*4 + 2
			if a[0] == proto.CmdStringBg {
				m += 4 + 2*4
			}
			if n < m {
				c.drawMu.Unlock()
				return -1, errShortdraw
			}
			dst := drawimage(c, a[1:])
			dstid := bgLong(a[1:])
			src := drawimage(c, a[5:])
			if dst == nil || src == nil {
				c.drawMu.Unlock()
				return -1, errNodrawimage
			}
			font := drawlookup(c, bgLong(a[9:]), true)
			if font == nil {
				c.drawMu.Unlock()
				return -1, errNodrawimage
			}
			if font.NFchar == 0 {
				c.drawMu.Unlock()
				return -1, errNotfont
			}
			p := drawpoint(a[13:])
			r := drawrectangle(a[21:])
			sp := drawpoint(a[37:])
			strni := bgShort(a[45:])
			u := a[m:]
			m += strni * 2
			if n < m {
				c.drawMu.Unlock()
				return -1, errShortdraw
			}
			clipr := dst.Clipr
			dst.Clipr = r
			op := draw.Drawop(drawclientop(c))

			if a[0] == proto.CmdStringBg {
				// Paint background.
				bgimg := drawimage(c, a[47:])
				if bgimg == nil {
					dst.Clipr = clipr
					c.drawMu.Unlock()
					return -1, errNodrawimage
				}
				bgpt := drawpoint(a[51:])
				bgr := draw.Rectangle{
					Min: draw.Point{X: p.X, Y: p.Y - font.Ascent},
					Max: draw.Point{X: p.X, Y: p.Y - font.Ascent + font.Image.R.Dy()},
				}
				// Sum widths.
				uu := u
				for k := 0; k < strni; k++ {
					ci := bgShort(uu)
					if ci < 0 || ci >= font.NFchar {
						dst.Clipr = clipr
						c.drawMu.Unlock()
						return -1, errIndex
					}
					bgr.Max.X += int(font.Fchar[ci].Width)
					uu = uu[2:]
				}
				memdraw.Draw(dst, bgr, bgimg, bgpt, memdraw.MemOpaque, draw.ZP, op)
			}

			if c.trace != 0 {
				fmt.Fprintf(os.Stderr, "s: dst=%d nchars=%d p=(%d,%d) r=(%d,%d)-(%d,%d)\n",
					dstid, strni, p.X, p.Y, r.Min.X, r.Min.Y, r.Max.X, r.Max.Y)
			}
			q := p
			for k := 0; k < strni; k++ {
				ci := bgShort(u)
				if ci < 0 || ci >= font.NFchar {
					dst.Clipr = clipr
					c.drawMu.Unlock()
					return -1, errIndex
				}
				q = drawchar(dst, q, src, &sp, font, ci, op)
				u = u[2:]
			}
			dst.Clipr = clipr
			p.Y -= font.Ascent
			dstflush(c, dstid, draw.Rect(p.X, p.Y, q.X, p.Y+font.Image.R.Dy()))

		case proto.CmdPublicScreen: // 'S'
			m = 1 + 4 + 4
			if n < m {
				c.drawMu.Unlock()
				return -1, errShortdraw
			}
			// Public screen not yet implemented.
			c.drawMu.Unlock()
			return -1, fmt.Errorf("public screen not yet implemented")

		case proto.CmdTopBottom: // 't'
			m = 1 + 1 + 2
			if n < m {
				c.drawMu.Unlock()
				return -1, errShortdraw
			}
			nw := bgShort(a[2:])
			if nw < 0 {
				c.drawMu.Unlock()
				return -1, errBadarg
			}
			if nw == 0 {
				// nothing to do
			} else {
				m += nw * 4
				if n < m {
					c.drawMu.Unlock()
					return -1, errShortdraw
				}
				// Layer top/bottom — not yet implemented.
				// Just consume the bytes.
			}

		case proto.CmdFlush: // 'v'
			m = 1
			if c.trace != 0 {
				fmt.Fprintf(os.Stderr, "v: flush r=(%d,%d)-(%d,%d)\n",
					c.flushRect.Min.X, c.flushRect.Min.Y, c.flushRect.Max.X, c.flushRect.Max.Y)
			}
			drawflush(c)

		case proto.CmdWrite, proto.CmdWriteComp: // 'y', 'Y'
			m = 1 + 4 + 4*4
			if n < m {
				c.drawMu.Unlock()
				return -1, errShortdraw
			}
			dstid := bgLong(a[1:])
			dst := drawimage(c, a[1:])
			if dst == nil {
				c.drawMu.Unlock()
				return -1, errNodrawimage
			}
			r := drawrectangle(a[5:])
			if !draw.RectInRect(r, dst.R) {
				c.drawMu.Unlock()
				return -1, errWriteOutside
			}
			var y int
			var err error
			if a[0] == proto.CmdWriteComp {
				y, err = memdraw.CLoad(dst, r, a[m:n])
			} else {
				y, err = memdraw.Load(dst, r, a[m:n])
			}
			if c.trace != 0 {
				comp := "y"
				if a[0] == proto.CmdWriteComp {
					comp = "Y"
				}
				fmt.Fprintf(os.Stderr, "%s: dst=%d r=(%d,%d)-(%d,%d) bytes=%d err=%v\n",
					comp, dstid, r.Min.X, r.Min.Y, r.Max.X, r.Max.Y, y, err)
			}
			if err != nil || y < 0 {
				c.drawMu.Unlock()
				return -1, fmt.Errorf("bad writeimage call")
			}
			dstflush(c, dstid, r)
			m += y
		}
	}

	c.drawMu.Unlock()
	return oldn - n, nil
}
