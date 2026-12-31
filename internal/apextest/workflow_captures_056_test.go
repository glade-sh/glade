package apextest

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// TestWorkflowCapturesMatchNative logs every turn of the triggers of a record and
// of its parent when a workflow, a process or a flow writes the summed amount, and
// when a trigger refuses a record in the save that a workflow makes. A third
// capture writes the decimal places of each amount and total.
//
// NATIVE workflow_total/org.tsv, workflow_refusal/org.tsv and total_places/org.tsv, @IsTest at 50.0,
// 62.0, 67.0 and 68.0, the same in two orgs.
func TestWorkflowCapturesMatchNative(t *testing.T) {
	split := regexp.MustCompile(`(?:^|; )(\w+)=(Pass|Fail)`)
	cache := newConformanceProjectCache(t)
	for name, permissions := range map[string]string{"workflow_total": "WtAccess", "workflow_refusal": "WrAccess", "total_places": "DpAccess"} {
		dir := filepath.Join("testdata", "conformance", name)
		data, err := os.ReadFile(filepath.Join(dir, "org.tsv"))
		if err != nil {
			t.Fatal(err)
		}
		for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n")[1:] {
			row := strings.Split(line, "\t")
			api, answers := row[1], strings.ReplaceAll(row[5], `\n`, "\n")
			native := map[string]string{}
			at := split.FindAllStringSubmatchIndex(answers, -1)
			for i, m := range at {
				end := len(answers)
				if i+1 < len(at) {
					end = at[i+1][0]
				}
				native[answers[m[2]:m[3]]] = strings.TrimSpace(strings.TrimPrefix(answers[m[5]:end], " System.AssertException:"))
			}
			t.Run(name+"/"+api, func(t *testing.T) {
				files := map[string]string{
					"config/project-scratch-def.json": `{"edition":"Developer"}`,
					"glade.yml":                       "test:\n  permissionSets: [" + permissions + "]\n",
				}
				err := filepath.WalkDir(filepath.Join(dir, "force-app"), func(path string, entry fs.DirEntry, err error) error {
					if err != nil || entry.IsDir() {
						return err
					}
					text, err := os.ReadFile(path)
					rel, _ := filepath.Rel(dir, path)
					files[filepath.ToSlash(rel)] = strings.ReplaceAll(string(text), "__API__", api)
					return err
				})
				if err != nil {
					t.Fatal(err)
				}
				seen := 0
				for _, suite := range Run(cache.index(t, api, files), Options{NoDiskCache: true}).Suites {
					for _, result := range suite.Cases {
						want, ok := native[result.MethodName]
						if !ok {
							t.Errorf("no answer for %s", result.MethodName)
							continue
						}
						seen++
						got := ""
						if result.Problem != nil {
							got = result.Problem.Message
						}
						if got != want {
							t.Errorf("%s\n got %s\nwant %s", result.MethodName, got, want)
						}
					}
				}
				if seen != len(native) {
					t.Errorf("%d methods, want %d", seen, len(native))
				}
			})
		}
	}
}
