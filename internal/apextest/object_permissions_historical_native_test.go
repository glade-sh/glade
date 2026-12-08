package apextest

import (
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/sema"
)

func TestObjectPermissionsHistoricalFieldNativeConformance(t *testing.T) {
	const dir = "testdata/conformance/object_permissions_schema_qualified_token/historical"
	file, err := os.Open(filepath.Join(dir, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil || len(rows) != 31 {
		t.Fatalf("native rows: %d, %v", len(rows), err)
	}
	for offset := 1; offset < len(rows); offset += 5 {
		observed := rows[offset : offset+5]
		api := observed[0][0]
		t.Run(api, func(t *testing.T) {
			for i, variant := range []string{"dynamic", "static-get", "static-put"} {
				t.Run(variant, func(t *testing.T) {
					source, err := os.ReadFile(filepath.Join(dir, variant+".cls"))
					if err != nil {
						t.Fatal(err)
					}
					root := t.TempDir()
					writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), `{"edition":"Developer"}`)
					writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":%q}`, api))
					cls := filepath.Join(root, "force-app/main/default/classes/ObjectPermissionFieldProbe.cls")
					writeFile(t, cls, string(source))
					writeFile(t, cls+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion><status>Active</status></ApexClass>")
					index := loadTestIndex(t, root)
					if i != 0 {
						want := observed[i+2][2]
						for _, d := range sema.Analyze(index).Diagnostics {
							if d.Message == want || d.NativeMessage == want {
								return
							}
						}
						t.Fatalf("missing native compile diagnostic %q", want)
					}
					run := Run(index, Options{SelectedClasses: []string{"ObjectPermissionFieldProbe"}, SelectedMethod: "fabric000", Parallelism: 1, NoDiskCache: true})
					if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 || run.Suites[0].Cases[0].Problem == nil {
						t.Fatalf("missing runtime observation: %+v", run)
					}
					want := "G4TAIL:" + observed[0][2] + "|" + observed[1][2] + "|" + observed[2][2] + ":END"
					if !strings.HasSuffix(run.Suites[0].Cases[0].Problem.Message, want) {
						t.Fatalf("Glade %q, native %q", run.Suites[0].Cases[0].Problem.Message, want)
					}
				})
			}
		})
	}
}
