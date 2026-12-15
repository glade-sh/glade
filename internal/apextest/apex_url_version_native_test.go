package apextest

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/sema"
)

func TestApexURLVersionNative(t *testing.T) {
	const fixture = "testdata/conformance/apex_url_version"
	rows := readPlatformVersionTSV(t, fixture, "org.tsv")
	if len(rows) != 54 || strings.Join(rows[0], "\t") != "id\tapi\troute\tcompiled\tsuccess\toutcome\tclass_api\ttrigger_api\tresidue" {
		t.Fatal("expected a header and 53 native URL control rows")
	}
	seen := make(map[[2]string]bool)
	versions := make(map[string]bool)
	for _, row := range rows[1:] {
		id, api, compiled, success, outcome := row[0], row[1], row[3], row[4], row[5]
		key := [2]string{id, api}
		if seen[key] || row[2] != "istest" || row[6] != api || row[7] != "n/a" || row[8] != "n/a" {
			t.Fatalf("invalid URL control row %q", row)
		}
		seen[key], versions[api] = true, true
		t.Run(id+"/"+api, func(t *testing.T) {
			root := t.TempDir()
			source, err := os.ReadFile(filepath.Join(fixture, "source", id+".cls"))
			if err != nil {
				t.Fatal(err)
			}
			writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api))
			file := filepath.Join(root, "force-app", "main", "default", "classes", id+".cls")
			writeFile(t, file, string(source))
			writeFile(t, file+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion><status>Active</status></ApexClass>")
			index := loadTestIndex(t, root)
			switch {
			case compiled == "false" && success == "false":
				expected, found := strings.CutPrefix(outcome, id+": ")
				if !found {
					t.Fatalf("invalid native compile result %q", outcome)
				}
				analysis := sema.Analyze(index)
				for _, message := range strings.Split(expected, "; ") {
					matched := false
					for _, d := range analysis.Diagnostics {
						if matchesCapturedCompileDiagnostic(d, message) {
							matched = true
							break
						}
					}
					if !matched {
						t.Errorf("native compile error %q, Glade diagnostics %v", message, analysis.Diagnostics)
					}
				}
			case compiled == "true" && success == "Failed":
				run := Run(index, Options{SelectedClasses: []string{id}, SelectedMethod: "probe", NoDiskCache: true, Parallelism: 1})
				if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
					t.Fatalf("expected one test observation, got %+v", run.Summary())
				}
				result := run.Suites[0].Cases[0]
				if result.Status != "fail" || result.Problem == nil {
					t.Fatalf("native %q, Glade %+v", outcome, result)
				}
				got := result.MethodName + "=Fail " + result.Problem.Type + ": " + result.Problem.NativeResultMessage()
				if got != outcome {
					t.Errorf("native %q, Glade %q", outcome, got)
				}
			default:
				t.Fatalf("unexpected compiled/success in native row %q", row)
			}
		})
	}
	for _, api := range nativeAPIs50Through68() {
		if !versions[api] {
			t.Errorf("missing native URL controls at API %s", api)
		}
	}
}
