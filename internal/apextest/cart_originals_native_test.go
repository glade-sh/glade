package apextest

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/testreport"
)

func TestCartDeliveryOriginalStateGateNative(t *testing.T) {
	const path = "testdata/conformance/g2p_cart_originals/org.tsv"
	read := func(name string) string {
		t.Helper()
		b, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	lines := strings.Split(strings.TrimSpace(read(path)), "\n")
	if len(lines) != 3 {
		t.Fatalf("incomplete capture in %s", path)
	}
	seen := map[string]bool{}
	for i, line := range lines[1:] {
		cols := strings.Split(line, "\t")
		if len(cols) != 8 || cols[1] != "66.0" || cols[2] != "istest" {
			t.Fatalf("%s:%d invalid row", path, i+2)
		}
		api, family, name := cols[1], cols[3], cols[4]
		if seen[name] || (name != "SyntheticTaxControls" && name != "SyntheticTaxRoute") {
			t.Fatalf("%s:%d unexpected class", path, i+2)
		}
		seen[name] = true
		t.Run(family, func(t *testing.T) {
			citation := fmt.Sprintf("NATIVE %s %s:%d istest %s", family, path, i+2, api)
			if cols[5] != "true" || cols[6] != "[]" {
				t.Fatalf("%s: expected the recorded deployment to succeed", citation)
			}
			base := filepath.Join("testdata/conformance", family)
			dir := t.TempDir()
			writeFile(t, filepath.Join(dir, "sfdx-project.json"), fmt.Sprintf(`{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":%q}`, api))
			writeFile(t, filepath.Join(dir, "config/project-scratch-def.json"), read(filepath.Join(base, "project-scratch-def.json")))
			rel := filepath.Join("force-app/main/default/classes", name+".cls")
			class := filepath.Join(dir, rel)
			writeFile(t, class, read(filepath.Join(base, "project", rel)))
			writeFile(t, class+"-meta.xml", fmt.Sprintf(`<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>%s</apiVersion><status>Active</status></ApexClass>`, api))
			index := loadTestIndex(t, dir)
			result := sema.Analyze(index)
			if result.HasErrors() {
				t.Fatalf("%s: Glade compile errors %v", citation, result.Diagnostics)
			}
			var expected map[string]string
			if err := json.Unmarshal([]byte(cols[7]), &expected); err != nil {
				t.Fatal(err)
			}
			run := Run(index, Options{SelectedClasses: []string{name}, NoDiskCache: true, Parallelism: 1})
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != len(expected) {
				t.Fatalf("%s: test selection %+v", citation, run.Summary())
			}
			for _, c := range run.Suites[0].Cases {
				outcome := string(c.Status)
				switch c.Status {
				case testreport.StatusPass:
					outcome = "Pass"
				case testreport.StatusFail:
					outcome = "Fail"
					if c.Problem != nil {
						outcome += " " + c.Problem.Type + ": " + c.Problem.ResultMessage()
					}
				}
				if expected[c.MethodName] != outcome {
					t.Errorf("%s %s: native %q, Glade %q", citation, c.MethodName, expected[c.MethodName], outcome)
				}
			}
		})
	}
}
