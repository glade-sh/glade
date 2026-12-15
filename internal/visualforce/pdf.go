package visualforce

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/glade-sh/glade/internal/vm"
)

// PDFCommandEnvironmentVariable names the user-owned renderer setting.
const PDFCommandEnvironmentVariable = "GLADE_PDF_COMMAND"

// PDFCommandFromEnvironment returns the renderer selected by the Glade user's
// process environment. Project files never contribute to this value.
func PDFCommandFromEnvironment() string {
	return strings.TrimSpace(os.Getenv(PDFCommandEnvironmentVariable))
}

// PDFRenderer converts rendered Visualforce HTML into PDF bytes.
type PDFRenderer interface {
	RenderPDF(ctx context.Context, html string, baseURL string) ([]byte, error)
}

// PDFToolchain is the Glade-managed PDF renderer entry point.
type PDFToolchain struct {
	Command       string
	renderBuiltin func(string) []byte
}

func (p PDFToolchain) RenderPDF(ctx context.Context, html string, baseURL string) ([]byte, error) {
	if strings.TrimSpace(p.Command) == "" {
		if p.renderBuiltin != nil {
			return p.renderBuiltin(html), nil
		}
		return renderBasicPDF(html, baseURL), nil
	}
	return runPDFCommand(ctx, p.Command, html, baseURL)
}

var (
	pdfRendererMu sync.Mutex
	// A nil renderer selects the process-level command or the local writer.
	pdfRenderer PDFRenderer
)

// SetPDFRenderer installs a trusted process-level renderer. Nil restores the
// renderer selected by GLADE_PDF_COMMAND, or the local writer when it is unset.
func SetPDFRenderer(renderer PDFRenderer) {
	pdfRendererMu.Lock()
	defer pdfRendererMu.Unlock()
	pdfRenderer = renderer
}

func SetPDFRendererForTest(renderer PDFRenderer) func() {
	pdfRendererMu.Lock()
	previous := pdfRenderer
	pdfRenderer = renderer
	pdfRendererMu.Unlock()
	return func() {
		pdfRendererMu.Lock()
		pdfRenderer = previous
		pdfRendererMu.Unlock()
	}
}

func renderPDFWithToolchain(machine *vm.VM, renderBuiltin func(string) []byte, ctx context.Context, html, baseURL string) ([]byte, error) {
	pdfRendererMu.Lock()
	renderer := pdfRenderer
	pdfRendererMu.Unlock()
	var toolchain PDFToolchain
	switch renderer := renderer.(type) {
	case nil:
		// Projectless VMs, including the public playground, use the built-in writer.
		if machine == nil || renderEnvironmentFromVM(machine).Project.Root != "" {
			toolchain.Command = PDFCommandFromEnvironment()
		}
	case PDFToolchain:
		toolchain = renderer
	case *PDFToolchain:
		if renderer != nil {
			toolchain = *renderer
		}
	default:
		return renderer.RenderPDF(ctx, html, baseURL)
	}
	toolchain.renderBuiltin = renderBuiltin
	return toolchain.RenderPDF(ctx, html, baseURL)
}

func RenderPDFContent(ctx context.Context, html string, baseURL string) ([]byte, error) {
	return renderPDFWithToolchain(nil, nil, ctx, html, baseURL)
}

func runPDFCommand(ctx context.Context, command string, html string, baseURL string) ([]byte, error) {
	command = strings.TrimSpace(command)
	if !filepath.IsAbs(command) {
		return nil, vm.UnsupportedFeature("PageReference.getContentAsPDF requires an absolute PDF toolchain command path")
	}
	cmd := exec.CommandContext(ctx, command, baseURL)
	cmd.Dir = filepath.Dir(command)
	cmd.Env = pdfCommandEnvironment()
	cmd.Stdin = strings.NewReader(html)
	// Bound the wait for inherited pipes after the renderer exits.
	cmd.WaitDelay = 250 * time.Millisecond
	var stderr pdfCommandStderr
	cmd.Stderr = &stderr
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, err
	}

	out, readErr := io.ReadAll(io.LimitReader(stdout, MaxVisualforcePDFBytes+1))
	sizeErr := CheckVisualforcePDFSize(len(out))
	if sizeErr != nil || readErr != nil {
		_ = cmd.Process.Kill()
		_ = stdout.Close()
	}
	waitErr := cmd.Wait()
	if sizeErr != nil {
		return nil, sizeErr
	}
	if readErr != nil {
		return nil, readErr
	}
	// Stdout reached EOF above. ErrWaitDelay means the renderer exited normally
	// and Wait stopped waiting for the remaining I/O copies.
	if waitErr != nil && !errors.Is(waitErr, exec.ErrWaitDelay) {
		if _, ok := waitErr.(*exec.ExitError); ok {
			return nil, fmt.Errorf("PDF toolchain failed: %s", strings.TrimSpace(stderr.String()))
		}
		return nil, waitErr
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("PDF toolchain produced no output")
	}
	return out, nil
}

// Preserve the first and last 32 KiB of diagnostics, as exec.Cmd.Output does.
type pdfCommandStderr struct {
	prefix, suffix bytes.Buffer
	omitted        int64
}

func (s *pdfCommandStderr) Write(p []byte) (int, error) {
	const keep = 32 << 10
	prefixLen := min(len(p), keep-s.prefix.Len())
	s.prefix.Write(p[:prefixLen])

	tail := p[prefixLen:]
	total := s.suffix.Len() + len(tail)
	if len(tail) >= keep {
		s.suffix.Reset()
		tail = tail[len(tail)-keep:]
	} else {
		s.suffix.Next(max(0, total-keep))
	}
	s.suffix.Write(tail)
	s.omitted += int64(total - s.suffix.Len())
	return len(p), nil
}

func (s *pdfCommandStderr) String() string {
	if s.omitted > 0 {
		return fmt.Sprintf("%s\n... omitting %d bytes ...\n%s", &s.prefix, s.omitted, &s.suffix)
	}
	return s.prefix.String() + s.suffix.String()
}

func pdfCommandEnvironment() []string {
	// Do not expose credentials, user startup settings, or project-influenced
	// search paths. Windows requires SystemRoot to load platform libraries.
	env := []string{"LANG=C.UTF-8"}
	if runtime.GOOS == "windows" {
		if root := os.Getenv("SystemRoot"); root != "" {
			env = append(env, "SystemRoot="+root)
		}
	}
	return env
}

func renderBasicPDF(rawHTML string, _ string) []byte {
	return vm.RenderTextPDF(rawHTML, time.Unix(0, 0).UTC(), "glade "+vm.PDFVersion)
}
