//go:build unix

package gladehome

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"

	"github.com/glade-sh/glade/lwcruntime"
)

func TestInstallCancellationDuringStampVerificationRollsBack(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("GLADE_HOME", "")
	if err := InstallFrom(unstampedCheckout(t)); err != nil {
		t.Fatal(err)
	}
	source := unstampedCheckout(t)
	parser := filepath.Join("lwcruntime", filepath.FromSlash(lwcruntime.GraphQLDocumentPath))
	document, err := os.ReadFile(filepath.Join(source, parser))
	if err != nil {
		t.Fatal(err)
	}
	// Only final stamp verification reads the parser through this symlink.
	// Serving the original bytes makes verification itself succeed.
	pipe := filepath.Join(t.TempDir(), "parser")
	if err := syscall.Mkfifo(pipe, 0o600); err != nil {
		t.Fatal(err)
	}
	linkFile(t, pipe, filepath.Join(source, parser))
	lock, err := lockInstall()
	if err != nil {
		t.Fatal(err)
	}
	defer lock.Close()
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- installFromContext(ctx, source, lock) }()
	var writer *os.File
	for {
		writer, err = os.OpenFile(pipe, os.O_WRONLY|syscall.O_NONBLOCK, 0)
		if err == nil {
			break
		}
		if !errors.Is(err, syscall.ENXIO) {
			t.Fatal(err)
		}
		select {
		case err := <-done:
			t.Fatalf("installation finished before reading the parser: %v", err)
		case <-ctx.Done():
			t.Fatal("verification did not open the parser")
		case <-time.After(10 * time.Millisecond):
		}
	}
	// Nonblocking open detects the verifier. Once connected, let the
	// verifier drain the FIFO even when the document exceeds its capacity.
	if err := syscall.SetNonblock(int(writer.Fd()), false); err != nil {
		_ = writer.Close()
		t.Fatal(err)
	}
	cancel()
	_, writeErr := writer.Write(document)
	closeErr := writer.Close()
	if err := <-done; !errors.Is(err, context.Canceled) {
		t.Errorf("installation returned %v, want context canceled", err)
	}
	if err := errors.Join(writeErr, closeErr); err != nil {
		t.Fatal(err)
	}
	installed, err := os.Lstat(filepath.Join(UserShareDir(), parser))
	if err != nil {
		t.Fatal(err)
	}
	if !installed.Mode().IsRegular() {
		t.Fatal("cancelled installation replaced the previous parser")
	}
	if marker, err := readInstallMarker(lock); err != nil || marker != 0 {
		t.Fatalf("marker after rollback = %q, %v", marker, err)
	}
}
