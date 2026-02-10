// Package macgfx implements the macOS (Cocoa/Metal) graphics backend.
package macgfx

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework Cocoa -framework Metal -framework QuartzCore
#include "cocoa.h"
#include <stdlib.h>
*/
import "C"

import (
	"fmt"
	"sync"
	"unsafe"

	"github.com/paul-lalonde/devdraw-go/internal/backend"
	"github.com/paul-lalonde/devdraw-go/internal/draw"
	"github.com/paul-lalonde/devdraw-go/internal/memdraw"
)

// MacBackend implements the Backend interface for macOS.
type MacBackend struct {
	mu   sync.Mutex
	sink backend.EventSink
	view unsafe.Pointer
	img  *memdraw.Memimage
	dpi  int
}

// Global singleton — single-client architecture, matching C.
var globalBackend *MacBackend

// startedCh is signaled when the NSApp event loop has launched.
var startedCh = make(chan struct{})

// New creates a new MacBackend. The EventSink can be set later via SetSink.
func New(sink backend.EventSink) *MacBackend {
	b := &MacBackend{sink: sink}
	globalBackend = b
	return b
}

// SetSink sets the event sink after construction.
func (b *MacBackend) SetSink(sink backend.EventSink) {
	b.mu.Lock()
	b.sink = sink
	b.mu.Unlock()
}

// RunEventLoop runs [NSApp run] on the main thread. Never returns.
// Must be called from the main goroutine (with runtime.LockOSThread).
func (b *MacBackend) RunEventLoop() {
	C.cocoa_run_app()
}

// WaitStarted blocks until the NSApp event loop has finished launching.
func (b *MacBackend) WaitStarted() {
	<-startedCh
}

// RpcAttach creates a window and returns its screen image.
func (b *MacBackend) RpcAttach(label, winsize string) (*memdraw.Memimage, error) {
	clabel := C.CString(label)
	defer C.free(unsafe.Pointer(clabel))

	var cwinsize *C.char
	if winsize != "" {
		cwinsize = C.CString(winsize)
		defer C.free(unsafe.Pointer(cwinsize))
	}

	var w, h, dpi C.int
	view := C.cocoa_attach(clabel, cwinsize, &w, &h, &dpi)
	if view == nil {
		return nil, fmt.Errorf("cocoa_attach failed")
	}
	b.view = view
	b.dpi = int(dpi)

	img, err := memdraw.AllocMemimage(draw.Rect(0, 0, int(w), int(h)), draw.XRGB32)
	if err != nil {
		return nil, fmt.Errorf("allocmemimage: %v", err)
	}
	b.img = img

	b.mu.Lock()
	if b.sink != nil {
		// Update mouse rect in the client.
		// The client's mouseRect is set via GfxReplaceScreenImage path.
	}
	b.mu.Unlock()

	return img, nil
}

// RpcFlush flushes the dirty region to the screen.
func (b *MacBackend) RpcFlush(r draw.Rectangle) {
	if b.view == nil || b.img == nil {
		return
	}
	stride := b.img.Width * 4 // Width is in 32-bit words

	C.cocoa_flush(b.view,
		C.int(r.Min.X), C.int(r.Min.Y), C.int(r.Max.X), C.int(r.Max.Y),
		unsafe.Pointer(&b.img.Data.Base[0]), C.int(stride),
		C.int(b.img.R.Dx()), C.int(b.img.R.Dy()))
}

// RpcSetCursor sets the mouse cursor.
func (b *MacBackend) RpcSetCursor(cursor *draw.Cursor, cursor2 *draw.Cursor2) {
	if b.view == nil {
		return
	}
	if cursor == nil {
		C.cocoa_set_cursor(b.view, nil, nil, 0, 0, nil, nil, 0, 0)
		return
	}
	C.cocoa_set_cursor(b.view,
		unsafe.Pointer(&cursor.Clr[0]), unsafe.Pointer(&cursor.Set[0]),
		C.int(cursor.Offset.X), C.int(cursor.Offset.Y),
		unsafe.Pointer(&cursor2.Clr[0]), unsafe.Pointer(&cursor2.Set[0]),
		C.int(cursor2.Offset.X), C.int(cursor2.Offset.Y))
}

// RpcSetLabel sets the window title.
func (b *MacBackend) RpcSetLabel(label string) {
	if b.view == nil {
		return
	}
	clabel := C.CString(label)
	defer C.free(unsafe.Pointer(clabel))
	C.cocoa_set_label(b.view, clabel)
}

// RpcSetMouse moves the mouse cursor.
func (b *MacBackend) RpcSetMouse(p draw.Point) {
	if b.view == nil {
		return
	}
	C.cocoa_set_mouse(b.view, C.int(p.X), C.int(p.Y))
}

// RpcTopWin raises the window.
func (b *MacBackend) RpcTopWin() {
	if b.view == nil {
		return
	}
	C.cocoa_top_win(b.view)
}

// RpcBounceMouse is a no-op on macOS (used by rio on X11).
func (b *MacBackend) RpcBounceMouse(m draw.Mouse) {}

// RpcResizeImg recreates the screen image (e.g., after DPI change).
// Returns nil if the dimensions are unchanged (avoids invalidating
// layer images that share the screen's pixel data).
func (b *MacBackend) RpcResizeImg() *memdraw.Memimage {
	if b.view == nil {
		return nil
	}
	var w, h, cdpi C.int
	C.cocoa_resize_img(b.view, &w, &h, &cdpi)
	b.dpi = int(cdpi)

	b.mu.Lock()
	if b.img != nil && b.img.R.Dx() == int(w) && b.img.R.Dy() == int(h) {
		b.mu.Unlock()
		return nil
	}
	b.mu.Unlock()

	img, err := memdraw.AllocMemimage(draw.Rect(0, 0, int(w), int(h)), draw.XRGB32)
	if err != nil {
		return nil
	}

	b.mu.Lock()
	b.img = img
	b.mu.Unlock()
	return img
}

// RpcResizeWindow requests a window resize.
func (b *MacBackend) RpcResizeWindow(r draw.Rectangle) {
	if b.view == nil {
		return
	}
	C.cocoa_resize_window(b.view, C.int(r.Min.X), C.int(r.Min.Y),
		C.int(r.Max.X), C.int(r.Max.Y))
}

// RpcGetSnarf returns the clipboard contents.
func (b *MacBackend) RpcGetSnarf() string {
	cs := C.cocoa_get_snarf()
	if cs == nil {
		return ""
	}
	s := C.GoString(cs)
	C.free(unsafe.Pointer(cs))
	return s
}

// RpcPutSnarf sets the clipboard contents.
func (b *MacBackend) RpcPutSnarf(s string) {
	cs := C.CString(s)
	defer C.free(unsafe.Pointer(cs))
	C.cocoa_put_snarf(cs)
}

// RpcShutdown terminates the application.
func (b *MacBackend) RpcShutdown() {
	C.cocoa_shutdown()
}

// DPI returns the current display DPI.
func (b *MacBackend) DPI() int {
	return b.dpi
}

// CGo callbacks from Objective-C.

//export goKeystroke
func goKeystroke(ch C.int) {
	if globalBackend == nil || globalBackend.sink == nil {
		return
	}
	globalBackend.sink.GfxKeystroke(rune(ch))
}

//export goMouseTrack
func goMouseTrack(x, y, buttons C.int, msec C.uint32_t) {
	if globalBackend == nil || globalBackend.sink == nil {
		return
	}
	globalBackend.sink.GfxMouseTrack(int(x), int(y), int(buttons), uint32(msec))
}

//export goMouseResized
func goMouseResized() {
	if globalBackend == nil || globalBackend.sink == nil {
		return
	}
	b := globalBackend
	// Reallocate the image with the new window dimensions.
	img := b.RpcResizeImg()
	if img != nil {
		b.sink.GfxReplaceScreenImage(img)
	}
}

//export goAbortCompose
func goAbortCompose() {
	if globalBackend == nil || globalBackend.sink == nil {
		return
	}
	globalBackend.sink.GfxAbortCompose()
}

//export goStarted
func goStarted() {
	select {
	case startedCh <- struct{}{}:
	default:
	}
}
