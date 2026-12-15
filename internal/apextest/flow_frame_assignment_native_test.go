package apextest

import (
	"encoding/csv"
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestFlowFrameAssignmentNativeProject(t *testing.T) {
	const fixture = "testdata/conformance/flow_frame_assignment"
	file, err := os.Open(filepath.Join(fixture, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range rows[1:] {
		flowAPI, testAPI := row[0], row[1]
		t.Run(flowAPI+"/"+testAPI, func(t *testing.T) {
			root := t.TempDir()
			err := filepath.WalkDir(filepath.Join(fixture, "project"), func(path string, entry fs.DirEntry, err error) error {
				if err != nil || entry.IsDir() {
					return err
				}
				rel, err := filepath.Rel(filepath.Join(fixture, "project"), path)
				if err != nil {
					return err
				}
				body, err := os.ReadFile(path)
				if err != nil {
					return err
				}
				if flowAPI == "67.0" && strings.HasSuffix(rel, ".flow-meta.xml") {
					body, err = os.ReadFile(filepath.Join(fixture, "ceiling-"+filepath.Base(path)))
					if err != nil {
						return err
					}
				}
				if flowAPI != "67.0" && strings.HasSuffix(rel, ".flow-meta.xml") {
					body = []byte(strings.Replace(string(body), "<apiVersion>62.0</apiVersion>", "<apiVersion>"+flowAPI+"</apiVersion>", 1))
				}
				if testAPI != "62.0" && testAPI != "67.0" && strings.HasSuffix(rel, "FrameProbe62.cls-meta.xml") {
					body = []byte(strings.Replace(string(body), "<apiVersion>62.0</apiVersion>", "<apiVersion>"+testAPI+"</apiVersion>", 1))
				}
				writeFile(t, filepath.Join(root, rel), string(body))
				return nil
			})
			if err != nil {
				t.Fatal(err)
			}
			index := loadTestIndex(t, root)
			class := "FrameProbe62"
			if testAPI == "67.0" {
				class = "FrameProbe67"
			}
			result := Run(index, Options{SelectedClasses: []string{class}, SelectedMethod: "probe", RuntimeRESTAPIVersion: "67.0", NoDiskCache: true, Parallelism: 1})
			if result.Summary().Total != 1 || len(result.Suites) != 1 || len(result.Suites[0].Cases) != 1 {
				t.Fatalf("unexpected selection: %+v; %s", result.Summary(), firstRunProblem(result))
			}
			problem := result.Suites[0].Cases[0].Problem
			if problem == nil {
				t.Fatal("missing capture assertion")
			}
			marker := "CAPTURE|Frame|"
			pos := strings.Index(problem.Message, marker)
			if pos < 0 {
				t.Fatalf("missing payload: %s: %s", problem.Type, problem.Message)
			}
			var got struct {
				Rows map[string]any `json:"rows"`
			}
			if err := json.NewDecoder(strings.NewReader(problem.Message[pos+len(marker):])).Decode(&got); err != nil {
				t.Fatal(err)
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
