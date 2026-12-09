package apextest

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/sema"
)

// NATIVE runAs filtered Contact reads g2p_runas_filtered_query_visibility/org.tsv:218 Apex test 62.0
// NATIVE Account-share revoke g2p_runas_filtered_query_visibility/org.tsv:219 Apex test 62.0
// NATIVE file and feed reads g2p_runas_filtered_query_visibility/org.tsv:314 Apex test 67.0
// NATIVE rows: every probe of the filtered-Contact-visibility review (static,
// explicit-mode, dynamic, bind, aggregate, windowed, relationship, locator,
// UserRecordAccess, SOSL, controller, Flow, duplicate-rule, file and revoked
// Account-share reads) captured at API 50.0 through 68.0.
func TestG2pRunAsFilteredQueryVisibilityNativeConformance(t *testing.T) {
	dir := filepath.Join("testdata", "conformance", "g2p_runas_filtered_query_visibility")
	raw, err := os.Open(filepath.Join(dir, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer raw.Close()
	reader := csv.NewReader(raw)
	reader.Comma = '\t'
	reader.LazyQuotes = true
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 343 || strings.Join(rows[0], ",") != "source_api,class,method,observation" {
		t.Fatal("incomplete native observations")
	}
	type key struct{ api, class string }
	byClass := map[key][]int{}
	var apis []string
	for i, row := range rows[1:] {
		k := key{row[0], row[1]}
		if len(byClass[k]) == 0 && row[1] == "G2pModeTest" {
			apis = append(apis, row[0])
		}
		byClass[k] = append(byClass[k], i+1)
	}
	for _, api := range apis {
		api := api
		runConformanceAPIVersion(t, api, func(t *testing.T) {
			root := t.TempDir()
			project := filepath.Join(dir, "project")
			err := filepath.WalkDir(project, func(path string, entry fs.DirEntry, err error) error {
				if err != nil || entry.IsDir() {
					return err
				}
				body, err := os.ReadFile(path)
				if err != nil {
					return err
				}
				name, err := filepath.Rel(project, path)
				if err != nil {
					return err
				}
				content := string(body)
				if strings.HasSuffix(name, ".cls-meta.xml") {
					content = strings.Replace(content, "<apiVersion>62.0</apiVersion>", "<apiVersion>"+api+"</apiVersion>", 1)
				}
				if strings.HasSuffix(name, ".flow-meta.xml") && !strings.Contains(content, "<apiVersion>62.0</apiVersion>") {
					return fmt.Errorf("%s: captured Flow API version must be 62.0", name)
				}
				writeFile(t, filepath.Join(root, name), content)
				return nil
			})
			if err != nil {
				t.Fatal(err)
			}
			index := loadTestIndex(t, root)
			analysis := sema.Analyze(index)
			if index.HasErrors() || analysis.HasErrors() {
				t.Fatalf("native source compiled; Glade diagnostics: %v %v", index.Diagnostics, analysis.Diagnostics)
			}
			for _, class := range []string{"G2pCoreTest", "G2pModeTest", "G2pBindsTest", "G2pCursorTest"} {
				class := class
				want := byClass[key{api, class}]
				run := Run(index, Options{SelectedClasses: []string{class}, NoDiskCache: true, Parallelism: 1})
				if len(run.Suites) != 1 {
					t.Fatalf("%s: expected one suite: %+v", class, run.Summary())
				}
				results := map[string]string{}
				for _, c := range run.Suites[0].Cases {
					if c.Problem == nil {
						results[c.MethodName] = "PASS"
						continue
					}
					if _, payload, ok := strings.Cut(c.Problem.Message, "OBSERVED|"+c.MethodName+"|"); ok && strings.HasSuffix(c.Problem.Type, "AssertException") {
						results[c.MethodName] = payload
						continue
					}
					results[c.MethodName] = "ERROR " + c.Problem.Type + ": " + c.Problem.Message
				}
				if len(results) != len(want) {
					t.Fatalf("%s: Glade ran %d methods, native observed %d", class, len(results), len(want))
				}
				for _, rowIndex := range want {
					row := rows[rowIndex]
					method := row[2]
					t.Run(class+"/"+method, func(t *testing.T) {
						got, ok := results[method]
						if !ok {
							t.Fatalf("method missing from Glade run")
						}
						if strings.HasPrefix(row[3], "ERROR ") {
							if got != row[3] {
								t.Fatalf("g2p_runas_filtered_query_visibility/org.tsv:%d: native=%s; Glade=%s", rowIndex+1, row[3], got)
							}
							return
						}
						var gotJSON, wantJSON map[string]any
						if json.Unmarshal([]byte(got), &gotJSON) != nil || json.Unmarshal([]byte(row[3]), &wantJSON) != nil {
							t.Fatalf("invalid observation: native=%s; Glade=%s", row[3], got)
						}
						if !reflect.DeepEqual(gotJSON, wantJSON) {
							t.Fatalf("g2p_runas_filtered_query_visibility/org.tsv:%d: native=%s; Glade=%s", rowIndex+1, row[3], got)
						}
					})
				}
			}
		})
	}
}
