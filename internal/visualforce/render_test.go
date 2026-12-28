package visualforce

import (
	"archive/zip"
	"bytes"
	"errors"
	"html"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/vm"
)

func TestRenderRepeatResolvesIndexedCustomLabels(t *testing.T) {
	tree, err := ParseMarkupTree(`<apex:page><apex:repeat value="{!names}" var="name">[{!$Label[name]}]</apex:repeat></apex:page>`)
	if err != nil {
		t.Fatal(err)
	}
	machine := testRunner(t)
	machine.Org.Metadata.Labels = []storage.LabelMetadata{
		{Name: "Greeting", Value: "Hello"},
		{Name: "Farewell", Value: "Goodbye"},
	}
	controller := vm.Object("Controller")
	controller.Fields["names"] = vmList("Greeting", "Farewell")
	ctx := RenderContext{
		VM:         machine,
		PageName:   "Labels",
		Expression: &ExpressionContext{VM: machine, Controller: controller},
		Scope:      NewScopeStack(),
	}
	rendered, err := RenderMarkupTree(tree, &ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered, "[Hello][Goodbye]") {
		t.Fatalf("repeat did not render both label values in order: %q", rendered)
	}
}

func TestRenderMarkupTreeRendersOutputTextAndOutputField(t *testing.T) {
	markup := `<apex:page><apex:outputText value="{!greeting}" /><apex:outputText value="{!$Label.EditTitle}" /><apex:outputField value="{!account.Name}" /></apex:page>`
	tree, err := ParseMarkupTree(markup)
	if err != nil {
		t.Fatal(err)
	}
	org := storage.NewOrgState()
	org.Metadata.Labels = append(org.Metadata.Labels, storage.LabelMetadata{Name: "EditTitle", Value: "Hello"})
	runner := vm.New(nil)
	runner.Org = &org
	controller := vm.Object("Controller")
	controller.Fields["greeting"] = vm.String("Greetings")
	account := vm.Object("Account")
	account.Fields["Name"] = vm.String("Acme")
	controller.Fields["account"] = account
	ctx := RenderContext{
		VM:         runner,
		PageName:   "Test",
		Expression: &ExpressionContext{VM: runner, Controller: controller},
	}
	rendered, err := RenderMarkupTree(tree, &ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered, "Greetings") {
		t.Fatalf("rendered = %q", rendered)
	}
	if !strings.Contains(rendered, "Hello") {
		t.Fatalf("rendered = %q", rendered)
	}
	if !strings.Contains(rendered, "Acme") {
		t.Fatalf("rendered = %q", rendered)
	}
}

func TestRenderMarkupTreeRendersPagePrimitives(t *testing.T) {
	markup := `<apex:page title="Demo"><apex:form><apex:outputPanel><apex:outputLink value="/next">Next</apex:outputLink></apex:outputPanel></apex:form><apex:pageBlock><apex:pageBlockSection><apex:pageBlockSectionItem><apex:outputText value="{!status}" /></apex:pageBlockSectionItem></apex:pageBlockSection></apex:pageBlock></apex:page>`
	tree, err := ParseMarkupTree(markup)
	if err != nil {
		t.Fatal(err)
	}
	org := storage.NewOrgState()
	runner := vm.New(nil)
	runner.Org = &org
	controller := vm.Object("Controller")
	controller.Fields["status"] = vm.String("ok")
	ctx := RenderContext{
		VM:         runner,
		PageName:   "Demo",
		Expression: &ExpressionContext{VM: runner, Controller: controller},
	}
	rendered, err := RenderMarkupTree(tree, &ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered, "<form") {
		t.Fatalf("rendered = %q", rendered)
	}
	if !strings.Contains(rendered, "<a href=\"/next\">Next</a>") {
		t.Fatalf("rendered = %q", rendered)
	}
	if !strings.Contains(rendered, "bPageBlock") {
		t.Fatalf("rendered = %q", rendered)
	}
}

func TestRenderCommandControlsPostActionExpression(t *testing.T) {
	markup := `<apex:page><apex:form><apex:commandButton value="Save" action="{!save}"/><apex:commandLink value="Cancel" action="{!cancel}"/></apex:form></apex:page>`
	tree, err := ParseMarkupTree(markup)
	if err != nil {
		t.Fatal(err)
	}
	rendered, err := RenderMarkupTree(tree, &RenderContext{PageName: "Edit", Expression: &ExpressionContext{}})
	if err != nil {
		t.Fatal(err)
	}
	rendered = html.UnescapeString(rendered)
	for _, want := range []string{
		`type="hidden" name="__vf_action" value=""`,
		`value="Save"`,
		`elements['__vf_action'].value='{!save}'`,
		`elements['__vf_action'].value='{!cancel}'`,
	} {
		if !strings.Contains(rendered, want) {
			t.Fatalf("rendered missing %q: %s", want, rendered)
		}
	}
	if strings.Contains(rendered, `name="__vf_action" value="Save"`) {
		t.Fatalf("command button posts label as action: %s", rendered)
	}
}

func TestRenderMarkupTreeUsesComponentRegistry(t *testing.T) {
	markup := `<apex:page><apex:facet name="body"><span>facet body</span></apex:facet></apex:page>`
	tree, err := ParseMarkupTree(markup)
	if err != nil {
		t.Fatal(err)
	}
	rendered, err := RenderMarkupTree(tree, &RenderContext{Expression: &ExpressionContext{}})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(strings.ToLower(rendered), "<facet") {
		t.Fatalf("rendered leaked unsupported facet element = %q", rendered)
	}
	if !strings.Contains(rendered, "facet body") {
		t.Fatalf("rendered = %q", rendered)
	}
}

func TestRenderMarkupTreeUsesRegistryForDocumentedNonApexComponents(t *testing.T) {
	markup := `<flow:interview name="demo"/>`
	tree, err := ParseMarkupTree(markup)
	if err != nil {
		t.Fatal(err)
	}
	_, err = RenderMarkupTree(tree, &RenderContext{Expression: &ExpressionContext{}})
	if err == nil || !strings.Contains(err.Error(), "flow:interview") {
		t.Fatalf("err = %v, want flow:interview unsupported diagnostic", err)
	}
}

func TestRenderMarkupTreeHonorsOutputTextEscapeFalse(t *testing.T) {
	markup := `<apex:page><apex:outputText escape="false" value="{!payload}"/></apex:page>`
	tree, err := ParseMarkupTree(markup)
	if err != nil {
		t.Fatal(err)
	}
	controller := vm.Object("Controller")
	controller.Fields["payload"] = vm.String(`<strong>raw</strong>`)
	rendered, err := RenderMarkupTree(tree, &RenderContext{
		Expression: &ExpressionContext{Controller: controller},
	})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered, `<strong>raw</strong>`) {
		t.Fatalf("rendered = %q", rendered)
	}
}

func TestRenderIncludeLightningWithoutBootstrapDoesNotEmitNotice(t *testing.T) {
	markup := `<apex:page><apex:includeLightning/><div id="probeLightning">Lightning Out include</div></apex:page>`
	tree, err := ParseMarkupTree(markup)
	if err != nil {
		t.Fatal(err)
	}
	rendered, err := RenderMarkupTree(tree, &RenderContext{Expression: &ExpressionContext{}})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered, "Lightning Out is not available") {
		t.Fatalf("includeLightning emitted local fallback notice: %s", rendered)
	}
	if !strings.Contains(rendered, "Lightning Out include") {
		t.Fatalf("rendered = %q", rendered)
	}
}

func TestRenderMarkupTreePropagatesVisibleExpressionTemplateErrors(t *testing.T) {
	cases := []struct {
		name   string
		markup string
	}{
		{
			name:   "select list selected value",
			markup: `<apex:page><apex:selectList value="{!$Api.Session_ID}"><apex:selectOption itemValue="A" itemLabel="A"/></apex:selectList></apex:page>`,
		},
		{
			name:   "data table cell value",
			markup: `<apex:page><apex:dataTable value="{!items}" var="item"><apex:column value="{!$Api.Session_ID}"/></apex:dataTable></apex:page>`,
		},
		{
			name:   "page message summary",
			markup: `<apex:page><apex:pageMessage summary="{!$Api.Session_ID}"/></apex:page>`,
		},
		{
			name:   "message summary",
			markup: `<apex:page><apex:message for="field" summary="{!$Api.Session_ID}"/></apex:page>`,
		},
		{
			name:   "image alt text",
			markup: `<apex:page><apex:image value="/resource/logo" alt="{!$Api.Session_ID}"/></apex:page>`,
		},
	}
	controller := vm.Object("Controller")
	controller.Fields["items"] = vmList("first")
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tree, err := ParseMarkupTree(tc.markup)
			if err != nil {
				t.Fatal(err)
			}
			_, err = RenderMarkupTree(tree, &RenderContext{
				Expression: &ExpressionContext{Controller: controller},
			})
			if err == nil || !strings.Contains(err.Error(), "$Api: unsupported Visualforce global") {
				t.Fatalf("err = %v, want unsupported global expression error", err)
			}
		})
	}
}

func TestReadStaticResourceReadsNestedZipResourceEntry(t *testing.T) {
	root := t.TempDir()
	resourcePath := filepath.Join(root, "force-app/main/default/staticresources", "Bundle.resource")
	writeStaticResourceZip(t, resourcePath, map[string]string{
		"css/site.css": "body { color: steelblue; }",
		"img/logo.svg": "<svg></svg>",
	})

	content, filename, err := ReadStaticResource(root, "Bundle", "css/site.css")
	if err != nil {
		t.Fatal(err)
	}
	if string(content) != "body { color: steelblue; }" {
		t.Fatalf("content = %q", content)
	}
	if filename != "css/site.css" {
		t.Fatalf("filename = %q", filename)
	}
}

func TestReadStaticResourceAllowsDeflatedZipMemberAtExpandedSizeLimit(t *testing.T) {
	root := t.TempDir()
	resourcePath := filepath.Join(root, "force-app/main/default/staticresources", "Bundle.resource")
	want := bytes.Repeat([]byte("x"), maxStaticResourceMemberBytes)
	writeStaticResourceZipEntry(t, resourcePath, "asset.bin", want, zip.Deflate)

	content, filename, err := ReadStaticResource(root, "Bundle", "asset.bin")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(content, want) {
		t.Fatalf("content length = %d, want %d", len(content), len(want))
	}
	if filename != "asset.bin" {
		t.Fatalf("filename = %q", filename)
	}
}

func TestReadStaticResourceRejectsZipMemberBeyondExpandedSizeLimit(t *testing.T) {
	root := t.TempDir()
	resourcePath := filepath.Join(root, "force-app/main/default/staticresources", "Bundle.resource")
	writeStaticResourceZipEntry(t, resourcePath, "asset.bin", bytes.Repeat([]byte("x"), maxStaticResourceMemberBytes+1), zip.Store)

	_, _, err := ReadStaticResource(root, "Bundle", "asset.bin")
	if !errors.Is(err, errStaticResourceLimitExceeded) {
		t.Fatalf("err = %v, want static resource limit error", err)
	}
}

func TestReadStaticResourceReadsDirectoryBundleBytes(t *testing.T) {
	root := t.TempDir()
	resourcePath := filepath.Join(root, "force-app/main/default/staticresources", "Bundle", "css", "site.css")
	if err := os.MkdirAll(filepath.Dir(resourcePath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(resourcePath, []byte("body { color: green; }"), 0o644); err != nil {
		t.Fatal(err)
	}

	content, filename, err := ReadStaticResource(root, "Bundle", "css/site.css")
	if err != nil {
		t.Fatal(err)
	}
	if string(content) != "body { color: green; }" {
		t.Fatalf("content = %q", content)
	}
	if filename != "css/site.css" {
		t.Fatalf("filename = %q", filename)
	}
}

func TestReadStaticResourceReadsFlatResourceBytes(t *testing.T) {
	root := t.TempDir()
	resourcePath := filepath.Join(root, "force-app/main/default/staticresources", "Logo.resource")
	if err := os.MkdirAll(filepath.Dir(resourcePath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(resourcePath, []byte("plain bytes"), 0o644); err != nil {
		t.Fatal(err)
	}

	content, filename, err := ReadStaticResource(root, "Logo", "")
	if err != nil {
		t.Fatal(err)
	}
	if string(content) != "plain bytes" {
		t.Fatalf("content = %q", content)
	}
	if filename != "Logo.resource" {
		t.Fatalf("filename = %q", filename)
	}
}

func TestReadStaticResourceReportsMissingZipResourceEntry(t *testing.T) {
	root := t.TempDir()
	resourcePath := filepath.Join(root, "force-app/main/default/staticresources", "Bundle.resource")
	writeStaticResourceZip(t, resourcePath, map[string]string{
		"css/site.css": "body {}",
	})

	_, _, err := ReadStaticResource(root, "Bundle", "css/missing.css")
	if err == nil || !strings.Contains(err.Error(), "css/missing.css") {
		t.Fatalf("err = %v, want missing zip entry name", err)
	}
}

func TestReadStaticResourceRejectsUnsafeZipResourcePath(t *testing.T) {
	root := t.TempDir()
	resourcePath := filepath.Join(root, "force-app/main/default/staticresources", "Bundle.resource")
	writeStaticResourceZip(t, resourcePath, map[string]string{
		"css/site.css": "body {}",
	})

	_, _, err := ReadStaticResource(root, "Bundle", "../outside.css")
	if err == nil || !strings.Contains(err.Error(), "invalid static resource path") {
		t.Fatalf("err = %v, want invalid static resource path", err)
	}
}

func TestReadStaticResourceIgnoresUnsafeZipResourceEntry(t *testing.T) {
	root := t.TempDir()
	resourcePath := filepath.Join(root, "force-app/main/default/staticresources", "Bundle.resource")
	writeStaticResourceZip(t, resourcePath, map[string]string{
		"css/../site.css": "body {}",
	})

	_, _, err := ReadStaticResource(root, "Bundle", "site.css")
	if err == nil || !strings.Contains(err.Error(), "site.css") {
		t.Fatalf("err = %v, want missing zip entry name", err)
	}
}

func TestReadStaticResourceRejectsUnsafeResourceNames(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{"../Bundle", "..", "a/b", `a\\b`, "Bundle\x00evil"} {
		t.Run(name, func(t *testing.T) {
			_, _, err := ReadStaticResource(root, name, "")
			if err == nil || !strings.Contains(err.Error(), "invalid static resource name") {
				t.Fatalf("err = %v, want invalid static resource name", err)
			}
		})
	}
}

func TestReadStaticResourceRejectsDirectoryBundleSymlinkEscape(t *testing.T) {
	root := t.TempDir()
	bundle := filepath.Join(root, "force-app/main/default/staticresources", "Bundle")
	if err := os.MkdirAll(filepath.Join(bundle, "css"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(bundle, "css", "site.css"), []byte("safe bytes"), 0o644); err != nil {
		t.Fatal(err)
	}
	outside := filepath.Join(t.TempDir(), "outside.css")
	if err := os.WriteFile(outside, []byte("outside sentinel"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(bundle, "css", "outside.css")); err != nil {
		t.Fatal(err)
	}

	content, _, err := ReadStaticResource(root, "Bundle", "css/site.css")
	if err != nil {
		t.Fatal(err)
	}
	if string(content) != "safe bytes" {
		t.Fatalf("content = %q", content)
	}
	_, _, err = ReadStaticResource(root, "Bundle", "css/outside.css")
	if err == nil {
		t.Fatal("ReadStaticResource succeeded through bundle symlink")
	}
}

func writeStaticResourceZip(t *testing.T, path string, entries map[string]string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	writer := zip.NewWriter(file)
	for name, content := range entries {
		entry, err := writer.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := entry.Write([]byte(content)); err != nil {
			t.Fatal(err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
}

func writeStaticResourceZipEntry(t *testing.T, path, name string, content []byte, method uint16) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	writer := zip.NewWriter(file)
	entry, err := writer.CreateHeader(&zip.FileHeader{Name: name, Method: method})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := entry.Write(content); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestPackageLabelValidationAndRendering(t *testing.T) {
	machine := testRunner(t)
	machine.Org.Metadata.Labels = []storage.LabelMetadata{{Name: "Greeting", Namespace: "lib", Value: "Hello"}}
	check := expressionValidationContext{registry: machine.Org.Metadata, sourceBindings: true}
	for _, tc := range []struct {
		path  string
		found bool
	}{
		{"$Label.lib.Greeting", true}, {"$Label.Greeting", false}, {"$Label.c.Greeting", false}, {"$Label.other.Greeting", false},
	} {
		parts := strings.Split(tc.path, ".")
		if _, err := check.identifierType(parts); (err == nil) != tc.found {
			t.Errorf("validate %s: %v", tc.path, err)
		}
		got := resolveLabel(parts, &ExpressionContext{VM: machine})
		if tc.found && got.Text != "Hello" || !tc.found && got.Kind != vm.ValueNull {
			t.Errorf("render %s: %v", tc.path, got)
		}
	}
}
