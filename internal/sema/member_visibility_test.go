package sema

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestSetterAccessUsesAssignmentReceiver(t *testing.T) {
	for _, tc := range []struct {
		name, method string
		blocked      bool
	}{
		{"parameter", "void write(Account row) { row.Name = 'new'; }", false},
		{"local", "void write() { EditableBox row = new EditableBox(); ROW.Name = 'new'; }", false},
		{"expression", "String write(EditableBox row) { return (row.Name = 'new'); }", false},
		{"field", "void write() { row.Name = 'new'; }", true},
		{"explicit field", "void write(Account row) { this.row.Name = 'new'; }", true},
		{"private parameter setter", "void write(SnapshotBox item) { item.Name = 'new'; }", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			result := analyzeDeclarationProject(t, map[string]string{
				"SnapshotBox.cls": "public class SnapshotBox { public String Name { get; private set; } }",
				"EditableBox.cls": "public class EditableBox { public String Name { get; set; } }",
				"Caller.cls":      "public class Caller { SnapshotBox row; " + tc.method + " }",
			})
			if tc.blocked {
				if len(result.Diagnostics) != 1 || semaNativeDiagnosticText(result.Diagnostics[0]) != "Variable is not visible: SnapshotBox.Name" {
					t.Fatalf("expected a private setter error, got %+v", result.Diagnostics)
				}
			} else if result.HasErrors() {
				t.Fatalf("write to shadowing variable failed: %+v", result.Diagnostics)
			}
		})
	}
}

// NATIVE testdata/member_visibility/org.tsv:2-55 deploy 50, 62, 68
func TestMemberVisibilityThroughFieldNativeConformance(t *testing.T) {
	const dir = "testdata/member_visibility"
	files := map[string]string{}
	paths, err := filepath.Glob(dir + "/*.cls")
	if err != nil || len(paths) != 4 {
		t.Fatalf("sources: %v %v", paths, err)
	}
	for _, path := range paths {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		files[filepath.Base(path)] = string(data)
	}
	data, err := os.ReadFile(dir + "/org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	want := map[string][]string{}
	for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n")[1:] {
		row := strings.Split(line, "\t")
		want[row[0]] = append(want[row[0]], row[1]+":"+row[2]+" "+row[4])
	}
	if len(want) != 3 {
		t.Fatal("expected three API versions")
	}
	for api, rows := range want {
		t.Run(api, func(t *testing.T) {
			result := analyzeDeclarationProjectWithAPIVersion(t, files, api)
			var got []string
			for _, d := range result.Diagnostics {
				if d.Range == nil {
					t.Fatal(d)
				}
				place := fmt.Sprintf("%s:%d", filepath.Base(d.File), d.Range.Start.Line)
				shown := semaNativeDiagnosticText(d)
				// The internal text distinguishes a write from a read and
				// retains the original name of an unresolved call.
				internal := shown
				switch place {
				case "UvnFld.cls:11":
					internal = "Variable is not visible: UvnHost.Hid.z (assigned)"
				case "UvnMtd.cls:11":
					internal = `method "run" calls unknown method "h.priv.nope"`
				}
				if d.Message != internal {
					t.Errorf("%s: internal message %q, want %q", place, d.Message, internal)
				}
				got = append(got, place+" "+shown)
			}
			slices.Sort(rows)
			slices.Sort(got)
			if len(rows) != 18 || !slices.Equal(got, rows) {
				t.Errorf("got %d diagnostics, want 18\n%s", len(got), strings.Join(got, "\n"))
			}
		})
	}
}
