#ifndef COCOA_H
#define COCOA_H

#include <stdint.h>

// cocoa_run_app runs [NSApp run]. Never returns.
void cocoa_run_app(void);

// cocoa_attach creates a window. Returns an opaque view handle.
// Writes the pixel dimensions and DPI into *w, *h, *dpi.
void* cocoa_attach(const char *label, const char *winsize,
    int *w, int *h, int *dpi);

// cocoa_flush uploads pixels to the Metal texture and marks the
// dirty rectangle for display.
void cocoa_flush(void *view, int x0, int y0, int x1, int y1,
    void *pixels, int stride, int imgw, int imgh);

// cocoa_set_cursor sets the mouse cursor.
// If clr==NULL, sets default arrow cursor.
void cocoa_set_cursor(void *view, void *clr16, void *set16,
    int ox16, int oy16, void *clr32, void *set32, int ox32, int oy32);

// cocoa_set_label sets the window title.
void cocoa_set_label(void *view, const char *label);

// cocoa_set_mouse warps the mouse cursor.
void cocoa_set_mouse(void *view, int x, int y);

// cocoa_top_win raises the window to front.
void cocoa_top_win(void *view);

// cocoa_resize_window asks to resize the window.
void cocoa_resize_window(void *view, int x0, int y0, int x1, int y1);

// cocoa_resize_img is called when DPI changes (Cmd-R toggle).
// Returns new pixel dimensions in *w, *h, *dpi.
void cocoa_resize_img(void *view, int *w, int *h, int *dpi);

// cocoa_get_snarf returns the clipboard contents (caller frees).
char* cocoa_get_snarf(void);

// cocoa_put_snarf sets the clipboard contents.
void cocoa_put_snarf(const char *s);

// cocoa_shutdown terminates the application.
void cocoa_shutdown(void);

// Callbacks from Objective-C back to Go.
// These are implemented as //export functions in macgfx.go.
extern void goKeystroke(int ch);
extern void goMouseTrack(int x, int y, int buttons, uint32_t msec);
extern void goMouseResized(void);
extern void goAbortCompose(void);
extern void goStarted(void);

#endif
