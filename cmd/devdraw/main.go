// Devdraw is the plan9port graphics server.
// It receives draw protocol commands from clients over pipes
// and renders them using platform-native windowing.
package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"runtime"
	"strconv"
	"syscall"

	"github.com/paul-lalonde/devdraw-go/internal/backend/macgfx"
	"github.com/paul-lalonde/devdraw-go/internal/devdraw"
	"github.com/paul-lalonde/devdraw-go/internal/memdraw"
)

func init() {
	// Cocoa requires the main thread.
	runtime.LockOSThread()
}

var (
	flagD   = flag.Bool("D", false, "ignored (for ps listings)")
	flagF   = flag.Bool("f", false, "ignored (backward compat)")
	flagG   = flag.Bool("g", false, "ignored (backward compat)")
	flagB   = flag.Bool("b", false, "ignored (backward compat)")
	srvName = flag.String("s", "", "serve on named unix socket")
)

func main() {
	log.SetFlags(0)
	log.SetPrefix("devdraw: ")
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "usage: devdraw (don't run directly)\n")
		os.Exit(1)
	}
	flag.Parse()
	// Extra positional args are ignored (C clients pass argv0 and "(devdraw)").

	if err := memdraw.Init(); err != nil {
		log.Fatalf("memimageinit: %v", err)
	}

	traceEnv := 0
	if s := os.Getenv("DEVDRAWTRACE"); s != "" {
		if v, err := strconv.Atoi(s); err == nil {
			traceEnv = v
		}
	}

	if *srvName == "" {
		// Legacy single-client mode.
		// The pipe is on fd 0 (read) and fd 1 (write).
		// Move protocol off stdin/stdout so inadvertent prints
		// don't corrupt the stream (matching C behavior exactly).
		syscall.Dup2(0, 3)
		syscall.Dup2(1, 4)
		syscall.Close(0)
		syscall.Close(1)
		syscall.Open(os.DevNull, syscall.O_RDONLY, 0) // reopens as fd 0
		syscall.Open(os.DevNull, syscall.O_WRONLY, 0)  // reopens as fd 1

		rfd := os.NewFile(3, "rfd")
		wfd := os.NewFile(4, "wfd")
		if rfd == nil || wfd == nil {
			log.Fatal("cannot open protocol fds")
		}

		// Create the macOS backend (sink set below).
		be := macgfx.New(nil)

		// Create the client, passing the backend.
		// DPI is set by RpcAttach when the window is created.
		c := devdraw.NewClient(rfd, wfd, 0, traceEnv, be)

		// Wire the client as the event sink (Client implements EventSink).
		be.SetSink(c)

		// Start the RPC goroutine.
		go func() {
			// Wait for NSApp to finish launching before serving.
			be.WaitStarted()
			devdraw.Serve(c)
		}()

		// Run the Cocoa event loop on the main thread. Never returns.
		be.RunEventLoop()
	} else {
		// Server mode: listen on unix socket.
		// TODO: implement multi-client server mode
		log.Fatal("server mode (-s) not yet implemented")
	}
}
