package visualforce

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/storage"
)

func TestLoadProjectIndexesPagesAndComponents(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}]}`)
	writeFile(t, filepath.Join(root, "force-app/main/default/pages/Edit.page"), `<apex:page controller="EditController" action="{!load}">
  <apex:stylesheet value="{!URLFOR($Resource.SiteAssets, 'site.css')}" />
  <apex:outputText value="{!$Label.EditTitle}" />
  <apex:outputText value="{!$ObjectType.Account.fields.Name.label}" />
  <apex:composition template="{!$Site.Template}" />
</apex:page>`)
	writeFile(t, filepath.Join(root, "force-app/main/default/pages/AccountView.page"), `<apex:page standardController="Account" recordSetVar="accounts" extensions="AccountExt, AuditExt">
  {!$Resource.Logo}
</apex:page>`)
	writeFile(t, filepath.Join(root, "force-app/main/default/pages/zpkg__Order.page"), `<apex:page standardController="zpkg__Order__c" />`)
	writeFile(t, filepath.Join(root, "force-app/main/default/components/Picker.component"), `<apex:component controller="PickerController">
  <apex:attribute name="value" type="String" assignTo="{!selectedValue}" required="true" description="Selected value"/>
  {!$Label.PickerHelp}
</apex:component>`)

	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	idx, err := LoadProject(p)
	if err != nil {
		t.Fatal(err)
	}

	if len(idx.Pages) != 3 || len(idx.Components) != 1 {
		t.Fatalf("unexpected visualforce inventory: %#v", idx)
	}
	edit, ok := idx.Page("Page.Edit")
	if !ok || edit.Controller != "EditController" || edit.Action != "{!load}" {
		t.Fatalf("controller page lookup = %#v, %v", edit, ok)
	}
	if ref, ok := idx.PageReference("Page.Edit"); !ok || ref.Name != "Edit" {
		t.Fatalf("page reference lookup = %#v, %v", ref, ok)
	}
	if ref, ok := idx.PageReference("Page.pkg__Edit"); !ok || ref.Name != "Edit" {
		t.Fatalf("namespaced page reference lookup = %#v, %v", ref, ok)
	}
	if ref, ok := idx.PageFile(filepath.Join(root, "force-app/main/default/pages/Edit.page")); !ok || ref.Name != "Edit" {
		t.Fatalf("page file lookup = %#v, %v", ref, ok)
	}
	if !idx.HasPageReference("Page.Edit") || idx.HasPageReference("Page.Missing") {
		t.Fatalf("page readiness lookup failed: %#v", idx.pagesByName)
	}
	if !hasMerge(edit.MergeReferences, "URLFOR", "$Resource", "SiteAssets") {
		t.Fatalf("missing URLFOR resource ref: %#v", edit.MergeReferences)
	}
	if !hasMerge(edit.MergeReferences, "Label", "$Label", "EditTitle") {
		t.Fatalf("missing label ref: %#v", edit.MergeReferences)
	}
	if !hasMerge(edit.MergeReferences, "ObjectType", "$ObjectType", "Account.fields.Name.label") {
		t.Fatalf("missing object type ref: %#v", edit.MergeReferences)
	}
	if !hasMerge(edit.MergeReferences, "Site", "$Site", "Template") {
		t.Fatalf("missing site ref: %#v", edit.MergeReferences)
	}

	account, ok := idx.Page("AccountView")
	if !ok || account.StandardController != "Account" || account.RecordSetVar != "accounts" || len(account.Extensions) != 2 || account.Extensions[0] != "AccountExt" || account.Extensions[1] != "AuditExt" {
		t.Fatalf("standard controller page = %#v, %v", account, ok)
	}
	if !hasMerge(account.MergeReferences, "StaticResource", "$Resource", "Logo") {
		t.Fatalf("missing direct resource ref: %#v", account.MergeReferences)
	}

	namespaced, ok := idx.PageReference("Page.zpkg__Order")
	if !ok || namespaced.Name != "zpkg__Order" {
		t.Fatalf("managed page lookup = %#v, %v", namespaced, ok)
	}

	component, ok := idx.Component("picker")
	if !ok || component.Controller != "PickerController" || len(component.Attributes) != 1 {
		t.Fatalf("component lookup = %#v, %v", component, ok)
	}
	attribute := component.Attributes[0]
	if attribute.Name != "value" || attribute.Type != "String" || attribute.AssignTo != "{!selectedValue}" || attribute.Required != "true" {
		t.Fatalf("component attribute = %#v", attribute)
	}
	if !hasMerge(attribute.MergeReferences, "ControllerExpression", "", "selectedValue") {
		t.Fatalf("missing assignTo ref: %#v", attribute.MergeReferences)
	}
	if !hasMerge(component.MergeReferences, "Label", "$Label", "PickerHelp") {
		t.Fatalf("missing component label ref: %#v", component.MergeReferences)
	}
}

func TestLoadProjectUsesVisualforceSidecarVersionAndProjectFallback(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"65.0"}`)
	pagePath := filepath.Join(root, "force-app/main/default/pages/Legacy52.page")
	componentPath := filepath.Join(root, "force-app/main/default/components/LegacyComponent.component")
	fallbackPath := filepath.Join(root, "force-app/main/default/pages/ProjectFallback.page")
	admittedPath := filepath.Join(root, "force-app/main/default/pages/Admitted68.page")
	writeFile(t, pagePath, `<apex:page/>`)
	// meta_page_api61 accepts the numeric sidecar version at API 59 and 67.
	writeFile(t, pagePath+"-meta.xml", `<ApexPage><apiVersion>61.0</apiVersion></ApexPage>`)
	writeFile(t, componentPath, `<apex:component/>`)
	writeFile(t, componentPath+"-meta.xml", `<ApexComponent><apiVersion>62.0</apiVersion></ApexComponent>`)
	writeFile(t, fallbackPath, `<apex:page/>`)
	writeFile(t, admittedPath, `<apex:page/>`)
	writeFile(t, admittedPath+"-meta.xml", `<ApexPage><apiVersion>68.0</apiVersion></ApexPage>`)

	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	idx, err := LoadProject(p)
	if err != nil {
		t.Fatal(err)
	}
	page, ok := idx.Page("Legacy52")
	if !ok || page.APIVersion != "61.0" {
		t.Fatalf("sidecar page = %#v, %v; want API 61.0", page, ok)
	}
	component, ok := idx.Component("LegacyComponent")
	if !ok || component.APIVersion != "62.0" {
		t.Fatalf("sidecar component = %#v, %v; want API 62.0", component, ok)
	}
	fallback, ok := idx.Page("ProjectFallback")
	if !ok || fallback.APIVersion != "65.0" {
		t.Fatalf("fallback page = %#v, %v; want project API 65.0", fallback, ok)
	}
	// PreserveSource admits any whole major up to 68. The 69.0/67.1
	// rejection is pinned separately; this row holds the upper edge of the
	// admitted band, which no other test covers.
	admitted, ok := idx.Page("Admitted68")
	if !ok || admitted.APIVersion != "68.0" {
		t.Fatalf("admitted edge page = %#v, %v; want API 68.0", admitted, ok)
	}
}

func TestLoadProjectRejectsInvalidVisualforceSidecarVersion(t *testing.T) {
	for _, raw := range []string{"67.1", "69.0", "not-a-version"} {
		t.Run(raw, func(t *testing.T) {
			root := t.TempDir()
			path := filepath.Join(root, "force-app/main/default/pages/Probe.page")
			writeFile(t, path, `<apex:page/>`)
			writeFile(t, path+"-meta.xml", `<ApexPage><apiVersion>`+raw+`</apiVersion></ApexPage>`)

			_, err := LoadProject(project.Project{
				Root:                 root,
				SourceAPIVersion:     "65.0",
				VisualforcePageFiles: []string{path},
			})
			want := "unsupported Visualforce source API version"
			if raw == "not-a-version" {
				// Native meta_page_version_nonnumeric/meta_component_version_nonnumeric
				// uses the xsd:double diagnostic for a nonnumeric sidecar value.
				want = "Error parsing file: '" + raw + "' is not valid for the type xsd:double"
			}
			if err == nil || !strings.Contains(err.Error(), want) {
				t.Fatalf("LoadProject error = %v, want invalid sidecar version", err)
			}
		})
	}
}

func TestLoadProjectIndexesMetadataOnlyPages(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}]}`)
	writeFile(t, filepath.Join(root, "force-app/main/default/pages/MetadataOnly.page-meta.xml"), `<ApexPage>
  <label>Metadata Only</label>
</ApexPage>`)

	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	idx, err := LoadProject(p)
	if err != nil {
		t.Fatal(err)
	}
	page, ok := idx.PageReference("Page.MetadataOnly")
	if !ok || page.Name != "MetadataOnly" || page.File == "" {
		t.Fatalf("metadata-only page lookup = %#v, %v", page, ok)
	}
}

func TestVisualforceParsesStandardControllerRecordSetVar(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "force-app/main/default/pages/Accounts.page")
	writeFile(t, path, `<apex:page standardController="Account" recordSetVar="accounts" />`)

	page, err := ParsePageFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if page.StandardController != "Account" || page.RecordSetVar != "accounts" {
		t.Fatalf("page = %#v", page)
	}
}

func TestParsePageToleratesGreaterThanInQuotedAttribute(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "force-app/main/default/pages/Filtered.page")
	writeFile(t, path, `<apex:page controller="FilterController" action="{!amount > 0}">
  <apex:outputText rendered="{!amount > 10}" value="{!$Label.Filtered}" />
</apex:page>`)

	page, err := ParsePageFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if page.Controller != "FilterController" || page.Action != "{!amount > 0}" {
		t.Fatalf("page metadata = %#v", page)
	}
	if !hasMerge(page.MergeReferences, "Label", "$Label", "Filtered") {
		t.Fatalf("missing label merge reference: %#v", page.MergeReferences)
	}
}

func TestLenientPageParseIgnoresControllerInCDATAAndProcessingInstruction(t *testing.T) {
	for _, tc := range []struct {
		name, body string
	}{
		{"CDATA", `<![CDATA[> <apex:page controller="Ghost"/>]]>`},
		{"processing instruction", `<?probe > <apex:page controller="Ghost"/> ?>`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "Probe.page")
			writeFile(t, path, "<apex:page>"+tc.body+"</apex:page>")
			page, err := parsePageFileLenient(path, "")
			if err != nil {
				t.Fatal(err)
			}
			if page.Controller != "" {
				t.Errorf("page controller = %q, want empty", page.Controller)
			}
		})
	}
}

func TestParseComponentKeepsAttributeAfterMarkupComment(t *testing.T) {
	for _, delimiter := range []string{"<?", "<![CDATA["} {
		t.Run(delimiter, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "Probe.component")
			writeFile(t, path, `<apex:component><!-- text > `+delimiter+` --><apex:attribute name="value" type="String" description="Probe attribute"/></apex:component>`)
			component, err := ParseComponentFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if len(component.Attributes) != 1 || component.Attributes[0].Name != "value" || component.Attributes[0].Type != "String" {
				t.Fatalf("component attributes = %#v, want one String attribute named value", component.Attributes)
			}
		})
	}
}

func TestParseComponentKeepsRequiredAttributeAfterScript(t *testing.T) {
	path := filepath.Join(t.TempDir(), "Probe.component")
	writeFile(t, path, `<apex:component><script type="text/plain"><?php></script>
		<apex:attribute name="value" type="Integer" required="true" description="Probe attribute"/>
	</apex:component>`)

	component, err := ParseComponentFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(component.Attributes) != 1 || component.Attributes[0].Name != "value" ||
		component.Attributes[0].Type != "Integer" || component.Attributes[0].Required != "true" {
		t.Fatalf("component attributes = %#v, want one required Integer attribute named value", component.Attributes)
	}
}

func TestExtractMergeReferences(t *testing.T) {
	refs := ExtractMergeReferences(`{!URLFOR($Resource.Bundle, 'x.css')} {!$Site.BaseUrl}`)
	if len(refs) != 2 {
		t.Fatalf("refs = %#v", refs)
	}
	if !hasMerge(refs, "URLFOR", "$Resource", "Bundle") || !hasMerge(refs, "Site", "$Site", "BaseUrl") {
		t.Fatalf("classified refs = %#v", refs)
	}
}

func TestLoadProjectBestEffortKeepsLenientMarkup(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "force-app/main/default/pages/Good.page"), `<apex:page controller="GoodController" />`)
	writeFile(t, filepath.Join(root, "force-app/main/default/pages/Broken.page"), `<apex:page><apex:outputText>`)
	writeFile(t, filepath.Join(root, "force-app/main/default/components/Good.component"), `<apex:component>
  <apex:attribute name="actSupAction" type="ApexPages.Action" />
</apex:component>`)

	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	// Native root_page_unclosed_html rejects malformed markup on the strict
	// source path; this fixture checks the explicitly lenient indexing API.
	idx := LoadProjectBestEffort(p)
	if _, ok := idx.Page("Good"); !ok {
		t.Fatalf("best-effort index missed lenient page: %#v", idx)
	}
	if _, ok := idx.Page("Broken"); !ok {
		t.Fatalf("best-effort index missed XML-hostile page: %#v", idx)
	}
	component, ok := idx.Component("Good")
	if !ok || len(component.Attributes) != 1 || component.Attributes[0].Name != "actSupAction" {
		t.Fatalf("best-effort index missed parseable component: %#v", idx)
	}
}

func TestParseComponentToleratesVisualforceMarkupThatIsNotStrictXML(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "BulkBilling.component")
	writeFile(t, path, `<apex:component controller="BulkBillingController">
  <apex:attribute name="cancelAction" type="ApexPages.Action" required="true"
    description="The action to execute." />
  <apex:commandButton action="{!cancelAction}" />
  <div>{!IF(ISBLANK(city), '', city & ',')}</div>
  <h1>{!c.Subheader}&nbsp;</h1>
  <script>
    if (event.status && event.result != null) {
      poll();
    }
  </script>
</apex:component>`)

	component, err := ParseComponentFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if component.Controller != "BulkBillingController" || len(component.Attributes) != 1 {
		t.Fatalf("component metadata = %#v", component)
	}
	if component.Attributes[0].Name != "cancelAction" || component.Attributes[0].Type != "ApexPages.Action" {
		t.Fatalf("component attribute = %#v", component.Attributes[0])
	}
	if !hasMerge(component.MergeReferences, "ControllerExpression", "", "cancelAction") {
		t.Fatalf("missing action merge reference: %#v", component.MergeReferences)
	}
}

func TestStandardComponentReferenceNamesIncludesLocalTestMetadataShapes(t *testing.T) {
	refs := StandardComponentReferenceNames()
	for _, want := range []string{"pageBlockTable", "commandButton", "includeLightning"} {
		if !hasString(refs, want) {
			t.Fatalf("standard component reference %q missing from %#v", want, refs)
		}
	}
}

func TestResolveResourceURL(t *testing.T) {
	registry := storage.MetadataRegistry{
		StaticResources: []storage.StaticResourceMetadata{{Name: "Bundle", URL: "/resource/Bundle"}},
		ContentAssets:   []storage.ContentAssetMetadata{{Name: "Logo", URL: "/sfc/servlet.shepherd/version/download/Logo"}},
	}
	if got, ok := ResolveResourceURL(registry, `URLFOR($Resource.Bundle, 'x.css')`); !ok || got != "/resource/Bundle/x.css" {
		t.Fatalf("URLFOR = %q, %v", got, ok)
	}
	if got, ok := ResolveResourceURL(registry, `$Resource.Logo`); !ok || got != "/sfc/servlet.shepherd/version/download/Logo" {
		t.Fatalf("$Resource = %q, %v", got, ok)
	}
}

func hasMerge(refs []MergeReference, kind, root, name string) bool {
	for _, ref := range refs {
		if ref.Kind == kind && ref.Root == root && ref.Name == name {
			return true
		}
	}
	return false
}

func hasString(values []string, want string) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}
