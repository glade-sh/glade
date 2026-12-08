package vm_test

import (
	"bytes"
	"compress/zlib"
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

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
	for _, api := range []string{"50.0", "59.0", "62.0", "67.0"} {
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
	if !strings.Contains(pagePDFStreamText(t, []byte(pdf)), "(Invoice Total)Tj") {
		t.Fatal("PDF omitted Invoice Total page text")
	}
	if !strings.HasPrefix(pdf, "%PDF-1.4") || !strings.Contains(pdf, "/BaseFont/Times-Roman") || !strings.Contains(pdf, "/Filter/FlateDecode") {
		t.Fatalf("pdf blob = %q", pdf[:min(len(pdf), 80)])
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

func pagePDFStreamText(t *testing.T, data []byte) string {
	t.Helper()
	var text strings.Builder
	for _, m := range regexp.MustCompile(`/Length (\d+)>>stream\n`).FindAllSubmatchIndex(data, -1) {
		n, err := strconv.Atoi(string(data[m[2]:m[3]]))
		if err != nil || n > len(data)-m[1] {
			t.Fatal("invalid PDF stream length")
		}
		r, err := zlib.NewReader(bytes.NewReader(data[m[1] : m[1]+n]))
		if err != nil {
			t.Fatal(err)
		}
		content, err := io.ReadAll(r)
		r.Close()
		if err != nil {
			t.Fatal(err)
		}
		text.Write(content)
	}
	return text.String()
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
