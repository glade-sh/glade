package redact

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"regexp"
	"runtime"
	"runtime/debug"
	"runtime/pprof"
	"strconv"
	"strings"
)

// An extended fatal traceback is produced by the Go runtime after deferred
// functions have finished. A reader in the crashing process cannot finish
// filtering that output. Only on such a crash, start the same image with a
// private argv[0] and send the runtime's stderr to its input.
const tracebackReaderName = "glade: native traceback reader"

var absoluteStackDirectory = regexp.MustCompile(`(?m)^\t(?:/|[A-Za-z]:[/\\]|\\\\)(?:[^\r\n]*[/\\])?`)

func init() {
	if len(os.Args) != 1 || os.Args[0] != tracebackReaderName {
		return
	}
	r := New()
	reader := bufio.NewReader(os.Stdin)
	for {
		line, err := reader.ReadString('\n')
		io.WriteString(os.Stdout, r.crashStack(line))
		if err != nil {
			os.Exit(0)
		}
	}
}

func (r Redactor) crashStack(text string) string {
	return absoluteStackDirectory.ReplaceAllString(r.Stack(text), "\t")
}

func filterNativeTraceback(output *os.File) bool {
	exe, err := os.Executable()
	if err != nil {
		return false
	}
	reader, writer, err := os.Pipe()
	if err != nil {
		return false
	}
	defer reader.Close()
	defer writer.Close()
	p, err := os.StartProcess(exe, []string{tracebackReaderName}, &os.ProcAttr{
		Files: []*os.File{reader, output, output},
	})
	if err != nil {
		return false
	}
	_ = p.Release()
	return redirectNativeStderr(writer) == nil
}

// RunWithCrashReport preserves the requested traceback and fatal status while
// removing credentials and private build paths from the complete report.
func RunWithCrashReport(stderr *os.File, command func() int) (code int) {
	native := false
	defer func() {
		if native {
			// Start the runtime traceback after recovering the private value.
			panic("glade: fatal error")
		}
	}()
	returned := false
	defer func() {
		if returned {
			return
		}
		value := recover() // nil is possible with GODEBUG=panicnil=1.
		r := New()
		fmt.Fprintln(stderr, "glade: panic:", r.DiagnosticText(fmt.Sprint(value)))
		mode := os.Getenv("GOTRACEBACK")
		level, _ := strconv.ParseUint(mode, 10, 32)
		switch {
		case mode == "" || mode == "single":
			io.WriteString(stderr, r.crashStack(string(debug.Stack())))
		case mode == "all" || level == 1:
			var stack strings.Builder
			_ = pprof.Lookup("goroutine").WriteTo(&stack, 2)
			io.WriteString(stderr, r.crashStack(stack.String()))
		case mode == "system" || mode == "crash" || mode == "wer" && runtime.GOOS == "windows" || level >= 2:
			io.WriteString(stderr, r.crashStack(string(debug.Stack())))
			native = filterNativeTraceback(stderr)
		}
		code = 2
	}()
	code = command()
	returned = true
	return code
}
