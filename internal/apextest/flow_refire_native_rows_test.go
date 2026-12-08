package apextest

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"
)

func runFlowRefireNativeRows(t *testing.T, fixture string) {
	t.Helper()
	f, err := os.Open(filepath.Join(fixture, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	reader := csv.NewReader(f)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	// Every source version has the fixed API 62 probe. The message and
	// rejection matrices also run a same-version probe at every API.
	pairs := map[[2]string]bool{}
	for version := 50; version <= 68; version++ {
		api := fmt.Sprintf("%d.0", version)
		pairs[[2]string{api, "62.0"}] = true
		if !strings.HasSuffix(fixture, "_versions") || version >= 67 {
			pairs[[2]string{api, api}] = true
		}
	}
	for _, row := range rows[1:] {
		pair := [2]string{row[0], row[1]}
		if !pairs[pair] {
			t.Fatalf("duplicate or unexpected Flow/Apex API pair %v", pair)
		}
		delete(pairs, pair)
	}
	if len(pairs) != 0 {
		t.Fatalf("missing native Flow/Apex API pairs: %v", pairs)
	}
	for _, row := range rows[1:] {
		flowAPI, testAPI := row[0], row[1]
		t.Run(flowAPI+"/"+testAPI, func(t *testing.T) {
			root := t.TempDir()
			writeRefireNativeProject(t, root, fixture, flowAPI, testAPI)
			index := loadTestIndex(t, root)
			class := "FaultProbe" + strings.TrimSuffix(testAPI, ".0")
			// The archived probes used REST API 67. The recaptures used 68.
			restAPI := "68.0"
			if archivedRefireSource(fixture, flowAPI) {
				restAPI = "67.0"
			}
			result := Run(index, Options{SelectedClasses: []string{class}, SelectedMethod: "probe", RuntimeRESTAPIVersion: restAPI, NoDiskCache: true, Parallelism: 1})
			if result.Summary().Total != 1 || len(result.Suites) != 1 || len(result.Suites[0].Cases) != 1 {
				t.Fatalf("unexpected selection: %+v; %s", result.Summary(), firstRunProblem(result))
			}
			problem := result.Suites[0].Cases[0].Problem
			if problem == nil {
				t.Fatal("missing capture assertion")
			}
			const marker = "CAPTURE|Refire|"
			pos := strings.Index(problem.Message, marker)
			if pos < 0 {
				t.Fatalf("missing capture payload: %s: %s", problem.Type, problem.Message)
			}
			var got struct {
				Rows map[string]any `json:"rows"`
			}
			if err := json.NewDecoder(strings.NewReader(problem.Message[pos+len(marker):])).Decode(&got); err != nil {
				t.Fatal(err)
			}
			// The Apex probe normalizes its scratch object's assigned prefix.
			// Glade can allocate a different prefix at the same message position.
			id := regexp.MustCompile(`(The flow tried to update these records: )a[A-Za-z0-9]{14}(?:[A-Za-z0-9]{3})?(\. This error occurred:)`)
			last := "rejectSecond"
			if strings.Contains(fixture, "_subset_") {
				last = "rejectLast"
			}
			for _, key := range []string{"rejectFirst", last} {
				if fields, ok := got.Rows[key].(map[string]any); ok {
					if msg, ok := fields["normalizedMessage"].(string); ok {
						fields["normalizedMessage"] = id.ReplaceAllString(msg, `${1}[record]${2}`)
					}
				}
			}
			var want map[string]any
			if err := json.Unmarshal([]byte(row[2]), &want); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got.Rows, want) {
				t.Fatalf("got %#v; native %#v", got.Rows, want)
			}
		})
	}
}

func archivedRefireSource(fixture, flowAPI string) bool {
	switch flowAPI {
	case "62.0", "67.0":
		return true
	case "63.0", "64.0", "65.0", "66.0":
		return strings.HasSuffix(fixture, "_versions")
	}
	return false
}

func writeRefireNativeProject(t *testing.T, root, fixture, flowAPI, testAPI string) {
	t.Helper()
	project := filepath.Join(fixture, "project")
	versionDir := filepath.Join(fixture, "source-"+strings.TrimSuffix(flowAPI, ".0"))
	savedMetadata := map[string]string{
		"SyntheticFault.flow-meta.xml":     "flow.xml",
		"SyntheticAction.cls-meta.xml":     "action-meta.xml",
		"SyntheticRefire.trigger-meta.xml": "trigger-meta.xml",
		"SyntheticGuard.cls-meta.xml":      "guard-meta.xml",
	}
	err := filepath.WalkDir(project, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		rel, err := filepath.Rel(project, path)
		if err != nil {
			return err
		}
		body, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		text := string(body)
		if name := savedMetadata[entry.Name()]; name != "" {
			// Replay saved per-version metadata where available. Recaptures
			// otherwise replace only the source API in the owned API 62 files.
			var archived string
			if strings.HasSuffix(fixture, "_versions") && archivedRefireSource(fixture, flowAPI) {
				archived = filepath.Join(versionDir, name)
			} else if flowAPI == "67.0" {
				archived = filepath.Join(fixture, "ceiling-"+name)
			}
			if archived != "" {
				saved, err := os.ReadFile(archived)
				if err != nil {
					return err
				}
				text = string(saved)
			} else {
				const base = "<apiVersion>62.0</apiVersion>"
				if strings.Count(text, base) != 1 {
					t.Fatalf("%s: missing unique source version", rel)
				}
				text = strings.Replace(text, base, "<apiVersion>"+flowAPI+"</apiVersion>", 1)
			}
		}
		writeFile(t, filepath.Join(root, rel), text)
		if strings.HasPrefix(entry.Name(), "FaultProbe62.cls") && testAPI != "62.0" && testAPI != "67.0" {
			class := "FaultProbe" + strings.TrimSuffix(testAPI, ".0")
			target := strings.Replace(rel, "FaultProbe62", class, 1)
			text = strings.ReplaceAll(text, "FaultProbe62", class)
			text = strings.ReplaceAll(text, "<apiVersion>62.0</apiVersion>", "<apiVersion>"+testAPI+"</apiVersion>")
			writeFile(t, filepath.Join(root, target), text)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
