package gladecli

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"sync"
	"time"

	"github.com/glade-sh/glade/internal/lsp"
)

func serveLSPStdio(ctx context.Context, root string, w io.Writer) error {
	in, release, err := lspStdioFile(ctx, os.Stdin)
	if err != nil {
		return err
	}
	defer release()
	if file, ok := commandStdoutFile(w); ok {
		out, release, err := lspStdioFile(ctx, file)
		if err != nil {
			return err
		}
		defer release()
		w = out
	}

	ctx, cancel := context.WithCancel(ctx)
	handler := lsp.NewPendingHandler()
	defer handler.Close()
	var cacheWork sync.RWMutex
	beginCacheWork := func() func() {
		cacheWork.RLock()
		if ctx.Err() != nil {
			cacheWork.RUnlock()
			return nil
		}
		return cacheWork.RUnlock
	}
	// Initialize can respond while the loader builds the disk generation.
	go func() {
		loader, err := newLSPProjectLoaderWithCacheScope(root, beginCacheWork)
		release := beginCacheWork()
		if release == nil {
			return
		}
		defer release()
		if err != nil {
			handler.Fail(err)
			return
		}
		handler.SetRefresher(loader.refresh)
		handler.SetGenerationValidator(loader.valid)
		handler.SetBase(loader.base())
		handler.StartAnalysis()
	}()
	defer func() {
		cancel()
		// Initial project reads can block. Only wait for cache publication
		// or analysis that already acquired the gate before cancellation.
		cacheWork.Lock()
		cacheWork.Unlock()
		// Release diagnostics waiting for an initial generation that can
		// no longer be installed.
		handler.Fail(ctx.Err())
	}()
	if err := lsp.ServeContext(ctx, in, w, handler); err != nil {
		if ctx.Err() != nil && errors.Is(err, ctx.Err()) {
			return nil
		}
		return err
	}
	// An acknowledged shutdown determines the exit status even if indexing failed.
	if handler.Shutdown() {
		return nil
	}
	return handler.LoadError()
}

func lspStdioFile(ctx context.Context, file *os.File) (io.ReadWriter, func(), error) {
	if ctx.Done() == nil || file.SetDeadline(time.Time{}) == nil {
		return file, func() {}, nil
	}
	stat, err := file.Stat()
	if err != nil {
		return nil, nil, err
	}
	if stat.Mode().IsRegular() {
		return file, func() {}, nil
	}
	if pipe := reopenLSPPipe(file, stat.Mode()); pipe != nil {
		return pipe, func() { _ = pipe.Close() }, nil
	}
	return lspBlockingFile{ctx: ctx, file: file}, func() {}, nil
}

// Some inherited descriptors cannot be polled without changing their shared
// file status flags. An outstanding syscall on those descriptors may finish
// after cancellation. Give it a private buffer and let the CLI drain and exit.
type lspBlockingFile struct {
	ctx  context.Context
	file *os.File
}

type lspIOResult struct {
	n   int
	err error
}

func (f lspBlockingFile) Read(p []byte) (int, error) {
	if err := f.ctx.Err(); err != nil {
		return 0, err
	}
	buf := make([]byte, len(p))
	done := make(chan lspIOResult, 1)
	go func() {
		n, err := f.file.Read(buf)
		done <- lspIOResult{n: n, err: err}
	}()
	select {
	case result := <-done:
		return copy(p, buf[:result.n]), result.err
	case <-f.ctx.Done():
		return 0, f.ctx.Err()
	}
}

func (f lspBlockingFile) Write(p []byte) (int, error) {
	if err := f.ctx.Err(); err != nil {
		return 0, err
	}
	buf := bytes.Clone(p)
	done := make(chan lspIOResult, 1)
	go func() {
		n, err := f.file.Write(buf)
		done <- lspIOResult{n: n, err: err}
	}()
	select {
	case result := <-done:
		return result.n, result.err
	case <-f.ctx.Done():
		return 0, f.ctx.Err()
	}
}
