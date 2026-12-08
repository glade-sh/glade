package apextest

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

func TestDefaultDeveloperFieldAccessNative(t *testing.T) {
	for _, fixture := range []string{"permset_in_test", "flow_decision_shapes"} {
		dir := filepath.Join("testdata/conformance", fixture)
		rows := readReleaseGateTSV(t, filepath.Join(dir, "default_developer/org.tsv"), "api,entry,status,exception_type,message")
		if len(rows) != 19 {
			t.Fatalf("%s: incomplete native version matrix", fixture)
		}
		for i, row := range rows {
			api := fmt.Sprintf("%d.0", 50+i)
			if row[0] != api {
				t.Fatalf("%s: expected API %s, got %s", fixture, api, row[0])
			}
			t.Run(fixture+"/"+api, func(t *testing.T) {
				root := copyNativeBehaviorProject(t, filepath.Join(dir, "project"), api)
				writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), `{"edition":"Developer"}`)
				class, method, _ := strings.Cut(row[1], ".")
				run := Run(loadTestIndex(t, root), Options{SelectedClasses: []string{class}, SelectedMethod: method, NoDiskCache: true, Parallelism: 1})
				if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
					t.Fatalf("expected exactly %s, got %+v", row[1], run.Summary())
				}
				got := run.Suites[0].Cases[0]
				if got.ClassName != class || got.MethodName != method || string(got.Status) != row[2] || got.Problem == nil {
					t.Fatalf("unexpected test result: %+v", got)
				}
				if got.Problem.Type != row[3] || got.Problem.NativeResultMessage() != row[4] {
					t.Errorf("Glade %s: %q\nnative %s: %q", got.Problem.Type, got.Problem.NativeResultMessage(), row[3], row[4])
				}
			})
		}
	}
}
