package apextest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/testutil"
)

// Native @IsTest outcomes are in ../sema/testdata/schema_shorthand/org.tsv.
func TestSchemaShorthandNativeProject(t *testing.T) {
	fixture := filepath.Join("testdata", "conformance", "schema_shorthand_project", "project")
	root := t.TempDir()
	if err := os.CopyFS(root, os.DirFS(fixture)); err != nil {
		t.Fatal(err)
	}
	const template = "ShorthandProbe62"
	source, err := os.ReadFile(filepath.Join(root, "classes", template+".cls"))
	if err != nil {
		t.Fatal(err)
	}
	metadata, err := os.ReadFile(filepath.Join(root, "classes", template+".cls-meta.xml"))
	if err != nil {
		t.Fatal(err)
	}
	var classes []string
	for _, api := range testutil.ApexCaptureAPIs() {
		class := "ShorthandProbe" + strings.TrimSuffix(api, ".0")
		classes = append(classes, class)
		if api != "62.0" && api != "67.0" {
			writeFile(t, filepath.Join(root, "classes", class+".cls"), strings.ReplaceAll(string(source), template, class))
			writeFile(t, filepath.Join(root, "classes", class+".cls-meta.xml"), strings.ReplaceAll(string(metadata), "62.0", api))
		}
	}
	index := loadTestIndex(t, root)
	for _, class := range classes {
		t.Run(class, func(t *testing.T) {
			opts := Options{SelectedClasses: []string{class}, SelectedMethod: "run", NoDiskCache: true, Parallelism: 1, PerfCounters: true}
			for _, runName := range []string{"initial", "warm"} {
				ResetPerfCounters()
				run := Run(index, opts)
				if runName == "warm" {
					if phases := SnapshotPerfCounters().Phases; phases.MemoryCacheHits != 1 || phases.CacheMisses != 0 {
						t.Fatalf("warm project cache: %+v", phases)
					}
				}
				if summary := run.Summary(); summary.Total != 1 || summary.Passed != 1 || summary.Failed != 0 || summary.Errors != 0 {
					for _, suite := range run.Suites {
						for _, c := range suite.Cases {
							if c.Problem != nil {
								t.Logf("%s: %+v", c.MethodName, *c.Problem)
							}
						}
					}
					t.Fatalf("%s: native test passed; Glade: %+v", runName, summary)
				}
			}
		})
	}
}
