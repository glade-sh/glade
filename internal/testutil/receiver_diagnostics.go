package testutil

import (
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const ReceiverFixture = "../apextest/testdata/conformance/receiver_diagnostics_r3g3"

type ReceiverDiagnosticRow struct {
	ID, Route, API, ClassAPI, Problem, Citation string
	Compiled                                    bool
	Line, Column                                int
}

func EnumMapPutDiagnostics(t *testing.T) []ReceiverDiagnosticRow {
	t.Helper()
	return ReceiverRows(t, "R3G3-5_string-key_tooling", "tooling", false, "62.0", "65.0")
}

func ObjectAddDaysDiagnostics(t *testing.T) []ReceiverDiagnosticRow {
	t.Helper()
	return ReceiverRows(t, "R3G3-8_two-calls_anonymous", "anonymous", false,
		"50.0", "62.0", "63.0", "64.0", "65.0", "66.0", "67.0", "68.0")
}

// ReceiverRows reads captured outcomes for one receiver case and requires every
// documented version of the selected case to appear exactly once.
func ReceiverRows(t *testing.T, id, route string, wantCompiled bool, versions ...string) []ReceiverDiagnosticRow {
	t.Helper()
	compiled, success := "false", "false"
	if wantCompiled {
		compiled, success = "true", "true"
	} else if route == "istest" {
		success = "Fail"
	}
	path := filepath.Join(ReceiverFixture, "org.tsv")
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	r := csv.NewReader(f)
	r.Comma = '\t'
	records, err := r.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(records) == 0 || strings.Join(records[0], "\t") != "id\tapi\troute\tcompiled\tsuccess\toutcome\tclass_api\ttrigger_api\tresidue" {
		t.Fatalf("invalid receiver capture header in %s", path)
	}
	seen := make(map[string]bool)
	var result []ReceiverDiagnosticRow
	for i, fields := range records[1:] {
		if fields[0] != id {
			continue
		}
		api := fields[1]
		classAPI := api
		switch route {
		case "anonymous":
			classAPI = "n/a"
		case "tooling":
			// Both captured requests use the same deployed enum.
			classAPI = "65.0"
		case "named", "istest":
		default:
			t.Fatalf("unexpected receiver capture route %q", route)
		}
		citation := fmt.Sprintf("NATIVE %s %s:%d %s %s", id, path, i+2, route, api)
		if seen[api] || !slices.Contains(versions, api) || fields[2] != route || fields[3] != compiled || fields[4] != success ||
			fields[6] != classAPI || fields[7] != "n/a" || fields[8] != "n/a" {
			t.Fatalf("%s: unexpected row %q", citation, fields)
		}
		row := ReceiverDiagnosticRow{ID: id, Route: route, API: api, ClassAPI: classAPI, Compiled: wantCompiled, Citation: citation}
		if row.Compiled {
			if fields[5] != "ran" {
				t.Fatalf("%s: unexpected execution outcome %q", citation, fields[5])
			}
		} else {
			outcome, ok := strings.CutPrefix(fields[5], "compile ")
			pos, problem, _ := strings.Cut(outcome, " ")
			row.Problem = problem
			_, err := fmt.Sscanf(pos, "%d:%d", &row.Line, &row.Column)
			if !ok || err != nil || row.Line <= 0 || row.Column <= 0 || problem == "" ||
				fmt.Sprintf("compile %d:%d %s", row.Line, row.Column, problem) != fields[5] {
				t.Fatalf("%s: invalid compile outcome %q", citation, fields[5])
			}
		}
		seen[api] = true
		result = append(result, row)
	}
	for _, api := range versions {
		if !seen[api] {
			t.Fatalf("%s: missing %s at API %s", path, id, api)
		}
	}
	return result
}
