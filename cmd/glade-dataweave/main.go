package main

import (
	"context"
	"fmt"
	"os"
	"runtime/debug"

	"github.com/glade-sh/glade/internal/dataweave"
	"github.com/glade-sh/glade/internal/dataweave/dwgo"
)

const workerHeapBytes = 256 << 20

func main() {
	if len(os.Args) == 2 && os.Args[1] == "--version" {
		fmt.Println("glade-dataweave " + dataweave.EngineVersion)
		return
	}
	if len(os.Args) != 1 {
		fmt.Fprintln(os.Stderr, "this DataWeave executable is managed by Glade")
		os.Exit(2)
	}
	if err := limitWorkerMemory(); err != nil {
		fmt.Fprintln(os.Stderr, "could not set DataWeave worker memory limit")
		os.Exit(1)
	}
	// Give the collector room to recycle temporary buffers before the kernel limit.
	debug.SetMemoryLimit(workerHeapBytes * 3 / 4)
	if err := dataweave.Serve(context.Background(), os.Stdin, os.Stdout, dwgo.Execute); err != nil {
		// Request bytes and process paths stay out of diagnostics.
		fmt.Fprintln(os.Stderr, "DataWeave worker protocol failed")
		os.Exit(1)
	}
}
