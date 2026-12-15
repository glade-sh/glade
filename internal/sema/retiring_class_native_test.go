package sema

import (
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
)

func TestRetiringClassCompilationNativeConformance(t *testing.T) {
	const dir = "../apextest/testdata/conformance/api68_native/versioning/retirement"
	data, err := os.ReadFile(filepath.Join(dir, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	reader := csv.NewReader(strings.NewReader(string(data)))
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil || len(rows) != 14 {
		t.Fatalf("retirement observations: %d rows, %v", len(rows), err)
	}

	deployments := map[string][][]string{}
	for _, row := range rows[1:] {
		deployments[row[0]] = append(deployments[row[0]], row)
	}
	for name, cases := range deployments {
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			p := project.Project{Root: root, SourceAPIVersion: "68.0"}
			for _, row := range cases {
				file := row[1] + ".cls"
				source, err := os.ReadFile(filepath.Join(dir, file))
				if err != nil {
					t.Fatal(err)
				}
				path := filepath.Join(root, file)
				writeSemaFile(t, path, string(source))
				writeSemaFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+row[2]+"</apiVersion></ApexClass>")
				p.ApexFiles = append(p.ApexFiles, path)
			}
			result := Analyze(typesys.Build(p, schema.Schema{}))
			deployed := result.DeploymentDiagnostics()
			if name == "mixed" && !hasDiagnosticCode(result.Diagnostics, retiringClassAPIVersionCode) {
				t.Fatal("an unrelated compilation error removed the project retirement warning")
			}
			for i, row := range cases {
				count := 0
				for _, d := range deployed {
					if d.File != p.ApexFiles[i] || (d.Severity != "error" && d.Code != "GLADESEMA_VERSION_RETIRING") {
						continue
					}
					count++
					if string(d.Severity) != row[4] || d.NativeMessage != row[6] {
						t.Errorf("%s: expected %s %q, got %+v", row[1], row[4], row[6], d)
					}
					if !d.HasNativeTokenRange || d.Range == nil || fmt.Sprintf("%d:%d", d.Range.Start.Line, d.Range.Start.Column) != row[5] {
						t.Errorf("%s: expected native token at %s, got %+v", row[1], row[5], d.Range)
					}
				}
				want := 1
				if row[4] == "compiled" {
					want = 0
				}
				if count != want {
					t.Errorf("%s: got %d diagnostics, want %d", row[1], count, want)
				}
			}
		})
	}
}
