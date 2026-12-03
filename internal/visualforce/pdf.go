package visualforce

import (
	"context"
	"fmt"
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
	Command string
	machine *vm.VM
}

func (p PDFToolchain) RenderPDF(ctx context.Context, html string, baseURL string) ([]byte, error) {
	if strings.TrimSpace(p.Command) == "" {
		if p.machine != nil {
			return p.machine.RenderTextPDF(html), nil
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

func renderPDFForVM(machine *vm.VM, ctx context.Context, html string, baseURL string) ([]byte, error) {
	return renderPDFWithToolchain(machine, ctx, html, baseURL)
}

func renderPDFWithToolchain(machine *vm.VM, ctx context.Context, html, baseURL string) ([]byte, error) {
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
	toolchain.machine = machine
	return toolchain.RenderPDF(ctx, html, baseURL)
}

func RenderPDFContent(ctx context.Context, html string, baseURL string) ([]byte, error) {
	return renderPDFWithToolchain(nil, ctx, html, baseURL)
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
	out, err := cmd.Output()
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			return nil, fmt.Errorf("PDF toolchain failed: %s", strings.TrimSpace(string(exitErr.Stderr)))
		}
		return nil, err
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("PDF toolchain produced no output")
	}
	return out, nil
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
