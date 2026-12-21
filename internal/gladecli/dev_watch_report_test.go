package gladecli

import (
	"bufio"
	"context"
	"io"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/glade-sh/glade/internal/testutil"
)

// A person watching tests must see each result when the run ends, not only
// after stopping the command.
func TestDevWatchReportsEachRunWhileWatching(t *testing.T) {
	root := t.TempDir()
	writeTestProject(t, root)
	ctx, cancel := context.WithTimeout(t.Context(), testutil.Deadline(60*time.Second))
	runsDir := filepath.Join(t.TempDir(), "runs")
	reader, writer := io.Pipe()
	done := make(chan int, 1)
	go func() {
		code := Run(ctx, []string{"dev", "watch", "--project", root, "--out", runsDir}, writer, io.Discard)
		_ = writer.Close()
		done <- code
	}()
	lines := bufio.NewScanner(reader)
	t.Cleanup(func() {
		cancel()
		_, _ = io.Copy(io.Discard, reader)
		<-done
	})
	readUntil := func(want string) string {
		t.Helper()
		var seen strings.Builder
		for lines.Scan() {
			seen.WriteString(lines.Text() + "\n")
			if strings.Contains(lines.Text(), want) {
				return seen.String()
			}
		}
		t.Fatalf("dev watch ended without %q:\n%s", want, seen.String())
		return ""
	}

	readUntil("Running all tests")
	readUntil("1 selected, 1 passed, 0 failed")
	readUntil("Waiting for changes")
	writeTestFile(t, filepath.Join(root, "force-app/main/classes/MathUtilTest.cls"), `
@isTest
private class MathUtilTest {
  @isTest static void adds() {
    System.assertEquals(4, MathUtil.add(1, 2), 'edited expectation');
  }
}
`)
	readUntil("1 selected, 0 passed, 1 failed")
	if report := readUntil("Waiting for changes"); !strings.Contains(report, "edited expectation") || strings.Contains(report, "Next:") {
		t.Errorf("live report = %s", report)
	}
}
