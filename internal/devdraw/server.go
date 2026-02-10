// Server-side message loop for the draw protocol.

package devdraw

import (
	"fmt"
	"io"
	"log"

	"github.com/paul-lalonde/devdraw-go/internal/draw"
	"github.com/paul-lalonde/devdraw-go/internal/memdraw"
	"github.com/paul-lalonde/devdraw-go/internal/proto"
)

// Serve reads draw protocol messages from the client pipe and dispatches them.
// It runs on the RPC goroutine (one per client).
func Serve(c *Client) {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("serveproc: PANIC: %v", r)
		}
	}()
	for {
		buf, err := proto.ReadMsg(c.rfd)
		if err != nil {
			if err != io.EOF {
				log.Printf("serveproc: read error: %v", err)
			}
			break
		}

		var m proto.Wsysmsg
		if err := proto.Unmarshal(buf, &m); err != nil {
			log.Printf("serveproc: cannot convert message: %v", err)
			break
		}

		if c.trace > 0 {
			log.Printf("<- type=%d tag=%d", m.Type, m.Tag)
		}
		runmsg(c, &m)
		if c.trace > 0 {
			log.Printf("   done type=%d tag=%d", m.Type, m.Tag)
		}
	}

	if c.backend != nil {
		c.backend.RpcShutdown()
	}
}

func runmsg(c *Client, m *proto.Wsysmsg) {
	switch m.Type {
	case proto.Tctxt:
		c.wsysID = m.ID
		replymsg(c, m)

	case proto.Tinit:
		i, err := c.backend.RpcAttach(m.Label, m.Winsize)
		if err != nil {
			replyerror(c, m, err.Error())
			return
		}
		DrawInitDisplayMemimage(c, i)
		c.displayDPI = c.backend.DPI()
		replymsg(c, m)

	case proto.Trdmouse:
		c.eventMu.Lock()
		if (c.mouseTags.wi+1)%len(c.mouseTags.t) == c.mouseTags.ri {
			c.eventMu.Unlock()
			replyerror(c, m, "too many queued mouse reads")
			return
		}
		c.mouseTags.t[c.mouseTags.wi] = int(m.Tag)
		c.mouseTags.wi++
		if c.mouseTags.wi == len(c.mouseTags.t) {
			c.mouseTags.wi = 0
		}
		c.mouse.stall = false
		matchmouse(c)
		c.eventMu.Unlock()

	case proto.Trdkbd, proto.Trdkbd4:
		c.eventMu.Lock()
		if (c.kbdTags.wi+1)%len(c.kbdTags.t) == c.kbdTags.ri {
			c.eventMu.Unlock()
			replyerror(c, m, "too many queued keyboard reads")
			return
		}
		tag := int(m.Tag) << 1
		if m.Type == proto.Trdkbd4 {
			tag |= 1
		}
		c.kbdTags.t[c.kbdTags.wi] = tag
		c.kbdTags.wi++
		if c.kbdTags.wi == len(c.kbdTags.t) {
			c.kbdTags.wi = 0
		}
		c.kbd.stall = false
		matchkbd(c)
		c.eventMu.Unlock()

	case proto.Tmoveto:
		c.backend.RpcSetMouse(m.Mouse.XY)
		replymsg(c, m)

	case proto.Tcursor:
		if m.ArrowCursor != 0 {
			c.backend.RpcSetCursor(nil, nil)
		} else {
			c2 := scaleCursor(&m.Cursor)
			c.backend.RpcSetCursor(&m.Cursor, &c2)
		}
		replymsg(c, m)

	case proto.Tcursor2:
		if m.ArrowCursor != 0 {
			c.backend.RpcSetCursor(nil, nil)
		} else {
			c.backend.RpcSetCursor(&m.Cursor, &m.Cursor2)
		}
		replymsg(c, m)

	case proto.Tbouncemouse:
		c.backend.RpcBounceMouse(m.Mouse)
		replymsg(c, m)

	case proto.Tlabel:
		c.backend.RpcSetLabel(m.Label)
		replymsg(c, m)

	case proto.Trdsnarf:
		m.Snarf = c.backend.RpcGetSnarf()
		replymsg(c, m)

	case proto.Twrsnarf:
		c.backend.RpcPutSnarf(m.Snarf)
		replymsg(c, m)

	case proto.Trddraw:
		data, err := DrawDataRead(c, int(m.Count))
		if err != nil {
			log.Printf("rddraw error: count=%d err=%v", m.Count, err)
			replyerror(c, m, err.Error())
		} else {
			m.Count = uint32(len(data))
			m.Data = data
			replymsg(c, m)
		}

	case proto.Twrdraw:
		if _, err := DrawDataWrite(c, m.Data[:m.Count]); err != nil {
			if len(m.Data) > 0 {
				log.Printf("wrdraw error: cmd=%c err=%v", m.Data[0], err)
			}
			replyerror(c, m, err.Error())
		} else {
			replymsg(c, m)
		}

	case proto.Ttop:
		c.backend.RpcTopWin()
		replymsg(c, m)

	case proto.Tresize:
		c.backend.RpcResizeWindow(m.Rect)
		replymsg(c, m)

	default:
		replyerror(c, m, fmt.Sprintf("unknown message type %d", m.Type))
	}
}

func replyerror(c *Client, m *proto.Wsysmsg, err string) {
	m.Type = proto.Rerror
	m.Error = err
	replymsg(c, m)
}

// replymsg converts T→R type and sends the reply.
func replymsg(c *Client, m *proto.Wsysmsg) {
	// T -> R: odd types are replies
	if m.Type%2 == 0 {
		m.Type++
	}

	if c.trace > 0 {
		log.Printf("-> %+v", m)
	}

	c.writeMu.Lock()
	defer c.writeMu.Unlock()
	if err := proto.WriteMsg(c.wfd, m); err != nil {
		log.Printf("client write: %v", err)
	}
}

// matchkbd matches queued keyboard reads with queued keyboard events.
// Must be called with c.eventMu held.
func matchkbd(c *Client) {
	if c.kbd.stall {
		return
	}
	for c.kbd.ri != c.kbd.wi && c.kbdTags.ri != c.kbdTags.wi {
		tag := c.kbdTags.t[c.kbdTags.ri]
		c.kbdTags.ri++
		if c.kbdTags.ri == len(c.kbdTags.t) {
			c.kbdTags.ri = 0
		}

		var m proto.Wsysmsg
		m.Type = proto.Rrdkbd
		if tag&1 != 0 {
			m.Type = proto.Rrdkbd4
		}
		m.Tag = byte(tag >> 1)
		m.Rune = c.kbd.r[c.kbd.ri]
		c.kbd.ri++
		if c.kbd.ri == len(c.kbd.r) {
			c.kbd.ri = 0
		}
		replymsg(c, &m)
	}
}

// matchmouse matches queued mouse reads with queued mouse events.
// Must be called with c.eventMu held.
func matchmouse(c *Client) {
	for c.mouse.ri != c.mouse.wi && c.mouseTags.ri != c.mouseTags.wi {
		var m proto.Wsysmsg
		m.Type = proto.Rrdmouse
		m.Tag = byte(c.mouseTags.t[c.mouseTags.ri])
		c.mouseTags.ri++
		if c.mouseTags.ri == len(c.mouseTags.t) {
			c.mouseTags.ri = 0
		}
		m.Mouse = c.mouse.m[c.mouse.ri]
		m.Resized = 0
		if c.mouse.resized {
			m.Resized = 1
		}
		c.mouse.resized = false
		c.mouse.ri++
		if c.mouse.ri == len(c.mouse.m) {
			c.mouse.ri = 0
		}
		replymsg(c, &m)
	}
}

// GfxKeystroke records a keyboard event from the graphics thread.
// Called with no locks held.
func (c *Client) GfxKeystroke(ch rune) {
	c.eventMu.Lock()
	if ch == draw.Kalt {
		c.kbd.alting = !c.kbd.alting
		c.kbd.nk = 0
		c.eventMu.Unlock()
		return
	}
	if ch == draw.Kcmd+'r' {
		if c.forceDPI != 0 {
			c.forceDPI = 0
		} else if c.displayDPI >= 200 {
			c.forceDPI = 100
		} else {
			c.forceDPI = 225
		}
		c.eventMu.Unlock()
		if c.backend != nil {
			img := c.backend.RpcResizeImg()
			if img != nil {
				c.GfxReplaceScreenImage(img)
				c.GfxMouseResized()
			}
		}
		return
	}
	if !c.kbd.alting {
		kputc(c, ch)
		c.eventMu.Unlock()
		return
	}
	if c.kbd.nk >= len(c.kbd.k) {
		c.kbd.nk = 0
	}
	c.kbd.k[c.kbd.nk] = ch
	c.kbd.nk++
	composed := draw.Latin1(c.kbd.k[:c.kbd.nk], c.kbd.nk)
	if composed > 0 {
		c.kbd.alting = false
		kputc(c, composed)
		c.kbd.nk = 0
		c.eventMu.Unlock()
		return
	}
	if composed == -1 {
		c.kbd.alting = false
		for i := 0; i < c.kbd.nk; i++ {
			kputc(c, c.kbd.k[i])
		}
		c.kbd.nk = 0
		c.eventMu.Unlock()
		return
	}
	// need more input
	c.eventMu.Unlock()
}

// kputc adds ch to the keyboard buffer.
// Must be called with c.eventMu held.
func kputc(c *Client, ch rune) {
	c.kbd.r[c.kbd.wi] = ch
	c.kbd.wi++
	if c.kbd.wi == len(c.kbd.r) {
		c.kbd.wi = 0
	}
	if c.kbd.ri == c.kbd.wi {
		c.kbd.stall = true
	}
	matchkbd(c)
}

// GfxMouseTrack records a mouse event from the graphics thread.
// Called with no locks held.
func (c *Client) GfxMouseTrack(x, y, buttons int, msec uint32) {
	c.eventMu.Lock()
	defer c.eventMu.Unlock()

	// Clamp to mouse rect
	if x < c.mouseRect.Min.X {
		x = c.mouseRect.Min.X
	}
	if x > c.mouseRect.Max.X {
		x = c.mouseRect.Max.X
	}
	if y < c.mouseRect.Min.Y {
		y = c.mouseRect.Min.Y
	}
	if y > c.mouseRect.Max.Y {
		y = c.mouseRect.Max.Y
	}

	// If reader has stopped reading, don't bother.
	// If reader is completely caught up, definitely queue.
	// Otherwise, queue only button change events.
	if c.mouse.stall {
		return
	}
	if c.mouse.wi != c.mouse.ri && c.mouse.last.Buttons == buttons {
		return
	}

	c.mouse.last.XY.X = x
	c.mouse.last.XY.Y = y
	c.mouse.last.Buttons = buttons
	c.mouse.last.Msec = msec

	c.mouse.m[c.mouse.wi] = c.mouse.last
	c.mouse.wi++
	if c.mouse.wi == len(c.mouse.m) {
		c.mouse.wi = 0
	}
	if c.mouse.wi == c.mouse.ri {
		c.mouse.stall = true
		c.mouse.ri = 0
		c.mouse.wi = 1
		c.mouse.m[0] = c.mouse.last
	}
	matchmouse(c)
}

// GfxMouseResized signals a window resize by repeating the last mouse event
// with resized=true. Called with no locks held.
func (c *Client) GfxMouseResized() {
	c.eventMu.Lock()
	var last draw.Mouse
	if c.mouse.ri == 0 {
		last = c.mouse.m[len(c.mouse.m)-1]
	} else {
		last = c.mouse.m[c.mouse.ri-1]
	}
	c.mouse.resized = true
	c.eventMu.Unlock()

	c.GfxMouseTrack(last.XY.X, last.XY.Y, last.Buttons, last.Msec)
}

// GfxAbortCompose cancels any pending compose sequence.
// Called with no locks held.
func (c *Client) GfxAbortCompose() {
	c.eventMu.Lock()
	if c.kbd.alting {
		c.kbd.alting = false
		c.kbd.nk = 0
	}
	c.eventMu.Unlock()
}

// GfxReplaceScreenImage replaces the screen image after resize.
// Called from the graphics thread with no locks held.
func (c *Client) GfxReplaceScreenImage(img *memdraw.Memimage) {
	c.drawMu.Lock()
	om := c.screenImage
	c.screenImage = img
	img.ScreenRef = 1
	c.mouseRect = img.R
	if om != nil {
		om.ScreenRef--
		if om.ScreenRef == 0 {
			memdraw.FreeMemimage(om)
		}
	}
	c.displayDPI = c.backend.DPI()
	c.drawMu.Unlock()
	c.GfxMouseResized()
}

// scaleCursor doubles a 16x16 cursor to fill the 32x32 Cursor2 format.
func scaleCursor(c *draw.Cursor) draw.Cursor2 {
	var c2 draw.Cursor2
	c2.Offset = draw.Pt(c.Offset.X*2, c.Offset.Y*2)
	for y := 0; y < 16; y++ {
		for x := 0; x < 2; x++ {
			// Expand each byte horizontally and vertically.
			b := c.Clr[y*2+x]
			var expanded uint16
			for bit := 0; bit < 8; bit++ {
				if b&(1<<uint(7-bit)) != 0 {
					expanded |= 3 << uint(14-bit*2)
				}
			}
			c2.Clr[(y*2)*4+x*2] = byte(expanded >> 8)
			c2.Clr[(y*2)*4+x*2+1] = byte(expanded)
			c2.Clr[(y*2+1)*4+x*2] = byte(expanded >> 8)
			c2.Clr[(y*2+1)*4+x*2+1] = byte(expanded)

			b = c.Set[y*2+x]
			expanded = 0
			for bit := 0; bit < 8; bit++ {
				if b&(1<<uint(7-bit)) != 0 {
					expanded |= 3 << uint(14-bit*2)
				}
			}
			c2.Set[(y*2)*4+x*2] = byte(expanded >> 8)
			c2.Set[(y*2)*4+x*2+1] = byte(expanded)
			c2.Set[(y*2+1)*4+x*2] = byte(expanded >> 8)
			c2.Set[(y*2+1)*4+x*2+1] = byte(expanded)
		}
	}
	return c2
}
