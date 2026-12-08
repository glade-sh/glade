package apextest

import (
	"encoding/csv"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/sema"
)

func TestAuthFlowDefaultDirectFieldNativeRoutes(t *testing.T) {
	f, err := os.Open(filepath.Join("testdata/conformance/auth_flow_default_direct_fields", "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	r := csv.NewReader(f)
	r.Comma = '\t'
	rows, err := r.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 77 {
		t.Fatalf("native observations=%d, want 76", len(rows)-1)
	}
	for _, row := range rows[1:] {
		row := row
		body := `AuthProvider source=new AuthProvider(); Id value=source.` + row[2] + `;`
		t.Run(row[0]+"/"+row[1]+"/"+row[2], func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"`+row[0]+`","packageDirectories":[{"path":"force-app","default":true}]}`)
			if row[1] == "named" {
				path := filepath.Join(root, "force-app/main/default/classes/SyntheticStatic.cls")
				writeFile(t, path, "public class SyntheticStatic { public static void observe() { "+body+" } }")
				writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+row[0]+"</apiVersion></ApexClass>")
			}
			index := loadTestIndex(t, root)
			analysis := sema.Analyze(index)
			if row[1] == "anonymous" {
				analysis = sema.AnalyzeAnonymous(index, body, row[0])
			}
			got := "accepted"
			if index.HasErrors() || analysis.HasErrors() {
				got = "rejected"
			}
			checkAuthFlowCompilerDiagnostic(t, row[1], row[4], analysis)
			if got != row[3] {
				t.Errorf("got %s, native %s; index=%v diagnostics=%v", got, row[3], index.Diagnostics, analysis.Diagnostics)
			}
		})
	}
}

func checkAuthFlowCompilerDiagnostic(t *testing.T, route, observation string, analysis sema.Result) {
	t.Helper()
	var expected []string
	if route == "anonymous" {
		var problem string
		if err := json.Unmarshal([]byte(observation), &problem); err != nil {
			t.Fatal(err)
		}
		// Early anonymous captures recorded only acceptance or rejection.
		if problem == "" {
			return
		}
		expected = []string{problem}
	} else if err := json.Unmarshal([]byte(observation), &expected); err != nil {
		t.Fatal(err)
	}
	var actual []string
	for _, item := range analysis.Diagnostics {
		if item.Severity == diagnostic.Error {
			actual = append(actual, nativeDiagnosticText(item))
		}
	}
	if !slices.Equal(actual, expected) {
		t.Errorf("compiler diagnostics %q, native %q", actual, expected)
	}
}
