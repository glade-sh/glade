package apextest

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// NATIVE wrong-reference-first internal/apextest/testdata/conformance/apex_test_queue_insert/org.tsv:2-4 istest 62,67,68
// NATIVE status-put internal/apextest/testdata/conformance/apex_test_queue_insert/org.tsv:5-7 istest 62,67,68
// NATIVE mixed-caller internal/apextest/testdata/conformance/apex_test_queue_insert/org.tsv:8-9 istest 62,68
// NATIVE blank-row internal/apextest/testdata/conformance/apex_test_queue_insert/org.tsv:10-12 istest 62,67,68
// NATIVE existing-class internal/apextest/testdata/conformance/apex_test_queue_insert/org.tsv:13-15 istest 62,67,68
// NATIVE with-sharing internal/apextest/testdata/conformance/apex_test_queue_insert/org.tsv:16-18 istest 62,67,68
func TestApexTestQueueInsertNative(t *testing.T) {
	const fixture = "testdata/conformance/apex_test_queue_insert"
	rows := readNativeTSV(t, filepath.Join(fixture, "org.tsv"))
	if len(rows) != 17 {
		t.Fatalf("native rows = %d, want 17", len(rows))
	}
	helpers := readVersionOracleClasses(t, filepath.Join(fixture, "classes"), "QuartzRelay", "QuartzTarget")
	fixed := map[string]string{"QuartzRelay": "67.0", "QuartzTarget": "62.0"}
	for _, row := range rows {
		t.Run(row["id"]+"/"+row["api"], func(t *testing.T) {
			if row["route"] != "istest" || row["class_api"] != row["api"] {
				t.Fatalf("unsupported native row: %v", row)
			}
			class := "Quartz" + row["id"]
			classes := readVersionOracleClasses(t, filepath.Join(fixture, "classes"), class)
			for name, source := range helpers {
				classes[name] = source
			}
			index := nativeBoundaryIndexWithClassAPIs(t, row["api"], classes, nil, fixed,
				nativeBoundaryMetadata{scratchDefinition: `{"edition":"Developer"}`})
			run := Run(index, Options{SelectedClasses: []string{class}, SelectedMethod: "probe", NoDiskCache: true, Parallelism: 1})
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
				t.Fatalf("expected one result: %+v", run.Summary())
			}
			problem := run.Suites[0].Cases[0].Problem
			switch row["success"] {
			case "Passed":
				if problem != nil {
					t.Fatalf("native passed; Glade=%s: %s", problem.Type, problem.Message)
				}
			case "Failed":
				want := strings.TrimPrefix(row["outcome"], "probe=Fail ")
				if problem == nil {
					t.Fatalf("native=%s; Glade passed", want)
				}
				got := problem.Type + ": " + problem.Message
				if !strings.HasPrefix(got, "System.") {
					got = "System." + got
				}
				if got != want {
					t.Fatalf("Glade=%s\nnative=%s", got, want)
				}
			default:
				t.Fatalf("unknown native success %q", row["success"])
			}
		})
	}
}

// The original remaining-lookup helper inserts from a non-test class inside
// System.runAs with explicit system DML, in a LiveAgent and LiveMessage org.
//
// NATIVE queue-runAs internal/apextest/testdata/conformance/nulls_order_remaining_lookup/org.tsv:6,194,3598 saved-system 62,67,68
func TestApexTestQueueRunAsHelperNative(t *testing.T) {
	const fixture = "testdata/conformance/nulls_order_remaining_lookup"
	scratch, err := os.ReadFile(filepath.Join(fixture, "scratch-def.json"))
	if err != nil {
		t.Fatal(err)
	}
	lines, err := os.ReadFile(filepath.Join(fixture, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	all := strings.Split(string(lines), "\n")
	for _, line := range []int{6, 194, 3598} {
		columns := strings.Split(all[line-1], "\t")
		if len(columns) != 4 || columns[1] != "ApexTestQueueItem" || columns[2] != "ApexClassId" {
			t.Fatalf("org.tsv:%d is not the queue row: %q", line, all[line-1])
		}
		api := columns[0]
		t.Run(api, func(t *testing.T) {
			var native map[string]any
			if err := json.Unmarshal([]byte(strings.ReplaceAll(strings.Trim(columns[3], `"`), `""`, `"`)), &native); err != nil {
				t.Fatalf("invalid native observation: %v", err)
			}
			got := runTier2LookupMethod(t, filepath.Join(fixture, "force-app/main/default/classes"), api,
				"NullProbe62_00", "m04", "NullCore62", nativeBoundaryMetadata{scratchDefinition: string(scratch)})
			_, payload, found := strings.Cut(got, "|{")
			var observed map[string]map[string]any
			if !found || json.Unmarshal([]byte("{"+payload), &observed) != nil {
				t.Fatalf("invalid Glade observation: %s", got)
			}
			if !reflect.DeepEqual(observed["ApexClassId"], native) {
				t.Fatalf("Glade=%v\nnative=%v", observed["ApexClassId"], native)
			}
		})
	}
}
