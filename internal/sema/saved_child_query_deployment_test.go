package sema

import (
	"bufio"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
)

func TestSavedChildQueryDeployment(t *testing.T) {
	data, err := os.Open("testdata/saved_child_query_deployment/org.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	defer data.Close()
	files := map[string]string{}
	const selected = "VersionProbe707238586161.cls"
	for _, path := range []string{
		"testdata/saved_child_query_deployment/" + selected,
		"../apextest/testdata/conformance/platform_relationships/PlatformRelationshipNativeTest.cls",
		"../apextest/testdata/conformance/platform_relationships/PlatformRelationshipProbe.cls",
	} {
		source, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		files[filepath.Base(path)] = string(source)
	}
	scan := bufio.NewScanner(data)
	nextVersion := 50
	for scan.Scan() {
		var native struct {
			API    string
			Errors []struct {
				FullName     string
				LineNumber   int
				ColumnNumber int
				Problem      string
			}
		}
		if err := json.Unmarshal(scan.Bytes(), &native); err != nil {
			t.Fatal(err)
		}
		if want := fmt.Sprintf("%d.0", nextVersion); native.API != want {
			t.Fatalf("native API = %s, want %s", native.API, want)
		}
		nextVersion++
		t.Run(native.API, func(t *testing.T) {
			want := map[savedChildDeploymentProblem]int{}
			for _, e := range native.Errors {
				problem := savedChildDeploymentProblem{e.FullName + ".cls", e.Problem, e.LineNumber, e.ColumnNumber}
				want[problem]++
			}
			result := analyzeDeclarationProjectWithAPIVersion(t, files, native.API)
			observed := map[savedChildDeploymentProblem]int{}
			for _, d := range result.Diagnostics {
				if d.Severity != diagnostic.Error {
					continue
				}
				observed[savedChildProblem(d)]++
			}
			assertSavedChildProblems(t, observed, want)
		})
	}
	if err := scan.Err(); err != nil {
		t.Fatal(err)
	}
	if nextVersion != 69 {
		t.Fatalf("missing native API %d.0", nextVersion)
	}
}

type savedChildDeploymentProblem struct {
	File, Message string
	Line, Column  int
}

func savedChildProblem(d diagnostic.Diagnostic) savedChildDeploymentProblem {
	problem := savedChildDeploymentProblem{File: filepath.Base(d.File), Message: d.Message}
	if d.NativeMessage != "" {
		problem.Message = d.NativeMessage
	}
	if d.NativePosition != nil {
		problem.Line, problem.Column = d.NativePosition.Line, d.NativePosition.Column
	} else if d.Range != nil {
		problem.Line = d.Range.Start.Line
		if d.HasNativeTokenRange {
			problem.Column = d.Range.Start.Column
		}
	}
	if d.NativeLine != nil {
		problem.Line = *d.NativeLine
	}
	return problem
}

func assertSavedChildProblems(t *testing.T, observed, want map[savedChildDeploymentProblem]int) {
	t.Helper()
	if maps.Equal(observed, want) {
		return
	}
	for problem, count := range want {
		if observed[problem] < count {
			t.Errorf("missing %d occurrence(s) of %+v", count-observed[problem], problem)
		}
	}
	for problem, count := range observed {
		if want[problem] < count {
			t.Errorf("unexpected %d occurrence(s) of %+v", count-want[problem], problem)
		}
	}
}
