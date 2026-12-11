package automation

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/project"
)

func TestFlowMetadataVersionUsesCanonicalTransportVersion(t *testing.T) {
	const fixture = "../dml/testdata/conformance/flow_value_boundaries/project/force-app/main/default/flows/ValueIntegerWholeTrigger.flow-meta.xml"
	dir := t.TempDir()
	body, err := os.ReadFile(fixture)
	if err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(dir, filepath.Base(fixture))
	if err := os.WriteFile(file, []byte("\uFEFF"+string(body)+"\n<!-- done --><?done ok?> "), 0600); err != nil {
		t.Fatal(err)
	}
	const action = "<actionCalls><flowTransactionModel/></actionCalls>"
	p := project.Project{FlowFiles: []string{file}}
	for name, input := range map[string]string{
		"truncated":               "<Flow>" + action,
		"second_root":             "<Flow>" + action + "</Flow><Other/>",
		"leading_text":            "unexpected<Flow>" + action + "</Flow>",
		"trailing_text":           "<Flow>" + action + "</Flow>unexpected",
		"property_in_second_root": "<Flow/><Flow>" + action + "</Flow>",
	} {
		path := filepath.Join(dir, name+".flow-meta.xml")
		if err := os.WriteFile(path, []byte(input), 0600); err != nil {
			t.Fatal(err)
		}
		p.FlowFiles = append(p.FlowFiles, path)
	}
	for _, version := range []string{"50.0", "51.0", "52.0", "53.0"} {
		for _, spelling := range []string{version, "v" + version} {
			t.Run(spelling, func(t *testing.T) {
				problems := FlowDeploymentDiagnostics(p, spelling)
				if version != "50.0" {
					if len(problems) != 0 {
						t.Fatal(problems)
					}
					return
				}
				if len(problems) != 1 || problems[0].File != file || problems[0].Code != FlowVersionDiagnosticCode ||
					problems[0].Message != "Property 'flowTransactionModel' not valid in version 50.0" {
					t.Fatalf("expected one version rejection for the complete Flow, got %v", problems)
				}
			})
		}
	}
}
