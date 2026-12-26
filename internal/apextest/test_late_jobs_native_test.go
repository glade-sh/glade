package apextest

import (
	"errors"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// TestLateJobsNativeConformance runs the jobs a test leaves pending: without
// Test.stopTest, after Test.startTest, after Test.stopTest and submitted by
// another job. gaps.tsv lists the forms that still differ, with Glade's answer.
//
// NATIVE jobs at the end of a test testdata/conformance/test-late-jobs/org.tsv isTest 50.0, 57.0-60.0, 62.0, 67.0, 68.0
func TestLateJobsNativeConformance(t *testing.T) {
	// The answers of LjeAutoTest are the same in an org with Sites.
	nativeJobRows{set: "test-late-jobs", versions: 8, sites: "LjeAutoTest."}.check(t)
}

// nativeJobRows is a capture whose tests report through their outcome.
type nativeJobRows struct {
	set      string
	versions int    // how many API versions org.tsv has
	sites    string // tests that run in an org with Sites too
	ends     string // random forms that run at the first and the last version only
	same     func(outcome string) string
}

// check runs the project of the capture at each version of its org.tsv and
// compares what every test reports. Answers that differ in what same drops
// count as equal. gaps.tsv lists what Glade answers elsewhere.
func (rows nativeJobRows) check(t *testing.T) {
	t.Helper()
	dir := filepath.Join("testdata", "conformance", rows.set)
	same := rows.same
	if same == nil {
		same = func(outcome string) string { return outcome }
	}
	lines := func(name string) []string {
		raw, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		return strings.Split(strings.TrimSpace(string(raw)), "\n")[1:]
	}
	native, listed := map[string]map[string]string{}, map[string]bool{}
	for _, line := range lines("org.tsv") {
		cells := strings.SplitN(line, "\t", 4)
		class, _, _ := strings.Cut(cells[0], ".")
		listed[class] = true
		for _, api := range strings.Split(cells[1], ",") {
			if native[api] == nil {
				native[api] = map[string]string{}
			}
			native[api][cells[0]] = cells[3]
		}
	}
	gaps := map[string]string{}
	for _, line := range lines("gaps.tsv") {
		cells := strings.SplitN(line, "\t", 3)
		for _, api := range strings.Split(cells[1], ",") {
			gaps[cells[0]+"@"+api] = cells[2]
		}
	}
	if len(native) != rows.versions {
		t.Fatalf("org.tsv has %d API versions", len(native))
	}
	exception := regexp.MustCompile(`^Fail (?:System\.\w+|(?:\w+\.)?\w*Exception): `)
	if rows.sites != "" {
		sites := map[string]string{}
		for id, message := range native["67.0"] {
			if strings.HasPrefix(id, rows.sites) {
				sites[id] = message
			}
		}
		native["sites"] = sites
	}
	if rows.ends != "" {
		apis := slices.Sorted(maps.Keys(native))
		for _, api := range apis[1 : len(apis)-1] {
			maps.DeleteFunc(native[api], func(id, _ string) bool { return strings.HasPrefix(id, rows.ends) })
		}
	}
	for name, want := range native {
		t.Run(name, func(t *testing.T) {
			api := name
			root, classes := t.TempDir(), map[string]bool{}
			for id := range want {
				class, _, _ := strings.Cut(id, ".")
				classes[class] = true
			}
			if name == "sites" {
				api = "67.0"
				writeFile(t, filepath.Join(root, "config", "project-scratch-def.json"), `{"edition":"Developer","features":["EnableSetPasswordInApi","Sites"]}`)
			}
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"`+api+`"}`)
			// classes.txt holds many small classes in place of a project.
			if raw, err := os.ReadFile(filepath.Join(dir, "classes.txt")); err == nil {
				for _, class := range strings.Split(string(raw), "=== ")[1:] {
					name, text, _ := strings.Cut(class, "\n")
					if strings.HasSuffix(name, "Test") && !classes[name] {
						continue
					}
					path := filepath.Join(root, "force-app", "main", "default", "classes", name+".cls")
					writeFile(t, path, text)
					writeFile(t, path+"-meta.xml", `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+api+`</apiVersion><status>Active</status></ApexClass>`)
				}
			}
			source := filepath.Join(dir, "project")
			if err := filepath.WalkDir(source, func(path string, entry fs.DirEntry, err error) error {
				if errors.Is(err, fs.ErrNotExist) && path == source {
					return nil
				}
				if err != nil || entry.IsDir() {
					return err
				}
				raw, err := os.ReadFile(path)
				if err != nil {
					return err
				}
				name, err := filepath.Rel(source, path)
				if err != nil {
					return err
				}
				// Some rows cover more versions than the other test classes.
				class, isClass := strings.CutSuffix(strings.TrimSuffix(entry.Name(), "-meta.xml"), ".cls")
				if isClass && (listed[class] || strings.HasSuffix(class, "Test")) && !classes[class] {
					return nil
				}
				writeFile(t, filepath.Join(root, name), strings.ReplaceAll(string(raw), "__API__", api))
				return nil
			}); err != nil {
				t.Fatal(err)
			}
			ran := 0
			for _, suite := range Run(loadTestIndex(t, root), Options{NoDiskCache: true}).Suites {
				for _, c := range suite.Cases {
					id := c.ClassName + "." + c.MethodName
					message, ok := want[id]
					if !ok {
						t.Errorf("%s: no native row", id)
						continue
					}
					ran++
					// The runner reports an exception's type apart from its message.
					message = exception.ReplaceAllString(message, "Fail ")
					// The user who runs the tests is called User User in a scratch org.
					message = strings.Replace(message, "Standard User User", "Standard System User", 1)
					got := "Pass"
					if c.Problem != nil {
						got = "Fail " + strings.ReplaceAll(c.Problem.Message, "\n", `\n`)
					}
					message, got = same(message), same(got)
					gap, declared := gaps[id+"@"+name]
					if declared && got == message {
						t.Errorf("%s: Glade now matches the native answer; remove it from gaps.tsv", id)
					}
					if got != message && !(declared && got == same(gap)) {
						t.Errorf("%s: native %q; Glade %q", id, message, got)
					}
				}
			}
			if ran != len(want) {
				t.Errorf("ran %d of %d native rows", ran, len(want))
			}
		})
	}
}
