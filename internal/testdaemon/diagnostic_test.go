package testdaemon

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/glade-sh/glade/internal/testreport"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/watch"
)

func TestDiscoveryWarningRedactsDirectory(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	secret := "discovery-" + "credential"
	t.Setenv("SF_SESSION_ID", secret)
	var log bytes.Buffer
	old := discoveryWarnWriter
	discoveryWarnWriter = &log
	discoveryWarnOnce = sync.Once{}
	defer func() { discoveryWarnWriter = old; discoveryWarnOnce = sync.Once{} }()
	dir := filepath.Join(home, secret, "refused")
	warnUntrustedDiscovery(dir)
	warnUntrustedDiscovery(dir)
	out := log.String()
	if strings.Contains(out, home) || strings.Contains(out, secret) || !strings.Contains(out, filepath.Join("~", "[REDACTED]", "refused")) || strings.Count(out, "\n") != 1 {
		t.Error("discovery warning exposed private data or lost the rejected location")
	}
}

func TestDaemonWorkerPanicTerminatesProcess(t *testing.T) {
	const secret = "worker-credential"
	if kind := os.Getenv("GLADE_TEST_WORKER_PANIC"); kind != "" {
		root := os.Getenv("HOME")
		writeTestProject(t, root)
		server, err := NewServer(ServerConfig{Root: root, Socket: filepath.Join(root, secret+".sock")})
		if err != nil {
			t.Fatal(err)
		}
		if kind == "connection" {
			server.runRequestV1 = func(context.Context, RunRequestV1) (testreport.Run, watch.TestSelection, *ClassShardPlanV1, error) {
				panic("request sentinel " + secret)
			}
			ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
			defer cancel()
			done := make(chan error, 1)
			go func() { done <- server.ListenAndServe(ctx, os.Stderr) }()
			waitForServerCondition(t, func() bool {
				_, err := PingV1(ctx, server.socket)
				return err == nil
			}, "server unavailable")
			_, _ = RunV1(ctx, server.socket, RunRequestV1{Parallelism: 1})
			<-done
		} else {
			server.warmDone = make(chan struct{})
			server.daemon.warmRuntimeFn = func(context.Context, typesys.Index, *typesys.BuildArtifacts) error {
				if kind == "nil" {
					panic(nil)
				}
				panic("warm sentinel " + secret)
			}
			server.startWarm(os.Stderr)
			_ = server.waitReady(t.Context())
		}
		os.Exit(97)
	}

	t.Setenv("SF_ACCESS_TOKEN", secret)
	t.Setenv("GODEBUG", "panicnil=1")
	for _, tc := range []struct{ kind, mode, want string }{
		{"connection", "single", "request sentinel [REDACTED]"}, {"warm", "single", "warm sentinel [REDACTED]"}, {"nil", "single", "<nil>"},
		{"warm", "none", "warm sentinel [REDACTED]"}, {"warm", "0", "warm sentinel [REDACTED]"}, {"warm", "wer", "warm sentinel [REDACTED]"},
	} {
		t.Run(tc.kind+"/"+tc.mode, func(t *testing.T) {
			t.Setenv("GOTRACEBACK", tc.mode)
			root, err := os.MkdirTemp("", "glade-worker-")
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = os.RemoveAll(root) })
			t.Setenv("HOME", root)
			t.Setenv("USERPROFILE", root)
			t.Setenv("GLADE_TEST_WORKER_PANIC", tc.kind)
			cmd := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^TestDaemonWorkerPanicTerminatesProcess$")
			out, err := cmd.CombinedOutput()
			var exit *exec.ExitError
			wer := tc.mode == "wer" && runtime.GOOS == "windows"
			if !errors.As(err, &exit) || (!wer && exit.ExitCode() != 2) || (wer && (exit.ExitCode() == 2 || exit.ExitCode() == 97)) {
				t.Error("worker failed to terminate with panic status")
			}
			if tc.kind == "connection" && !bytes.Contains(out, []byte(filepath.Join("~", "[REDACTED].sock"))) {
				t.Error("listener did not report a usable redacted socket location")
			}
			if !bytes.Contains(out, []byte(tc.want)) ||
				bytes.Contains(out, []byte(secret)) || bytes.Contains(out, []byte(root)) {
				t.Fatal("worker failed to terminate with a masked panic")
			}
			for line := range strings.SplitSeq(string(out), "\n") {
				if frame, ok := strings.CutPrefix(line, "\t"); ok && filepath.IsAbs(frame) {
					t.Fatal("worker traceback exposed a build path")
				}
			}
			wantTrace := tc.mode == "single" || wer
			if bytes.Contains(out, []byte("diagnostic_test.go:")) != wantTrace || bytes.Contains(out, []byte("goroutine ")) != wantTrace {
				t.Fatal("worker panic ignored the requested traceback mode")
			}
		})
	}
}

func TestProtocolErrorRedactsOnlyDiagnostic(t *testing.T) {
	server := protocolWiringReadyServer(t)
	secret := "request-" + "credential"
	t.Setenv("SF_ACCESS_TOKEN", secret)
	reply := exchangeProtocolWiringV1(t, server, RequestV1{Version: ProtocolVersionV1, ID: secret, Op: secret})
	if reply.ID != secret || reply.Op != OpError || strings.Contains(reply.Error, secret) || !strings.Contains(reply.Error, "unknown op") || !strings.Contains(reply.Error, "[REDACTED]") {
		t.Error("server failed to mask the error or changed the request correlation ID")
	}
}

func TestWireRunPreservesStopAndMasksAssertionKeys(t *testing.T) {
	const key = "fixture-map-member"
	t.Setenv("GH_TOKEN", key)
	for _, cause := range []error{nil, context.Canceled, context.DeadlineExceeded} {
		if cause != nil {
			t.Setenv("SF_SESSION_ID", cause.Error())
		}
		server := protocolWiringReadyServer(t)
		server.runRequestV1 = func(context.Context, RunRequestV1) (testreport.Run, watch.TestSelection, *ClassShardPlanV1, error) {
			c := testreport.Case{Status: testreport.StatusFail, Reason: testreport.ReasonAssertion, Problem: &testreport.Problem{Message: `comparison {"` + key + `":42}`}}
			return testreport.Run{Suites: []testreport.Suite{{Cases: []testreport.Case{c}}}}, watch.TestSelection{}, nil, cause
		}
		reply := exchangeProtocolWiringV1(t, server, RequestV1{Version: ProtocolVersionV1, Op: OpRun, Run: &RunRequestV1{Parallelism: 1}})
		if cause != nil && reply.Error != cause.Error() {
			t.Error("lost canonical stop reason")
		}
		if reply.Run == nil || len(reply.Run.Suites) != 1 || reply.Run.Suites[0].Cases[0].Problem.Message != `comparison {"[REDACTED]":42}` {
			t.Error("wire run did not protect assertion key")
		}
	}
}
