package apextest

import (
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

// NATIVE internal/storage/testdata/knowledge_picklist_test_route/org.tsv:2-4
// The same assertions ran in Salesforce @IsTest at API 62, 67 and 68.
func TestKnowledgePicklistLabelProjectRoutes(t *testing.T) {
	for _, api := range []string{"62.0", "67.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"`+api+`","packageDirectories":[{"path":"force-app","default":true}]}`)
			writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), `{"edition":"Developer","features":["Knowledge"],"settings":{"knowledgeSettings":{"enableKnowledge":true}}}`)
			body := `Integer seen=0;
for (Schema.PicklistEntry e : Schema.SObjectType.ListView.fields.getMap().get('SobjectType').getDescribe().getPicklistValues()) {
 if (e.getValue() == 'Knowledge__ka' || e.getValue() == 'Knowledge__kav') { System.assertEquals(null, e.getLabel()); seen++; }
}
for (Schema.PicklistEntry e : Schema.SObjectType.RecordType.fields.getMap().get('SobjectType').getDescribe().getPicklistValues()) {
 if (e.getValue() == 'Knowledge__kav') { System.assertEquals(null, e.getLabel()); seen++; }
}
for (Schema.PicklistEntry e : Schema.SObjectType.ObjectPermissions.fields.getMap().get('SobjectType').getDescribe().getPicklistValues()) {
 if (e.getValue() == 'Knowledge__kav') { System.assertEquals('Knowledge', e.getLabel()); seen++; }
}
System.assertEquals(4, seen);`
			runKnowledgePicklistCapturedRoutes(t, root, api, body)
		})
	}
}

// The evidence covers anonymous execution and a direct test method, not a named helper.
func runKnowledgePicklistCapturedRoutes(t *testing.T, root, api, body string) {
	t.Helper()
	const class = "OwnedKnowledgePicklistTest"
	path := filepath.Join(root, "force-app/main/default/classes", class+".cls")
	writeFile(t, path, "@IsTest private class "+class+" { @IsTest static void sample(){"+body+"} }")
	writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion></ApexClass>")
	index := loadTestIndex(t, root)
	if index.HasErrors() {
		t.Fatalf("index: %v", index.Diagnostics)
	}
	org := orgFromIndex(index)
	if err := applyConfiguredTestPermissions(&org, loadProjectForTest(t, root)); err != nil {
		t.Fatal(err)
	}
	runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
	program, err := vm.CompileAnonymousWithOptions(body, vm.CompileOptions{APIVersion: api})
	if err != nil {
		t.Fatal(err)
	}
	for _, state := range []string{"cold", "warm"} {
		t.Run(state, func(t *testing.T) {
			if _, err := runner.execute(program); err != nil {
				t.Fatal(err)
			}
			run := Run(index, Options{SelectedClasses: []string{class}, SelectedMethod: "sample", NoDiskCache: true, Parallelism: 1})
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 || run.Suites[0].Cases[0].Problem != nil {
				t.Fatalf("project runner: %+v", run.Summary())
			}
		})
	}
}
