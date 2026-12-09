// Native row: internal/apextest/testdata/conformance/flow_related_fields/org.tsv
// 67.0 istest: generatedSoqlRelationshipFilterCount=1.
package apextest

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/sema"
)

func TestFlowRelatedFieldsNativeConformance(t *testing.T) {
	const directory = "testdata/conformance/flow_related_fields"
	capture, err := os.ReadFile(filepath.Join(directory, "RUN-FACTS.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(capture), "native_complete=true\n") {
		t.Fatal("incomplete native capture")
	}
	raw, err := os.ReadFile(filepath.Join(directory, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	rows := strings.Split(strings.TrimSpace(string(raw)), "\n")
	const minAPI, maxAPI = 50, 68
	if len(rows)-1 != maxAPI-minAPI+1 || rows[0] != "source_api\troute\tobservation" {
		t.Fatal("expected one native observation for every API from 50.0 through 68.0")
	}
	seen := map[string]bool{}
	for _, row := range rows[1:] {
		columns := strings.SplitN(row, "\t", 3)
		if len(columns) != 3 || columns[1] != "istest" || seen[columns[0]] {
			t.Fatalf("invalid or duplicate native observation: %q", row)
		}
		api := columns[0]
		major := strings.TrimSuffix(api, ".0")
		version, err := strconv.Atoi(major)
		if err != nil || version < minAPI || version > maxAPI || api != fmt.Sprintf("%d.0", version) {
			t.Fatalf("invalid native API %q", api)
		}
		seen[api] = true
		t.Run(api+"/istest", func(t *testing.T) {
			var want map[string]any
			if err := json.Unmarshal([]byte(columns[2]), &want); err != nil {
				t.Fatal(err)
			}
			if len(want) != 6 || want["flowGetRecordsRelatedField"] == nil || want["relationshipSoqlSelection"] == nil || want["generatedSoqlRelationshipFilterCount"] != float64(1) || want["generatedSoqlAccountRelationshipFilterCount"] != float64(1) || want["relationshipSoqlSafeNavigationBindCount"] != float64(1) || want["relationshipSoqlSafeNavigationBindName"] == nil {
				t.Fatalf("native observation is missing a relationship behavior: %s", columns[2])
			}

			sourceAPI := "62"
			if api == "67.0" {
				sourceAPI = "67"
			}
			projectDirectory := filepath.Join(directory, "native", "api"+sourceAPI)
			root := t.TempDir()
			err := filepath.WalkDir(projectDirectory, func(path string, entry fs.DirEntry, err error) error {
				if err == nil && entry.IsDir() && strings.HasPrefix(entry.Name(), ".") {
					return filepath.SkipDir
				}
				if err != nil || entry.IsDir() {
					return err
				}
				body, err := os.ReadFile(path)
				if err != nil {
					return err
				}
				name, err := filepath.Rel(projectDirectory, path)
				if err != nil {
					return err
				}
				if sourceAPI != major {
					name = strings.ReplaceAll(name, "OwnedRelationshipProbe62", "OwnedRelationshipProbe"+major)
					switch {
					case strings.HasSuffix(name, ".cls"):
						text := strings.ReplaceAll(string(body), "Probe62", "Probe"+major)
						body = []byte(strings.ReplaceAll(text, "API 62", "API "+major))
					case strings.HasSuffix(name, ".cls-meta.xml"), strings.HasSuffix(name, ".flow-meta.xml"), name == "sfdx-project.json":
						body = []byte(strings.ReplaceAll(string(body), "62.0", api))
					}
				}
				if !strings.Contains(string(capture), fmt.Sprintf("source_sha256:%s:%s=%x\n", api, filepath.ToSlash(name), sha256.Sum256(body))) {
					t.Fatalf("native source mismatch: %s", name)
				}
				writeFile(t, filepath.Join(root, name), string(body))
				return nil
			})
			if err != nil {
				t.Fatal(err)
			}

			if api != "62.0" {
				// The API 67 capture and the recapture used this permission set.
				writeFile(t, filepath.Join(root, "glade.yml"), "test:\n  permissionSets: [Owned_Relationship_Probe_Access]\n")
			}
			index := loadTestIndex(t, root)
			if analysis := sema.Analyze(index); index.HasErrors() || analysis.HasErrors() {
				t.Fatalf("native source compiled; Glade diagnostics: %v %v", index.Diagnostics, analysis.Diagnostics)
			}
			class := "OwnedRelationshipProbe" + strings.TrimSuffix(api, ".0")
			run := Run(index, Options{SelectedClasses: []string{class}, SelectedMethod: "observe", NoDiskCache: true, Parallelism: 1})
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
				t.Fatalf("unexpected selection: %+v", run.Summary())
			}
			result := run.Suites[0].Cases[0]
			if result.Problem == nil || !strings.HasSuffix(result.Problem.Type, "AssertException") {
				t.Fatalf("missing observation assertion: %+v; problem: %+v", result, result.Problem)
			}
			_, payload, found := strings.Cut(result.Problem.Message, "OBSERVED|flowRelatedFields|")
			var got map[string]any
			if !found || json.Unmarshal([]byte(payload), &got) != nil {
				t.Fatalf("invalid Glade observation: %s", result.Problem.Message)
			}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("native=%s; Glade=%s", columns[2], payload)
			}
		})
	}
}
