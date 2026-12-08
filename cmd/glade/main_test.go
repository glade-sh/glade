package main

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"runtime/debug"
	"strings"
	"testing"
	"time"
)

func TestTuneExecGC(t *testing.T) {
	for _, test := range []struct {
		name string
		args []string
		gogc string
		want int
	}{
		{name: "exec", args: []string{"exec"}, want: 400},
		{name: "explicit", args: []string{"exec"}, gogc: "73", want: 73},
		{name: "disabled", args: []string{"exec"}, gogc: "off", want: 73},
		{name: "other command", args: []string{"test"}, want: 73},
		{name: "no command", want: 73},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Setenv("GOGC", test.gogc)
			old := debug.SetGCPercent(73)
			defer debug.SetGCPercent(old)
			tuneExecGC(test.args)
			if got := debug.SetGCPercent(73); got != test.want {
				t.Fatalf("GC percent = %d, want %d", got, test.want)
			}
		})
	}
}

func TestRootContextStopCancelsContext(t *testing.T) {
	ctx, stop := rootContext()
	stop()
	select {
	case <-ctx.Done():
	default:
		t.Fatal("root context was not canceled by stop")
	}
}

func TestDoctorOutsideProject(t *testing.T) {
	checkDoctorOutsideProject(t, t.TempDir())
}

func checkDoctorOutsideProject(t *testing.T, dir string) {
	t.Helper()
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, executable, coldStartChildArg, "doctor")
	cmd.Dir = dir
	cmd.Env = append(cmd.Environ(), "GLADE_HOME=", "GLADE_ROOT=", "GLADE_ALLOW_PROJECT_TOOLCHAIN=", "XDG_DATA_HOME="+t.TempDir())
	// Keep stdin open and silent, as it would be in an unattended shell.
	if _, err := cmd.StdinPipe(); err != nil {
		t.Fatal(err)
	}
	out, err := cmd.CombinedOutput()
	if ctx.Err() != nil {
		t.Fatalf("doctor did not finish before the deadline: %v", ctx.Err())
	}
	var exit *exec.ExitError
	if !errors.As(err, &exit) || exit.ExitCode() != 1 {
		t.Fatalf("doctor returned %v, want exit code 1; output:\n%s", err, out)
	}
	for _, want := range []string{"no Salesforce DX project found", "no glade.yml found", "Parser", "LWC tools", "Runtime", "not contacted"} {
		if !strings.Contains(string(out), want) {
			t.Errorf("doctor output missing %q:\n%s", want, out)
		}
	}
}
