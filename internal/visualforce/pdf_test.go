package visualforce

import (
	"bytes"
	"compress/zlib"
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/vm"
)

func TestPDFToolchainRendersBasicPDFWithoutExternalCommand(t *testing.T) {
	body, err := PDFToolchain{}.RenderPDF(context.Background(), "<html><body>Invoice Total</body></html>", "/apex/Invoice")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(body), "%PDF-1.4") {
		t.Fatalf("pdf = %q, want PDF header", string(body[:min(len(body), 20)]))
	}
	if !strings.Contains(pdfInflatedText(t, body), "(Invoice Total)Tj") {
		t.Fatalf("pdf omitted page text:\n%s", string(body))
	}
	for _, want := range []string{"/BaseFont/Times-Roman", "/Encoding/WinAnsiEncoding", "/Filter/FlateDecode", "/MediaBox[0 0 612 792]"} {
		if !bytes.Contains(body, []byte(want)) {
			t.Errorf("missing %s", want)
		}
	}
}

func TestPDFTextLinesMatchesVisualforcePDFVisibleText(t *testing.T) {
	body, err := PDFToolchain{}.RenderPDF(context.Background(), `<html><body>
<style>body { font-family: sans-serif; }</style>
<span class="actionStatusStart">Working</span><span class="actionStatusStop">Done</span>
<select><option>United States</option><option>Canada</option></select>
</body></html>`, "/apex/Probe")
	if err != nil {
		t.Fatal(err)
	}
	got := pdfInflatedText(t, body)
	want := "(Done United States Canada)Tj"
	if !strings.Contains(got, want) {
		t.Fatalf("pdf text = %q, want %q", got, want)
	}
}

func TestRenderPageURLUsesConfiguredPDFRendererForRenderAsPDF(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}]}`)
	writeFile(t, filepath.Join(root, "force-app/main/default/pages/Invoice.page"), `<apex:page renderAs="pdf"><h1>Invoice Total</h1></apex:page>`)
	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	machine := vm.New(nil)
	SetVMRenderEnvironment(machine, p)
	renderer := &testPDFRenderer{pdf: []byte("%PDF-1.4\ninvoice")}
	restore := SetPDFRendererForTest(renderer)
	defer restore()

	body, err := RenderPageURL(machine, "/apex/Invoice", false)
	if err != nil {
		t.Fatal(err)
	}
	if body.Kind != vm.ValueObject || body.Type != "Blob" || body.Fields["value"].Text != string(renderer.pdf) {
		t.Fatalf("body = %#v, want PDF blob", body)
	}
	if !strings.Contains(renderer.html, "Invoice Total") {
		t.Fatalf("pdf renderer html = %q", renderer.html)
	}
	if renderer.baseURL != "/apex/Invoice" {
		t.Fatalf("pdf renderer baseURL = %q", renderer.baseURL)
	}
}

func TestRenderPageURLChecksPDFOutputSize(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}]}`)
	writeFile(t, filepath.Join(root, "force-app/main/default/pages/Invoice.page"), `<apex:page renderAs="pdf"><h1>Invoice Total</h1></apex:page>`)
	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	machine := vm.New(nil)
	SetVMRenderEnvironment(machine, p)
	restore := SetPDFRendererForTest(&testPDFRenderer{pdf: bytes.Repeat([]byte("x"), MaxVisualforcePDFBytes+1)})
	defer restore()

	_, err = RenderPageURL(machine, "/apex/Invoice", false)
	if err == nil || !strings.Contains(err.Error(), "visualforce pdf limit exceeded") {
		t.Fatalf("err = %v, want PDF size limit", err)
	}
}

type testPDFRenderer struct {
	html    string
	baseURL string
	pdf     []byte
}

func (r *testPDFRenderer) RenderPDF(ctx context.Context, html string, baseURL string) ([]byte, error) {
	r.html = html
	r.baseURL = baseURL
	return r.pdf, nil
}

func pdfInflatedText(t *testing.T, data []byte) string {
	t.Helper()
	var out strings.Builder
	for _, m := range regexp.MustCompile(`/Length (\d+)>>stream\n`).FindAllSubmatchIndex(data, -1) {
		n, _ := strconv.Atoi(string(data[m[2]:m[3]]))
		r, err := zlib.NewReader(bytes.NewReader(data[m[1] : m[1]+n]))
		if err != nil {
			t.Fatal(err)
		}
		raw, err := io.ReadAll(r)
		r.Close()
		if err != nil {
			t.Fatal(err)
		}
		out.Write(raw)
	}
	return out.String()
}

func TestPagePDFLocalLayoutRouteTwins(t *testing.T) {
	t.Setenv(PDFCommandEnvironmentVariable, "")
	for _, renderAs := range []bool{false, true} {
		for _, asPDF := range []bool{false, true} {
			if !renderAs && !asPDF {
				continue
			}
			t.Run(fmt.Sprintf("renderAs=%v/asPDF=%v", renderAs, asPDF), func(t *testing.T) {
				root := t.TempDir()
				writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}]}`)
				attr := ""
				if renderAs {
					attr = ` renderAs="pdf"`
				}
				writeFile(t, filepath.Join(root, "force-app/main/default/pages/Invoice.page"), `<apex:page`+attr+`><p>one</p><div style="page-break-before:always"></div><p>two</p><select><option>United States</option><option>Canada</option></select></apex:page>`)
				p, err := project.Load(root)
				if err != nil {
					t.Fatal(err)
				}
				machine := vm.New(nil)
				SetVMRenderEnvironment(machine, p)
				defer ClearVMRenderEnvironment(machine)
				body, err := RenderPageURL(machine, "/apex/Invoice", asPDF)
				if err != nil {
					t.Fatal(err)
				}
				data := []byte(body.Fields["value"].Text)
				if !bytes.Contains(data, []byte("/Type/Pages/Count 2")) || !bytes.Contains(data, []byte("/BaseFont/Times-Roman")) {
					t.Fatal("missing shared PDF layout")
				}
				text := pdfInflatedText(t, data)
				if !strings.Contains(text, "(one)Tj") || !strings.Contains(text, "(two)Tj") || !strings.Contains(text, "(United States Canada)Tj") {
					t.Fatalf("text=%q", text)
				}
			})
		}
	}
}

func TestPagePDFProjectlessVMUsesBuiltInWriter(t *testing.T) {
	t.Setenv(PDFCommandEnvironmentVariable, filepath.Join(t.TempDir(), "unused-renderer"))
	restore := SetPDFRendererForTest(nil)
	defer restore()

	body, err := RenderPageURL(vm.New(nil), "/apex/Invoice", true)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(body.Fields["value"].Text, "%PDF-") {
		t.Fatal("projectless VM did not produce a PDF")
	}
}

func TestPagePDFExternalCommandFromUserEnvironment(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("external renderer fixture requires a POSIX executable script")
	}
	for _, renderAs := range []bool{false, true} {
		t.Run(fmt.Sprint(renderAs), func(t *testing.T) {
			toolchainRoot := t.TempDir()
			command := filepath.Join(toolchainRoot, "render-pdf")
			if err := os.WriteFile(command, []byte("#!/bin/sh\nwhile IFS= read -r line || [ -n \"$line\" ]; do :; done\nprintf '%%PDF-1.4 external renderer'\n"), 0700); err != nil {
				t.Fatal(err)
			}
			t.Setenv(PDFCommandEnvironmentVariable, command)
			restore := SetPDFRendererForTest(nil)
			defer restore()

			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}]}`)
			attr := ""
			if renderAs {
				attr = ` renderAs="pdf"`
			}
			writeFile(t, filepath.Join(root, "force-app/main/default/pages/Invoice.page"), `<apex:page`+attr+`>Invoice</apex:page>`)
			p, err := project.Load(root)
			if err != nil {
				t.Fatal(err)
			}
			machine := vm.New(nil)
			SetVMRenderEnvironment(machine, p)
			defer ClearVMRenderEnvironment(machine)
			body, err := RenderPageURL(machine, "/apex/Invoice", !renderAs)
			if err != nil {
				t.Fatal(err)
			}
			if body.Fields["value"].Text != "%PDF-1.4 external renderer" {
				t.Fatal("configured command was not used")
			}
		})
	}
}

func TestPDFCommandReturnsCompleteOutputWhenHelperHoldsStderr(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("external renderer fixture requires a POSIX executable script")
	}
	root := t.TempDir()
	const html = "<p>Invoice</p>"
	want := renderBasicPDF(html, "")
	if err := os.WriteFile(filepath.Join(root, "invoice.pdf"), want, 0600); err != nil {
		t.Fatal(err)
	}
	command := filepath.Join(root, "render-pdf")
	// The helper inherits stderr only and outlives the renderer's pipe wait.
	script := `#!/bin/sh
set -e
cat invoice.pdf
sleep 5 </dev/null >/dev/null &
`
	if err := os.WriteFile(command, []byte(script), 0700); err != nil {
		t.Fatal(err)
	}

	start := time.Now()
	out, err := runPDFCommand(t.Context(), command, html, "/apex/Invoice")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(out, want) {
		t.Fatal("renderer did not return the complete PDF")
	}
	if elapsed := time.Since(start); elapsed >= 5*time.Second {
		t.Fatalf("renderer took %v to return while helper held stderr", elapsed)
	}
}

func TestPDFCommandStopsAtOutputLimit(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("external renderer fixture requires a POSIX executable script")
	}
	root := t.TempDir()
	command := filepath.Join(root, "render-pdf")
	script := "#!/bin/sh\nset -e\ncount=$1\nwhile [ \"$count\" -gt 0 ]; do\n  printf '%01000000d' 0\n  count=$((count - 1))\ndone\n: > finished\n"
	if err := os.WriteFile(command, []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	t.Run("at limit", func(t *testing.T) {
		out, err := runPDFCommand(ctx, command, "", strconv.Itoa(MaxVisualforcePDFBytes/1000000))
		if err != nil || len(out) != MaxVisualforcePDFBytes {
			t.Fatalf("renderer at limit returned %d bytes and error %v", len(out), err)
		}
	})
	if err := os.Remove(filepath.Join(root, "finished")); err != nil {
		t.Fatal(err)
	}
	t.Run("above limit", func(t *testing.T) {
		out, err := runPDFCommand(ctx, command, "", strconv.Itoa(MaxVisualforcePDFBytes/1000000+2))
		want := CheckVisualforcePDFSize(MaxVisualforcePDFBytes + 1)
		if err == nil || err.Error() != want.Error() || out != nil {
			t.Errorf("renderer above limit returned %d bytes and error %v, want %v", len(out), err, want)
		}
		if _, err := os.Stat(filepath.Join(root, "finished")); !os.IsNotExist(err) {
			t.Errorf("renderer reached the end of its script: stat error = %v", err)
		}
	})
}

func TestPDFCommandUsesControlledProcessContext(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("external renderer fixture requires a POSIX executable script")
	}
	toolchainRoot := t.TempDir()
	command := filepath.Join(toolchainRoot, "render-pdf")
	script := "#!/bin/sh\nwhile IFS= read -r line || [ -n \"$line\" ]; do :; done\nprintf '%s\\n%s\\n%s\\n%s' \"$PWD\" \"${GLADE_PDF_TEST_SECRET-unset}\" \"${LANG-unset}\" \"$1\"\n"
	if err := os.WriteFile(command, []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GLADE_PDF_TEST_SECRET", "must-not-be-inherited")

	body, err := runPDFCommand(context.Background(), command, "<html>Invoice</html>", "/apex/Invoice")
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(string(body), "\n")
	want := []string{"unset", "C.UTF-8", "/apex/Invoice"}
	if len(lines) != len(want)+1 {
		t.Fatalf("renderer context = %q", body)
	}
	actualDir, err := os.Stat(lines[0])
	if err != nil {
		t.Fatal(err)
	}
	expectedDir, err := os.Stat(toolchainRoot)
	if err != nil {
		t.Fatal(err)
	}
	if !os.SameFile(actualDir, expectedDir) {
		t.Fatalf("renderer directory = %q, want %q", lines[0], toolchainRoot)
	}
	for i, got := range lines[1:] {
		if got != want[i] {
			t.Fatalf("renderer context[%d] = %q, want %q", i, got, want[i])
		}
	}
}
