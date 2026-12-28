package automation

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
)

// The save target comes from Get Records for either cardinality.
// NATIVE flow_save_boundaries/org.tsv found anonymous 50.0 62.0 67.0 68.0.
func TestFlowAutomaticLookupSaveTarget(t *testing.T) {
	for _, name := range []string{"UpdateFirst", "UpdateAll", "DeleteFirst", "DeleteAll"} {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join("..", "apextest", "testdata", "conformance", "flow_save_boundaries", "force-app", "main", "default", "flows", name+".flow-meta.xml")
			index, err := LoadProject(project.Project{FlowFiles: []string{path}})
			if err != nil {
				t.Fatal(err)
			}
			if len(index.Diagnostics) != 0 || len(index.Flows) != 1 || len(index.Flows[0].Rules) != 1 {
				t.Fatalf("loading %s: %v", name, index.Diagnostics)
			}
			steps := index.Flows[0].Rules[0].Steps
			if len(steps) != 2 || steps[0].Kind != "recordLookup" || steps[0].RecordLookup.GetFirstRecordOnly != strings.HasSuffix(name, "First") {
				t.Fatalf("steps: %+v", steps)
			}
			save := steps[1]
			object, input := save.RecordUpdate.ObjectName, save.RecordUpdate.InputReference
			if strings.HasPrefix(name, "Delete") {
				object, input = save.RecordDelete.ObjectName, save.RecordDelete.InputReference
			}
			if object != "Account" || input != "Found" {
				t.Fatalf("save target %q from %q", object, input)
			}
		})
	}
}
