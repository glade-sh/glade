package automation

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/storage"
)

// Sorting by the declared object name preserves the shared Flow catalog order.
func TestLoadProjectProcessBuilderPreservesSharedCatalogObjectOrder(t *testing.T) {
	root := t.TempDir()
	fixture := filepath.Join("..", "apextest", "testdata", "conformance", "process_builder_review_reverse", "project")
	if err := os.CopyFS(root, os.DirFS(fixture)); err != nil {
		t.Fatal(err)
	}
	flowPath := func(name string) string {
		t.Helper()
		paths, err := filepath.Glob(filepath.Join(root, "*", "main", "default", "flows", name+".flow-meta.xml"))
		if err != nil || len(paths) != 1 {
			t.Fatalf("find %s: %v, %v", name, paths, err)
		}
		return paths[0]
	}
	writer, reader := flowPath("Fern_Mpr_Z"), flowPath("Fern_Mpr_A")
	data, err := os.ReadFile(writer)
	if err != nil {
		t.Fatal(err)
	}
	writeWorkflowTestFile(t, writer, strings.ReplaceAll(string(data), "Fern_Mpr__c", "fern_mpr__c"))
	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	p.FlowFiles = []string{writer, reader}
	idx, err := LoadProject(p)
	if err != nil {
		t.Fatal(err)
	}
	org := storage.NewOrgState()
	org.Objects["Fern_Mpr__c"] = storage.ObjectState{Definition: storage.ObjectDefinition{APIName: "Fern_Mpr__c"}}
	ApplyToOrg(&org, idx)
	rules := org.Objects["Fern_Mpr__c"].Definition.FlowRules
	if len(rules) != 2 || rules[0].Name != "Fern_Mpr_A" || rules[1].Name != "Fern_Mpr_Z" {
		t.Fatalf("installed processes in unexpected order: %#v (diagnostics %v)", rules, idx.Diagnostics)
	}
}
