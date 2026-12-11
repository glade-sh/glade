package automation

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/project"
)

func TestFlowValueBoundaryCustomParentUpdateLowering(t *testing.T) {
	root := filepath.Join("../dml/testdata/conformance/flow_value_boundaries", "project")
	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	idx, err := LoadProject(p)
	if err != nil {
		t.Fatal(err)
	}
	for _, flow := range idx.Flows {
		if strings.TrimSuffix(filepath.Base(flow.File), ".flow-meta.xml") != "ValueParentRecordUpdateTrigger" {
			continue
		}
		if len(flow.Rules) != 1 || len(flow.Rules[0].Steps) != 1 {
			t.Fatalf("native parent update must lower: rules=%+v diagnostics=%v", flow.Rules, idx.Diagnostics)
		}
		step := flow.Rules[0].Steps[0]
		if step.Kind != "recordUpdate" || step.RecordUpdate.ObjectName != "Account" || step.RecordUpdate.InputReference != "$Record.Parent__r" {
			t.Fatalf("native custom parent target=Account: %+v", step)
		}
		return
	}
	t.Fatal("missing synthetic parent update")
}

func TestFlowValueBoundaryFormulaRecordResourceRoutes(t *testing.T) {
	for _, route := range []string{"interview", "action", "trigger", "subflow"} {
		t.Run(route, func(t *testing.T) {
			reference := "InputRecord"
			want := `InputRecord.Search__c & ":" & TEXT(InputRecord.When__c)`
			if route == "trigger" {
				reference = "$Record"
				want = `Search__c & ":" & TEXT(When__c)`
			}
			expression := `{!` + reference + `.Search__c} & ":" & TEXT({!` + reference + `.When__c})`
			if got := normalizeFlowFormula(expression); got != want {
				t.Fatalf("native formula retains its record resource: got %q, want %q", got, want)
			}
		})
	}
}

func TestFlowValueBoundaryBooleanAssignmentEntryValidation(t *testing.T) {
	p, err := project.Load(filepath.Join("../dml/testdata/conformance/flow_value_boundaries", "project"))
	if err != nil {
		t.Fatal(err)
	}
	index, err := LoadProject(p)
	if err != nil {
		t.Fatal(err)
	}
	for _, flow := range index.Flows {
		if filepath.Base(flow.File) == "ValueConstantsAssignTrigger.flow-meta.xml" {
			if len(flow.Rules) != 1 {
				t.Fatalf("native accepts Boolean resource assignments in a save Flow: %v", index.Diagnostics)
			}
			return
		}
	}
	t.Fatal("missing synthetic Boolean assignment save Flow")
}

func TestFlowActionTransactionModelNativeDeployments(t *testing.T) {
	root := "../dml/testdata/conformance/flow_value_boundaries"
	integer := filepath.Join(root, "integer_errors")
	for _, capture := range []struct {
		fixture string
		count   int
	}{{root, 4}, {integer, 4}, {"../apextest/testdata/conformance/platform_event_flow_elements", 1}} {
		fixture := capture.fixture
		rows, err := os.ReadFile(filepath.Join(fixture, "versioned-rejections.tsv"))
		if err != nil {
			t.Fatal(err)
		}
		lines := strings.Split(strings.TrimSpace(string(rows)), "\n")
		if lines[0] != "source_api\tcomponent\tmessage\tsource_sha256" || len(lines) != capture.count+1 {
			t.Fatalf("invalid native metadata rejections in %s", fixture)
		}
		for _, line := range lines[1:] {
			row := strings.Split(line, "\t")
			if len(row) != 4 {
				t.Fatal("invalid native rejection row")
			}
			t.Run(filepath.Base(fixture)+"/"+row[0]+"/"+row[1], func(t *testing.T) {
				rel := filepath.Join("project/force-app/main/default/flows", row[1]+".flow-meta.xml")
				path := filepath.Join(fixture, rel)
				source, err := os.ReadFile(path)
				if os.IsNotExist(err) && fixture == integer {
					// The integer project overlays its own definitions onto the base project.
					path = filepath.Join(root, rel)
					source, err = os.ReadFile(path)
				}
				if err != nil {
					t.Fatal(err)
				}
				source = []byte(strings.ReplaceAll(string(source), "62.0", row[0]))
				if got := fmt.Sprintf("%x", sha256.Sum256(source)); got != row[3] {
					t.Fatalf("native rejected source digest %s, local %s", row[3], got)
				}
				path = filepath.Join(t.TempDir(), filepath.Base(path))
				if err := os.WriteFile(path, source, 0600); err != nil {
					t.Fatal(err)
				}
				p := project.Project{FlowFiles: []string{path}}
				diagnostics := FlowDeploymentDiagnostics(p, row[0])
				for _, diag := range diagnostics {
					if diag.Severity == diagnostic.Error && diag.File == path && diag.Message == row[2] {
						return
					}
				}
				t.Fatalf("native diagnostic %q, Glade %v", row[2], diagnostics)
			})
		}
	}
}
