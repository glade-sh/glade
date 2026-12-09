package apextest

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// Replay the captured 62/67/68 named and test-method Date controls through
// the project runner, including the ordinary and strict null variants.
func TestJSONDateAPI68CapturedProject(t *testing.T) {
	index := loadTestIndex(t, "testdata/conformance/api68plumb_date_probe/named-project")
	run := Run(index, Options{})
	if got := run.Summary(); got.Total != 12 || got.Passed != 12 {
		data, _ := json.Marshal(run)
		t.Fatalf("captured Date project: %s", data)
	}
}

// Replay the Date probe callers and test methods against each source version's org.tsv rows.
func TestJSONDateNativeMatrix(t *testing.T) {
	const dir = "testdata/conformance/api68plumb_date_probe"
	const project = dir + "/named-project"
	byVersion := map[string]map[string]map[string]string{}
	for _, row := range readNativeTSV(t, dir+"/org.tsv") {
		api, key := row["source_api"], row["route"]+"/"+row["case_id"]
		if byVersion[api] == nil {
			byVersion[api] = map[string]map[string]string{}
		}
		if byVersion[api][key] != nil {
			t.Fatalf("duplicate Date capture %s/%s", api, key)
		}
		byVersion[api][key] = row
	}
	for major := 50; major <= 68; major++ {
		api := fmt.Sprintf("%d.0", major)
		t.Run(api, func(t *testing.T) {
			rows := byVersion[api]
			if len(rows) != 15 {
				t.Fatalf("got %d of 15 native rows", len(rows))
			}
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), strings.ReplaceAll(readTestFile(t, project+"/sfdx-project.json"), "68.0", api))
			const classes = "force-app/main/default/classes"
			for _, class := range []string{"OwnedDateProbe62", "OwnedDateAdjacent62", "OwnedDateProbeTest62", "OwnedDateAdjacentTest62"} {
				for _, ext := range []string{".cls", ".cls-meta.xml"} {
					name := filepath.Join(classes, class+ext)
					body := readTestFile(t, filepath.Join(project, name))
					writeFile(t, filepath.Join(root, name), strings.ReplaceAll(body, "<apiVersion>62.0", "<apiVersion>"+api))
				}
			}
			index := loadTestIndex(t, root)
			runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true})
			check := func(path string, expected []string) {
				t.Helper()
				result, err := runAnonymousObservation(t, runner, index, readTestFile(t, path), api)
				if err != nil || !slices.Equal(result.Debug, expected) {
					t.Errorf("%s: got %q (%v), native %q", filepath.Base(path), result.Debug, err, expected)
				}
			}
			var direct, adjacent []string
			for _, id := range []string{"boundary", "date-null", "date-valid"} {
				direct = append(direct, "API68PLUMB|"+id+"|"+rows["anonymous/"+id]["observation"])
			}
			check(dir+"/source.apex", direct)
			check(project+"/named62.apex", []string{
				"API68NAMED|rejected|" + rows["named/date-null"]["observation"],
				"API68NAMED|accepted|" + rows["named/date-valid"]["observation"],
			})
			for i, id := range []string{"date-null", "quoted-null", "strict-null", "strict-quoted-null"} {
				adjacent = append(adjacent,
					fmt.Sprintf("API68ADJ|direct|%d|%s", i, rows["anonymous/"+id]["observation"]),
					fmt.Sprintf("API68ADJ|named|%d|%s", i, rows["named/"+id]["observation"]))
			}
			check(project+"/adjacent62.apex", adjacent)
			result := Run(index, Options{})
			if got := result.Summary().Total; got != 4 {
				t.Fatalf("ran %d of 4 Date test methods", got)
			}
			for _, suite := range result.Suites {
				for _, c := range suite.Cases {
					id := c.MethodName
					if c.ClassName == "OwnedDateAdjacentTest62" {
						id = "adjacent-" + id
					}
					want := rows["isTest/"+id]
					if strings.ToUpper(string(c.Status)) != want["outcome"] || (c.Problem != nil && c.Problem.ResultMessage() != want["observation"]) {
						t.Errorf("%s: got %s (%+v), native %s (%s)", id, c.Status, c.Problem, want["outcome"], want["observation"])
					}
				}
			}
		})
	}
}
