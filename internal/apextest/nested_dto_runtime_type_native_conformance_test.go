package apextest

import (
	"encoding/csv"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNestedDTORuntimeTypeNativeConformance(t *testing.T) {
	fixture := filepath.Join("testdata", "conformance", "nested_dto_runtime_type")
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
	if len(rows) != 9 || strings.Join(rows[0], ",") != "api,route,observation" {
		t.Fatal("incomplete nested DTO native observations")
	}
	const helper = "NestedDtoProbe"
	const testClass = "NestedDtoProbeTest"
	classes := map[string]string{
		helper:        readFixtureFile(t, filepath.Join(fixture, helper+".cls")),
		testClass:     readFixtureFile(t, filepath.Join(fixture, testClass+".cls")),
		"TopLevelDto": readFixtureFile(t, filepath.Join(fixture, "TopLevelDto.cls")),
	}
	for _, row := range rows[1:] {
		api, route, want := row[0], row[1], row[2]
		t.Run(api+"/"+route, func(t *testing.T) {
			index := listSObjectCastIndex(t, api, classes)
			switch route {
			case "anonymous":
				runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true})
				const source = "System.assert(false, 'OBS|' + JSON.serialize(NestedDtoProbe.observations()));"
				_, err := runAnonymousObservation(t, runner, index, source, api)
				compareMethodObservation(t, want, anonymousAssertionMessage(t, err))
			case "istest":
				run := Run(index, Options{SelectedClasses: []string{testClass}, NoDiskCache: true, Parallelism: 1})
				if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
					t.Fatalf("expected one selected probe, got %+v", run.Summary())
				}
				problem := run.Suites[0].Cases[0].Problem
				if problem == nil || !strings.HasSuffix(problem.Type, "AssertException") {
					t.Fatalf("missing assertion observation, got %+v", problem)
				}
				compareMethodObservation(t, want, problem.ResultMessage())
			default:
				t.Fatalf("unexpected native route %q", route)
			}
		})
	}
}
