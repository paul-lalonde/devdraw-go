// Devdraw is the plan9port graphics server.
// It receives draw protocol commands from clients over pipes
// and renders them using platform-native windowing.
package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"strconv"

	"github.com/paul-lalonde/devdraw-go/internal/devdraw"
	"github.com/paul-lalonde/devdraw-go/internal/memdraw"
)

var (
	flagD    = flag.Bool("D", false, "ignored (for ps listings)")
	flagF    = flag.Bool("f", false, "ignored (backward compat)")
	flagG    = flag.Bool("g", false, "ignored (backward compat)")
	flagB    = flag.Bool("b", false, "ignored (backward compat)")
	srvName  = flag.String("s", "", "serve on named unix socket")
	traceEnv int
)

func main() {
	log.SetFlags(0)
	log.SetPrefix("devdraw: ")
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "usage: devdraw (don't run directly)\n")
		os.Exit(1)
	}
	flag.Parse()
	if flag.NArg() != 0 {
		flag.Usage()
	}

	if err := memdraw.Init(); err != nil {
		log.Fatalf("memimageinit: %v", err)
	}

	if s := os.Getenv("DEVDRAWTRACE"); s != "" {
		if v, err := strconv.Atoi(s); err == nil {
			traceEnv = v
		}
	}

	if *srvName == "" {
		// Legacy single-client mode: protocol on fd 3 (read) and fd 4 (write).
		// The C devdraw dup's stdin/stdout to 3/4, then reopens 0/1 as /dev/null.
		// Go's runtime has already set up stdin/stdout, so we work with fd 3/4 directly.
		rfd := os.NewFile(uintptr(0), "rfd")
		wfd := os.NewFile(uintptr(1), "wfd")
		if rfd == nil || wfd == nil {
			log.Fatal("cannot open protocol fds")
		}
		// Reopen stdin/stdout as /dev/null
		devNull, err := os.Open(os.DevNull)
		if err == nil {
			devNull.Close()
		}

		c := devdraw.NewClient(rfd, wfd, 100, traceEnv)
		go devdraw.Serve(c)
		// Main goroutine will run the backend event loop.
		// For now, just block until the RPC goroutine exits.
		select {}
	} else {
		// Server mode: listen on unix socket.
		// TODO: implement multi-client server mode
		log.Fatal("server mode (-s) not yet implemented")
	}
}
