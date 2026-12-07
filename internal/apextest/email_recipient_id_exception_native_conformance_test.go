package apextest

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"
)

func TestEmailRecipientIDExceptionNativeConformance(t *testing.T) {
	runEmailRecipientExceptionNativeConformance(t, "g1-33", "61.0")
}

func runEmailRecipientExceptionNativeConformance(t *testing.T, probe string, versions ...string) {
	t.Helper()
	fixture := filepath.Join("testdata", "conformance", "messaging", "recipient_errors", probe)
	for _, api := range versions {
		for _, row := range emailObservationRows(t, fixture, api) {
			t.Run(api+"/"+row.shape, func(t *testing.T) {
				if row.route != "istest" {
					t.Fatalf("expected native test route, got %s", row.route)
				}
				root := t.TempDir()
				writeEmailObservationProject(t, root, api)
				classes := installEmailObservationClasses(t, root, api, filepath.Join(fixture, row.shape))
				if len(classes) != 1 {
					t.Fatalf("expected one native test class, got %v", classes)
				}
				index := loadTestIndex(t, root)
				if index.HasErrors() {
					t.Fatal(index.Diagnostics)
				}
				run := Run(index, Options{SelectedClasses: classes, NoDiskCache: true, Parallelism: 1})
				if run.Summary().Total != 1 || run.Summary().Failed != 1 {
					t.Fatalf("expected one failing observation assertion, got %+v: %s", run.Summary(), firstRunProblem(run))
				}
				result := run.Suites[0].Cases[0]
				if result.Problem == nil || !strings.HasSuffix(result.Problem.Type, "AssertException") {
					t.Fatalf("expected observation assertion, got %+v", result.Problem)
				}
				assertEmailObservation(t, row, result.Problem.Message)
			})
		}
	}
}

type emailObservationRow struct {
	shape string
	route string
	want  []string
}

func emailObservationRows(t *testing.T, fixture, api string) []emailObservationRow {
	t.Helper()
	rows, err := readTSV(filepath.Join(fixture, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) < 2 {
		t.Fatal("native observation table is empty")
	}
	var observations []emailObservationRow
	for _, row := range rows[1:] {
		if len(row) != 9 {
			t.Fatalf("invalid native observation %q", row)
		}
		if row[1] != api {
			continue
		}
		parts := strings.Split(row[0], "_")
		raw, ok := strings.CutPrefix(row[5], "observed: ")
		if len(parts) != 3 || !ok {
			t.Fatalf("invalid native observation %q", row)
		}
		observation := emailObservationRow{shape: parts[1], route: row[2]}
		if err := json.Unmarshal([]byte(raw), &observation.want); err != nil {
			t.Fatal(err)
		}
		observations = append(observations, observation)
	}
	if len(observations) == 0 {
		t.Fatalf("no native observations for API %s", api)
	}
	return observations
}

func writeEmailObservationProject(t *testing.T, root, api string) {
	t.Helper()
	writeFile(t, filepath.Join(root, "sfdx-project.json"),
		`{"sourceApiVersion":"`+api+`","packageDirectories":[{"path":"force-app","default":true}]}`)
}

func installEmailObservationClasses(t *testing.T, root, api, fixture string) []string {
	t.Helper()
	paths, err := filepath.Glob(filepath.Join(fixture, "*.cls"))
	if err != nil {
		t.Fatal(err)
	}
	var classes []string
	for _, source := range paths {
		content, err := os.ReadFile(source)
		if err != nil {
			t.Fatal(err)
		}
		name := filepath.Base(source)
		path := filepath.Join(root, "force-app", "main", "default", "classes", name)
		writeFile(t, path, string(content))
		writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion></ApexClass>")
		classes = append(classes, strings.TrimSuffix(name, ".cls"))
	}
	return classes
}

var emailObservationRecordID = regexp.MustCompile(`\b(?:001|005)[a-zA-Z0-9]{12}(?:[a-zA-Z0-9]{3})?\b`)

func assertEmailObservation(t *testing.T, row emailObservationRow, message string) {
	t.Helper()
	_, payload, ok := strings.Cut(message, "JUNIPER_OBSERVE|")
	if !ok {
		t.Fatalf("observation assertion is missing: %s", message)
	}
	var actual []string
	if err := json.Unmarshal([]byte(payload), &actual); err != nil {
		t.Fatalf("invalid observation %q: %v", payload, err)
	}
	for i, value := range actual {
		actual[i] = emailObservationRecordID.ReplaceAllString(value, "<record-id>")
	}
	if !reflect.DeepEqual(actual, row.want) {
		t.Fatalf("native %q, Glade %q", row.want, actual)
	}
}
