package sema

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/testutil"
	"github.com/glade-sh/glade/internal/typesys"
)

func TestNeighborReceiverDiagnostics(t *testing.T) {
	for _, tc := range []struct {
		body, class, code       string
		rows                    []testutil.ReceiverDiagnosticRow
		checkNativePresentation bool
	}{
		{"05/string-key.anonymous.apex", "05/NeighborG3EnumInput.cls", "GLADESEMA023",
			testutil.EnumMapPutDiagnostics(t), true},
		{"08/two-calls.anonymous.apex", "", "GLADESEMA008",
			testutil.ObjectAddDaysDiagnostics(t), false},
	} {
		source, err := os.ReadFile(filepath.Join(testutil.ReceiverFixture, tc.body))
		if err != nil {
			t.Fatal(err)
		}
		for _, row := range tc.rows {
			t.Run(tc.body+"/"+row.API, func(t *testing.T) {
				t.Log(row.Citation)
				p := project.Project{Root: t.TempDir(), SourceAPIVersion: row.API}
				if tc.class != "" {
					body, err := os.ReadFile(filepath.Join(testutil.ReceiverFixture, tc.class))
					if err != nil {
						t.Fatal(err)
					}
					path := filepath.Join(p.Root, filepath.Base(tc.class))
					writeSemaFile(t, path, string(body))
					writeSemaFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+row.ClassAPI+"</apiVersion></ApexClass>")
					p.ApexFiles = []string{path}
				}
				index := typesys.Build(p, schema.Schema{})
				if index.HasErrors() {
					t.Fatal(index.Diagnostics)
				}
				got := AnalyzeAnonymous(index, string(source), row.API).Diagnostics
				if len(got) != 1 {
					t.Fatalf("expected one compile failure, got %+v", got)
				}
				d := got[0]
				if d.Severity != diagnostic.Error || d.Code != tc.code || d.NativeMessage != row.Problem ||
					d.Range == nil || d.Range.Start.Line != row.Line || d.Range.Start.Column != row.Column {
					t.Fatalf("expected %s at %d:%d with %q, got %+v", tc.code, row.Line, row.Column, row.Problem, d)
				}
				if tc.checkNativePresentation && (d.Message != row.Problem || !d.HasNativeTokenRange) {
					t.Fatalf("expected native presentation %q with a native token range, got %q (HasNativeTokenRange=%t)", row.Problem, d.Message, d.HasNativeTokenRange)
				}
			})
		}
	}
}

func TestObjectAddDaysDiagnosticOnFirstCall(t *testing.T) {
	result := analyzeScopeProject(t, `public class Probe {
    static void run() {
        Object bad = Date.today();
        Date good = Date.today();
        List<Object> items = new List<Object>{bad.addDays(2), good.addDays(2)};
    }
}`)
	if len(result.Diagnostics) != 1 {
		t.Fatalf("expected one rejected call, got %+v", result.Diagnostics)
	}
	d := result.Diagnostics[0]
	// The caret can coincide with the old statement scan when addDays is
	// first. The parsed token must also be marked for native presentation.
	if d.Code != "GLADESEMA008" || !d.HasNativeTokenRange || d.Range == nil ||
		d.Range.Start.Line != 5 || d.Range.Start.Column != 51 ||
		d.Range.End.Line != 5 || d.Range.End.Column != 58 {
		t.Fatalf("expected the rejected addDays token at 5:51–5:58, got %+v at %v", d, d.Range)
	}
}

func TestQualifiedConstructorDiagnosticSpansNewToken(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "NeighborG3Mid.cls")
	writeSemaFile(t, path, "public class NeighborG3Mid {}")
	index := typesys.Build(project.Project{Root: root, SourceAPIVersion: "62.0", ApexFiles: []string{path}}, schema.Schema{})
	// NATIVE 03-namespace-anonymous, API 62.0, g2p_saved_compilation/org.tsv:44.
	got := AnalyzeAnonymous(index, "Object pod = new NeighborG3Void.NeighborG3Mid();", "62.0").Diagnostics
	if len(got) != 1 {
		t.Fatalf("expected one compile failure, got %+v", got)
	}
	d := got[0]
	if d.NativeMessage != "Invalid type: NeighborG3Void.NeighborG3Mid" ||
		!d.HasNativeTokenRange || d.Range == nil ||
		d.Range.Start.Line != 1 || d.Range.Start.Column != 14 ||
		d.Range.End.Line != 1 || d.Range.End.Column != 17 {
		t.Fatalf("expected range 1:14–1:17 covering new, got %+v at %v", d, d.Range)
	}
}
