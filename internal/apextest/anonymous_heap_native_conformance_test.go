package apextest

import (
	"encoding/json"
	"maps"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/vm"
)

// Replay the same source as a Tooling anonymous block and a saved test body.
// In particular the leading blank lines of the offset case are significant.
func TestAnonymousHeapEntryNativeConformance(t *testing.T) {
	root := filepath.Join("testdata", "conformance", "heap_throw_point", "anonymous_entry")
	var bodies map[string]string
	if err := json.Unmarshal([]byte(readFixtureFile(t, filepath.Join(root, "bodies.json"))), &bodies); err != nil {
		t.Fatal(err)
	}
	template := readFixtureFile(t, filepath.Join(root, "saved.cls.in"))
	rows := readNativeTSV(t, filepath.Join(root, "org.tsv"))
	if len(rows) != 72 {
		t.Fatalf("expected 72 native pairs, got %d", len(rows))
	}
	for version := 50; version <= 68; version++ {
		api := strconv.Itoa(version) + ".0"
		t.Run(api, func(t *testing.T) {
			classes := map[string]string{}
			wantSaved := map[string]string{}
			var names []string
			for _, row := range rows {
				if row["api"] != api {
					continue
				}
				name := row["saved_class"]
				body := bodies[row["case"]]
				if name == "" || body == "" || classes[name] != "" {
					t.Fatalf("invalid capture %v", row)
				}
				classes[name] = strings.NewReplacer("@CLASS@", name, "@BODY@", body).Replace(template)
				wantSaved[name+".sample"] = "Assertion Failed: " + row["saved_bytes"]
				names = append(names, name)
			}
			wantPairs := 3
			if version == 62 || version == 67 || version == 68 {
				wantPairs = 8
			}
			if len(names) != wantPairs {
				t.Fatalf("captured %d pairs, want %d", len(names), wantPairs)
			}
			index := flowRefsIndex(t, api, classes, nil)
			for _, row := range rows {
				if row["api"] == api {
					_, execErr := runAnonymousObservationOnMachine(t, vm.New(nil), index, bodies[row["case"]], api)
					if got, want := anonymousAssertionMessage(t, execErr), "Assertion Failed: "+row["anonymous_bytes"]; got != want {
						t.Errorf("%s anonymous: %q, native %q", row["case"], got, want)
					}
				}
			}
			if got := savedHeapAssertions(t, index, names); !maps.Equal(got, wantSaved) {
				t.Errorf("saved heap assertions: %v, native %v", got, wantSaved)
			}
		})
	}
}

func savedHeapAssertions(t *testing.T, index typesys.Index, names []string) map[string]string {
	t.Helper()
	report := Run(index, Options{SelectedClasses: names, NoDiskCache: true, Parallelism: 1})
	messages := map[string]string{}
	for _, suite := range report.Suites {
		for _, c := range suite.Cases {
			method := c.ClassName + "." + c.MethodName
			if _, duplicate := messages[method]; duplicate || c.Status != testreport.StatusFail || c.Problem == nil || c.Problem.Type != "System.AssertException" {
				t.Fatalf("%s: expected one assertion, got %s %+v", method, c.Status, c.Problem)
			}
			messages[method] = c.Problem.Message
		}
	}
	return messages
}
