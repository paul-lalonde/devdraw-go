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
			log.Printf("<- %+v", m)
		}
		runmsg(c, &m)
	}

	// TODO: if c == client0, shut down backend and exit.
}

func runmsg(c *Client, m *proto.Wsysmsg) {
	switch m.Type {
	case proto.Tctxt:
		c.wsysID = m.ID
		replymsg(c, m)

	case proto.Tinit:
		// TODO: call backend RpcAttach, draw_initdisplaymemimage
		replyerror(c, m, "Tinit not yet implemented")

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
		// TODO: call backend RpcSetMouse
		replymsg(c, m)

	case proto.Tcursor:
		// TODO: call backend RpcSetCursor (with scalecursor for Tcursor)
		replymsg(c, m)

	case proto.Tcursor2:
		// TODO: call backend RpcSetCursor
		replymsg(c, m)

	case proto.Tbouncemouse:
		// TODO: call backend RpcBounceMouse
		replymsg(c, m)

	case proto.Tlabel:
		// TODO: call backend RpcSetLabel
		replymsg(c, m)

	case proto.Trdsnarf:
		// TODO: call backend RpcGetSnarf
		m.Snarf = ""
		replymsg(c, m)

	case proto.Twrsnarf:
		// TODO: call backend RpcPutSnarf
		replymsg(c, m)

	case proto.Trddraw:
		// TODO: call draw_dataread
		replyerror(c, m, "Trddraw not yet implemented")

	case proto.Twrdraw:
		// TODO: call draw_datawrite
		replyerror(c, m, "Twrdraw not yet implemented")

	case proto.Ttop:
		// TODO: call backend RpcTopWin
		replymsg(c, m)

	case proto.Tresize:
		// TODO: call backend RpcResizeWindow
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
		// TODO: call backend RpcResizeImg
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
	c.screenImage = img
	c.drawMu.Unlock()
}
