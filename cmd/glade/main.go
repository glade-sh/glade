package main

import (
	"context"
	"os"
	"os/signal"
	"runtime"
	"runtime/debug"
	"slices"
	"strings"
	"syscall"

	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/gladecli"
	"github.com/glade-sh/glade/internal/redact"
	"github.com/glade-sh/glade/internal/storage"
)

func main() {
	os.Exit(redact.RunWithCrashReport(os.Stderr, run))
}

func run() int {
	tuneHeapSampling(os.Args[1:])
	tuneExecGC(os.Args[1:])
	gladecli.EnableTestGCFloor(os.Args[1:])
	// One process builds one org shape. Free the decoded describe catalogs and
	// the unshaped seed org once that shape exists.
	storage.EnableStandardCatalogRelease()
	ctx, stop := rootContext()
	defer stop()
	// A canceled test can return while a shared cache computation still owns
	// a temporary file. Drain those computations before main calls os.Exit.
	defer apextest.WaitForRuntimeCacheWork()
	return gladecli.Run(ctx, os.Args[1:], os.Stdout, os.Stderr)
}

// tuneHeapSampling turns the runtime's heap samples off when this run writes no
// heap profile. The runtime takes one for every 512 KiB allocated, with the
// stack, and Apex runs on deep stacks. That was 3 percent of the CPU time of a
// large test run.
func tuneHeapSampling(args []string) {
	if !slices.ContainsFunc(args, func(arg string) bool {
		return strings.HasPrefix(arg, "-") && strings.HasPrefix(strings.TrimLeft(arg, "-"), "mem-profile")
	}) {
		runtime.MemProfileRate = 0
	}
}

// Tune only the standalone exec process. Library callers and test binaries keep
// their collector target; an explicit GOGC always takes precedence.
func tuneExecGC(args []string) {
	if len(args) > 0 && args[0] == "exec" && os.Getenv("GOGC") == "" {
		// Startup retains about 60 MB of platform tables. A higher target avoids
		// repeatedly marking them while the short-lived process starts up.
		debug.SetGCPercent(400)
	}
}

func rootContext() (context.Context, context.CancelFunc) {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	go func() {
		<-ctx.Done()
		// Restore default handling so a second signal can terminate work
		// that has not yet reached a cooperative cancellation boundary.
		stop()
	}()
	return ctx, stop
}
