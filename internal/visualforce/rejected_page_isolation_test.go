package visualforce

import (
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/project"
)

func TestPageSourcePrevalidationKeepsOpaqueMarkup(t *testing.T) {
	t.Run("processing instruction", func(t *testing.T) {
		root := t.TempDir()
		writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"65.0"}`)
		pages := filepath.Join(root, "force-app", "main", "default", "pages")
		writeFile(t, filepath.Join(pages, "Good.page"), `<apex:page>Good page marker</apex:page>`)
		writeFile(t, filepath.Join(pages, "Bad.page"), `<apex:page><?p > <apex:inputText value="literal"/> ?></apex:page>`)
		runAnonymousPageCoverage(t, root, "65.0", `
System.assert(new PageReference('/apex/Good').getContent().toString().contains('Good page marker'));
String observed;
try {
    new PageReference('/apex/Bad').getContent();
} catch (System.VisualforceException e) {
    observed = e.getMessage();
}
System.assertEquals('Page Bad does not exist', observed);
`)
	})
	t.Run("CDATA", func(t *testing.T) {
		root := t.TempDir()
		writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"65.0"}`)
		pages := filepath.Join(root, "force-app", "main", "default", "pages")
		writeFile(t, filepath.Join(pages, "Good.page"), `<apex:page><![CDATA[> <apex:inputText value="literal"/>]]>Good page marker</apex:page>`)
		runAnonymousPageCoverage(t, root, "65.0", `
String body = new PageReference('/apex/Good').getContent().toString();
System.assert(body.contains('Good page marker'));
System.assert(body.contains('<apex:inputText value="literal"/>'));
`)
	})
}

func TestRenderPageExcludesAPIRejectedSiblingFromFlowValidation(t *testing.T) {
	testRejectedSiblingValidation(t, `<flow:interview name="UndeployedFlow"/>`, "")
}

func TestRenderPageExcludesAPIRejectedSiblingFromComponentValidation(t *testing.T) {
	testRejectedSiblingValidation(t, `<c:Widget unknown="x"/>`, `<apex:component/>`)
}

func testRejectedSiblingValidation(t *testing.T, markup, component string) {
	t.Helper()
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"64.0"}`)
	if component != "" {
		writeFile(t, filepath.Join(root, "force-app/main/default/components/Widget.component"), component)
	}
	pages := filepath.Join(root, "force-app", "main", "default", "pages")
	writeFile(t, filepath.Join(pages, "Good.page"), `<apex:page>Good page marker</apex:page>`)
	writeFile(t, filepath.Join(pages, "Bad.page"), `<apex:page><apex:slds lightningStyleMode="SLDS1"/>`+markup+`</apex:page>`)
	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	index, err := LoadProjectForPageRender(p, "Good", true)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := index.Page("Good"); !ok {
		t.Error("Good is missing from the render index")
	}
	if _, ok := index.Page("Bad"); ok {
		t.Error("API-rejected Bad is present in the render index")
	}
}
