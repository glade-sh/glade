package vm_test

import (
	"bytes"
	"compress/zlib"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/visualforce"
	"github.com/glade-sh/glade/internal/vm"
)

func TestPageReferenceGetContentRendersLocalVisualforcePage(t *testing.T) {
	root := makePageReferenceContentProject(t, `<apex:page><h1>Invoice Total</h1></apex:page>`)
	machine := compileContentProject(t, root)
	visualforce.SetVMRenderEnvironment(machine, mustLoadProject(t, root))

	program, err := vm.CompileAnonymous(`
Blob body = Page.Invoice.getContent();
System.assert(body.toString().contains('Invoice Total'));
`)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}

func TestPageReferenceGetContentOrdinaryAndSVGProcessingInstructions(t *testing.T) {
	const instruction = "<?php echo 1 > 0 ?>"
	const svg = `<svg xmlns="http://www.w3.org/2000/svg">`
	const marker = `<apex:outputText value="MARK"/>`
	for _, api := range []string{"50.0", "51.0", "52.0", "53.0", "54.0", "55.0", "56.0", "57.0", "58.0", "59.0", "60.0", "61.0", "62.0", "63.0", "66.0", "67.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			t.Run("HTML", func(t *testing.T) {
				assertPageReferenceContentMarkup(t, api,
					`<p>A`+instruction+`B<apex:outputText value="MARK"/></p>`,
					"<p>A"+instruction+"BMARK</p>")
			})
			for _, tag := range []string{"text", "desc", "script"} {
				t.Run("SVG "+tag, func(t *testing.T) {
					body := svg + "<" + tag + ">BEFORE" + instruction + "AFTER</" + tag + "></svg>"
					assertPageReferenceContentMarkup(t, api, body+marker, body+"MARK")
				})
			}
			t.Run("SVG script component", func(t *testing.T) {
				assertPageReferenceContentMarkup(t, api,
					svg+`<script>BEFORE<?p > <apex:outputText value="INSIDE"/> ?>AFTER</script></svg>`+marker,
					svg+`<script>BEFORE<?p >INSIDE ?>AFTER</script></svg>MARK`)
			})
		})
	}
}

func TestPageReferenceGetContentProcessingInstructionText(t *testing.T) {
	for _, tc := range []struct{ name, source, rendered string }{
		{"empty payload", "<?simple?>", "<?simple ?>"},
		{"whitespace", "<?p   data  ?>", "<?p data  ?>"},
		{"entities", "<?p &amp; &lt; &quot; ?>", `<?p & < " ?>`},
		{"formula", "<?p {!1+2} ?>", "<?p 3 ?>"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			assertPageReferenceContentMarkup(t, "62.0", "BEFORE"+tc.source+"AFTER", "BEFORE"+tc.rendered+"AFTER")
		})
	}
}

func TestPageReferenceGetContentScriptProcessingInstructions(t *testing.T) {
	for _, api := range []string{"59.0", "67.0"} {
		t.Run(api, func(t *testing.T) {
			assertPageReferenceContentMarkup(t, api,
				`<script type="text/plain"><?probe > <apex:facet name="fake"/> ?></script>`,
				`<script type="text/plain"><?probe > ?></script>`)
			assertPageReferenceContentMarkup(t, api,
				`<script type="text/plain">BEFORE <?probe > <apex:facet name="fake"/> ?> BETWEEN <?simple > <b>plain</b> <apex:outputText value="INSIDE"/> ?> AFTER</script>`,
				`<script type="text/plain">BEFORE <?probe > ?> BETWEEN <?simple > <b>plain</b>INSIDE ?> AFTER</script>`)
		})
	}
}

func TestPageReferenceGetContentCDATAProcessingInstruction(t *testing.T) {
	for _, api := range []string{"59.0", "67.0"} {
		t.Run(api, func(t *testing.T) {
			const instruction = `<![CDATA[<?probe > <apex:facet name="fake"/> ?>]]>`
			assertPageReferenceContentMarkup(t, api, instruction, instruction)
			const adjacent = `<![CDATA[<b]]><![CDATA[>literal</b>]]>`
			assertPageReferenceContentMarkup(t, api, adjacent, adjacent)
		})
	}
}

func TestPageReferenceGetContentCDATAEntities(t *testing.T) {
	for _, api := range []string{"59.0", "62.0", "67.0"} {
		t.Run(api, func(t *testing.T) {
			for _, tc := range []struct{ source, rendered string }{
				{"&amp;", "&#38;"},
				{"&lang;", "&#9001;"},
				{"A&B", "A&B"},
				{"&amp; &lang; A&B", "&#38; &#9001; A&B"},
				{"&lt; &gt; &quot; &apos; &copy; &bogus; &#38; &#x26; A&B &", "&#60; &#62; &#34; &#39; &#169; &bogus; &#38; &#x26; A&B &"},
			} {
				t.Run(tc.source, func(t *testing.T) {
					assertPageReferenceContentMarkup(t, api,
						"<![CDATA["+tc.source+"]]>",
						"<![CDATA["+tc.rendered+"]]>")
				})
			}
		})
	}
}

func assertPageReferenceContentMarkup(t *testing.T, api, markup, expected string) {
	t.Helper()
	const after = "GLADE_REVIEW_AFTER"
	root := makePageReferenceContentProject(t, `<apex:page>`+markup+`<apex:outputText value="`+after+`"/></apex:page>`)
	pages := filepath.Join(root, "force-app/main/default/pages")
	writePageRenderTestFile(t, filepath.Join(pages, "Invoice.page-meta.xml"), `<ApexPage><apiVersion>`+api+`</apiVersion></ApexPage>`)
	machine := vm.New(nil)
	visualforce.SetVMRenderEnvironment(machine, mustLoadProject(t, root))
	t.Cleanup(func() { visualforce.ClearVMRenderEnvironment(machine) })

	program, err := vm.CompileAnonymousWithOptions(`
PageReference p = new PageReference('/apex/Invoice');
System.assertEquals('/apex/Invoice', p.getUrl());
String body = p.getContent().toString();
System.assert(body.contains('`+expected+after+`'), body.substringAfter('<body>').substringBefore('`+after+`'));
`, vm.CompileOptions{APIVersion: api})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
	machine.EnableTestContext()
	assertPageReferenceContentFault(t, machine, "Invoice", "Methods defined as TestMethod do not support getContent call")
}

func TestPageReferenceGetContentIgnoresSiblingAPIFeatureError(t *testing.T) {
	root := makePageReferenceContentProject(t, `<apex:page>Good page marker</apex:page>`)
	pages := filepath.Join(root, "force-app/main/default/pages")
	writePageRenderTestFile(t, filepath.Join(pages, "Bad.page"), `<apex:page><apex:slds lightningStyleMode="SLDS1"/></apex:page>`)
	writePageRenderTestFile(t, filepath.Join(pages, "Bad.page-meta.xml"), `<ApexPage><apiVersion>64.0</apiVersion><label>Bad</label></ApexPage>`)
	p := mustLoadProject(t, root)
	machine := vm.New(nil)
	for _, name := range visualforce.PageNames(p) {
		machine.RegisterPageReference(name)
	}
	visualforce.SetVMRenderEnvironment(machine, p)
	defer visualforce.ClearVMRenderEnvironment(machine)

	program, err := vm.CompileAnonymous(`
System.assert(Page.Invoice.getContent().toString().contains('Good page marker'));
`)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}

func TestPageReferenceGetContentIgnoresSiblingProcessingInstructionError(t *testing.T) {
	const diagnostic = `Error Parsing /apex/Bad: Error Traced[line: 1] The value of attribute "text" associated with an element type "apex:relaxedContent" must not contain the '<' character.`
	for version := 59; version <= 67; version++ {
		api := strconv.Itoa(version) + ".0"
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			writePageRenderTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"`+api+`"}`)
			pages := filepath.Join(root, "force-app/main/default/pages")
			bad := filepath.Join(pages, "Bad.page")
			writePageRenderTestFile(t, bad, `<apex:page><?p > <apex:outputText value="AFTERPI"/> ?></apex:page>`)
			writePageRenderTestFile(t, filepath.Join(pages, "Good.page"), `<apex:page>Good page marker</apex:page>`)
			p := mustLoadProject(t, root)
			names, rejected := visualforce.PageNamesWithDiagnostics(p, nil)
			if len(names) != 1 || names[0] != "Good" {
				t.Errorf("registered pages = %v, want [Good]", names)
			}
			if len(rejected) != 1 || rejected[0].File != bad || rejected[0].Message != diagnostic {
				t.Errorf("page rejections = %v, want Bad.page with %q", rejected, diagnostic)
			}

			machine := vm.New(nil)
			visualforce.SetVMRenderEnvironment(machine, p)
			t.Cleanup(func() { visualforce.ClearVMRenderEnvironment(machine) })
			program, err := vm.CompileAnonymousWithOptions(`
System.assert(new PageReference('/apex/Good').getContent().toString().contains('Good page marker'));
`, vm.CompileOptions{APIVersion: api})
			if err != nil {
				t.Fatal(err)
			}
			if _, err := machine.Execute(program); err != nil {
				t.Errorf("rendering Good: %v", err)
			}
			if _, err := visualforce.LoadProjectForPageRender(p, "Bad", false); err == nil || err.Error() != diagnostic {
				t.Errorf("loading Bad: %v, want %q", err, diagnostic)
			}
		})
	}
}

// visualforce-api-floor/org.tsv:111 records both URL requests after a partial deployment.
func TestPageReferenceGetContentRejectedProcessingInstructionURL(t *testing.T) {
	root := t.TempDir()
	writePageRenderTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"65.0"}`)
	pages := filepath.Join(root, "force-app/main/default/pages")
	writePageRenderTestFile(t, filepath.Join(pages, "Good.page"), `<apex:page>Good page marker</apex:page>`)
	writePageRenderTestFile(t, filepath.Join(pages, "Bad.page"), `<apex:page><?p > <flow:interview/> ?></apex:page>`)
	machine := vm.New(nil)
	visualforce.SetVMRenderEnvironment(machine, mustLoadProject(t, root))
	t.Cleanup(func() { visualforce.ClearVMRenderEnvironment(machine) })

	program, err := vm.CompileAnonymousWithOptions(`
System.assert(new PageReference('/apex/Good').getContent().toString().contains('Good page marker'));
String message = '';
try {
    new PageReference('/apex/Bad').getContent();
} catch (System.VisualforceException e) {
    message = e.getMessage();
}
System.assertEquals('Page Bad does not exist', message);
`, vm.CompileOptions{APIVersion: "65.0"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}

func TestPageReferenceGetContentRejectsExplicitAPIFeatureRejectedInclude(t *testing.T) {
	for _, tc := range []struct {
		name, childAPI, parentAPI, markup string
	}{
		{"SLDS", "64.0", "65.0", `<apex:page><apex:slds lightningStyleMode="SLDS1"/></apex:page>`},
		{"inputField", "48.0", "49.0", `<apex:page standardController="Account"><apex:form><apex:inputField value="{!Account.Name}" ignoreEditPermissionForRendering="true"/></apex:form></apex:page>`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := makePageReferenceContentProject(t, `<apex:page><apex:include pageName="Child"/></apex:page>`)
			pages := filepath.Join(root, "force-app/main/default/pages")
			writePageRenderTestFile(t, filepath.Join(pages, "Invoice.page-meta.xml"), `<ApexPage><apiVersion>`+tc.parentAPI+`</apiVersion></ApexPage>`)
			writePageRenderTestFile(t, filepath.Join(pages, "Child.page"), tc.markup)
			writePageRenderTestFile(t, filepath.Join(pages, "Child.page-meta.xml"), `<ApexPage><apiVersion>`+tc.childAPI+`</apiVersion></ApexPage>`)
			machine := vm.New(nil)
			visualforce.SetVMRenderEnvironment(machine, mustLoadProject(t, root))
			t.Cleanup(func() { visualforce.ClearVMRenderEnvironment(machine) })

			assertPageReferenceContentFault(t, machine, "Invoice", "Page Invoice does not exist")
			machine.EnableTestContext()
			assertPageReferenceContentFault(t, machine, "Invoice", "Methods defined as TestMethod do not support getContent call")
		})
	}
}

func TestPageReferenceGetContentRootedInclude(t *testing.T) {
	root := makePageReferenceContentProject(t, `<apex:page>PARENTMARKER<apex:include pageName="/apex/Child"/></apex:page>`)
	pages := filepath.Join(root, "force-app/main/default/pages")
	parent := filepath.Join(pages, "Invoice.page")
	child := filepath.Join(pages, "Child.page")
	writePageRenderTestFile(t, parent+"-meta.xml", `<ApexPage><apiVersion>65.0</apiVersion></ApexPage>`)
	writePageRenderTestFile(t, child, `<apex:page><apex:slds lightningStyleMode="SLDS1"/>CHILDMARKER</apex:page>`)
	writePageRenderTestFile(t, child+"-meta.xml", `<ApexPage><apiVersion>64.0</apiVersion></ApexPage>`)
	p := mustLoadProject(t, root)
	names, rejected := visualforce.PageNamesWithDiagnostics(p, nil)
	if len(names) != 0 || len(rejected) != 2 || rejected[0].File != child || rejected[1].File != parent ||
		!strings.Contains(rejected[0].Message, "requires API version 65 or higher") ||
		!strings.Contains(rejected[1].Message, "Page Child does not exist in Invoice") {
		t.Fatalf("registration names = %v, rejections = %v", names, rejected)
	}

	machine := vm.New(nil)
	visualforce.SetVMRenderEnvironment(machine, p)
	t.Cleanup(func() { visualforce.ClearVMRenderEnvironment(machine) })
	assertPageReferenceContentFault(t, machine, "Invoice", "Page Invoice does not exist")
	machine.EnableTestContext()
	assertPageReferenceContentFault(t, machine, "Invoice", "Methods defined as TestMethod do not support getContent call")

	writePageRenderTestFile(t, child+"-meta.xml", `<ApexPage><apiVersion>65.0</apiVersion></ApexPage>`)
	accepted := vm.New(nil)
	visualforce.SetVMRenderEnvironment(accepted, mustLoadProject(t, root))
	t.Cleanup(func() { visualforce.ClearVMRenderEnvironment(accepted) })
	program, err := vm.CompileAnonymousWithOptions(`
String body = new PageReference('/apex/Invoice').getContent().toString();
System.assert(body.contains('PARENTMARKER'));
System.assert(body.contains('CHILDMARKER'));
`, vm.CompileOptions{APIVersion: "65.0"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := accepted.Execute(program); err != nil {
		t.Fatal(err)
	}
	accepted.EnableTestContext()
	assertPageReferenceContentFault(t, accepted, "Invoice", "Methods defined as TestMethod do not support getContent call")
}

// visualforce-api-floor/org.tsv captures the same URL before and after the
// API-gated child and its two literal include ancestors can be deployed.
func TestPageReferenceGetContentColdIncludeChain(t *testing.T) {
	root := makePageReferenceContentProject(t, `<apex:page>Unrelated page</apex:page>`)
	pages := filepath.Join(root, "force-app/main/default/pages")
	writePageRenderTestFile(t, filepath.Join(pages, "GladeVfChainTop.page"), `<apex:page>ChainTopMarker<apex:include pageName="GladeVfChainParent"/></apex:page>`)
	writePageRenderTestFile(t, filepath.Join(pages, "GladeVfChainParent.page"), `<apex:page>ChainParentMarker<apex:include pageName="GladeVfChainChild"/></apex:page>`)
	writePageRenderTestFile(t, filepath.Join(pages, "GladeVfChainChild.page"), `<apex:page><apex:slds lightningStyleMode="SLDS1"/>ChainChildMarker</apex:page>`)
	for _, page := range []string{"GladeVfChainTop", "GladeVfChainParent"} {
		writePageRenderTestFile(t, filepath.Join(pages, page+".page-meta.xml"), `<ApexPage><apiVersion>65.0</apiVersion></ApexPage>`)
	}
	for _, tc := range []struct {
		name, childAPI string
	}{
		{"rejected", "64.0"},
		{"accepted", "65.0"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			writePageRenderTestFile(t, filepath.Join(pages, "GladeVfChainChild.page-meta.xml"), `<ApexPage><apiVersion>`+tc.childAPI+`</apiVersion></ApexPage>`)
			machine := vm.New(nil)
			visualforce.SetVMRenderEnvironment(machine, mustLoadProject(t, root))
			t.Cleanup(func() { visualforce.ClearVMRenderEnvironment(machine) })

			t.Run("anonymous", func(t *testing.T) {
				if tc.name == "rejected" {
					assertPageReferenceContentFault(t, machine, "GladeVfChainTop", "Page GladeVfChainTop does not exist")
					return
				}
				program, err := vm.CompileAnonymous(`
String body = new PageReference('/apex/GladeVfChainTop').getContent().toString();
System.assert(body.contains('ChainTopMarker'));
System.assert(body.contains('ChainParentMarker'));
System.assert(body.contains('ChainChildMarker'));
`)
				if err != nil {
					t.Fatal(err)
				}
				if _, err := machine.Execute(program); err != nil {
					t.Fatal(err)
				}
			})
			t.Run("test_context", func(t *testing.T) {
				machine.EnableTestContext()
				assertPageReferenceContentFault(t, machine, "GladeVfChainTop", "Methods defined as TestMethod do not support getContent call")
			})
		})
	}
}

func assertPageReferenceContentFault(t *testing.T, machine *vm.VM, pageName, wantMessage string) {
	t.Helper()
	program, err := vm.CompileAnonymous(`
PageReference page = new PageReference('/apex/` + pageName + `');
System.assertEquals('/apex/` + pageName + `', page.getUrl());
String message = '';
try {
    page.getContent();
} catch (VisualforceException e) {
    message = e.getMessage();
}
System.assertEquals('` + wantMessage + `', message);
`)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}

func TestPageReferenceGetContentSurfacesVisualforceRenderFailureAsExecutionException(t *testing.T) {
	root := makePageReferenceContentProject(t, `<apex:page><h1>Invoice Total</h1></apex:page>`)
	writePageRenderTestFile(t, filepath.Join(root, "force-app/main/default/pages/Broken.page"), `<apex:page><apex:outputText value="{!1/0}"/></apex:page>`)
	machine := compileContentProject(t, root)
	visualforce.SetVMRenderEnvironment(machine, mustLoadProject(t, root))

	program, err := vm.CompileAnonymous(`
Boolean caught = false;
try {
    new PageReference('/apex/Broken').getContent();
} catch (ExecutionException e) {
    caught = true;
}
System.assertEquals(true, caught);
`)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}

// missing_page_content/org.tsv:4 and :7 (MissingGamma, API 62.0 and 67.0)
// capture a catchable System.VisualforceException for a missing page.
func TestPageReferenceGetContentMissingPageIsCatchableVisualforceException(t *testing.T) {
	root := makePageReferenceContentProject(t, `<apex:page><h1>Invoice Total</h1></apex:page>`)
	machine := compileContentProject(t, root)
	visualforce.SetVMRenderEnvironment(machine, mustLoadProject(t, root))

	program, err := vm.CompileAnonymous(`
String kind = '';
try {
    new PageReference('/apex/Missing').getContent();
} catch (VisualforceException e) {
    kind = e.getMessage();
}
System.assertEquals('Page Missing does not exist', kind);
`)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}

func TestPageReferenceGetContentPreservesUnsupportedVisualforceGlobal(t *testing.T) {
	root := makePageReferenceContentProject(t, `<apex:page><h1>Global Probe</h1></apex:page>`)
	writePageRenderTestFile(t, filepath.Join(root, "force-app/main/default/pages/Global.page"), `<apex:page><apex:outputText value="{!$Action.Widget.save}"/></apex:page>`)
	machine := compileContentProject(t, root)
	visualforce.SetVMRenderEnvironment(machine, mustLoadProject(t, root))

	program, err := vm.CompileAnonymous(`
Boolean caught = false;
try {
    new PageReference('/apex/Global').getContent();
} catch (ExecutionException e) {
    caught = true;
}
System.assertEquals(false, caught);
`)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := machine.Execute(program); err == nil || !strings.Contains(err.Error(), "$Action") {
		t.Fatalf("err = %v, want unsupported $Action diagnostic", err)
	}
}

func TestPageReferenceGetContentPreservesUnsupportedVisualforceSurface(t *testing.T) {
	for _, method := range []string{"getContent", "getContentAsPDF"} {
		t.Run(method, func(t *testing.T) {
			root := makePageReferenceContentProject(t, `<apex:page><flow:interview name="demo"/></apex:page>`)
			machine := compileContentProject(t, root)
			visualforce.SetVMRenderEnvironment(machine, mustLoadProject(t, root))

			program, err := vm.CompileAnonymous(`
Boolean caught = false;
try {
    Page.Invoice.` + method + `();
} catch (ExecutionException e) {
    caught = true;
}
System.assertEquals(false, caught);
`)
			if err != nil {
				t.Fatal(err)
			}
			_, err = machine.Execute(program)
			var runtimeErr *vm.RuntimeError
			if !errors.As(err, &runtimeErr) || runtimeErr.Type != "UnsupportedFeature" || !strings.Contains(err.Error(), "flow:interview") {
				t.Fatalf("err = %v, want unsupported flow:interview diagnostic", err)
			}
		})
	}
}

func TestPageReferenceRendererRestoresCurrentPageContext(t *testing.T) {
	root := makePageReferenceContentProject(t, `<apex:page><h1>Invoice Total</h1></apex:page>`)
	writePageRenderTestFile(t, filepath.Join(root, "force-app/main/default/pages/Inner.page"), `<apex:page><span>Inner Body</span></apex:page>`)
	machine := compileContentProject(t, root)
	machine.EnableTestContext()
	visualforce.SetVMRenderEnvironment(machine, mustLoadProject(t, root))
	setup, err := vm.CompileAnonymous(`Test.setCurrentPage(new PageReference('/apex/Outer?mode=edit'));`)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := machine.Execute(setup); err != nil {
		t.Fatal(err)
	}
	body, err := visualforce.RenderPageURL(machine, "/apex/Inner", false)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(body.Fields["value"].Text, "Inner Body") {
		t.Fatal("missing inner page body")
	}
	program, err := vm.CompileAnonymous(`
System.assertEquals('/apex/Outer?mode=edit', ApexPages.currentPage().getUrl());
System.assertEquals('edit', ApexPages.currentPage().getParameters().get('mode'));
`)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}

func TestPageReferenceRenderPageURLUsesPDFRendererForRenderAsPDFPage(t *testing.T) {
	root := makePageReferenceContentProject(t, `<apex:page renderAs="pdf"><h1>Invoice Total</h1></apex:page>`)
	machine := compileContentProject(t, root)
	visualforce.SetVMRenderEnvironment(machine, mustLoadProject(t, root))
	recorder := &recordingPDFRenderer{pdf: []byte("%PDF-1.4\ninvoice")}
	restore := visualforce.SetPDFRendererForTest(recorder)
	defer restore()

	body, err := visualforce.RenderPageURL(machine, "/apex/Invoice", false)
	if err != nil {
		t.Fatal(err)
	}
	if body.Kind != vm.ValueObject || body.Type != "Blob" || body.Fields["value"].Text != string(recorder.pdf) {
		t.Fatalf("body = %#v, want PDF blob", body)
	}
	if !strings.Contains(recorder.html, "Invoice Total") {
		t.Fatalf("pdf renderer html = %q", recorder.html)
	}
	if recorder.baseURL != "/apex/Invoice" {
		t.Fatalf("pdf renderer baseURL = %q", recorder.baseURL)
	}
}

func TestPageReferenceGetContentAsPDFRendersDefaultPDFBlob(t *testing.T) {
	root := makePageReferenceContentProject(t, `<apex:page><apex:outputText value="Invoice Total"/></apex:page>`)
	machine := compileContentProject(t, root)
	visualforce.SetVMRenderEnvironment(machine, mustLoadProject(t, root))

	body, err := visualforce.RenderPageURL(machine, "/apex/Invoice", true)
	if err != nil {
		t.Fatal(err)
	}
	if body.Kind != vm.ValueObject || body.Type != "Blob" {
		t.Fatalf("body = %#v, want Blob", body)
	}
	pdf := body.Fields["value"].Text
	ids := regexp.MustCompile(`/ID \[<([0-9a-f]{32})><([0-9a-f]{32})>\]`).FindSubmatch([]byte(pdf))
	if ids == nil || !bytes.Equal(ids[1], ids[2]) {
		t.Fatal("expected matching IDs in a new Visualforce PDF")
	}
	if !strings.Contains(pagePDFStreamText(t, []byte(pdf)), "(Invoice Total)Tj") {
		t.Fatal("PDF omitted Invoice Total page text")
	}
	if !strings.HasPrefix(pdf, "%PDF-1.4") || !strings.Contains(pdf, "/BaseFont/Times-Roman") || !strings.Contains(pdf, "/Filter/FlateDecode") {
		t.Fatalf("pdf blob = %q", pdf[:min(len(pdf), 80)])
	}
}

func TestPageReferenceLinkedPDFTaggedNativeConformance(t *testing.T) {
	rows, err := os.ReadFile("testdata/pdf_text_layout/visualforce_tables/org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(rows)), "\n")[1:]
	if len(lines) != 4 {
		t.Fatalf("expected four native tagged PDF observations, got %d", len(lines))
	}
	for _, line := range lines {
		row := strings.Split(line, "\t")
		api, variant, wantSize, wantStream := row[0], row[2], row[3], row[4]
		t.Run(api+"/"+variant, func(t *testing.T) {
			version := strings.TrimSuffix(api, ".0")
			name := "CapPdf" + version
			path := filepath.Join("../apextest/testdata/conformance/api68_native/pdf/src", "v"+version, "force-app/main/default/pages", name+".page")
			source, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			markup := string(source)
			switch variant {
			case "no_header_scope":
				markup = strings.Replace(markup, ` scope="col"`, "", 1)
			case "border_zero":
				markup = strings.Replace(markup, "<table>", `<table border="0">`, 1)
			}
			root := makePageReferenceContentProject(t, markup)
			writePageRenderTestFile(t, filepath.Join(root, "force-app/main/default/pages/Invoice.page-meta.xml"),
				"<ApexPage><apiVersion>"+api+"</apiVersion><label>Invoice</label></ApexPage>")
			machine := compileContentProject(t, root)
			visualforce.SetVMRenderEnvironment(machine, mustLoadProject(t, root))
			t.Cleanup(func() { visualforce.ClearVMRenderEnvironment(machine) })
			program, err := vm.CompileAnonymousWithOptions("Blob pdf = Page.Invoice.getContentAsPDF();", vm.CompileOptions{APIVersion: api})
			if err != nil {
				t.Fatal(err)
			}
			result, err := machine.Execute(program)
			if err != nil {
				t.Fatal(err)
			}
			pdf := []byte(result.Vars["pdf"].Fields["value"].Text)
			if strconv.Itoa(len(pdf)) != wantSize {
				t.Errorf("linked PDF size = %d bytes, native %s", len(pdf), wantSize)
			}
			stream := pagePDFStreamText(t, pdf)
			if digest := fmt.Sprintf("%x", sha256.Sum256([]byte(stream))); digest != wantStream {
				t.Errorf("page stream SHA-256 = %s, native %s\n%s", digest, wantStream, stream)
			}
		})
	}
}

func TestPageReferencePDFHeadingMarginFitsText(t *testing.T) {
	rows, err := os.ReadFile("testdata/pdf_text_layout/visualforce_page_margin/org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(rows)), "\n")[1:]
	if len(lines) != 9 {
		t.Fatalf("expected nine native margin observations, got %d", len(lines))
	}
	heading := regexp.MustCompile(`24 Tf\n1 0 0 1 [0-9.]+ ([0-9.]+) Tm\n\(Invoice\)Tj`)
	for _, line := range lines {
		row := strings.Split(line, "\t")
		api, route, margin := row[0], row[1], row[2]
		t.Run(api+"/"+route+"/"+margin, func(t *testing.T) {
			markup := `<apex:page showHeader="false" sidebar="false" standardStylesheets="false" renderAs="pdf" applyHtmlTag="false" applyBodyTag="false"><html><head><style type="text/css">@page{size:landscape;margin:` + margin + `pt}</style></head><body><h1>Invoice</h1></body></html></apex:page>`
			root := makePageReferenceContentProject(t, markup)
			writePageRenderTestFile(t, filepath.Join(root, "force-app/main/default/pages/Invoice.page-meta.xml"),
				"<ApexPage><apiVersion>"+api+"</apiVersion><label>Invoice</label></ApexPage>")
			machine := compileContentProject(t, root)
			visualforce.SetVMRenderEnvironment(machine, mustLoadProject(t, root))
			t.Cleanup(func() { visualforce.ClearVMRenderEnvironment(machine) })
			if route == "istest" {
				machine.EnableTestContext()
			}
			program, err := vm.CompileAnonymousWithOptions("Blob pdf = Page.Invoice.getContentAsPDF();", vm.CompileOptions{APIVersion: api})
			if err != nil {
				t.Fatal(err)
			}
			result, err := machine.Execute(program)
			if row[3] != "pdf" {
				var fault *vm.RuntimeError
				if !errors.As(err, &fault) || "System."+strings.TrimPrefix(fault.Type, "System.")+"|"+fault.ExceptionMessage() != row[3] {
					t.Fatalf("got %v, native %s", err, row[3])
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			pdf := []byte(result.Vars["pdf"].Fields["value"].Text)
			streams := pagePDFStreams(t, pdf)
			count := bytes.Count(pdf, []byte("/Type/Page/"))
			if strconv.Itoa(count) != row[4] || len(streams) != count {
				t.Fatalf("got %d pages, %d streams, native %s pages", count, len(streams), row[4])
			}
			clip := map[string]string{"280": "280.01 331.99 m", "296": "295.99 316.01 m"}[margin]
			var painted, baselines []string
			for i, stream := range streams {
				if !strings.Contains(stream, clip) {
					t.Errorf("page %d omitted the %s pt clip", i+1, margin)
				}
				if strings.Contains(stream, "(Invoice)Tj") {
					m := heading.FindStringSubmatch(stream)
					if m == nil {
						t.Fatalf("missing full-size heading on page %d", i+1)
					}
					painted = append(painted, strconv.Itoa(i+1))
					baselines = append(baselines, m[1])
				}
			}
			if strings.Join(painted, ",") != row[5] {
				t.Errorf("heading painted on %v, native %s", painted, row[5])
			}
			if row[6] != "-" && strings.Join(baselines, ",") != row[6] {
				t.Errorf("heading baselines %v, native %s", baselines, row[6])
			}
		})
	}
}

func TestPageReferencePDFDoesNotClipInvoiceText(t *testing.T) {
	raw, err := os.ReadFile("testdata/pdf_text_layout/visualforce_invoice/org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	rows := strings.Split(strings.TrimSpace(string(raw)), "\n")[1:]
	if len(rows) != 22 {
		t.Fatalf("expected 22 native invoice captures, got %d", len(rows))
	}
	words := strings.Repeat("m", 26) + " " + strings.Repeat("m", 30)
	wordDraw := regexp.MustCompile(`/F(\d+) 12 Tf\n1 0 0 1 [0-9.]+ [0-9.]+ Tm\n\(([m ]+)\)Tj`)
	for _, line := range rows {
		row := strings.Split(line, "\t")
		api, route, shape, margin, family := row[0], row[1], row[2], row[3], row[4]
		t.Run(strings.Join(row[:5], "/"), func(t *testing.T) {
			page, call, _ := strings.Cut(route, ".")
			renderAs := ""
			if page == "pdfPage" {
				renderAs = ` renderAs="pdf"`
			}
			body := `<p>Invoice Total</p><p style="font-family:` + family + `">` + words + `</p>`
			if shape == "twins" {
				body = `<p>one</p>` + body + `<div style="page-break-before:always"></div><p>two</p><select><option>United States</option><option>Canada</option></select>`
			}
			markup := `<apex:page` + renderAs + `><style>@page{margin:` + margin + `pt}</style>` + body + `</apex:page>`
			root := makePageReferenceContentProject(t, markup)
			writePageRenderTestFile(t, filepath.Join(root, "force-app/main/default/pages/Invoice.page-meta.xml"),
				"<ApexPage><apiVersion>"+api+"</apiVersion><label>Invoice</label></ApexPage>")
			machine := compileContentProject(t, root)
			visualforce.SetVMRenderEnvironment(machine, mustLoadProject(t, root))
			t.Cleanup(func() { visualforce.ClearVMRenderEnvironment(machine) })
			program, err := vm.CompileAnonymousWithOptions("Blob pdf = Page.Invoice."+call+"();", vm.CompileOptions{APIVersion: api})
			if err != nil {
				t.Fatal(err)
			}
			result, err := machine.Execute(program)
			if err != nil {
				t.Fatal(err)
			}
			pdf := result.Vars["pdf"].Fields["value"].Text
			streams := pagePDFStreams(t, []byte(pdf))
			if strconv.Itoa(len(streams)) != row[5] {
				t.Fatalf("got %d page streams, native %s", len(streams), row[5])
			}
			if !strings.Contains(streams[0], row[6]+" m") || !strings.Contains(streams[0], "(Invoice Total)Tj") {
				t.Fatalf("missing native clip or invoice text on page 1: %q", streams[0])
			}
			if !strings.Contains(streams[0], "(@page{margin:"+margin+"pt})Tj") {
				t.Errorf("missing literal invoice stylesheet on page 1: %q", streams[0])
			}
			if shape == "twins" {
				if !strings.Contains(streams[0], "(one)Tj") || !strings.Contains(streams[1], "(two)Tj") {
					t.Fatal("missing text on either side of the page break")
				}
				optionDraw := regexp.MustCompile(`1 0 0 1 ([0-9.]+) ([0-9.]+) Tm\n\((United States|Canada)\)Tj`)
				options := optionDraw.FindAllStringSubmatch(streams[1], -1)
				if len(options) != 2 || options[0][3] != "United States" || options[1][3] != "Canada" || options[0][2] != options[1][2] {
					t.Fatalf("expected both option labels at one baseline on page 2: %q", streams[1])
				}
				firstX, _ := strconv.ParseFloat(options[0][1], 64)
				secondX, _ := strconv.ParseFloat(options[1][1], 64)
				// At 12 pt in Times-Roman the label spans 64.332 pt and a space spans 3 pt.
				if secondX-firstX < 67.33 {
					t.Errorf("option origins %.2f and %.2f leave less than a space", firstX, secondX)
				}
			}
			var draws []string
			for _, match := range wordDraw.FindAllStringSubmatch(streams[0], -1) {
				draws = append(draws, match[2])
				resource := regexp.MustCompile(`/F` + match[1] + ` (\d+) 0 R`).FindStringSubmatch(pdf)
				if resource == nil || !regexp.MustCompile(`(?m)^`+resource[1]+` 0 obj[^\n]*?/BaseFont/`+row[7]+`/`).MatchString(pdf) {
					t.Errorf("word run uses F%s, expected %s", match[1], row[7])
				}
			}
			if strings.Join(draws, "|") != row[8] {
				t.Errorf("word draws %q, native %s", draws, row[8])
			}
		})
	}
}

func TestPageReferencePDFDateMergesKeepVariablesAndAttributes(t *testing.T) {
	for _, route := range []struct{ name, renderAs, call string }{
		{"declared", ` renderAs="pdf"`, "getContent"},
		{"forced", "", "getContentAsPDF"},
	} {
		t.Run(route.name, func(t *testing.T) {
			root := makePageReferenceContentProject(t, `<apex:page controller="InvoiceController"`+route.renderAs+`>
				<apex:variable var="dayKey" value="day:{!invoiceDate}"/>
				<apex:outputPanel rendered="{!dayKey == 'day:2025-02-03'}">Invoice line</apex:outputPanel>
				<time datetime="{!invoiceDate}">{!invoiceDate}</time>
				<apex:outputText value="Posted {!invoiceTime} for {!invoiceDate}."/>
			</apex:page>`)
			source := filepath.Join(root, "force-app/main/default")
			writePageRenderTestFile(t, filepath.Join(source, "pages/Invoice.page-meta.xml"), `<ApexPage xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>67.0</apiVersion><label>Invoice</label></ApexPage>`)
			writePageRenderTestFile(t, filepath.Join(source, "classes/InvoiceController.cls"), `public class InvoiceController {
				public Date getInvoiceDate() { return Date.newInstance(2025, 2, 3); }
				public Datetime getInvoiceTime() { return Datetime.newInstanceGMT(2025, 2, 3, 12, 34, 56); }
			}`)
			writePageRenderTestFile(t, filepath.Join(source, "classes/InvoiceController.cls-meta.xml"), `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>67.0</apiVersion><status>Active</status></ApexClass>`)
			p := mustLoadProject(t, root)
			sch, err := schema.LoadProject(p)
			if err != nil {
				t.Fatal(err)
			}
			machine := vm.New(nil)
			if err := apextest.RegisterProjectRuntimeForRequest(machine, typesys.Build(p, sch)); err != nil {
				t.Fatal(err)
			}
			visualforce.SetVMRenderEnvironment(machine, p)
			t.Cleanup(func() { visualforce.ClearVMRenderEnvironment(machine) })
			recorder := &recordingPDFRenderer{pdf: []byte("%PDF-1.4")}
			t.Cleanup(visualforce.SetPDFRendererForTest(recorder))

			program, err := vm.CompileAnonymousWithOptions(
				"Blob pdf = Page.Invoice."+route.call+"(); System.assertEquals('%PDF-1.4', pdf.toString());",
				vm.CompileOptions{APIVersion: "67.0"},
			)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := machine.Execute(program); err != nil {
				t.Fatal(err)
			}
			for _, want := range []string{
				"Invoice line",
				`datetime="2025-02-03"`,
				">Mon Feb 03 00:00:00 GMT 2025</time>",
				"Posted Mon Feb 03 12:34:56 GMT 2025 for Mon Feb 03 00:00:00 GMT 2025.",
			} {
				if !strings.Contains(recorder.html, want) {
					_, body, _ := strings.Cut(recorder.html, "<body>")
					body, _, _ = strings.Cut(body, "<input")
					t.Errorf("PDF renderer HTML omitted %q in %q", want, body)
				}
			}
		})
	}
}

type recordingPDFRenderer struct {
	html    string
	baseURL string
	pdf     []byte
}

func (r *recordingPDFRenderer) RenderPDF(ctx context.Context, html string, baseURL string) ([]byte, error) {
	r.html = html
	r.baseURL = baseURL
	return r.pdf, nil
}

func makePageReferenceContentProject(t *testing.T, pageMarkup string) string {
	t.Helper()
	root := t.TempDir()
	writePageRenderTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}]}`)
	writePageRenderTestFile(t, filepath.Join(root, "force-app/main/default/pages/Invoice.page"), pageMarkup)
	return root
}

func compileContentProject(t *testing.T, root string) *vm.VM {
	t.Helper()
	machine := vm.New(nil)
	// Register render metadata without requiring hosted deployment dependencies.
	// Source admission is covered by the separate Salesforce conformance tests.
	idx, err := visualforce.LoadProjectForRender(mustLoadProject(t, root))
	if err != nil {
		t.Fatal(err)
	}
	for _, page := range idx.Pages {
		machine.RegisterPageReference(page.Name)
	}
	return machine
}

func mustLoadProject(t *testing.T, root string) project.Project {
	t.Helper()
	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func writePageRenderTestFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestTextPDFDrawingMatchesNativeSample(t *testing.T) {
	for _, tc := range []struct{ sample, input string }{
		{"sample62.0_SAMPLE_PLAIN.pdf", "Hello PDF world"},
		{"sample62.0_TEST.pdf", "<html><body><p>Hello PDF world</p></body></html>"},
	} {
		t.Run(tc.sample, func(t *testing.T) {
			native, err := os.ReadFile("../apextest/testdata/conformance/blob_pdf_rendering/" + tc.sample)
			if err != nil {
				t.Fatal(err)
			}
			pdf := vm.SavedBlobPDFForTest(t, "62.0", time.Unix(0, 0), "return Blob.toPdf('"+tc.input+"');")
			got, want := pagePDFStreamText(t, pdf), pagePDFStreamText(t, native)
			if want == "" || got != want {
				t.Fatalf("page stream differs: got %q, want %q", got, want)
			}
			gotStreams := pagePDFCompressedStreams(t, pdf)
			wantStreams := pagePDFCompressedStreams(t, native)
			if len(wantStreams) == 0 || !slices.EqualFunc(gotStreams, wantStreams, bytes.Equal) {
				t.Fatal("compressed page streams differ from the native sample")
			}
			headers := regexp.MustCompile(`(?m)^\d+ 0 obj *<<`)
			gotHeaders, wantHeaders := headers.FindAllString(string(pdf), -1), headers.FindAllString(string(native), -1)
			if len(wantHeaders) == 0 || !slices.Equal(gotHeaders, wantHeaders) {
				t.Fatalf("object headers differ: got %q, want %q", gotHeaders, wantHeaders)
			}
		})
	}
}

func pagePDFCompressedStreams(t *testing.T, data []byte) [][]byte {
	t.Helper()
	var streams [][]byte
	for _, m := range regexp.MustCompile(`/Length (\d+)>>stream\n`).FindAllSubmatchIndex(data, -1) {
		n, err := strconv.Atoi(string(data[m[2]:m[3]]))
		if err != nil || n > len(data)-m[1] {
			t.Fatal("invalid PDF stream length")
		}
		streams = append(streams, data[m[1]:m[1]+n])
	}
	return streams
}

func pagePDFStreamText(t *testing.T, data []byte) string {
	t.Helper()
	return strings.Join(pagePDFStreams(t, data), "")
}

func pagePDFStreams(t *testing.T, data []byte) []string {
	t.Helper()
	compressed := pagePDFCompressedStreams(t, data)
	streams := make([]string, 0, len(compressed))
	for _, stream := range compressed {
		r, err := zlib.NewReader(bytes.NewReader(stream))
		if err != nil {
			t.Fatal(err)
		}
		content, err := io.ReadAll(r)
		r.Close()
		if err != nil {
			t.Fatal(err)
		}
		streams = append(streams, string(content))
	}
	return streams
}

func TestPageReferenceContentTestContextRoutes(t *testing.T) {
	for _, method := range []string{"getContent", "getContentAsPDF"} {
		for route, receiver := range map[string]string{
			"constructor":   "new PageReference('/apex/Invoice')",
			"page_constant": "Page.Invoice",
		} {
			t.Run("test_context/"+method+"/"+route, func(t *testing.T) {
				root := makePageReferenceContentProject(t, `<apex:page><h1>Invoice Total</h1></apex:page>`)
				machine := compileContentProject(t, root)
				machine.EnableTestContext()
				visualforce.SetVMRenderEnvironment(machine, mustLoadProject(t, root))
				t.Cleanup(func() { visualforce.ClearVMRenderEnvironment(machine) })
				program, err := vm.CompileAnonymous(receiver + "." + method + "();")
				if err != nil {
					t.Fatal(err)
				}
				_, err = machine.Execute(program)
				var runtimeErr *vm.RuntimeError
				if !errors.As(err, &runtimeErr) || strings.TrimPrefix(runtimeErr.Type, "System.") != "VisualforceException" || runtimeErr.ExceptionMessage() != "Methods defined as TestMethod do not support getContent call" {
					t.Fatalf("route %s.%s: got %v, want native VisualforceException", route, method, err)
				}
			})
		}
	}
}

func TestPageReferenceContentAnonymousLocalRoutes(t *testing.T) {
	for _, method := range []string{"getContent", "getContentAsPDF"} {
		for route, receiver := range map[string]string{
			"constructor":   "new PageReference('/apex/Invoice')",
			"page_constant": "Page.Invoice",
		} {
			t.Run("anonymous_local/"+method+"/"+route, func(t *testing.T) {
				root := makePageReferenceContentProject(t, `<apex:page><h1>Invoice Total</h1></apex:page>`)
				machine := compileContentProject(t, root)
				visualforce.SetVMRenderEnvironment(machine, mustLoadProject(t, root))
				t.Cleanup(func() { visualforce.ClearVMRenderEnvironment(machine) })
				program, err := vm.CompileAnonymous("Blob body = " + receiver + "." + method + "(); System.assert(body.size() > 0);")
				if err != nil {
					t.Fatal(err)
				}
				if _, err := machine.Execute(program); err != nil {
					t.Fatal(err)
				}
			})
		}
	}
}

func TestPageReferenceContentTestRejectionPreservesCurrentPageContext(t *testing.T) {
	for _, method := range []string{"getContent", "getContentAsPDF"} {
		t.Run("test_context/"+method+"/current_page", func(t *testing.T) {
			machine := vm.New(nil)
			machine.EnableTestContext()
			program, err := vm.CompileAnonymous(`
Test.setCurrentPage(new PageReference('/apex/Outer?mode=edit'));
Boolean caught = false;
try {
    new PageReference('/apex/Inner').` + method + `();
} catch (VisualforceException e) {
    caught = true;
    System.assertEquals('Methods defined as TestMethod do not support getContent call', e.getMessage());
}
System.assertEquals(true, caught);
System.assertEquals('/apex/Outer?mode=edit', ApexPages.currentPage().getUrl());
System.assertEquals('edit', ApexPages.currentPage().getParameters().get('mode'));
`)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := machine.Execute(program); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestPageReferencePDFWrapsAdjacentLabels(t *testing.T) {
	label := strings.Repeat("A", 55)
	draw := regexp.MustCompile(`1 0 0 1 ([0-9.]+) ([0-9.]+) Tm\n\(([^)]*)\)Tj`)
	for name, body := range map[string]string{
		"options":    "<select><option>" + label + "</option><option>" + label + "</option></select>",
		"selectList": "<apex:selectList><apex:selectOption itemLabel='" + label + "'/><apex:selectOption itemLabel='" + label + "'/></apex:selectList>",
		"stylesheet": "<style>@page{margin:36pt}</style><span>" + label + "</span>",
	} {
		t.Run(name, func(t *testing.T) {
			root := makePageReferenceContentProject(t, "<apex:page>"+body+"</apex:page>")
			machine := compileContentProject(t, root)
			visualforce.SetVMRenderEnvironment(machine, mustLoadProject(t, root))
			t.Cleanup(func() { visualforce.ClearVMRenderEnvironment(machine) })
			program, err := vm.CompileAnonymousWithOptions("Blob pdf = Page.Invoice.getContentAsPDF();", vm.CompileOptions{APIVersion: "67.0"})
			if err != nil {
				t.Fatal(err)
			}
			result, err := machine.Execute(program)
			if err != nil {
				t.Fatal(err)
			}
			stream := pagePDFStreamText(t, []byte(result.Vars["pdf"].Fields["value"].Text))
			m := draw.FindAllStringSubmatch(stream, -1)
			first := label
			if name == "stylesheet" {
				first = "@page{margin:36pt}"
			}
			if len(m) != 2 || m[0][3] != first || m[1][3] != label || m[0][1] != "42" || m[1][1] != "42" || m[0][2] == m[1][2] {
				t.Fatalf("expected two complete draws on separate lines at 42 pt, got %q", m)
			}
		})
	}
}
