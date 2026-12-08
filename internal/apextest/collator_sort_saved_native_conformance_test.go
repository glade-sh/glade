package apextest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/testreport"
)

type savedValueProbe struct {
	class, source string
	files         map[string]string
}

func TestCollatorSortSavedNativeConformance(t *testing.T) {
	const family = "collator_uuid_versions"
	const class = "CollatorProbe"
	source, err := os.ReadFile(filepath.Join("testdata", "conformance", family, "source", class+".cls"))
	if err != nil {
		t.Fatal(err)
	}
	replaySavedValueProbes(t, family, map[string]savedValueProbe{class: {class: class, source: string(source)}}, 2)
}

func TestCollatorSortSavedTestHelper(t *testing.T) {
	const api = "59.0"
	const class = "CollatorProbe"
	t.Cleanup(InvalidateRuntimeCaches)
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"`+api+`","packageDirectories":[{"path":"force-app","default":true}]}`)
	path := filepath.Join(root, "force-app/main/default/classes", class+".cls")
	writeFile(t, path, `@IsTest private class CollatorProbe {
		@IsTest static void probe() {
			helper();
		}
		static void helper() {
			List<String> values = new List<String>{'b', 'a'};
			values.sort(Collator.getInstance());
			System.assertEquals('a,b', String.join(values, ','));
		}
	}`)
	writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion></ApexClass>")

	index := loadTestIndex(t, root)
	if analysis := sema.Analyze(index); analysis.HasErrors() {
		t.Fatalf("saved Collator helper should compile: %v", analysis.Diagnostics)
	}
	run := Run(index, Options{SelectedClasses: []string{class}, SelectedMethod: "probe", NoDiskCache: true, Parallelism: 1})
	if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
		t.Fatalf("expected one saved result: %+v", run.Summary())
	}
	if result := run.Suites[0].Cases[0]; result.Status != testreport.StatusPass || result.Problem != nil {
		t.Fatalf("saved Collator helper returned %s: %+v", result.Status, result.Problem)
	}
}

func replaySavedValueProbes(t *testing.T, family string, probes map[string]savedValueProbe, count int) {
	t.Helper()
	t.Cleanup(InvalidateRuntimeCaches)
	rows := readReleaseGateTSV(t, filepath.Join("testdata", "conformance", family, "org.tsv"), "id,api,route,compiled,success,outcome,class_api,trigger_api,residue")
	for _, row := range rows {
		probe, ok := probes[row[0]]
		if !ok {
			continue
		}
		count--
		api := row[1]
		want, ok := strings.CutPrefix(row[5], "probe=Fail System.AssertException: Assertion Failed: ")
		if row[2] != "istest" || row[3] != "true" || row[6] != api || !ok {
			t.Fatalf("invalid native observation %q", row)
		}
		t.Run(row[0]+"/"+api, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"`+api+`","packageDirectories":[{"path":"force-app","default":true}]}`)
			path := filepath.Join(root, "force-app/main/default/classes", probe.class+".cls")
			writeFile(t, path, probe.source)
			writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion></ApexClass>")
			for name, source := range probe.files {
				writeFile(t, filepath.Join(root, name), source)
			}

			index := loadTestIndex(t, root)
			if analysis := sema.Analyze(index); analysis.HasErrors() {
				t.Fatalf("native compiled, Glade diagnostics: %v", analysis.Diagnostics)
			}
			run := Run(index, Options{SelectedClasses: []string{probe.class}, SelectedMethod: "probe", NoDiskCache: true, Parallelism: 1})
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
				t.Fatalf("expected one saved result: %+v", run.Summary())
			}
			problem := run.Suites[0].Cases[0].Problem
			if problem == nil || problem.Type != "System.AssertException" || problem.ResultMessage() != "Assertion Failed: "+want {
				t.Fatalf("native observation %q, Glade result %+v", want, problem)
			}
		})
	}
	if count != 0 {
		t.Fatalf("native row count differs by %d", count)
	}
}

func TestCollatorSortInSavedTestHelper(t *testing.T) {
	const class = "CollatorProbe"
	const source = `@IsTest private class CollatorProbe {
		@IsTest static void probe() { helper(); }
		static void helper() {
			List<String> values = new List<String>{'b', 'a'};
			values.sort(Collator.getInstance());
			System.assert(false, 'COLLATOR_OBS|' + String.join(values, ','));
		}
	}`
	replaySavedValueProbes(t, "collator_uuid_versions", map[string]savedValueProbe{class: {class: class, source: source}}, 2)
}
