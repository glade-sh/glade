package apextest

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

// Compare a fresh native capture with the oracle used by the CDC runtime tests.
func TestCDCRefreshNativeObservations(t *testing.T) {
	read := func(path string) [][]string {
		t.Helper()
		body, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		var rows [][]string
		for _, line := range strings.Split(strings.TrimSpace(string(body)), "\n") {
			row := strings.SplitN(line, "\t", 4)
			if len(row) != 4 {
				t.Fatalf("malformed row in %s", path)
			}
			rows = append(rows, row)
		}
		return rows
	}
	base := filepath.Join("testdata", "conformance")
	old := map[string]any{}
	for _, row := range read(filepath.Join(base, "cdc_journal_delivery", "org.tsv"))[1:] {
		var value any
		if err := json.Unmarshal([]byte(row[3]), &value); err != nil {
			t.Fatal(err)
		}
		old[row[0]+"/"+row[2]] = value
	}
	rows := read(filepath.Join(base, "b7cdc_refresh", "org.tsv"))[1:]
	if len(rows) != 95 {
		t.Fatalf("got %d rows, want 95", len(rows))
	}
	seen := map[string]bool{}
	for _, row := range rows {
		key := row[0] + "/" + row[1] + "/" + row[2]
		if seen[key] {
			t.Fatalf("duplicate row %s", key)
		}
		seen[key] = true
		var got any
		if err := json.Unmarshal([]byte(row[3]), &got); err != nil {
			t.Fatal(err)
		}
		if row[0] != "62.0" && row[0] != "67.0" {
			t.Run(key, func(t *testing.T) { compareCDCRefreshCapture(t, base, row, got) })
			continue
		}
		var want any
		switch row[1] {
		case "istest":
			var ok bool
			want, ok = old[row[0]+"/"+row[2]]
			if !ok {
				t.Fatalf("missing original row %s", key)
			}
		case "anonymous":
			want = "System.TypeException"
		default:
			t.Fatalf("unknown route %s", key)
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s: got %v, want %v", key, got, want)
		}
	}
	for _, api := range []string{"50.0", "51.0", "52.0", "53.0", "54.0", "55.0", "56.0", "57.0", "58.0", "59.0", "60.0", "61.0", "62.0", "63.0", "64.0", "65.0", "66.0", "67.0", "68.0"} {
		for _, c := range []string{"istest/cdcExplicit", "istest/cdcDisabledDelivery", "istest/cdcHeaders", "anonymous/enable", "anonymous/deliver"} {
			if !seen[api+"/"+c] {
				t.Errorf("missing row %s/%s", api, c)
			}
		}
	}
}

func compareCDCRefreshCapture(t *testing.T, base string, row []string, want any) {
	t.Helper()
	api, route, name := row[0], row[1], row[2]
	var message string
	switch route {
	case "istest":
		root := t.TempDir()
		copyTree(t, filepath.Join(base, "cdc_journal_delivery", "api67"), root, api)
		index := loadTestIndex(t, root)
		run := Run(index, Options{SelectedClasses: []string{"CedarDeliveryObservationTest"}, SelectedMethod: name, NoDiskCache: true, Parallelism: 1})
		if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
			t.Fatalf("missing saved observation: %+v", run.Summary())
		}
		problem := run.Suites[0].Cases[0].Problem
		if problem == nil || problem.Type != "System.AssertException" {
			t.Fatalf("missing saved observation: %+v", problem)
		}
		message = problem.Message
		_, payload, ok := strings.Cut(message, "OBSERVED|"+name+"|")
		var got any
		if !ok || json.Unmarshal([]byte(payload), &got) != nil || !reflect.DeepEqual(got, want) {
			t.Fatalf("native=%v; Glade=%s", want, message)
		}
	case "anonymous":
		source, err := os.ReadFile(filepath.Join(base, "b7cdc_refresh", "anonymous-"+name+".apex"))
		if err != nil {
			t.Fatal(err)
		}
		program, err := vm.CompileAnonymousWithOptions(string(source), vm.CompileOptions{APIVersion: api})
		if err != nil {
			t.Fatal(err)
		}
		_, err = vm.New(nil).Execute(program)
		var fault *vm.RuntimeError
		if !errors.As(err, &fault) || fault.Type != "System.AssertException" {
			t.Fatalf("missing anonymous observation: %v", err)
		}
		_, got, ok := strings.Cut(fault.ExceptionMessage(), "OBSERVED|")
		if !ok || got != want {
			t.Fatalf("native=%v; Glade=%q", want, got)
		}
	default:
		t.Fatalf("unknown route %q", route)
	}
}
