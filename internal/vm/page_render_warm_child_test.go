package vm_test

import (
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/visualforce"
	"github.com/glade-sh/glade/internal/vm"
)

// org.tsv's warm getContent capture retains the deployed child after a
// rejected downgrade. A later accepted edit becomes visible on the same VM.
func TestPageReferenceGetContentRetainsAcceptedChildAfterRejectedUpdate(t *testing.T) {
	for _, firstLoad := range []string{"deployment", "render"} {
		t.Run(firstLoad, func(t *testing.T) {
			testRetainedChild(t, firstLoad == "deployment")
		})
	}
}

func testRetainedChild(t *testing.T, deployFirst bool) {
	t.Helper()
	root := makePageReferenceContentProject(t, `<apex:page>ParentMarker<apex:include pageName="Child"/></apex:page>`)
	pages := filepath.Join(root, "force-app/main/default/pages")
	child := filepath.Join(pages, "Child.page")
	writePageRenderTestFile(t, filepath.Join(pages, "Invoice.page-meta.xml"), `<ApexPage><apiVersion>65.0</apiVersion></ApexPage>`)
	updateChild := func(api, marker string) {
		t.Helper()
		writePageRenderTestFile(t, child, `<apex:page><apex:slds lightningStyleMode="SLDS1"/>`+marker+`</apex:page>`)
		writePageRenderTestFile(t, child+"-meta.xml", `<ApexPage><apiVersion>`+api+`</apiVersion></ApexPage>`)
	}
	updateChild("65.0", "DeployedMarker")
	p := mustLoadProject(t, root)
	if deployFirst {
		if _, err := visualforce.LoadProject(p); err != nil {
			t.Fatal(err)
		}
		updateChild("64.0", "RejectedMarker")
		if _, err := visualforce.LoadProject(p); err == nil {
			t.Fatal("API 64 downgrade compiled")
		}
	}
	machine := vm.New(nil)
	visualforce.SetVMRenderEnvironment(machine, p)
	t.Cleanup(func() { visualforce.ClearVMRenderEnvironment(machine) })

	assertParent := func(marker string) {
		t.Helper()
		program, err := vm.CompileAnonymousWithOptions(`
String body = new PageReference('/apex/Invoice').getContent().toString();
System.assert(body.contains('ParentMarker'), body);
System.assert(body.contains('`+marker+`'), body);
System.assert(!body.contains('RejectedMarker'), body);
`, vm.CompileOptions{APIVersion: "65.0"})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := machine.Execute(program); err != nil {
			t.Fatal(err)
		}
	}
	if !deployFirst {
		assertParent("DeployedMarker")
		updateChild("64.0", "RejectedMarker")
	}
	assertParent("DeployedMarker")
	updateChild("65.0", "UpdatedMarker")
	if deployFirst {
		if _, err := visualforce.LoadProject(p); err != nil {
			t.Fatal(err)
		}
	}
	assertParent("UpdatedMarker")
	updateChild("64.0", "RejectedMarker")
	assertParent("UpdatedMarker")
}
