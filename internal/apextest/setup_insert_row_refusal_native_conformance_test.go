package apextest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSetupInsertRowRefusalNativeConformance(t *testing.T) {
	const fixture = "testdata/conformance/setup_insert_row_refusal"
	data, err := os.ReadFile(filepath.Join(fixture, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimRight(string(data), "\n"), "\n")
	if len(lines) != 1+23*18+2 || lines[0] != "id\tapi\troute\tcompiled\tsuccess\toutcome\tclass_api\ttrigger_api\tresidue" {
		t.Fatalf("unexpected native matrix: %d lines", len(lines))
	}
	// One project per deployed API, owned by the parent test.
	roots := map[string]string{}
	project := func(api string) string {
		if root, ok := roots[api]; ok {
			return root
		}
		root := t.TempDir()
		source := filepath.Join(fixture, "project")
		err := filepath.WalkDir(source, func(path string, entry os.DirEntry, err error) error {
			if err != nil || entry.IsDir() {
				return err
			}
			rel, err := filepath.Rel(source, path)
			if err != nil {
				return err
			}
			body, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			text := strings.ReplaceAll(string(body), "__API__", api)
			if rel == "sfdx-project.json" {
				text = strings.ReplaceAll(text, "62.0", api)
			}
			writeFile(t, filepath.Join(root, rel), text)
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
		roots[api] = root
		return root
	}
	want := map[string]bool{}
	classes := map[string][]string{}
	for _, api := range nativeAPIs50Through68() {
		for _, name := range []string{"PIUserMode", "PISetupOnly", "PIDefaultMixed", "PIWholeList", "PIChunk", "PITriggerClear", "PIGovernor", "PIWMixed", "PIWOnly", "PIRuns", "PIUserW", "PIParentKey", "PIMixedDuplicate", "PIRetryId", "PINameKey"} {
			if api == "68.0" && name != "PINameKey" {
				continue
			}
			savedSuffix := "-istest"
			switch name {
			case "PIParentKey", "PIMixedDuplicate", "PIRetryId", "PINameKey":
				savedSuffix = "-test"
			}
			classes[api] = append(classes[api], name+"Test")
			want[name+savedSuffix+"/"+api+"/istest"] = true
			switch name {
			case "PIUserMode", "PIDefaultMixed", "PIWholeList", "PIWMixed", "PIParentKey", "PIMixedDuplicate", "PIRetryId", "PINameKey":
				want[name+"-anon/"+api+"/anonymous"] = true
			}
		}
	}
	// Glade isolates each saved test method. Build each deployed project once.
	observations := map[string]map[string]string{}
	for _, api := range nativeAPIs50Through68() {
		run := Run(loadTestIndex(t, project(api)), Options{SelectedClasses: classes[api], SelectedMethod: "probe", NoDiskCache: true, Parallelism: 1})
		if run.Summary().Total != len(classes[api]) {
			t.Fatalf("%s: unexpected observation count: %+v", api, run.Summary())
		}
		observed := map[string]string{}
		for _, suite := range run.Suites {
			for _, c := range suite.Cases {
				if c.MethodName != "probe" || c.Status != "fail" || c.Problem == nil || c.Problem.Type != "System.AssertException" {
					t.Fatalf("%s %s.%s: expected observation assertion; got %s %+v", api, c.ClassName, c.MethodName, c.Status, c.Problem)
				}
				_, obs, ok := strings.Cut(c.Problem.Message, "OBS|")
				if _, exists := observed[c.ClassName]; exists || !ok {
					t.Fatalf("%s: missing or duplicate observation for %s", api, c.ClassName)
				}
				observed[c.ClassName] = obs
			}
		}
		observations[api] = observed
	}
	for number, line := range lines[1:] {
		row := strings.Split(line, "\t")
		if len(row) != 9 || row[3] == "" || strings.HasPrefix(row[8], "tainted") {
			t.Fatalf("org.tsv:%d: unusable native row", number+2)
		}
		id, api, route := row[0], row[1], row[2]
		key := strings.Join(row[:3], "/")
		if !want[key] {
			t.Fatalf("org.tsv:%d: duplicate or unexpected row %s", number+2, key)
		}
		delete(want, key)
		name, _, _ := strings.Cut(id, "-")
		_, native, ok := strings.Cut(strings.ReplaceAll(row[5], "&#124;", "|"), "OBS|")
		if !ok {
			t.Fatalf("org.tsv:%d: no observation", number+2)
		}
		// NATIVE partial list insert with setup rows setup_insert_row_refusal/org.tsv:<line> <route> <api>
		if route == "anonymous" {
			// internal/gladecli runs the anonymous rows through glade exec.
			continue
		}
		t.Run(id+"/"+api, func(t *testing.T) {
			got, found := observations[api][name+"Test"]
			if !found || route != "istest" {
				t.Fatalf("org.tsv:%d: missing %s %s result", number+2, route, id)
			}
			if got != native {
				t.Fatalf("org.tsv:%d %s %s\nnative: %s\nGlade:  %s", number+2, route, api, native, got)
			}
		})
	}
	if len(want) != 0 {
		t.Fatalf("missing %d native rows", len(want))
	}
}
