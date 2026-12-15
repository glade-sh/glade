package apextest

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/sema"
)

// TestG2P037UndeleteNativeConformance replays the saved Case probes from
// g2p-037 at each captured source API.
func TestG2P037UndeleteNativeConformance(t *testing.T) {
	const family = "g2p_undelete"
	dir := filepath.Join("testdata", "conformance", family)
	rows := readReleaseGateTSV(t, filepath.Join(dir, "org.tsv"), "id,api,route,compiled,success,outcome,class_api,trigger_api,residue")
	byAPI := map[string][]int{}
	var apis []string
	for i, row := range rows {
		if row[2] != "istest" {
			t.Fatalf("%s/org.tsv:%d: unexpected route %s", family, i+2, row[2])
		}
		if _, ok := byAPI[row[1]]; !ok {
			apis = append(apis, row[1])
		}
		byAPI[row[1]] = append(byAPI[row[1]], i)
	}
	for _, api := range apis {
		t.Run(api, func(t *testing.T) {
			root := g2p037Project(t, filepath.Join(dir, "source"), api)
			index := loadTestIndex(t, root)
			analysis := sema.Analyze(index)
			failing := map[string]bool{}
			for _, d := range analysis.Diagnostics {
				if d.Severity == "error" {
					failing[strings.ToLower(strings.TrimSuffix(filepath.Base(d.File), ".cls"))] = true
				}
			}
			var selected []string
			for _, i := range byAPI[api] {
				if rows[i][3] == "true" {
					selected = append(selected, rows[i][0])
				}
			}
			observations := make(map[string]string, len(selected))
			if len(selected) > 0 {
				run := Run(index, Options{SelectedClasses: selected, SelectedMethod: "probe", NoDiskCache: true, Parallelism: 1})
				if len(run.Suites) != len(selected) {
					t.Fatalf("got %d probe suites, want %d", len(run.Suites), len(selected))
				}
				for _, suite := range run.Suites {
					if len(suite.Cases) != 1 {
						t.Fatalf("%s: got %d probes, want one", suite.Name, len(suite.Cases))
					}
					c := suite.Cases[0]
					if _, duplicate := observations[c.ClassName]; duplicate || c.MethodName != "probe" {
						t.Fatalf("unexpected probe result %s.%s", c.ClassName, c.MethodName)
					}
					got := "probe=" + string(c.Status)
					if c.Problem != nil {
						got = "probe=Fail " + c.Problem.Type + ": " + c.Problem.Message
					}
					observations[c.ClassName] = got
				}
			}
			for _, i := range byAPI[api] {
				row := rows[i]
				id, want := row[0], row[5]
				line := i + 2
				t.Run(id, func(t *testing.T) {
					if row[3] != "true" {
						if !failing[strings.ToLower(id)] {
							t.Fatalf("NATIVE compile error %s/org.tsv:%d istest %s\nnative=%q\nglade compiled the class", family, line, api, want)
						}
						return
					}
					got := observations[id]
					// The scrubbed rows drop trailing blanks.
					if strings.TrimSpace(got) != strings.TrimSpace(want) {
						t.Fatalf("NATIVE %s %s/org.tsv:%d istest %s\nnative=%q\nglade =%q", id, family, line, api, want, got)
					}
				})
			}
		})
	}
}

func g2p037Project(t *testing.T, source, api string) string {
	t.Helper()
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":%q}`, api))
	err := filepath.WalkDir(source, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		body, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(source, path)
		if err != nil {
			return err
		}
		writeFile(t, filepath.Join(root, "force-app", "main", "default", rel), strings.ReplaceAll(string(body), "__API__", api))
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return root
}
