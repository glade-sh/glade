package apextest_test

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/sema"
)

func TestC11DeniedChildLookup(t *testing.T) {
	root := filepath.Join("testdata", "conformance", "c11sharing_child_denied")
	expected := map[string]map[string]any{}
	for _, line := range strings.Split(strings.TrimSpace(string(c12Read(t, filepath.Join(root, "org.tsv")))), "\n")[1:] {
		parts := strings.SplitN(line, "\t", 3)
		if len(parts) != 3 {
			t.Fatal("native row")
		}
		var row map[string]any
		if err := json.Unmarshal([]byte(parts[2]), &row); err != nil {
			t.Fatal(err)
		}
		expected[parts[0]] = row
	}
	// The oracle grid records the same denial for the hidden-only
	// childProjection method at every API (complete.jsonl 97167-97185 and
	// 114153-114171), so both captured methods run through each case.
	for _, tc := range []struct{ api, class, marker string }{
		{"50.0", "C11Q3R62C1", "c11.Q3.restricted.api62"},
		{"61.0", "C11Q3R62C1", "c11.Q3.restricted.api62"},
		{"62.0", "C11Q3R62C1", "c11.Q3.restricted.api62"},
		{"67.0", "C11Q3R67C1", "c11.Q3.restricted.api67"},
		{"68.0", "C11Q3R67C1", "c11.Q3.restricted.api67"},
	} {
		for _, method := range []string{"positiveChildProjection", "childProjection"} {
			t.Run(tc.api+"/"+method, func(t *testing.T) {
				project := filepath.Join(root, "project")
				if tc.api != "62.0" && tc.api != "67.0" {
					staged := t.TempDir()
					if err := os.CopyFS(staged, os.DirFS(project)); err != nil {
						t.Fatal(err)
					}
					metadata := filepath.Join(staged, "packet", "classes", tc.class+".cls-meta.xml")
					body := fmt.Sprintf(`<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>%s</apiVersion><status>Active</status></ApexClass>`, tc.api)
					c12WriteFile(t, metadata, []byte(body))
					project = staged
				}
				index := c12LoadIndex(t, project)
				analysis := sema.Analyze(index)
				if index.HasErrors() || analysis.HasErrors() {
					t.Fatal("source diagnostics")
				}
				c12VerifyContext(t, index, tc.class, "", tc.api)
				report := apextest.Run(index, apextest.Options{SelectedClasses: []string{tc.class}, SelectedMethod: method, NoDiskCache: true, Parallelism: 1})
				if len(report.Suites) != 1 || len(report.Suites[0].Cases) != 1 {
					t.Fatal("selection mismatch")
				}
				raw, err := c12CapturePayload(report.Suites[0].Cases[0], tc.class, method, tc.marker+"|Q3."+method)
				if err != nil {
					t.Fatal(err)
				}
				var got map[string]any
				if err := json.Unmarshal(raw, &got); err != nil {
					t.Fatal(err)
				}
				actual := map[string]any{"status": got["status"], "stage": got["stage"], "exception": got["exception"]}
				if !reflect.DeepEqual(actual, expected[tc.api]) {
					t.Fatalf("denied lookup differs: %v", actual)
				}
			})
		}
	}
}
