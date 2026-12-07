package main

import (
	"errors"
	"os"
	"syscall"
	"testing"
	"time"

	"github.com/glade-sh/glade/internal/lsp"
	"github.com/glade-sh/glade/internal/testutil"
	"golang.org/x/sys/unix"
)

func TestLSPRetainsBlockingStdout(t *testing.T) {
	p := newInterruptProject(t)
	cmd := p.command(t, "lsp", "--project", p.root)
	stdin, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	defer stdin.Close()
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	defer writer.Close()
	if err := reader.SetReadDeadline(time.Now().Add(testutil.Deadline(10 * time.Second))); err != nil {
		t.Fatal(err)
	}
	fd := writer.Fd() // Keep the parent end blocking, as with an inherited pipe.
	capacity, err := unix.FcntlInt(fd, unix.F_GETPIPE_SZ, 0)
	if err != nil {
		t.Fatal(err)
	}
	cmd.Stdout = writer
	startInterruptCommand(t, cmd)
	lspExchange(t, stdin, lsp.NewProtocolReader(reader), 1, "initialize", nil)

	if n, err := unix.Write(int(fd), make([]byte, capacity)); n != capacity || err != nil {
		t.Fatalf("fill retained stdout: wrote %d of %d bytes: %v", n, capacity, err)
	}
	blocked := make(chan error, 1)
	go func() {
		_, err := unix.Write(int(fd), []byte("x"))
		blocked <- err
	}()
	select {
	case err := <-blocked:
		t.Fatalf("parent write to full stdout completed while LSP was running: %v", err)
	case <-time.After(100 * time.Millisecond):
	}
	waitInterruptCommand(t, cmd, syscall.SIGTERM, 0)
	if err := reader.Close(); err != nil {
		t.Fatal(err)
	}
	if err := <-blocked; !errors.Is(err, syscall.EPIPE) {
		t.Fatalf("parent write after read end closed: %v, want EPIPE", err)
	}
}
