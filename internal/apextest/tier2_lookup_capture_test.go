package apextest

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func replayTier2LookupCapture(t *testing.T, family, cluster, classesDir, helper string) {
	t.Helper()
	base := filepath.Join("testdata/conformance", family)
	replayTier2LookupRows(t, filepath.Join(base, classesDir), helper, readNativeTSV(t, filepath.Join(base, cluster, "org.tsv")))
}

func replayTier2LookupRows(t *testing.T, classesDir, helper string, rows []map[string]string, metadata ...nativeBoundaryMetadata) {
	t.Helper()
	if len(rows) == 0 {
		t.Fatal("missing native rows")
	}
	for _, row := range rows {
		class, method, _ := strings.Cut(row["entry"], ".")
		api := row["api"]
		t.Run(api+"/"+class+"."+method, func(t *testing.T) {
			got := runTier2LookupMethod(t, classesDir, api, class, method, helper, metadata...)
			var native []struct {
				Message string
			}
			if err := json.Unmarshal([]byte(row["observation_json"]), &native); err != nil || len(native) != 1 {
				t.Fatalf("invalid native observation: %s (%v)", row["observation_json"], err)
			}
			want := native[0].Message
			gotPrefix, gotJSON, gotOK := strings.Cut(got, "|{")
			wantPrefix, wantJSON, wantOK := strings.Cut(want, "|{")
			if !gotOK || !wantOK || gotPrefix != wantPrefix {
				t.Fatalf("Glade=%s\nnative=%s", got, want)
			}
			var actual, expected any
			if err := json.Unmarshal([]byte("{"+gotJSON), &actual); err != nil {
				t.Fatalf("invalid Glade observation: %v", err)
			}
			if err := json.Unmarshal([]byte("{"+wantJSON), &expected); err != nil {
				t.Fatalf("invalid native observation: %v", err)
			}
			if !reflect.DeepEqual(actual, expected) {
				t.Errorf("Glade=%s\nnative=%s", got, want)
			}
		})
	}
}

func runTier2LookupMethod(t *testing.T, classesDir, api, class, method, helper string, metadata ...nativeBoundaryMetadata) string {
	t.Helper()
	classes := make(map[string]string, 2)
	for _, name := range []string{class, helper} {
		source, err := os.ReadFile(filepath.Join(classesDir, name+".cls"))
		if err != nil {
			t.Fatal(err)
		}
		classes[name] = string(source)
	}
	index := nativeBoundaryIndexWithClassAPIs(t, api, classes, nil, nil, metadata...)
	run := Run(index, Options{SelectedClasses: []string{class}, SelectedMethod: method, NoDiskCache: true, Parallelism: 1})
	if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 || run.Suites[0].Cases[0].Problem == nil {
		t.Fatalf("expected one asserted observation: %+v", run.Summary())
	}
	return run.Suites[0].Cases[0].Problem.Message
}
