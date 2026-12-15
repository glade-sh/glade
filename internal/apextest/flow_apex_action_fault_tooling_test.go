package apextest

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFlowApexActionFaultToolingVersions(t *testing.T) {
	data, err := os.ReadFile(filepath.Join(automationResidualFixture, "flow-apex-tooling.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	header, body, ok := strings.Cut(string(data), "\n")
	if !ok || header != "source_api\ttooling_api\tflowApexThrowCaught\tflowApexThrow\tflowApexThrowSave" {
		t.Fatal("invalid Tooling capture header")
	}
	methods := strings.Split(header, "\t")[2:]
	for _, source := range []string{"50.0", "62.0"} {
		root := t.TempDir()
		if err := os.CopyFS(root, os.DirFS(filepath.Join(automationResidualFixture, "project"))); err != nil {
			t.Fatal(err)
		}
		if source == "50.0" {
			metadata := filepath.Join(root, "force-app", "main", "default")
			for _, folder := range []string{"assignmentRules", "duplicateRules", "matchingRules"} {
				if err := os.RemoveAll(filepath.Join(metadata, folder)); err != nil {
					t.Fatal(err)
				}
			}
			for _, pattern := range []string{"classes/*.cls-meta.xml", "triggers/*.trigger-meta.xml"} {
				files, err := filepath.Glob(filepath.Join(metadata, pattern))
				if err != nil || len(files) == 0 {
					t.Fatalf("fixture metadata %s: %v", pattern, err)
				}
				for _, path := range files {
					data, err := os.ReadFile(path)
					if err != nil {
						t.Fatal(err)
					}
					writeFile(t, path, strings.ReplaceAll(string(data), "<apiVersion>62.0</apiVersion>", "<apiVersion>50.0</apiVersion>"))
				}
			}
		} else {
			writeFile(t, filepath.Join(root, "glade.yml"), "test:\n  permissionSets: [ResidualFields]\n")
		}
		index := loadTestIndex(t, root)
		seen := map[string]bool{}
		for line := range strings.Lines(body) {
			cols := strings.Split(strings.TrimSuffix(line, "\n"), "\t")
			if len(cols) != 5 {
				t.Fatalf("invalid native observation: %q", line)
			}
			if cols[0] != source {
				continue
			}
			transport := cols[1]
			if seen[transport] {
				t.Fatalf("duplicate Tooling capture for %s/%s", source, transport)
			}
			seen[transport] = true
			t.Run(source+"/"+transport, func(t *testing.T) {
				report := Run(index, Options{Filter: "ResidualProbe.flowApexThrow", ToolingAPIVersion: transport, Parallelism: 1, NoDiskCache: true})
				if report.ToolingAPIVersion != transport || len(report.Suites) != 1 || len(report.Suites[0].Cases) != len(methods) {
					t.Fatalf("unexpected result: %+v; %s", report.Summary(), firstRunProblem(report))
				}
				got := map[string]string{}
				for _, c := range report.Suites[0].Cases {
					if c.Problem == nil {
						t.Fatalf("missing observation from %s", c.MethodName)
					}
					got[c.MethodName] = c.Problem.Type + ": " + c.Problem.Message
				}
				for i, method := range methods {
					if got[method] != cols[2+i] {
						t.Errorf("%s\nnative: %s\nGlade:  %s", method, cols[2+i], got[method])
					}
				}
			})
		}
		for v := 50; v <= 68; v++ {
			if source == "62.0" && v != 50 && v != 51 && v != 62 && v != 67 && v != 68 {
				continue
			}
			if !seen[fmt.Sprintf("%d.0", v)] {
				t.Errorf("missing native API %d capture for source %s", v, source)
			}
		}
	}
}
