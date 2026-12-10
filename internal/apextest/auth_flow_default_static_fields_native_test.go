package apextest

import (
	"encoding/csv"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/glade-sh/glade/internal/sema"
)

func TestAuthFlowDefaultStaticFieldQueryNativeRoutes(t *testing.T) {
	f, err := os.Open(filepath.Join("testdata/conformance/auth_flow_default_static_fields", "org.tsv"))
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
		body := `List<AuthProvider> rows=[SELECT ` + row[2] + ` FROM AuthProvider LIMIT 1];`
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
			if row[1] == "named" && row[3] == "rejected" {
				var want, observed []string
				if err := json.Unmarshal([]byte(row[4]), &want); err != nil || len(want) != 1 {
					t.Fatalf("invalid native deployment observation %q: %v", row[4], err)
				}
				for _, d := range analysis.Diagnostics {
					if d.Code == "GLADESEMA_QUERY_FIELD" {
						observed = append(observed, anonymousNativeMessage(d))
					}
				}
				if !slices.Equal(observed, want) {
					t.Errorf("saved-class query diagnostic: native %q, got %q", want, observed)
				}
			}
			if got != row[3] {
				t.Errorf("got %s, native %s; index=%v diagnostics=%v", got, row[3], index.Diagnostics, analysis.Diagnostics)
			}
		})
	}
}
