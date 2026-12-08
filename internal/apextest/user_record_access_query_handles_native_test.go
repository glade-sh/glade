package apextest

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/vm"
)

func TestAnonymousUserRecordAccessQueryHandlesNativeConformance(t *testing.T) {
	const fixture = "testdata/conformance/user_record_access_user_mode/anonymous_system_mode"
	rows := readNativeTSV(t, filepath.Join(fixture, "org.tsv"))
	if len(rows) != 28 {
		t.Fatalf("native observations = %d, want 28", len(rows))
	}
	for _, api := range []string{"62.0", "63.0", "64.0", "65.0", "66.0", "67.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api))
			index := loadTestIndex(t, root)
			org := orgFromIndex(index)
			seed := storage.NewFixture()
			seed.Objects = []storage.FixtureObject{{
				Name: "User",
				Records: []storage.FixtureRecord{{
					ID: "005000000000099",
					Fields: map[string]storage.Value{
						"Username": storage.StringValue("record-access-handle@example.invalid"),
						"LastName": storage.StringValue("FirOracleStandard"),
					},
				}},
			}}
			if err := storage.ApplyFixture(&org, seed); err != nil {
				t.Fatal(err)
			}
			runner := newConformanceRunner(t, index, conformanceRunnerOptions{Org: &org})
			checked := 0
			for _, row := range rows {
				if row["api"] != api {
					continue
				}
				checked++
				shape := strings.TrimSuffix(strings.TrimPrefix(row["id"], "R3G3-19_"), "_anonymous")
				t.Run(shape, func(t *testing.T) {
					source, err := os.ReadFile(filepath.Join(fixture, shape+".anonymous.apex"))
					if err != nil {
						t.Fatal(err)
					}
					program, err := vm.CompileAnonymousWithOptions(string(source), vm.CompileOptions{APIVersion: api})
					if err != nil {
						t.Fatal(err)
					}
					_, err = runner.execute(program)
					if err == nil {
						t.Fatal("missing native assertion observation")
					}
					_, got, _ := strings.Cut(err.Error(), "Assertion Failed: ")
					if got != row["outcome"] {
						t.Errorf("Glade = %q, native = %q", err, row["outcome"])
					}
				})
			}
			if checked != 4 {
				t.Fatalf("checked %d query handle rows, want 4", checked)
			}
		})
	}
}
