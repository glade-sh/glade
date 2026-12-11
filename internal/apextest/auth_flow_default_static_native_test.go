package apextest

import (
	"encoding/csv"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/testreport"
)

func TestAuthFlowDefaultStaticQueryNativeRoutes(t *testing.T) {
	f, err := os.Open(filepath.Join("testdata/conformance/auth_flow_default_static", "org.tsv"))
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
	if len(rows) != 39 {
		t.Fatalf("native observations=%d, want 38", len(rows)-1)
	}
	body := `List<AuthProvider> rows=[SELECT FlowDefaultAccountId,FlowDefaultProfileId FROM AuthProvider LIMIT 1];`
	for _, row := range rows[1:] {
		row := row
		t.Run(row[0]+"/"+row[1], func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"`+row[0]+`","packageDirectories":[{"path":"force-app","default":true}]}`)
			source := "public class SyntheticStatic { public static void observe() { " + body + " } }"
			if row[1] == "named" {
				path := filepath.Join(root, "force-app/main/default/classes/SyntheticStatic.cls")
				writeFile(t, path, source)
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
			if got != row[2] {
				t.Errorf("got %s, native %s; index=%v diagnostics=%v", got, row[2], index.Diagnostics, analysis.Diagnostics)
			}
			if row[1] == "named" {
				var messages []string
				if err := json.Unmarshal([]byte(row[3]), &messages); err != nil {
					t.Fatalf("invalid native deployment problems %q: %v", row[3], err)
				}
				var want []testreport.CompileProblem
				for _, message := range messages {
					want = append(want, testreport.CompileProblem{
						Line: 1, Column: strings.IndexByte(source, '[') + 1, Message: message,
					})
				}
				if observed := compileGateProblems(analysis.Diagnostics); !slices.Equal(observed, want) {
					t.Errorf("saved-class deployment problems = %+v, native %+v", observed, want)
				}
			}
		})
	}
}
