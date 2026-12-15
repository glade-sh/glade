package apextest

import (
	"bufio"
	"encoding/json"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// TestTriggerFrameworkStateConformance compares a synthetic trigger-framework
// project with the captured scratch org rows for each named-test API.
// Rows cover custom-setting rows invisible to tests, trigger exceptions and
// nested DML wrapped in DmlException, caller-only stack traces with no cause,
// and field defaults that apply on persistence rather than on `new`.
func TestTriggerFrameworkStateConformance(t *testing.T) {
	dir := filepath.Join("testdata", "trigger_framework_state")
	file, err := os.Open(filepath.Join(dir, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	want := map[string]map[string]string{}
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 1<<20), 1<<20)
	for scanner.Scan() {
		fields := strings.SplitN(scanner.Text(), "\t", 5)
		if len(fields) != 5 || fields[0] == "api" || fields[1] != "isTest" || fields[3] != "observed" {
			continue
		}
		var payload struct {
			Value string `json:"value"`
		}
		if err := json.Unmarshal([]byte(fields[4]), &payload); err != nil {
			t.Fatalf("row %s/%s: %v", fields[0], fields[2], err)
		}
		if want[fields[0]] == nil {
			want[fields[0]] = map[string]string{}
		}
		want[fields[0]][fields[2]] = payload.Value
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
	const methodCount = 12
	for _, api := range []string{"62.0", "67.0"} {
		if len(want[api]) != methodCount {
			t.Fatalf("native rows for %s = %d, want %d", api, len(want[api]), methodCount)
		}
	}
	for method, value := range want["62.0"] {
		if other, ok := want["67.0"][method]; !ok || value != other {
			t.Fatalf("captured rows for %s differ between 62.0 and 67.0", method)
		}
	}

	for _, api := range slices.Sorted(maps.Keys(want)) {
		t.Run(api, func(t *testing.T) {
			if len(want[api]) != methodCount {
				t.Fatalf("native rows for %s = %d, want %d", api, len(want[api]), methodCount)
			}
			compareTriggerFrameworkState(t, triggerFrameworkStateProject(t, dir, api), want[api])
		})
	}
}

func compareTriggerFrameworkState(t *testing.T, project string, want map[string]string) {
	t.Helper()
	index := loadTestIndex(t, project)
	if index.HasErrors() {
		t.Fatalf("synthetic project index: %v", index.Diagnostics)
	}
	run := Run(index, Options{SelectedClasses: []string{"C11Cells"}, NoDiskCache: true})
	got := map[string]string{}
	for _, suite := range run.Suites {
		for _, testCase := range suite.Cases {
			if testCase.Problem == nil {
				t.Fatalf("%s passed; every cell reports through a failing assertion", testCase.MethodName)
			}
			const marker = "Actual: "
			message := testCase.Problem.Message
			i := strings.Index(message, marker)
			if i < 0 {
				t.Fatalf("%s: unexpected problem %q", testCase.MethodName, message)
			}
			got[testCase.MethodName] = message[i+len(marker):]
		}
	}
	for method, value := range want {
		if actual, ok := got[method]; !ok {
			t.Errorf("cell %s did not run", method)
		} else if actual != value {
			t.Errorf("cell %s\n got: %q\nwant: %q", method, actual, value)
		}
	}
}

func triggerFrameworkStateProject(t *testing.T, dir, api string) string {
	t.Helper()
	if api == "67.0" {
		return dir
	}
	root := t.TempDir()
	if err := filepath.WalkDir(dir, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		name, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}
		if name != "sfdx-project.json" && name != "glade.yml" && !strings.HasPrefix(name, "force-app"+string(filepath.Separator)) {
			return nil
		}
		body, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		text := string(body)
		switch {
		case name == "sfdx-project.json":
			text = strings.Replace(text, `"67.0"`, `"`+api+`"`, 1)
		case strings.HasSuffix(name, ".cls-meta.xml"), strings.HasSuffix(name, ".trigger-meta.xml"):
			text = strings.Replace(text, "<apiVersion>67.0</apiVersion>", "<apiVersion>"+api+"</apiVersion>", 1)
		}
		writeFile(t, filepath.Join(root, name), text)
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	return root
}
