package visualforce

import (
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/vm"
)

func TestPageReferenceNativePartialDeployment(t *testing.T) {
	// docs/native-evidence/visualforce-api-floor/org.tsv records both URL
	// requests after Good deployed and Bad's processing instruction rejected.
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"65.0"}`)
	pages := filepath.Join(root, "force-app", "main", "default", "pages")
	writeFile(t, filepath.Join(pages, "Good.page"), `<apex:page>Good page marker</apex:page>`)
	writeFile(t, filepath.Join(pages, "Bad.page"), `<apex:page><?p > <flow:interview/> ?></apex:page>`)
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
}

func TestPageReferenceNativeRootedIncludeVersionBoundary(t *testing.T) {
	// docs/native-evidence/visualforce-api-floor/org.tsv captures the same
	// rooted include following a rejected API 64 child and a valid API 65 child.
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"65.0"}`)
	pages := filepath.Join(root, "force-app", "main", "default", "pages")
	writeFile(t, filepath.Join(pages, "Parent.page"), `<apex:page>PARENTMARKER<apex:include pageName="/apex/Child"/></apex:page>`)
	child := filepath.Join(pages, "Child.page")
	writeFile(t, child, `<apex:page><apex:slds lightningStyleMode="SLDS1"/>CHILDMARKER</apex:page>`)
	for _, tc := range []struct {
		childAPI, source string
	}{
		{"64.0", `
String observed;
try {
    new PageReference('/apex/Parent').getContent();
} catch (System.VisualforceException e) {
    observed = e.getMessage();
}
System.assertEquals('Page Parent does not exist', observed);
`},
		{"65.0", `
String body = new PageReference('/apex/Parent').getContent().toString();
System.assert(body.contains('PARENTMARKER'));
System.assert(body.contains('CHILDMARKER'));
`},
	} {
		t.Run(tc.childAPI, func(t *testing.T) {
			writeFile(t, child+"-meta.xml", "<ApexPage><apiVersion>"+tc.childAPI+"</apiVersion></ApexPage>")
			runAnonymousPageCoverage(t, root, "65.0", tc.source)
		})
	}
}

func TestPageReferenceNativeSVGScriptProcessingInstruction(t *testing.T) {
	// docs/native-evidence/visualforce-api-floor/org.tsv expects the component
	// inside the script processing instruction to render, and the marker after
	// the SVG to remain outside the script.
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"62.0"}`)
	page := filepath.Join(root, "force-app", "main", "default", "pages", "Probe.page")
	writeFile(t, page, `<apex:page><svg xmlns="http://www.w3.org/2000/svg"><script>BEFORE<?p > <apex:outputText value="INSIDE"/> ?>AFTER</script></svg><apex:outputText value="MARK"/></apex:page>`)
	runAnonymousPageCoverage(t, root, "62.0", `
String body = new PageReference('/apex/Probe').getContent().toString();
Integer scriptEnd = body.indexOf('BEFORE<?p >INSIDE ?>AFTER</script>');
Integer svgEnd = body.indexOf('</svg>');
System.assert(scriptEnd >= 0 && svgEnd > scriptEnd);
System.assert(body.indexOf('MARK') > svgEnd);
`)
}

func runAnonymousPageCoverage(t *testing.T, root, api, source string) {
	t.Helper()
	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	machine := vm.New(nil)
	SetVMRenderEnvironment(machine, p)
	t.Cleanup(func() { ClearVMRenderEnvironment(machine) })
	program, err := vm.CompileAnonymousWithOptions(source, vm.CompileOptions{APIVersion: api})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}
