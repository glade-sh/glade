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
