package gladecli

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/glade-sh/glade/internal/server"
)

func TestPublicDemoRequestUsesReachableAuthority(t *testing.T) {
	t.Setenv("GLADE_SERVER_ALLOWED_HOSTS", "")
	for _, fixture := range []struct{ bound, expected string }{
		{"0.0.0.0:1789", "127.0.0.1:1789"},
		{"[::]:1789", "[::1]:1789"},
		{"127.0.0.2:1789", "127.0.0.2:1789"},
	} {
		t.Run(fixture.bound, func(t *testing.T) {
			addr := publicDemoRequestAddr(fixture.bound)
			if addr != fixture.expected {
				t.Fatalf("public demo request address = %q, want %q", addr, fixture.expected)
			}
			handler := server.GuardHTTPAuthorityWithOptions(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusNoContent)
			}), fixture.bound, server.AuthorityOptions{AllowPublicDemo: true}, addr)
			request := httptest.NewRequest(http.MethodGet, server.URL(addr)+"/services/data", nil)
			request.Header.Set("X-Glade-Client", "1")
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, request)
			if response.Code != http.StatusNoContent {
				t.Fatalf("public demo request status = %d", response.Code)
			}
		})
	}
}

func TestDevServersGuardPublicBindsBeforeProjectLoading(t *testing.T) {
	t.Setenv("GLADE_SERVER_PUBLIC", "")
	missingProject := filepath.Join(t.TempDir(), "missing")
	writeTestFile(t, filepath.Join(missingProject, "sfdx-project.json"), "{")
	for name, run := range map[string]func(context.Context, []string, io.Writer, io.Writer) error{
		"vf":  runDevVF,
		"lwc": runDevLWC,
	} {
		t.Run(name, func(t *testing.T) {
			err := run(t.Context(), []string{"--project", missingProject, "--addr", "0.0.0.0:0"}, io.Discard, io.Discard)
			if err == nil || !strings.Contains(err.Error(), "GLADE_SERVER_PUBLIC=1") {
				t.Fatalf("public bind error = %v, want opt-in guidance before project loading", err)
			}
		})
	}
}

func TestDevServersAllowPublicBindOptInBeforeProjectLoading(t *testing.T) {
	t.Setenv("GLADE_SERVER_PUBLIC", "1")
	missingProject := filepath.Join(t.TempDir(), "missing")
	writeTestFile(t, filepath.Join(missingProject, "sfdx-project.json"), "{")
	for name, run := range map[string]func(context.Context, []string, io.Writer, io.Writer) error{
		"vf":  runDevVF,
		"lwc": runDevLWC,
	} {
		t.Run(name, func(t *testing.T) {
			err := run(t.Context(), []string{"--project", missingProject, "--addr", "0.0.0.0:0"}, io.Discard, io.Discard)
			if err == nil || strings.Contains(err.Error(), "GLADE_SERVER_PUBLIC=1") {
				t.Fatalf("opt-in error = %v, want later project loading error", err)
			}
		})
	}
}

func TestLocalHTTPListenerDrainsAdmittedWrite(t *testing.T) {
	for _, long := range []bool{false, true} {
		t.Run(fmt.Sprintf("long=%t", long), func(t *testing.T) {
			listener, err := net.Listen("tcp", "127.0.0.1:0")
			if err != nil {
				t.Fatal(err)
			}
			defer listener.Close()
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			entered, stopping, release := make(chan struct{}), make(chan struct{}), make(chan struct{})
			handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				close(entered)
				<-r.Context().Done()
				close(stopping)
				<-release
				w.WriteHeader(http.StatusCreated)
			})
			done := make(chan error, 1)
			go func() { done <- serveHTTPWithListener(ctx, listener, handler) }()
			client := make(chan error, 1)
			go func() {
				response, err := http.Post("http://"+listener.Addr().String(), "application/json", nil)
				if err == nil {
					response.Body.Close()
					if response.StatusCode != http.StatusCreated {
						err = fmt.Errorf("write returned HTTP %d", response.StatusCode)
					}
				}
				client <- err
			}()
			select {
			case <-entered:
			case err := <-client:
				close(release)
				t.Fatalf("client returned before admission: %v", err)
			}
			cancel()
			wait := 50 * time.Millisecond
			if long {
				wait = 4500 * time.Millisecond
			}
			<-stopping
			select {
			case err := <-done:
				close(release)
				t.Fatalf("listener returned before write: %v", err)
			case <-time.After(wait):
			}
			close(release)
			// A long write outlives the connection closed by HTTP shutdown.
			if err := <-client; !long && err != nil {
				t.Fatal(err)
			}
			if err := <-done; err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestLocalHTTPServersSetReadHeaderTimeout(t *testing.T) {
	if localHTTPReadHeaderTimeout != 10*time.Second {
		t.Fatalf("read header timeout = %s, want 10s", localHTTPReadHeaderTimeout)
	}
}

func TestRunServerRejectsPublicBindWithoutOptIn(t *testing.T) {
	t.Setenv("GLADE_SERVER_PUBLIC", "")
	err := validateServerBindAllowed("0.0.0.0:0")
	if err == nil {
		t.Fatal("expected public bind to be rejected")
	}
	if !strings.Contains(err.Error(), "GLADE_SERVER_PUBLIC=1") {
		t.Fatalf("error missing public bind guidance: %v", err)
	}
}

func TestRunPlaygroundPublicRequiresOptIn(t *testing.T) {
	t.Setenv("GLADE_SERVER_PUBLIC", "")
	var stdout, stderr bytes.Buffer
	code := Run(context.Background(), []string{"playground", "--public", "--once", "--no-open", "--data-root", t.TempDir()}, &stdout, &stderr)
	if code != 1 {
		t.Fatalf("exit code = %d, want 1; stdout=%q stderr=%q", code, stdout.String(), stderr.String())
	}
	if !strings.Contains(stderr.String(), "GLADE_SERVER_PUBLIC=1") {
		t.Fatalf("stderr missing public bind guidance: %q", stderr.String())
	}
}

func TestRunPlaygroundPublicOptInWarns(t *testing.T) {
	t.Setenv("GLADE_SERVER_PUBLIC", "1")
	var stdout, stderr bytes.Buffer
	code := Run(context.Background(), []string{"playground", "--public", "--once", "--no-open", "--data-root", t.TempDir()}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit code = %d, want 0; stdout=%q stderr=%q", code, stdout.String(), stderr.String())
	}
	// Warnings are human diagnostics and go to stderr (cli-output contract).
	if !strings.Contains(stderr.String(), "WARNING") || !strings.Contains(stderr.String(), "network-reachable") {
		t.Fatalf("stderr missing public warning: %q", stderr.String())
	}
}

func TestRunPlaygroundRejectsDisabledPublicSafeguards(t *testing.T) {
	t.Setenv("GLADE_SERVER_PUBLIC", "1")
	for _, test := range []struct {
		name  string
		flag  string
		value string
		want  string
	}{
		{name: "zero timeout", flag: "--run-timeout", value: "0s", want: "--run-timeout must be greater than zero"},
		{name: "negative timeout", flag: "--run-timeout", value: "-1s", want: "--run-timeout requires a value"},
		{name: "zero rate", flag: "--rate-per-minute", value: "0", want: "--rate-per-minute must be greater than zero"},
		{name: "negative rate", flag: "--rate-per-minute", value: "-1", want: "--rate-per-minute requires a value"},
	} {
		t.Run(test.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			code := Run(context.Background(), []string{
				"playground", "--public", "--once", "--no-open", "--data-root", t.TempDir(), test.flag, test.value,
			}, &stdout, &stderr)
			if code != 2 || !strings.Contains(stderr.String(), test.want) {
				t.Fatalf("code=%d stdout=%q stderr=%q, want %q", code, stdout.String(), stderr.String(), test.want)
			}
		})
	}
}

func TestRunPlaygroundWizardTrustedProxy(t *testing.T) {
	var output bytes.Buffer
	err := runPlayground(t.Context(), []string{"--wizard", "--public", "--trusted-proxy", "192.0.2.12", "--data-root", t.TempDir()}, &output, io.Discard)
	if err != nil || !strings.Contains(output.String(), "--trusted-proxy 192.0.2.12") {
		t.Fatalf("wizard: %v %s", err, output.String())
	}
	for _, invalid := range []string{"not-an-ip", "192.0.2.1,192.0.2.2", "192.0.2.0/24"} {
		if err := runPlayground(t.Context(), []string{"--wizard", "--trusted-proxy", invalid}, io.Discard, io.Discard); err == nil {
			t.Errorf("accepted invalid proxy %q", invalid)
		}
	}
}
