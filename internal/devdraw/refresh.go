package devdraw

import (
	"fmt"
	"os"

	"github.com/paul-lalonde/devdraw-go/internal/draw"
)

// addflush accumulates a dirty rectangle into c.flushRect.
// If waste gets too large, performs an early flush.
// Must be called with c.drawMu held.
func addflush(c *Client, r draw.Rectangle) {
	if !draw.RectClip(&r, c.screenImage.R) {
		return
	}

	if c.flushRect.Min.X >= c.flushRect.Max.X {
		c.flushRect = r
		c.waste = 0
		return
	}

	nbb := c.flushRect
	draw.CombineRect(&nbb, r)
	ar := r.Dx() * r.Dy()
	abb := c.flushRect.Dx() * c.flushRect.Dy()
	anbb := nbb.Dx() * nbb.Dy()

	c.waste += anbb - abb - ar
	if c.waste < 0 {
		c.waste = 0
	}

	if anbb <= 1024 || c.waste*2 < anbb || draw.RectXRect(c.flushRect, r) {
		c.flushRect = nbb
		return
	}

	// Emit current state, start fresh with r.
	fr := c.flushRect
	c.flushRect = r
	c.waste = 0
	if fr.Min.X < fr.Max.X {
		// Unlock drawMu before calling backend.RpcFlush to avoid deadlock.
		// The main thread may need drawMu during resize.
		c.drawMu.Unlock()
		c.backend.RpcFlush(fr)
		c.drawMu.Lock()
	}
}

// dstflush adds a flush rect for screen-visible drawing.
// For the screen image (id 0), combines directly into flushRect.
// For layers, verifies the layer is on our screen and adds the rect.
func dstflush(c *Client, dstid int, r draw.Rectangle) {
	if dstid == 0 {
		draw.CombineRect(&c.flushRect, r)
		return
	}
	di := drawlookup(c, dstid, false)
	if di == nil || di.DScreen == nil {
		return
	}
	// Verify the layer is on the client's display screen.
	if di.DScreen.Screen.Image.Data != c.screenImage.Data {
		if c.trace != 0 {
			fmt.Fprintf(os.Stderr, "dstflush: SKIP id=%d screenData=%p imgData=%p\n",
				dstid, c.screenImage.Data, di.DScreen.Screen.Image.Data)
		}
		return
	}
	// In our simplified layer model delta is always (0,0),
	// so r is already in screen coordinates.
	addflush(c, r)
}

// drawflush sends the accumulated flush rect to the backend.
// Must be called with c.drawMu held.
func drawflush(c *Client) {
	r := c.flushRect
	c.flushRect = draw.Rect(10000, 10000, -10000, -10000)
	if r.Min.X < r.Max.X {
		// Unlock drawMu before calling backend.RpcFlush to avoid deadlock.
		c.drawMu.Unlock()
		c.backend.RpcFlush(r)
		c.drawMu.Lock()
	}
}
