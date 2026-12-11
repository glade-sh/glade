package gladecli

import (
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"reflect"
	"time"
)

const helperOutputDelay = 250 * time.Millisecond

type helperStream interface {
	io.WriteCloser
	CloseTruncated() error
}

func helperDestination(w io.Writer) io.Writer {
	if dst, ok := w.(*commandJSONBuffer); ok && !dst.staged {
		return dst.destination
	}
	return w
}

func runCapturedHelperWith(ctx context.Context, cmd *exec.Cmd, stdout, stderr io.Writer, out, diagnostic helperStream) error {
	a, b := helperDestination(stdout), helperDestination(stderr)
	shared := a != nil && reflect.ValueOf(a).Comparable() && a == b
	left, lok := a.(*os.File)
	right, rok := b.(*os.File)
	cmd.WaitDelay = helperOutputDelay
	if lok && rok && !shared {
		x, xerr := left.Stat()
		y, yerr := right.Stat()
		if xerr == nil && yerr == nil {
			same := os.SameFile(x, y)
			if same && x.Mode().IsRegular() && !sameOpenFileDescription(left, right) {
				return runHelperAtFileOffsets(ctx, cmd, left, right, out, diagnostic)
			}
			shared = same && (x.Mode().IsRegular() || x.Mode()&os.ModeNamedPipe != 0)
			if x.Mode()&y.Mode()&os.ModeCharDevice != 0 {
				shared = sameTerminal(left, right, x, y)
			}
		}
	}
	// Give aliased destinations one kernel pipe, so interleaved writes retain
	// their order. Separate destinations each have one redactor.
	type pipe struct {
		reader, writer *os.File
		stream         helperStream
	}
	var pipes []pipe
	open := func(stream helperStream) (*os.File, error) {
		r, w, err := os.Pipe()
		if err == nil {
			pipes = append(pipes, pipe{r, w, stream})
		}
		return w, err
	}
	var err error
	cmd.Stdout, err = open(out)
	if err == nil {
		cmd.Stderr = cmd.Stdout
		if !shared {
			cmd.Stderr, err = open(diagnostic)
		}
	}
	defer func() {
		for _, p := range pipes {
			p.reader.Close()
			p.writer.Close()
		}
	}()
	if err != nil {
		return err
	}
	if err = cmd.Start(); err != nil {
		return err
	}
	exited := make(chan struct{})
	type result struct {
		stream    helperStream
		err       error
		truncated bool
	}
	results := make(chan result, len(pipes))
	for _, p := range pipes {
		p.writer.Close()
		go func() {
			err, truncated := copyHelperPipe(p.reader, p.stream, exited)
			results <- result{p.stream, err, truncated}
		}()
	}
	err = cmd.Wait()
	close(exited)
	interrupted := ctx.Err() != nil || cmd.ProcessState == nil || !cmd.ProcessState.Exited()
	for range pipes {
		r := <-results
		err = errors.Join(err, r.err, finishHelperStream(r.stream, interrupted || r.truncated))
	}
	return err
}

// Budget time waiting for input after the helper exits. A slow log sink
// cannot consume that budget, and a descendant retaining the descriptor
// cannot keep the command alive indefinitely.
func copyHelperPipe(r *os.File, dst io.Writer, exited <-chan struct{}) (error, bool) {
	type chunk struct {
		data []byte
		err  error
	}
	reads := make(chan chunk)
	stop := make(chan struct{})
	defer close(stop)
	defer r.Close()
	go func() {
		for {
			data := make([]byte, 32<<10)
			n, err := r.Read(data)
			select {
			case reads <- chunk{data[:n], err}:
			case <-stop:
				return
			}
			if err != nil {
				return
			}
		}
	}()
	remaining := helperOutputDelay
	for {
		var got chunk
		if exited != nil {
			select {
			case <-exited:
				exited = nil
				continue
			case got = <-reads:
			}
		} else {
			start := time.Now()
			timer := time.NewTimer(remaining)
			select {
			case <-timer.C:
				return nil, true
			case got = <-reads:
				timer.Stop()
			}
			remaining -= time.Since(start)
		}
		if len(got.data) > 0 {
			if _, err := dst.Write(got.data); err != nil {
				return err, true
			}
		}
		if got.err == io.EOF {
			return nil, false
		}
		if got.err != nil {
			return got.err, true
		}
	}
}

func finishHelperStream(stream helperStream, interrupted bool) error {
	if interrupted {
		return stream.CloseTruncated()
	}
	return stream.Close()
}

// Independent descriptors may overwrite each other's bytes. Let the OS apply
// the writes at their original relative offsets in a private file, then replay
// only the surviving ranges through the same redactor as a pipe or terminal.
func runHelperAtFileOffsets(ctx context.Context, cmd *exec.Cmd, stdout, stderr *os.File, out, diagnostic helperStream) error {
	first, err := stdout.Seek(0, io.SeekCurrent)
	if err != nil {
		return err
	}
	second, err := stderr.Seek(0, io.SeekCurrent)
	if err != nil {
		return err
	}
	left, right, err := openHelperFilePair()
	if err != nil {
		return err
	}
	defer left.Close()
	defer right.Close()
	start := min(first, second)
	first -= start
	second -= start
	if _, err = left.Seek(first, io.SeekStart); err != nil {
		return err
	}
	if _, err = right.Seek(second, io.SeekStart); err != nil {
		return err
	}
	cmd.Stdout, cmd.Stderr = left, right
	runErr := cmd.Run()
	endLeft, e1 := left.Seek(0, io.SeekCurrent)
	endRight, e2 := right.Seek(0, io.SeekCurrent)
	if e1 != nil || e2 != nil {
		return errors.Join(runErr, e1, e2)
	}
	if second < first {
		first, second, endLeft, endRight, out, diagnostic = second, first, endRight, endLeft, diagnostic, out
	}
	if endLeft > second && endRight > second {
		endLeft = max(endLeft, endRight)
		second = endRight // The combined range contains both streams' surviving bytes.
	}
	_, e1 = io.Copy(out, io.NewSectionReader(left, first, endLeft-first))
	_, e2 = io.Copy(diagnostic, io.NewSectionReader(left, second, endRight-second))
	interrupted := ctx.Err() != nil || cmd.ProcessState != nil && !cmd.ProcessState.Exited()
	return errors.Join(runErr, e1, e2, finishHelperStream(out, interrupted), finishHelperStream(diagnostic, interrupted))
}

// A shared open file description has a single seek position. On systems
// without an identity query, check that property and restore it before exec.
func sharesHelperFileOffset(a, b *os.File) bool {
	left, err := a.Seek(0, io.SeekCurrent)
	if err != nil {
		return false
	}
	right, err := b.Seek(0, io.SeekCurrent)
	if err != nil || left != right {
		return false
	}
	at, err := a.Seek(1, io.SeekCurrent)
	if err != nil {
		return false
	}
	observed, err := b.Seek(0, io.SeekCurrent)
	_, restore := a.Seek(left, io.SeekStart)
	return err == nil && restore == nil && observed == at
}
