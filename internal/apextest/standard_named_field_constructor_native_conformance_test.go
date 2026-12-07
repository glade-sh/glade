package apextest

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/typesys"
)

func TestStandardNamedFieldConstructorNativeConformance(t *testing.T) {
	dir := filepath.Join("testdata", "conformance", "standard-named-field-write-version")
	f, err := os.Open(filepath.Join(dir, "org-constructors.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	reader := csv.NewReader(f)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 25 {
		t.Fatalf("native constructor rows: %d", len(rows)-1)
	}
	classes := map[string]string{"history-constructor": "AccountHistoryConstructorProbe", "event-log-constructor": "EventLogConstructorProbe"}
	rows = expandFamilyVersionCoverage(rows)
	for _, row := range rows[1:] {
		row := row
		t.Run(strings.Join(row[:3], "/"), func(t *testing.T) {
			if len(row) != 4 || classes[row[0]] == "" {
				t.Fatalf("bad row %q", row)
			}
			var want struct{ Outcome, Value string }
			if err := json.Unmarshal([]byte(row[3]), &want); err != nil {
				t.Fatal(err)
			}
			root := t.TempDir()
			filename := row[0] + "-saved.cls"
			if row[2] == "anonymous" {
				filename = row[0] + "-anonymous.apex"
			}
			source, err := os.ReadFile(filepath.Join(dir, filename))
			if err != nil {
				t.Fatal(err)
			}
			if row[2] == "anonymous" {
				index := typesys.Build(project.Project{Root: root, SourceAPIVersion: row[1]}, schema.Schema{})
				analysis := sema.AnalyzeAnonymous(index, string(source), row[1])
				primary := ""
				for _, d := range analysis.Diagnostics {
					if d.Severity == diagnostic.Error {
						primary = d.NativeMessage
						if primary == "" {
							primary = d.Message
						}
						break
					}
				}
				if want.Outcome != "compile-rejected" || primary != want.Value {
					t.Fatalf("native %q; Glade %q; diagnostics %v", want.Value, primary, analysis.Diagnostics)
				}
				return
			}
			if row[2] != "istest" || want.Outcome != "pass" {
				t.Fatal("invalid route or outcome")
			}
			class := classes[row[0]]
			path := filepath.Join(root, "force-app/main/default/classes", class+".cls")
			writeFile(t, path, string(source))
			writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+row[1]+"</apiVersion></ApexClass>")
			writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, row[1]))
			run := Run(loadTestIndex(t, root), Options{SelectedClasses: []string{class}, NoDiskCache: true, Parallelism: 1})
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 || string(run.Suites[0].Cases[0].Status) != "pass" {
				t.Fatalf("native passed; Glade %+v", run.Summary())
			}
		})
	}
}
