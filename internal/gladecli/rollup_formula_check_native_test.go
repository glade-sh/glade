package gladecli

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
)

// NATIVE roll-up over a $Setup formula, created together: only the summary field is rejected
// setup_formula_automation/org.tsv:10 deploy 59.0, :4 deploy 62.0, :12 deploy 68.0.
// NATIVE the "derived values" message on the formula appears only when an existing
// roll-up's formula is updated (setup_formula_automation/org.tsv:14-16), which a project check cannot see.
func TestRollupHierarchyFormulaNativeConformance(t *testing.T) {
	for version := 50; version <= 68; version++ {
		api := fmt.Sprintf("%d.0", version)
		t.Run(api, func(t *testing.T) { testRollupHierarchyFormulaNativeConformance(t, api) })
	}
}

func testRollupHierarchyFormulaNativeConformance(t *testing.T, api string) {
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"`+api+`","packageDirectories":[{"path":"force-app","default":true}]}`)
	fixture := "../apextest/testdata/conformance/setup_formula_automation/project/rollup"
	const source = "force-app/main/default"
	const childField = "objects/ChildProbe__c/fields/Amount__c.field-meta.xml"
	const summaryField = "objects/ParentProbe__c/fields/Total__c.field-meta.xml"
	err := filepath.WalkDir(fixture, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		relative, err := filepath.Rel(fixture, path)
		if err != nil {
			return err
		}
		body, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		writeTestFile(t, filepath.Join(root, source, relative), string(body))
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}

	check := func() (int, map[string]string) {
		t.Helper()
		var out, stderr bytes.Buffer
		code := Run(context.Background(), []string{"check", "--project", root, "--json", "--no-progress", "--no-cache"}, &out, &stderr)
		var report diagnostic.Report
		if err := json.Unmarshal(out.Bytes(), &report); err != nil {
			t.Fatalf("decode check report: %v\n%s\n%s", err, out.String(), stderr.String())
		}
		errors := make(map[string]string)
		for _, d := range report.Diagnostics {
			if d.Severity == diagnostic.Error {
				errors[filepath.ToSlash(d.File)] = d.Message
			}
		}
		return code, errors
	}
	want := map[string]string{
		source + "/" + summaryField: "The summarized field in not deterministic.",
	}
	if code, errors := check(); code != 1 || !reflect.DeepEqual(errors, want) {
		t.Errorf("native errors=%+v, Glade exit=%d diagnostics=%+v", want, code, errors)
	}

	path := filepath.Join(root, source, childField)
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, path, strings.ReplaceAll(string(body), "IF($Setup.Prefs__c.Flag__c, 1, 2)", "1 + 2"))
	if code, errors := check(); code != 0 || len(errors) != 0 {
		t.Errorf("constant formula produced Glade exit=%d diagnostics=%+v", code, errors)
	}
}
