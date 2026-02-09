# Go Reimplementation of devdraw

## Context

devdraw is plan9port's graphics server — it receives binary draw commands from clients
(acme, sam, rio, etc.) over pipes/sockets, renders them via a software rasterizer
(memdraw/memlayer), and displays the result using platform-native windowing (X11 on Linux,
Cocoa/Metal on macOS). This is a wire-compatible Go reimplementation that serves as a
drop-in replacement: existing C clients work unmodified.

## Package Structure

```
cmd/devdraw/main.go              — entry point, fd setup, flag parsing

internal/
  draw/                          — core types (Point, Rectangle, Channel, etc.)
  proto/                         — wire protocol (Wsysmsg marshal/unmarshal)
  memdraw/                       — software rasterizer (Memimage, compositor, line, ellipse)
  memlayer/                      — layered window management
  devdraw/                       — draw command processor and client state
  backend/                       — Backend interface
  backend/x11gfx/                — X11 backend (jezek/xgb)
  backend/macgfx/                — macOS backend (CGo + Cocoa/Metal)
```

## Concurrency Model

1. **Main goroutine** — runs backend event loop. On macOS, calls runtime.LockOSThread().
2. **RPC goroutine** (per client) — reads Wsysmsg from pipe, dispatches commands, sends replies.
3. **Lock hierarchy**: drawMu > eventMu > writeMu. Never hold drawMu while calling backend.
4. **Backend dispatch** — closure-channel pattern for cross-goroutine calls.

## Wire Protocol

Big-endian framed messages: `size[4] tag[1] type[1] payload...`

See `internal/proto/` for exact encoding matching C `convW2M`/`convM2W`.

## Memory Layout

Memimage pixel data uses `[]byte` with word-aligned addressing. `Zero`, `Width`, `ByteAddr`
produce identical offsets to the C implementation for wire-compatible pixel data round-trips.
