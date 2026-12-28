package apextest

import (
	"maps"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/vm"
)

// NATIVE activity_assignments/org.tsv:2-9 istest 50.0,62.0,67.0,68.0.
func TestActivityAssignmentState(t *testing.T) {
	dir := filepath.Join("testdata", "conformance", "activity_assignments")
	rows := readNativeTSV(t, filepath.Join(dir, "org.tsv"))
	if len(rows) != 8 {
		t.Fatalf("got %d captures", len(rows))
	}
	for i, api := range []string{"50.0", "62.0", "67.0", "68.0"} {
		row, repeat := rows[2*i], rows[2*i+1]
		if row["api"] != api || row["class_api"] != api || row["id"] != "ActivityAssignments" || row["route"] != "istest" || row["residue"] != "n/a" || row["run"] != "one" || repeat["run"] != "two" {
			t.Fatalf("invalid capture for %s", api)
		}
		delete(row, "run")
		delete(repeat, "run")
		if !maps.Equal(row, repeat) {
			t.Fatalf("captures differ at %s", api)
		}
		project := profileAccessProject(t, dir, "", api)
		sets := filepath.Join("force-app", "main", "default", "permissionsets")
		copyTreePlain(t, filepath.Join(dir, "..", "assigned_activity_access", sets), filepath.Join(project, sets))
		if api == "50.0" {
			if row["compiled"] != "false" || row["success"] != "false" {
				t.Fatal("missing assignment update rejection")
			}
			analysis := sema.Analyze(loadTestIndex(t, project))
			var messages []string
			for _, d := range analysis.Diagnostics {
				if d.Severity == diagnostic.Error {
					messages = append(messages, row["id"]+": "+d.NativeMessage)
				}
			}
			gaps := readNativeTSV(t, filepath.Join(dir, "gaps.tsv"))
			if len(gaps) != 1 || gaps[0]["api"] != api || gaps[0]["run"] != "one,two" || gaps[0]["glade"] != "compiled=true" {
				t.Fatal("invalid assignment update gap")
			}
			got := strings.Join(messages, "; ")
			if !analysis.HasErrors() {
				got = "compiled=true"
			}
			if got == row["outcome"] {
				t.Fatal("assignment update matches now, remove its gap")
			}
			if got != gaps[0]["glade"] {
				t.Errorf("assignment update got %q, native %q", got, row["outcome"])
			}
			continue
		}
		if row["compiled"] != "true" || row["success"] != "Failed" {
			t.Fatalf("missing observations at %s", api)
		}
		want := map[string]string{}
		for _, item := range strings.Split(row["outcome"], "; ") {
			method, value, ok := strings.Cut(item, "=Fail System.AssertException: Assertion Failed: ")
			if !ok || value == "" || want[method] != "" {
				t.Fatalf("bad observation %s", item)
			}
			want[method] = value
		}
		if len(want) != 6 {
			t.Fatalf("got %d methods", len(want))
		}
		for _, tier := range []string{"interpreter", "bound"} {
			t.Run(api+"/"+tier, func(t *testing.T) {
				defer vm.SetBoundTier(tier == "bound")()
				got := deployedProfileMessages(t, project)
				if !maps.Equal(got, want) {
					t.Errorf("activity permissions got %v, want %v", got, want)
				}
			})
		}
	}
}
