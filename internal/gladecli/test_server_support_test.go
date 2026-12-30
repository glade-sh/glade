package gladecli

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/testdaemon"
)

// Windows has no persistent test server. The commands that need one say so, and
// a plain run does the work in its own process.
func TestCommandsWithoutPersistentTestServer(t *testing.T) {
	previous := testServerSupport
	testServerSupport = func() error { return testdaemon.UnsupportedServerError("windows") }
	t.Cleanup(func() { testServerSupport = previous })

	const reason = "is not available on Windows; glade test runs the tests in its own process"
	root := t.TempDir()
	for _, tc := range []struct {
		name string
		args []string
		code int
	}{
		{"serve", []string{"test", "serve", "--project", root}, 1},
		{"stop", []string{"test", "daemon", "stop", "--project", root}, 1},
		{"status", []string{"test", "daemon", "status", "--project", root}, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			code := Run(context.Background(), tc.args, &stdout, &stderr)
			if code != tc.code || !strings.Contains(stdout.String()+stderr.String(), reason) {
				t.Fatalf("exit code = %d, want %d; stdout=%q stderr=%q", code, tc.code, stdout.String(), stderr.String())
			}
		})
	}

	request := testdaemon.RunRequestV1{Parallelism: 1}
	if _, used, err := tryTestServerRequest(context.Background(), root, false, request); used || err != nil {
		t.Fatalf("plain run: used = %t, error = %v; want the run in this process", used, err)
	}
	if _, _, err := tryTestServerRequest(context.Background(), root, true, request); err == nil || !strings.Contains(err.Error(), reason) {
		t.Fatalf("--connect error = %v", err)
	}
	var wizard bytes.Buffer
	if err := writeTestWizard(context.Background(), root, &wizard); err != nil {
		t.Fatal(err)
	}
	if got := wizard.String(); !strings.Contains(got, "daemon: not available on this system") || strings.Contains(got, "glade test serve") {
		t.Fatalf("wizard = %q", got)
	}
}
