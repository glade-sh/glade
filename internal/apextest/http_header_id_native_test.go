package apextest

import (
	"github.com/glade-sh/glade/internal/sema"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunHttpHeaderIdNativeProject(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"67.0","packageDirectories":[{"path":"force-app","default":true}]}`)
	for _, name := range []string{"Pr163ApexCapture62", "Pr163ApexCapture67"} {
		for _, suffix := range []string{".cls", ".cls-meta.xml"} {
			data, err := os.ReadFile(filepath.Join("testdata/conformance/pr163_apex_basics/project/classes", name+suffix))
			if err != nil {
				t.Fatal(err)
			}
			if suffix == ".cls" {
				var method string
				for _, line := range strings.Split(string(data), "\n") {
					if strings.Contains(line, "static void idHeader()") {
						method = line
					}
				}
				if method == "" {
					t.Fatal("captured header method missing")
				}
				data = []byte("@IsTest private class " + name + " {\n" + method + "\n}\n")
			}
			writeFile(t, filepath.Join(root, "force-app/main/default/classes", name+suffix), string(data))
		}
	}
	run := Run(loadTestIndex(t, root), Options{SelectedClasses: []string{"Pr163ApexCapture62", "Pr163ApexCapture67"}, SelectedMethod: "idHeader", NoDiskCache: true, Parallelism: 1})
	if summary := run.Summary(); summary.Total != 2 || summary.Passed != 2 {
		t.Fatalf("summary=%#v, problem=%s", summary, firstRunProblem(run))
	}
	index := loadTestIndex(t, root)
	restore := EnableDiskCacheForTesting()
	defer restore()
	InvalidateRuntimeCaches()
	for pass, route := range []string{"cold", "memory", "disk"} {
		t.Run(route, func(t *testing.T) {
			if pass == 2 {
				InvalidateRuntimeCaches()
			}
			ResetPerfCounters()
			result := Run(index, Options{SelectedClasses: []string{"Pr163ApexCapture62", "Pr163ApexCapture67"}, SelectedMethod: "idHeader", Parallelism: 1, PerfCounters: true})
			if summary := result.Summary(); summary.Total != 2 || summary.Passed != 2 {
				t.Fatalf("summary=%#v, problem=%s", summary, firstRunProblem(result))
			}
			phases := SnapshotPerfCounters().Phases
			if pass == 1 && phases.MemoryCacheHits != 1 {
				t.Fatal("warm runner missed memory cache")
			}
			if pass == 2 && phases.DiskCacheHits != 1 {
				t.Fatal("restored runner missed disk cache")
			}
		})
	}
}

func TestPr163ApexBasicsNativeRows(t *testing.T) {
	const fixture = "testdata/conformance/pr163_apex_basics"
	rows, err := readTSV(filepath.Join(fixture, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1+19*6 || strings.Join(rows[0], ",") != "api,case,route,outcome" {
		t.Fatalf("incomplete Apex Basics matrix: %d rows", len(rows))
	}
	seen := map[string]bool{}
	for _, row := range rows[1:] {
		if len(row) != 4 {
			t.Fatalf("invalid Apex Basics row: %q", row)
		}
		api, method, route, native := row[0], row[1], row[2], row[3]
		key := api + "/" + method
		if seen[key] {
			t.Fatalf("duplicate observation %s", key)
		}
		seen[key] = true
		t.Run(key, func(t *testing.T) {
			stem := "Pr163ApexCapture"
			switch route {
			case "IsTest":
				if native != "Pass" {
					t.Fatalf("unexpected native test outcome %q", native)
				}
			case "metadata-deploy":
				switch method {
				case "rejectHeader", "rejectModifier", "rejectCompare":
					stem = "Pr163Reject" + strings.TrimPrefix(method, "reject")
				default:
					t.Fatalf("unrecognized deployment case %q", method)
				}
			default:
				t.Fatalf("unexpected native route %q", route)
			}
			template := stem + "62"
			versioned := stem + strings.TrimSuffix(api, ".0")
			if api == "67.0" {
				template = versioned
			}
			source, err := os.ReadFile(filepath.Join(fixture, "project/classes", template+".cls"))
			if err != nil {
				t.Fatal(err)
			}
			index := nativeBoundaryIndex(t, api, map[string]string{
				versioned: strings.ReplaceAll(string(source), template, versioned),
			}, nil)
			analysis := sema.Analyze(index)
			if route == "metadata-deploy" {
				if native == "" || (!index.HasErrors() && !analysis.HasErrors()) {
					t.Fatalf("native rejected deployment (%s); Glade accepted it", native)
				}
				return
			}
			if index.HasErrors() || analysis.HasErrors() {
				t.Fatalf("native compiled; Glade diagnostics: %v %v", index.Diagnostics, analysis.Diagnostics)
			}
			run := Run(index, Options{SelectedClasses: []string{versioned}, SelectedMethod: method, NoDiskCache: true, Parallelism: 1})
			if got := run.Summary(); got.Total != 1 || got.Passed != 1 {
				t.Fatalf("native=%s; Glade=%#v problem=%s", native, got, firstRunProblem(run))
			}
		})
	}
}
