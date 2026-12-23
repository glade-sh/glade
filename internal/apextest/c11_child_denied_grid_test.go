package apextest_test

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/sema"
)

// TestC11DeniedChildLookupEveryAPI replays the two captured denied-child
// classes, both methods, at every API from 50.0 to 68.0. Each cell is one
// native row:
//
//	NATIVE lookup-map c11sharing_child_denied_grid/org.tsv:2-77 istest 50.0-68.0
//
// (RUN-FACTS.txt maps every line to its grid key and complete.jsonl line.)
// The rule is C1 of docs/api68/api68-query-proj-child-lookup.md: a saved test
// inside runAs, a WITH USER_MODE parent query of Id and one child subquery
// through the exact __r relationship, a readable parent and child object and
// an unreadable child lookup fail with "Didn't understand relationship" and
// getInaccessibleFields() == {<child>=[<lookup>]}. A source API below 50.0
// runs at effective API 50.0, so it has no separate cell.
func TestC11DeniedChildLookupEveryAPI(t *testing.T) {
	root := filepath.Join("testdata", "conformance", "c11sharing_child_denied_grid")
	type cell struct{ api, class, method string }
	expected := map[cell]map[string]any{}
	var apis []string
	for _, line := range strings.Split(strings.TrimSpace(string(c12Read(t, filepath.Join(root, "org.tsv")))), "\n")[1:] {
		parts := strings.Split(line, "\t")
		if len(parts) != 5 || parts[3] != "fail" {
			t.Fatalf("native row %q", line)
		}
		var row map[string]any
		if err := json.Unmarshal([]byte(parts[4]), &row); err != nil {
			t.Fatal(err)
		}
		key := cell{parts[0], parts[1], parts[2]}
		if _, dup := expected[key]; dup {
			t.Fatalf("duplicate native row %v", key)
		}
		expected[key] = row
		if !slices.Contains(apis, parts[0]) {
			apis = append(apis, parts[0])
		}
	}
	if len(expected) != 76 || len(apis) != 19 {
		t.Fatalf("expected 76 native rows over 19 APIs, got %d rows over %d APIs", len(expected), len(apis))
	}
	classes := map[string]string{"C11Q3R62C1": "c11.Q3.restricted.api62", "C11Q3R67C1": "c11.Q3.restricted.api67"}
	methods := []string{"childProjection", "positiveChildProjection"}
	for _, api := range apis {
		t.Run(api, func(t *testing.T) {
			staged := t.TempDir()
			if err := os.CopyFS(staged, os.DirFS(filepath.Join("testdata", "conformance", "c11sharing_child_denied", "project"))); err != nil {
				t.Fatal(err)
			}
			for class := range classes {
				body := fmt.Sprintf(`<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>%s</apiVersion><status>Active</status></ApexClass>`, api)
				c12WriteFile(t, filepath.Join(staged, "packet", "classes", class+".cls-meta.xml"), []byte(body))
			}
			index := c12LoadIndex(t, staged)
			if analysis := sema.Analyze(index); index.HasErrors() || analysis.HasErrors() {
				t.Fatal("source diagnostics")
			}
			for _, class := range []string{"C11Q3R62C1", "C11Q3R67C1"} {
				c12VerifyContext(t, index, class, "", api)
				for _, method := range methods {
					t.Run(class+"/"+method, func(t *testing.T) {
						report := apextest.Run(index, apextest.Options{SelectedClasses: []string{class}, SelectedMethod: method, NoDiskCache: true, Parallelism: 1})
						if len(report.Suites) != 1 || len(report.Suites[0].Cases) != 1 {
							t.Fatal("selection mismatch")
						}
						raw, err := c12CapturePayload(report.Suites[0].Cases[0], class, method, classes[class]+"|Q3."+method)
						if err != nil {
							t.Fatal(err)
						}
						var got map[string]any
						if err := json.Unmarshal(raw, &got); err != nil {
							t.Fatal(err)
						}
						actual := map[string]any{"status": got["status"], "stage": got["stage"], "exception": got["exception"]}
						want := expected[cell{api, class, method}]
						if !reflect.DeepEqual(actual, want) {
							t.Fatalf("denied child lookup differs from %v: %s", want, raw)
						}
					})
				}
			}
		})
	}
}
