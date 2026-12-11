package apextest

import (
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/automation"
)

func TestFlowFilteredConflictNative(t *testing.T) {
	const fixture = "testdata/conformance/flow_filtered_conflict"
	data, err := os.ReadFile(filepath.Join(fixture, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	rows := make(map[string]map[string]any)
	for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n")[1:] {
		cells := strings.SplitN(line, "\t", 4)
		if len(cells) != 4 || cells[1] != "istest" {
			t.Fatalf("bad native row %q", line)
		}
		var value any
		if err := json.Unmarshal([]byte(cells[3]), &value); err != nil {
			t.Fatal(err)
		}
		if rows[cells[0]] == nil {
			rows[cells[0]] = map[string]any{}
		}
		if _, exists := rows[cells[0]][cells[2]]; exists {
			t.Fatalf("duplicate native observation for %s/%s", cells[0], cells[2])
		}
		rows[cells[0]][cells[2]] = value
	}
	apis := []string{"50.0", "51.0", "52.0", "53.0", "54.0", "55.0", "56.0", "57.0", "58.0", "59.0", "60.0", "61.0", "62.0", "63.0", "64.0", "65.0", "66.0", "67.0", "68.0"}
	if len(rows) != len(apis) {
		t.Fatalf("native observation versions=%d, want %d", len(rows), len(apis))
	}
	for _, api := range apis {
		t.Run(api, func(t *testing.T) {
			if len(rows[api]) != 1 {
				t.Fatalf("missing native observations for %s", api)
			}
			root := t.TempDir()
			sourceRoot := filepath.Join(fixture, "project")
			err := filepath.WalkDir(sourceRoot, func(path string, entry fs.DirEntry, err error) error {
				if err != nil || entry.IsDir() {
					return err
				}
				body, err := os.ReadFile(path)
				if err != nil {
					return err
				}
				rel, err := filepath.Rel(sourceRoot, path)
				if err != nil {
					return err
				}
				source := strings.ReplaceAll(string(body), "<apiVersion>62.0</apiVersion>", "<apiVersion>"+api+"</apiVersion>")
				if rel == "sfdx-project.json" && api != "62.0" && api != "67.0" {
					source = strings.Replace(source, `"sourceApiVersion":"62.0"`, `"sourceApiVersion":"`+api+`"`, 1)
				}
				writeFile(t, filepath.Join(root, rel), source)
				return nil
			})
			if err != nil {
				t.Fatal(err)
			}
			if checkFlowFilteredDeployment(t, root, api, rows[api]["2"]) {
				return
			}
			index := loadTestIndex(t, root)
			result := Run(index, Options{SelectedClasses: []string{"FlowBatchProbeTest"}, SelectedMethod: "observe", RuntimeRESTAPIVersion: "67.0", NoDiskCache: true, Parallelism: 1})
			if result.Summary().Total != 1 || len(result.Suites) != 1 || len(result.Suites[0].Cases) != 1 {
				t.Fatalf("unexpected selection: %+v; %s", result.Summary(), firstRunProblem(result))
			}
			problem := result.Suites[0].Cases[0].Problem
			if problem == nil || !strings.HasSuffix(problem.Type, "AssertException") {
				t.Fatalf("missing captured assertion: %+v", problem)
			}
			checkFlowFollowupsPayload(t, problem.Message, "FLOWCONFLICT|", rows[api])
		})
	}
}

// The named Apex case cannot run when Salesforce rejects its Flow deployment.
func checkFlowFilteredDeployment(t *testing.T, root, api string, observation any) bool {
	t.Helper()
	fields, _ := observation.(map[string]any)
	want, rejected := fields["deployError"]
	path := filepath.Join(root, "force-app", "main", "default", "flows", "FlowCoreAOOutput.flow-meta.xml")
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	got := automation.SelectedFlowDeploymentProblem(api, path, body)
	if rejected {
		if len(fields) != 1 || want != got {
			t.Fatalf("Flow deployment: native=%v, Glade=%q", want, got)
		}
	} else if got != "" {
		t.Fatalf("native Flow deployed, Glade=%q", got)
	}
	return rejected
}
