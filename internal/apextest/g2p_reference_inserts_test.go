package apextest

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// Each saved insert probe is compared with its native row at the same source API.
func TestG2PReferenceInserts(t *testing.T) {
	const dir = "testdata/conformance/g2p_dml_references"
	const rowsPath = dir + "/org.tsv"
	f, err := os.Open(rowsPath)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	reader := csv.NewReader(f)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1+3*19 || strings.Join(rows[0], ",") != "behavior,api,route,observation" {
		t.Fatal("incomplete reference insert observations")
	}
	seen := map[string]bool{}
	for i, row := range rows[1:] {
		behavior, api, route := row[0], row[1], row[2]
		key := behavior + "/" + api
		version, err := strconv.Atoi(strings.TrimSuffix(api, ".0"))
		if err != nil {
			t.Fatal(err)
		}
		var source string
		switch behavior {
		case "messaging-status":
			source = dir + "/messaging-status.cls"
		case "work-plan-parent", "work-plan-name":
			source = filepath.Join("testdata/conformance/standard_insert_validation", behavior, "probe.cls")
		default:
			t.Fatalf("unexpected reference insert behavior %s", behavior)
		}
		if version < 50 || version > 68 || api != fmt.Sprintf("%d.0", version) || seen[key] || route != "istest" {
			t.Fatalf("unexpected or duplicate observation %s %s", key, route)
		}
		seen[key] = true
		t.Run(fmt.Sprintf("NATIVE %s %s:%d %s %s", behavior, rowsPath, i+2, route, api), func(t *testing.T) {
			body, err := os.ReadFile(source)
			if err != nil {
				t.Fatal(err)
			}
			const class = "StandardInsertProbe"
			_, problem := runTier2SavedProbe(t, api, map[string]string{class: string(body)}, class, "probe")
			if problem == nil || problem.Type != "System.AssertException" {
				t.Fatalf("missing assertion transport: %+v", problem)
			}
			_, payload, ok := strings.Cut(problem.Message, "CAPTURE|")
			var got, want map[string]string
			if !ok || json.Unmarshal([]byte(payload), &got) != nil || json.Unmarshal([]byte(row[3]), &want) != nil {
				t.Fatalf("invalid observation: %s", problem.Message)
			}
			if !maps.Equal(got, want) {
				t.Errorf("Salesforce %v, Glade %v", want, got)
			}
		})
	}
}
