package vm_test

import (
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
)

// Replay the two original test methods with the specified class source API.
// Their assertion messages include the caught type, DML fields and record count.
func TestUserModeStatementExceptionVersions(t *testing.T) {
	t.Cleanup(apextest.InvalidateRuntimeCaches)
	const family = "../apextest/testdata/conformance/"
	f, err := os.Open(family + "user_mode_statement_exceptions/org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	reader := csv.NewReader(f)
	reader.Comma = '\t'
	reader.FieldsPerRecord = 3
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 20 || rows[0][0] != "api" {
		t.Fatal("expected native results for APIs 50 through 68")
	}
	for col, probe := range []struct{ fixture, class, method string }{
		{"sharing_access_modes", "SamProbe62", "d1_03_del_user"},
		{"sharing_access_gate", "SamGate55", "d5_05_account_no_name"},
	} {
		if rows[0][col+1] != probe.method {
			t.Fatalf("missing native column for %s", probe.method)
		}
		t.Run(probe.method, func(t *testing.T) {
			root := t.TempDir()
			if err := os.CopyFS(root, os.DirFS(family+probe.fixture+"/project")); err != nil {
				t.Fatal(err)
			}
			meta := filepath.Join(root, "force-app/main/default/classes", probe.class+".cls-meta.xml")
			for i, row := range rows[1:] {
				api := fmt.Sprintf("%d.0", 50+i)
				if row[0] != api {
					t.Fatalf("expected native row for API %s, got %s", api, row[0])
				}
				t.Run(api, func(t *testing.T) {
					xml := fmt.Sprintf(`<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>%s</apiVersion><status>Active</status></ApexClass>`, api)
					if err := os.WriteFile(meta, []byte(xml), 0644); err != nil {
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
					run := apextest.Run(typesys.Build(p, s), apextest.Options{
						SelectedClasses: []string{probe.class}, SelectedMethod: probe.method, NoDiskCache: true,
					})
					if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
						t.Fatalf("expected one test result, got %+v", run.Summary())
					}
					c := run.Suites[0].Cases[0]
					if c.ClassName != probe.class || c.MethodName != probe.method || c.Problem == nil {
						t.Fatalf("missing assertion from %s.%s", probe.class, probe.method)
					}
					want := "Assertion Failed: RESULT => " + row[col+1]
					if c.Problem.Message != want {
						t.Errorf("org.tsv:%d\nnative: %s\n glade: %s", i+2, want, c.Problem.Message)
					}
				})
			}
		})
	}
}
