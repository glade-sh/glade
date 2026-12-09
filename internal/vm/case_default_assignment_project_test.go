package vm_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
)

// Replay the four named methods at the fixture's declared Apex version.
func TestCaseDefaultAssignmentWithoutActiveRuleProjectConformance(t *testing.T) {
	t.Cleanup(apextest.InvalidateRuntimeCaches)
	fixture := filepath.Join("..", "apextest", "testdata", "conformance", "assignment_save_user_routes")
	root := t.TempDir()
	if err := os.CopyFS(root, os.DirFS(filepath.Join(fixture, "project"))); err != nil {
		t.Fatal(err)
	}
	if err := os.RemoveAll(filepath.Join(root, "force-app", "main", "default", "assignmentRules")); err != nil {
		t.Fatal(err)
	}
	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	s, err := schema.LoadProject(p)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(filepath.Join(fixture, "without_active_rule", "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	const class = "AssignmentSaveObservationTest"
	want := make(map[string]string)
	var filter []string
	for _, line := range strings.Split(strings.TrimSpace(string(raw)), "\n")[1:] {
		cells := strings.Split(line, "\t")
		if len(cells) != 4 {
			t.Fatalf("invalid capture row %q", line)
		}
		if cells[1] == p.SourceAPIVersion && cells[2] == "istest" {
			method := cells[0]
			filter = append(filter, class+"."+method)
			want[method] = "Assertion Failed: ASSIGN_SAVE|" + method + "|" + cells[3]
		}
	}
	if len(want) != 4 {
		t.Fatalf("found %d native methods for API %s, want 4", len(want), p.SourceAPIVersion)
	}
	report := apextest.Run(typesys.Build(p, s), apextest.Options{Filter: strings.Join(filter, ","), NoDiskCache: true, Parallelism: 1})
	for _, suite := range report.Suites {
		for _, row := range suite.Cases {
			expected, ok := want[row.MethodName]
			if !ok || row.ClassName != class || row.Problem == nil || row.Problem.Type != "System.AssertException" || row.Problem.Message != expected {
				t.Errorf("%s: got %+v, want %s", row.MethodName, row.Problem, expected)
			}
			delete(want, row.MethodName)
		}
	}
	if len(want) != 0 {
		t.Fatalf("missing %d native observations", len(want))
	}
}
