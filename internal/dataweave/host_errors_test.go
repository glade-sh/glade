package dataweave

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestEngineAndHostErrorMessages(t *testing.T) {
	if got := (&EngineError{Type: "Parse", Message: "bad"}).Error(); got != "Parse: bad" {
		t.Fatalf("engine error = %q", got)
	}
	cause := errors.New("boom")
	host := &HostError{Kind: "process", Detail: "failed", Cause: cause}
	if host.Error() != "failed: boom" || !errors.Is(host, cause) || host.Unwrap() != cause {
		t.Fatalf("host error = %q", host.Error())
	}
	if got := (&HostError{Detail: "plain"}).Error(); got != "plain" {
		t.Fatalf("host error without cause = %q", got)
	}
}

func requireHostError(t *testing.T, err error, kind string) *HostError {
	t.Helper()
	var host *HostError
	if !errors.As(err, &host) || host.Kind != kind {
		t.Fatalf("error = %T %v, want HostError of kind %q", err, err, kind)
	}
	return host
}

func TestRuntimeExecuteRejectsUnconfiguredAndUnverifiedToolchains(t *testing.T) {
	executable := filepath.Join(t.TempDir(), "missing-helper")
	digest := digestBytes([]byte("owned fixture"))
	for name, rt := range map[string]Runtime{
		"zero value":        {},
		"no executable":     {SHA256: digest},
		"no digest":         {Executable: executable},
		"missing file":      {Executable: executable, SHA256: digest},
		"invalid digest":    {Executable: executable, SHA256: "invalid"},
		"directory as file": {Executable: filepath.Dir(executable), SHA256: digest},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := rt.Execute(t.Context(), Request{})
			requireHostError(t, err, "toolchain")
		})
	}
}

func writeEngineFixture(t *testing.T, body string) Runtime {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("owned subprocess fixture requires a POSIX shell")
	}
	executable := filepath.Join(t.TempDir(), "owned-helper")
	data := []byte("#!/bin/sh\n" + body + "\n")
	if err := os.WriteFile(executable, data, 0o700); err != nil {
		t.Fatal(err)
	}
	return Runtime{Executable: executable, SHA256: digestBytes(data)}
}

func engineFixtureResponse(t *testing.T, status byte, fields ...string) []byte {
	t.Helper()
	var response bytes.Buffer
	response.WriteByte(status)
	for _, field := range fields {
		if err := writeField(&response, []byte(field)); err != nil {
			t.Fatal(err)
		}
	}
	return response.Bytes()
}

func TestRuntimeSubprocessProtocol(t *testing.T) {
	rt := writeEngineFixture(t, `
/bin/cat > "$0.request"
printf '%s' "${GLADE_OWNED_TEST_SECRET-unset}" > "$0.environment"
exec /bin/cat "$0.response"`)
	t.Setenv("GLADE_OWNED_TEST_SECRET", "private-fixture")
	req := Request{Name: "owned", APIVersion: "67.0", Source: "%dw 2.0\noutput application/json\n---\n7"}
	payload, err := encodeRequest(req)
	if err != nil {
		t.Fatal(err)
	}
	reply := func(data []byte) (Result, error) {
		t.Helper()
		if err := os.WriteFile(rt.Executable+".response", data, 0o600); err != nil {
			t.Fatal(err)
		}
		return rt.Execute(t.Context(), req)
	}
	result, err := reply(engineFixtureResponse(t, 0, "application/json", "UTF-8", "7"))
	if err != nil || result.MIMEType != "application/json" || result.Charset != "UTF-8" ||
		string(result.Data) != "7" || result.Typed != nil || result.RequestSHA256 != digestBytes(payload) {
		t.Fatalf("response = %+v, %v", result, err)
	}
	actual, err := os.ReadFile(rt.Executable + ".request")
	if err != nil || !bytes.Equal(actual, payload) {
		t.Fatalf("request changed in transit: %x, %v", actual, err)
	}
	environment, err := os.ReadFile(rt.Executable + ".environment")
	if err != nil || string(environment) != "unset" {
		t.Fatalf("engine inherited the caller's environment: %q, %v", environment, err)
	}

	_, err = reply(engineFixtureResponse(t, 1, "compile", "Parse", "owned diagnostic"))
	var engine *EngineError
	if !errors.As(err, &engine) || engine.Phase != "compile" || engine.Type != "Parse" || engine.Message != "owned diagnostic" {
		t.Fatalf("engine diagnostic = %v", err)
	}
	_, err = reply(engineFixtureResponse(t, 2, "unsupported-output-format", "owned diagnostic"))
	if host := requireHostError(t, err, "unsupported-output-format"); host.Detail != "owned diagnostic" {
		t.Fatalf("host diagnostic = %v", host)
	}
	_, err = reply(append(engineFixtureResponse(t, 0, "application/json", "UTF-8", "7"), 'x'))
	requireHostError(t, err, "protocol")
}

func TestRuntimeSubprocessFailures(t *testing.T) {
	req := Request{Name: "owned", APIVersion: "67.0", Source: "%dw 2.0\n---\n7"}
	t.Run("exit", func(t *testing.T) {
		rt := writeEngineFixture(t, "printf 'owned diagnostic' >&2\nexit 1")
		_, err := rt.Execute(t.Context(), req)
		if host := requireHostError(t, err, "process"); !strings.Contains(host.Error(), "owned diagnostic") {
			t.Fatalf("process diagnostic = %v", host)
		}
	})
	for _, stream := range []struct {
		name, command string
		excess        int64
	}{
		{"stdout", "exec /bin/cat \"$0.excess\"", 18 << 20},
		{"stderr", "exec /bin/cat \"$0.excess\" >&2", (64 << 10) + 1},
	} {
		t.Run(stream.name, func(t *testing.T) {
			rt := writeEngineFixture(t, stream.command)
			f, err := os.Create(rt.Executable + ".excess")
			if err != nil {
				t.Fatal(err)
			}
			truncateErr := f.Truncate(stream.excess)
			if err := errors.Join(truncateErr, f.Close()); err != nil {
				t.Fatal(err)
			}
			_, err = rt.Execute(t.Context(), req)
			requireHostError(t, err, "output-limit")
		})
	}
	t.Run("timeout", func(t *testing.T) {
		rt := writeEngineFixture(t, "exec /bin/sleep 10")
		rt.Timeout = 25 * time.Millisecond
		_, err := rt.Execute(t.Context(), req)
		requireHostError(t, err, "timeout")
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("deadline cause = %v", err)
		}
	})
	t.Run("cancelled", func(t *testing.T) {
		rt := writeEngineFixture(t, "exec /bin/sleep 10")
		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		_, err := rt.Execute(ctx, req)
		requireHostError(t, err, "cancelled")
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("cancellation cause = %v", err)
		}
	})
}

func TestIsolatedEnvironment(t *testing.T) {
	t.Setenv("SystemRoot", "")
	if env := isolatedEnvironment(); len(env) != 1 || env[0] != "LANG=C.UTF-8" {
		t.Fatalf("env = %v", env)
	}
	t.Setenv("SystemRoot", `C:\Windows`)
	if env := isolatedEnvironment(); len(env) != 2 || env[1] != `SystemRoot=C:\Windows` {
		t.Fatalf("env = %v", env)
	}
}
