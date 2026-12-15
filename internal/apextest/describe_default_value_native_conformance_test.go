package apextest

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/typesys"
)

func TestDescribeDefaultValueNativeConformance(t *testing.T) {
	const fixture = "testdata/conformance/describe_default_value"
	index := loadDescribeNativeIndex(t, fixture, "DefaultProbe", "DefaultMatrix", "DefaultProbeTest")
	for _, api := range nativeAPIs50Through68() {
		class := "DefaultProbeTest" + strings.TrimSuffix(api, ".0")
		t.Run(class, func(t *testing.T) {
			opts := Options{SelectedClasses: []string{class}, SelectedMethod: "observe", NoDiskCache: true, Parallelism: 1, PerfCounters: true}
			for pass := 0; pass < 2; pass++ {
				if pass == 1 {
					ResetPerfCounters()
				}
				run := Run(index, opts)
				if pass == 1 {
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
					t.Fatalf("native test passed; Glade: %+v", summary)
				}
			}
		})
	}
}

// loadDescribeNativeIndex versions the original cases without adding duplicate fixture classes.
func loadDescribeNativeIndex(t *testing.T, fixture string, classBases ...string) typesys.Index {
	t.Helper()
	root := copyPermsetMutingProject(t, filepath.Join(fixture, "project"), "62.0")
	dir := filepath.Join(root, "force-app/main/default/classes")
	for _, api := range nativeAPIs50Through68() {
		if api == "62.0" || api == "67.0" {
			continue
		}
		version := strings.TrimSuffix(api, ".0")
		replacements := make([]string, 0, 2*len(classBases))
		for _, base := range classBases {
			replacements = append(replacements, base+"62", base+version)
		}
		rename := strings.NewReplacer(replacements...)
		for _, base := range classBases {
			source := readTestFile(t, filepath.Join(dir, base+"62.cls"))
			path := filepath.Join(dir, base+version+".cls")
			writeFile(t, path, rename.Replace(source))
			writeFile(t, path+"-meta.xml", gapClassMeta(api))
		}
	}
	return loadTestIndex(t, root)
}
