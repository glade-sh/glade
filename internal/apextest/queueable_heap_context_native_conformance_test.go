package apextest

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestQueueableHeapContextNativeConformance(t *testing.T) {
	root := filepath.Join("testdata", "conformance", "source_boundary", "heap", "queueable_context")
	raw, err := os.ReadFile(filepath.Join(root, "sources.json"))
	if err != nil {
		t.Fatal(err)
	}
	var sources struct {
		Drivers map[string]string
		Cases   map[string]struct{ Class, Driver, Worker string }
	}
	if err := json.Unmarshal(raw, &sources); err != nil {
		t.Fatal(err)
	}
	rows := readNativeTSV(t, filepath.Join(root, "org.tsv"))
	if len(rows) != 36 || len(sources.Cases) != 10 {
		t.Fatal("missing Queueable context captures")
	}
	for _, major := range []string{"62", "67", "68"} {
		api := major + ".0"
		t.Run(api, func(t *testing.T) {
			classes := map[string]string{}
			var tests []string
			for _, c := range sources.Cases {
				name := strings.ReplaceAll(c.Class, "@API@", major)
				classes[name] = strings.ReplaceAll(c.Worker, "@CLASS@", name)
				classes[name+"Test"] = strings.ReplaceAll(sources.Drivers[c.Driver], "@CLASS@", name)
				tests = append(tests, name+"Test")
			}
			index := flowRefsIndex(t, api, classes, nil)
			messages := savedHeapAssertions(t, index, tests)
			runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true})
			for _, row := range rows {
				if row["api"] != api {
					continue
				}
				name := strings.ReplaceAll(sources.Cases[row["case"]].Class, "@API@", major)
				message := messages[name+"Test."+row["method"]]
				if row["route"] == "anonymous" {
					_, err := runAnonymousObservationOnMachine(t, runner.newMachine(), index, "new "+name+"().execute(null);", api)
					message = anonymousAssertionMessage(t, err)
				}
				tail, ok := strings.CutPrefix(message, "Assertion Failed: H|")
				if !ok {
					t.Fatalf("%s %s: unexpected heap assertion %q", name, row["route"], message)
				}
				got := heapSampleTriple(t, tail)
				want := heapSampleTriple(t, row["h0"]+"|"+row["h1"]+"|"+row["h2"])
				if got != want {
					t.Errorf("%s %s: heap readings %v, native %v", name, row["route"], got, want)
				}
			}
		})
	}
}
