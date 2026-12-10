package vm_test

import (
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/visualforce"
	"github.com/glade-sh/glade/internal/vm"
)

func TestBlobPDFWordLayoutNativeConformance(t *testing.T) {
	raw, err := os.ReadFile("testdata/pdf_text_layout/word_layout/org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	words := map[string]string{"m55": strings.Repeat("m", 55), "a90": strings.Repeat("a", 90), "short": "short"}
	lines := strings.Split(strings.TrimSpace(string(raw)), "\n")
	// Twelve additional rows capture a static-method access diagnostic from
	// the Apex compiler. The remaining rows exercise the runtime renderer.
	rendered := 0
	for _, line := range lines[1:] {
		row := strings.Split(line, "\t")
		if len(row) != 8 {
			t.Fatalf("invalid capture row %q", line)
		}
		api, entry, call, word := row[0], row[1], row[2], words[row[3]]
		if call == "instance.toPdf" && row[4] == "compile-error" {
			continue
		}
		rendered++
		t.Run(strings.Join(row[:4], "/"), func(t *testing.T) {
			markup := `<p style="font-family:Helvetica">` + word + "</p>"
			machine := vm.New(nil)
			options := vm.CompileOptions{APIVersion: api}
			var expr string
			switch call {
			case "Blob.toPdf":
				expr = "Blob.toPdf('" + markup + "')"
			case "pdfPage.getContent", "htmlPage.getContentAsPDF":
				attr, method := "", "getContentAsPDF"
				if call == "pdfPage.getContent" {
					attr = ` renderAs="pdf"`
					method = "getContent"
				}
				root := makePageReferenceContentProject(t, `<apex:page showHeader="false" sidebar="false" standardStylesheets="false" applyHtmlTag="false" applyBodyTag="false"`+attr+`><html><body>`+markup+`</body></html></apex:page>`)
				writePageRenderTestFile(t, filepath.Join(root, "force-app/main/default/pages/Invoice.page-meta.xml"), "<ApexPage><apiVersion>"+api+"</apiVersion><label>Invoice</label></ApexPage>")
				machine = compileContentProject(t, root)
				visualforce.SetVMRenderEnvironment(machine, mustLoadProject(t, root))
				t.Cleanup(func() { visualforce.ClearVMRenderEnvironment(machine) })
				expr = "Page.Invoice." + method + "()"
			default:
				t.Fatal("unknown native call", call)
			}
			if entry == "isTest" {
				body, err := vm.CompileAnonymousWithOptions("return "+expr+";", options)
				if err != nil {
					t.Fatal(err)
				}
				if err := machine.RegisterMethod(vm.Method{Name: "WordProbe.render", ClassName: "WordProbe", IsStatic: true, Access: "public", ReturnType: "Blob", APIVersion: api, Program: body}); err != nil {
					t.Fatal(err)
				}
				expr = "WordProbe.render()"
				machine.EnableTestContext()
			}
			program, err := vm.CompileAnonymousWithOptions("Blob pdf="+expr+";", options)
			if err != nil {
				t.Fatal(err)
			}
			var result vm.Result
			if entry == "isTest" {
				result, err = machine.ExecuteTestInClass(program, "WordProbeTest")
			} else {
				result, err = machine.Execute(program)
			}
			if row[4] == "exception" {
				var fault *vm.RuntimeError
				if !errors.As(err, &fault) || strings.TrimPrefix(fault.Type, "System.")+" "+fault.ExceptionMessage() != strings.TrimPrefix(row[5], "System.") {
					t.Fatalf("got %v, want %s", err, row[5])
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			pdf := result.Vars["pdf"].Fields["value"].Text
			assertPDFWordDraw(t, pdf, row[6], row[7])
		})
	}
	if rendered != 36 || len(lines) != 49 {
		t.Fatalf("runtime rows=%d, total rows=%d", rendered, len(lines)-1)
	}
	// The anonymous clipping replay in pdf_text_layout/RUN-FACTS.txt used
	// a fallback list. At 12 pt its 55 Helvetica m glyphs exceed the clip.
	for _, api := range []string{"50.0", "62.0", "67.0", "68.0"} {
		t.Run(api+"/anonymous/Helvetica,sans-serif/m55", func(t *testing.T) {
			word := words["m55"]
			source := `Blob pdf = Blob.toPdf('<p style="font-family:Helvetica,sans-serif">` + word + `</p>');`
			program, err := vm.CompileAnonymousWithOptions(source, vm.CompileOptions{APIVersion: api})
			if err != nil {
				t.Fatal(err)
			}
			result, err := vm.New(nil).Execute(program)
			if err != nil {
				t.Fatal(err)
			}
			pdf := result.Vars["pdf"].Fields["value"].Text
			assertPDFWordDraw(t, pdf, "Helvetica", word)
		})
	}
}

func assertPDFWordDraw(t *testing.T, pdf, wantFont, wantWord string) {
	t.Helper()
	font := regexp.MustCompile(`/BaseFont/([^/>\s]+)`).FindAllStringSubmatch(pdf, -1)
	if len(font) != 1 || font[0][1] != wantFont {
		t.Errorf("font dictionaries = %v, native %s", font, wantFont)
	}
	commands := pagePDFStreamText(t, []byte(pdf))
	var texts []string
	for _, m := range regexp.MustCompile(`\(([^()]*)\)Tj`).FindAllStringSubmatch(commands, -1) {
		texts = append(texts, m[1])
	}
	if !slices.Equal(texts, []string{wantWord}) {
		t.Errorf("text runs = %q, native %q", texts, wantWord)
	}
}
