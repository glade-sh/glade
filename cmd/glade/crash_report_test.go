package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"testing"

	"github.com/glade-sh/glade/internal/redact"
)

type crashTestValue struct{ message string }

func (v crashTestValue) Format(s fmt.State, verb rune) {
	fmt.Fprint(s, v.message)
	if s.Flag('+') {
		fmt.Fprintf(s, "\n\t%s:12", filepath.Join(os.Getenv("HOME"), "stack-bearing-error.go"))
	}
}

func TestCrashReportHonorsTraceback(t *testing.T) {
	const private = "traceback-private-fixture"
	if kind := os.Getenv("GLADE_CRASH_TEST_MODE"); kind != "" {
		if kind == "main" {
			os.Args = nil // run slices the argument vector before dispatch.
			main()
		}
		go func() {
			code := redact.RunWithCrashReport(os.Stderr, func() int {
				if kind == "panicnil" {
					panic(nil)
				}
				panic(crashTestValue{fmt.Sprintf("fixture: access_token=%s at %s", private, filepath.Join(os.Getenv("HOME"), "trace"))})
			})
			if kind == "crash" || kind == "wer" && runtime.GOOS == "windows" {
				os.Exit(97) // Returning bypassed the runtime's crash handler.
			}
			os.Exit(code)
		}()
		select {}
	}

	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("missing test source location")
	}
	home := t.TempDir()
	if filepath.IsAbs(file) {
		home = filepath.Dir(file)
	}
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("SF_ACCESS_TOKEN", private)
	t.Setenv("GODEBUG", "panicnil=1")
	for _, name := range []string{"main", "default", "none", "0", "single", "panicnil", "all", "1", "system", "2", "02", "3", "crash", "wer"} {
		t.Run(name, func(t *testing.T) {
			mode := name
			message := "glade: panic: fixture: access_token=[REDACTED] at " + filepath.Join("~", "trace") + "\n"
			switch name {
			case "main":
				mode = "single"
				t.Setenv("SF_ACCESS_TOKEN", "slice bounds out of range")
				message = "glade: panic: runtime error: [REDACTED]"
			case "default":
				mode = ""
			case "panicnil":
				mode = "single"
				message = "glade: panic: <nil>\n"
			}
			t.Setenv("GOTRACEBACK", mode)
			t.Setenv("GLADE_CRASH_TEST_MODE", name)
			cmd := exec.Command(os.Args[0], "-test.run=^TestCrashReportHonorsTraceback$")
			cmd.Dir = t.TempDir()
			out, _ := cmd.CombinedOutput()
			report := string(out)
			native := mode == "system" || mode == "2" || mode == "02" || mode == "3" || mode == "crash" || mode == "wer" && runtime.GOOS == "windows"
			// Check both the original site and every line of the runtime traceback.
			if native && !strings.Contains(report, "runtime.forcegchelper") {
				t.Fatal("runtime system frame missing")
			}
			if cmd.ProcessState == nil || !strings.HasPrefix(report, message) ||
				strings.Contains(report, private) || strings.Contains(report, home) {
				t.Fatal("lost the panic status or emitted private details")
			}
			if mode == "crash" && runtime.GOOS != "windows" {
				if status := cmd.ProcessState.Sys().(syscall.WaitStatus); status.Signal() != syscall.SIGABRT {
					t.Fatal("expected the runtime abort signal")
				}
			} else if runtime.GOOS == "windows" && (mode == "crash" || mode == "wer") {
				if cmd.ProcessState.Success() || cmd.ProcessState.ExitCode() == 97 || cmd.ProcessState.ExitCode() == 2 {
					t.Fatal("expected a native crash")
				}
			} else if cmd.ProcessState.ExitCode() != 2 {
				t.Fatal("lost the panic exit status")
			}
			switch {
			case mode == "none" || mode == "0" || mode == "wer" && runtime.GOOS != "windows":
				if report != message {
					t.Fatal("expected only the masked panic message")
				}
				return
			case mode == "" || mode == "single":
			default:
				if !strings.Contains(report, "testing.(*T).Run") || !strings.Contains(report, "testing.go:") {
					t.Fatal("extended traceback lost another goroutine's function or source location")
				}
				for line := range strings.SplitSeq(report, "\n") {
					if frame, ok := strings.CutPrefix(line, "\t"); ok && filepath.IsAbs(frame) {
						t.Fatal("extended traceback exposed an absolute source path")
					}
				}
			}
			if !strings.Contains(report, "goroutine ") || !strings.Contains(report, "TestCrashReportHonorsTraceback") ||
				!strings.Contains(report, "crash_report_test.go:") || (filepath.IsAbs(file) && !strings.Contains(filepath.ToSlash(report), "~/crash_report_test.go:")) {
				t.Fatal("traceback lost the original function or source location")
			}
		})
	}
}
