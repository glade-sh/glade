package apextest

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/typesys"
)

func TestURAPackageVersionFloorsNativeConformance(t *testing.T) {
	const dir = "testdata/conformance/ura_package_version_floors"
	f, err := os.Open(filepath.Join(dir, "org.tsv"))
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
	anonymous, err := os.ReadFile(filepath.Join(dir, "anonymous-rejection.apex"))
	if err != nil {
		t.Fatal(err)
	}
	checked, checkedAnonymous := 0, 0
	for _, row := range rows[1:] {
		if row[1] == "anonymous" && row[2] == "direct-access" {
			checkedAnonymous++
			t.Run("anonymous/"+row[0], func(t *testing.T) {
				analysis := sema.AnalyzeAnonymous(typesys.Index{}, string(anonymous), row[0])
				if len(analysis.Diagnostics) != 1 || !analysis.HasErrors() || analysis.Diagnostics[0].Range == nil || !analysis.Diagnostics[0].HasNativeTokenRange {
					t.Fatalf("expected one compile error with a native location, got %+v", analysis.Diagnostics)
				}
				d := analysis.Diagnostics[0]
				got := fmt.Sprintf("NO_OBSERVATION Compilation failed at Ln %d, Col %d with the error:\n\n%s", d.Range.Start.Line, d.Range.Start.Column, d.Message)
				if got != row[3] {
					t.Errorf("native: %q; Glade: %q", row[3], got)
				}
			})
			continue
		}
		if row[1] != "istest" || row[2] != "package-version" {
			continue
		}
		row := row
		checked++
		t.Run(row[0], func(t *testing.T) {
			root := t.TempDir()
			namespace := "localprobe"
			if row[0] == "50.0" {
				namespace = ""
			}
			writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"packageDirectories":[{"path":"force-app","default":true}],"namespace":%q,"sourceApiVersion":%q}`, namespace, row[0]))
			writeFile(t, filepath.Join(root, "force-app/main/default/objects/Order/Order.object-meta.xml"), `<CustomObject xmlns="http://soap.sforce.com/2006/04/metadata"><sharingModel>ReadWrite</sharingModel></CustomObject>`)
			class := "VersionProbe" + strings.TrimSuffix(row[0], ".0")
			for _, suffix := range []string{".cls", ".cls-meta.xml"} {
				b, err := os.ReadFile(filepath.Join(dir, "sources", class+suffix))
				if err != nil {
					t.Fatal(err)
				}
				writeFile(t, filepath.Join(root, "force-app/main/default/classes", class+suffix), string(b))
			}
			index := loadTestIndex(t, root)
			if index.HasErrors() {
				t.Fatalf("project diagnostics: %v", index.Diagnostics)
			}
			run := Run(index, Options{SelectedClasses: []string{class}, SelectedMethod: "pv", NoDiskCache: true, Parallelism: 1})
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 || run.Suites[0].Cases[0].Problem == nil {
				t.Fatalf("missing assertion transport: %+v", run.Summary())
			}
			msg := run.Suites[0].Cases[0].Problem.Message
			_, payload, ok := strings.Cut(msg, "LC2PV|")
			if !ok {
				t.Fatalf("missing observation: %s", msg)
			}
			var got, want any
			if err := json.Unmarshal([]byte(payload), &got); err != nil {
				t.Fatal(err)
			}
			if err := json.Unmarshal([]byte(row[3]), &want); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("native=%v Glade=%v", want, got)
			}
		})
	}
	if checked != 7 || checkedAnonymous != 3 {
		t.Fatalf("native rows: named=%d anonymous=%d, want 7 named and 3 anonymous", checked, checkedAnonymous)
	}
}
