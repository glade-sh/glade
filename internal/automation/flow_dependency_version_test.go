package automation

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/project"
)

// NATIVE r6flow_expiry/org.tsv:14-73 rejects customErrors at manifest
// versions 50-58 and admits it at 59. Only the consumer's own files are
// deployed under that manifest. Installed packages were deployed separately.
func TestFlowCustomErrorsConsumerManifest(t *testing.T) {
	body, err := os.ReadFile("../apextest/testdata/conformance/r6flow_expiry/api62/force-app/main/default/flows/R6_Permission.flow-meta.xml")
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	own := filepath.Join(root, "force-app/main/default/flows/Local.flow-meta.xml")
	installed := filepath.Join(root, ".glade-deps/pkg/force-app/main/default/flows/Installed.flow-meta.xml")
	for _, path := range []string{own, installed} {
		writeWorkflowTestFile(t, path, string(body))
	}
	for _, api := range []string{"50.0", "58.0", "59.0"} {
		t.Run(api, func(t *testing.T) {
			if got := SelectedFlowDeploymentProblem(api, installed, body); got != "" {
				t.Fatalf("installed Flow rejected by consumer: %s", got)
			}
			idx, err := LoadProject(project.Project{Root: root, SourceAPIVersion: api, FlowFiles: []string{own, installed}})
			if err != nil {
				t.Fatal(err)
			}
			if len(idx.Flows) != 2 || len(idx.Flows[1].Rules) != 1 {
				t.Fatalf("installed Flow did not load: %+v", idx.Diagnostics)
			}
			if api == "59.0" {
				if len(idx.Diagnostics) != 0 || len(idx.Flows[0].Rules) != 1 {
					t.Fatalf("local Flow did not load: %+v", idx.Diagnostics)
				}
			} else if len(idx.Diagnostics) != 1 || idx.Diagnostics[0].File != own || idx.Diagnostics[0].Message != "Property 'customErrors' not valid in version "+api || len(idx.Flows[0].Rules) != 0 {
				t.Fatalf("expected only a local rejection: %+v", idx.Diagnostics)
			}
		})
	}
}
