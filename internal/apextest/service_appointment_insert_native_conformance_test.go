package apextest

import (
	"encoding/csv"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/dml"
)

type serviceAppointmentInsertObservation struct {
	ControlErrors  []dml.Error
	ControlSuccess bool
	NullErrors     []dml.Error
	NullSuccess    bool
}

func TestServiceAppointmentInsertNativeConformance(t *testing.T) {
	const fixture = "testdata/conformance/nulls_order_parent_boundaries"
	const object = "ServiceAppointment"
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
	observations := make(map[string]string)
	for _, row := range rows[1:] {
		if row[1] == object && row[2] == "ParentRecordId" {
			observations[row[0]+"/"+row[4]] = row[3]
		}
	}
	index := loadTestIndex(t, filepath.Join(fixture, "project"))
	for _, probe := range []struct {
		shape, method string
	}{
		{"unscheduled", "m00"},
		{"scheduled_null_parent", "m03"},
		{"scheduled_omitted_parent", "m04"},
	} {
		for _, api := range []string{"62.0", "67.0"} {
			key := api + "/" + probe.shape
			t.Run(key, func(t *testing.T) {
				var want serviceAppointmentInsertObservation
				if err := json.Unmarshal([]byte(observations[key]), &want); err != nil {
					t.Fatalf("invalid native observation: %v", err)
				}
				class := "NullProbe" + strings.TrimSuffix(api, ".0") + "_00"
				run := Run(index, Options{SelectedClasses: []string{class}, SelectedMethod: probe.method, NoDiskCache: true, Parallelism: 1})
				if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
					t.Fatalf("expected one observation: %+v; %s", run.Summary(), firstRunProblem(run))
				}
				problem := run.Suites[0].Cases[0].Problem
				if problem == nil || !strings.HasSuffix(problem.Type, "AssertException") {
					t.Fatalf("missing assertion transport: %+v", problem)
				}
				_, payload, ok := strings.Cut(problem.Message, "CAPTURE|"+object+"|")
				if !ok {
					t.Fatalf("missing capture marker: %s", problem.Message)
				}
				var got struct {
					ParentRecordId serviceAppointmentInsertObservation
				}
				if err := json.Unmarshal([]byte(payload), &got); err != nil {
					t.Fatalf("invalid observation: %v; %s", err, problem.Message)
				}
				if !reflect.DeepEqual(got.ParentRecordId, want) {
					t.Fatalf("native=%+v; Glade=%+v", want, got.ParentRecordId)
				}
			})
		}
	}
}
