package apextest

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/testreport"
)

func TestDefaultAccountFieldAccessNativeConformance(t *testing.T) {
	const fixture = "testdata/conformance/g2p_fls"
	rows := readReleaseGateTSV(t, filepath.Join(fixture, "org.tsv"), "id,api,route,compiled,success,outcome,class_api,trigger_api,residue")
	byAPI := make(map[string][]int)
	for i, row := range rows {
		if row[2] != "istest" {
			t.Fatalf("org.tsv:%d: unexpected route %s", i+2, row[2])
		}
		byAPI[row[1]] = append(byAPI[row[1]], i)
	}

	for version := 50; version <= 68; version++ {
		api := fmt.Sprintf("%d.0", version)
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":%q}`, api))
			dir := filepath.Join(root, "force-app", "main", "default")
			if err := os.CopyFS(dir, os.DirFS(filepath.Join(fixture, "source"))); err != nil {
				t.Fatal(err)
			}
			sidecars, err := filepath.Glob(filepath.Join(dir, "classes", "*.cls-meta.xml"))
			if err != nil {
				t.Fatal(err)
			}
			for _, file := range sidecars {
				content, err := os.ReadFile(file)
				if err != nil {
					t.Fatal(err)
				}
				writeFile(t, file, strings.ReplaceAll(string(content), "__API__", api))
			}

			index := loadTestIndex(t, root)
			analysis := sema.Analyze(index)
			for _, i := range byAPI[api] {
				row := rows[i]
				id, want := row[0], row[5]
				t.Run(id, func(t *testing.T) {
					if row[3] == "false" {
						_, want, ok := strings.Cut(want, id+": ")
						if !ok {
							t.Fatalf("org.tsv:%d: missing diagnostic", i+2)
						}
						var got []string
						for _, d := range analysis.Diagnostics {
							if d.Severity == "error" && filepath.Base(d.File) == id+".cls" {
								message := d.NativeMessage
								if message == "" {
									message = d.Message
								}
								got = append(got, message)
							}
						}
						if len(got) != 1 || got[0] != want {
							t.Fatalf("org.tsv:%d: compile diagnostic = %q, want %q", i+2, got, want)
						}
						return
					}

					run := Run(index, Options{SelectedClasses: []string{id}, SelectedMethod: "probe", NoDiskCache: true, Parallelism: 1})
					if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
						t.Fatalf("org.tsv:%d: expected one test outcome for %s: %s", i+2, id, firstRunProblem(run))
					}
					c := run.Suites[0].Cases[0]
					got := "probe=" + string(c.Status)
					if c.Status == testreport.StatusFail && c.Problem != nil {
						got = "probe=Fail" + " " + c.Problem.Type + ": " + c.Problem.Message
					}
					// The capture trims trailing blanks from reported outcomes.
					if strings.TrimRight(got, " ") != want {
						t.Fatalf("org.tsv:%d: outcome = %q\nwant %q", i+2, got, want)
					}
				})
			}
		})
	}
}
