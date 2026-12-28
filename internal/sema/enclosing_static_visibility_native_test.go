package sema

import (
	"encoding/csv"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/testutil"
)

// Replays native compile-time visibility and overload controls. Runtime values
// have separate anonymous rows and require a linked VM replay.
func TestCapturedEnclosingStaticVisibility(t *testing.T) {
	const fixture = "testdata/enclosing_static_visibility"
	file, err := os.Open(filepath.Join(fixture, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	testutil.RequireVisibilityCaptureRows(t, fixture, rows, testutil.ApexCaptureAPIs())
	seen := map[string]bool{}
	for _, row := range rows[1:] {
		if len(row) != 4 {
			t.Fatalf("invalid native row: %v", row)
		}
		if row[2] != "metadata-deploy" {
			continue
		}
		name, api, outcome := row[0], row[1], row[3]
		key := name + "/" + api
		if seen[key] || strings.Contains(outcome, "CAPTURE_ERROR") {
			t.Fatalf("invalid native observation: %v", row)
		}
		seen[key] = true
		t.Run(key, func(t *testing.T) {
			files, _ := testutil.VisibilitySources(t, fixture, name, api)
			analysis := analyzeDeclarationProjectWithAPIVersion(t, files, api)
			rejected := outcome != "accepted"
			if analysis.HasErrors() != rejected {
				t.Fatalf("native=%q; local diagnostics=%v", outcome, analysis.Diagnostics)
			}
			if !rejected {
				return
			}
			want := ""
			switch {
			case strings.Contains(outcome, "Ambiguous method signature"):
				want = "ambiguous"
			case strings.Contains(outcome, "protected methods cannot be static"):
				want = "protected"
			case strings.Contains(outcome, "Method is not visible"):
				// Glade answers with the native message itself.
				want = "method is not visible"
			case strings.Contains(outcome, "Method does not exist"):
				want = "value"
			default:
				t.Fatalf("unknown native rejection: %q", outcome)
			}
			found := false
			for _, diagnostic := range analysis.Diagnostics {
				if strings.Contains(strings.ToLower(diagnostic.Message+" "+diagnostic.NativeMessage), want) {
					found = true
				}
			}
			if !found {
				t.Fatalf("native rejection %q lacked local %q diagnostic: %v", outcome, want, analysis.Diagnostics)
			}
		})
	}
	if len(seen) != 12*19 {
		t.Fatalf("native deployments covered %d cells, want 228", len(seen))
	}
}
