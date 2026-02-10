// Package backend defines the interface between devdraw and platform-native windowing.
package backend

import (
	"github.com/paul-lalonde/devdraw-go/internal/draw"
	"github.com/paul-lalonde/devdraw-go/internal/memdraw"
)

// Backend is the platform graphics driver interface.
// Methods prefixed with Rpc are called from the RPC goroutine.
// The backend must dispatch them appropriately to the graphics thread.
type Backend interface {
	// RpcAttach creates a window and returns its screen image.
	RpcAttach(label, winsize string) (*memdraw.Memimage, error)

	// RpcFlush flushes the dirty region to the screen.
	RpcFlush(r draw.Rectangle)

	// RpcSetCursor sets the mouse cursor. nil means use default arrow.
	RpcSetCursor(cursor *draw.Cursor, cursor2 *draw.Cursor2)

	// RpcSetLabel sets the window title.
	RpcSetLabel(label string)

	// RpcSetMouse moves the mouse cursor.
	RpcSetMouse(p draw.Point)

	// RpcTopWin raises the window.
	RpcTopWin()

	// RpcBounceMouse sends a synthetic mouse event.
	RpcBounceMouse(m draw.Mouse)

	// RpcResizeImg recreates the screen image (e.g., after DPI change).
	RpcResizeImg() *memdraw.Memimage

	// RpcResizeWindow requests a window resize.
	RpcResizeWindow(r draw.Rectangle)

	// RpcGetSnarf returns the clipboard contents.
	RpcGetSnarf() string

	// RpcPutSnarf sets the clipboard contents.
	RpcPutSnarf(s string)

	// RpcShutdown cleanly shuts down the backend.
	RpcShutdown()

	// DPI returns the current display DPI.
	DPI() int
}

// EventSink receives events from the backend (keyboard, mouse, resize).
// Methods are called from the graphics thread.
type EventSink interface {
	// GfxKeystroke records a keyboard event.
	GfxKeystroke(ch rune)

	// GfxMouseTrack records a mouse movement/button event.
	GfxMouseTrack(x, y, buttons int, msec uint32)

	// GfxMouseResized signals that the window was resized.
	GfxMouseResized()

	// GfxAbortCompose cancels any pending compose sequence.
	GfxAbortCompose()

	// GfxReplaceScreenImage replaces the screen image after resize.
	GfxReplaceScreenImage(img *memdraw.Memimage)
}
