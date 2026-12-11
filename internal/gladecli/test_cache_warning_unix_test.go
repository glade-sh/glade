//go:build unix

package gladecli

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"golang.org/x/sys/unix"
)

// A FIFO makes an otherwise invisible status read observable without relying
// on timing or allocation budgets. --no-cache disables execution cache reads.
func TestRedirectedTestSkipsStartupCacheStatus(t *testing.T) {
	if root := os.Getenv("GLADE_TEST_CACHE_FIFO_ROOT"); root != "" {
		var stdout, stderr bytes.Buffer
		code := Run(context.Background(), []string{"test", "--project", root, "--filter", "ExampleTest", "--no-serve", "--no-cache"}, &stdout, &stderr)
		if code != 0 || stderr.Len() != 0 {
			t.Fatalf("exit=%d stderr=%q stdout=%q", code, stderr.String(), stdout.String())
		}
		return
	}
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}]}`)
	writeTestFile(t, filepath.Join(root, "force-app/main/default/classes/ExampleTest.cls"), `@IsTest private class ExampleTest { @IsTest static void passes() { System.assert(true); } }`)
	cacheDir := filepath.Join(root, ".glade", "test")
	if err := os.MkdirAll(cacheDir, 0700); err != nil {
		t.Fatal(err)
	}
	if err := unix.Mkfifo(filepath.Join(cacheDir, "startup.meta.json"), 0600); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestRedirectedTestSkipsStartupCacheStatus$")
	cmd.Env = append(os.Environ(), "GLADE_TEST_CACHE_FIFO_ROOT="+root)
	output, err := cmd.CombinedOutput()
	if ctx.Err() != nil {
		t.Fatal("redirected progress blocked reading the startup cache for a discarded warning")
	}
	if err != nil {
		t.Fatalf("child: %v: %s", err, output)
	}
}
