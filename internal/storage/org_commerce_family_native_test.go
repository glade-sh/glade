package storage

import (
	"encoding/csv"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func readCommerceTable(t *testing.T, filename string) [][]string {
	t.Helper()
	f, err := os.Open(filepath.Join("../apextest/testdata/conformance/org_commerce_family", filename))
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
	return rows
}

func TestOrgCommerceFamilyAvailabilityCaptured(t *testing.T) {
	rows := readCommerceTable(t, "org.tsv")
	if len(rows) < 100 {
		t.Fatalf("insufficient native rows: %d", len(rows)-1)
	}
	org := NewOrgState()
	for _, row := range rows[1:] {
		EnsureStandardObject(&org, row[0])
	}
	ApplyProjectOrgShape(&org, nil)
	for _, row := range rows[1:] {
		if org.AllowsStandardObject(row[0]) {
			t.Errorf("plain shape exposes %s", row[0])
		}
	}
	ApplyProjectOrgShape(&org, []string{"OrderManagement"})
	for _, row := range rows[1:] {
		if !org.AllowsStandardObject(row[0]) {
			t.Errorf("enabled shape rejects %s", row[0])
		}
	}

	combined := readCommerceTable(t, "versioned-org.tsv")
	if len(combined) != 1+19*(len(rows)-1) {
		t.Fatal("incomplete combined Commerce observations")
	}
	controls := make(map[string][]string)
	for _, row := range combined[1:] {
		if row[0] == "67.0" {
			if len(row) != 6 || row[2] != "00Q" || row[3] != "00Q" || row[4] != "111" || row[5] != "111" {
				t.Fatalf("unexpected native shape observation %v", row)
			}
			if _, duplicate := controls[row[1]]; duplicate {
				t.Fatalf("repeated API 67 object %s", row[1])
			}
			controls[row[1]] = row
		}
	}
	for _, row := range rows[1:] {
		if controls[row[0]] == nil {
			t.Fatalf("missing API 67 object %s", row[0])
		}
	}

	versioned := readCommerceTable(t, "versioned.tsv")
	if len(versioned) == 0 || !slices.Equal(versioned[0], []string{"api", "shape", "route", "object", "observation"}) || len(versioned)-1 != 19*2*2*(len(rows)-1) {
		t.Fatal("incomplete versioned Commerce table")
	}
	anchors := make(map[string][]string, len(rows)-1)
	for _, row := range rows[1:] {
		anchors[row[0]] = row
	}
	for _, row := range versioned[1:] {
		api, shape, route, name, observation := row[0], row[1], row[2], row[3], row[4]
		major, err := strconv.Atoi(strings.TrimSuffix(api, ".0"))
		legacy, ok := anchors[name]
		if err != nil || !ok || len(observation) != 3 {
			t.Fatalf("invalid Commerce observation %v", row)
		}
		if api == "62.0" || api == "67.0" {
			suffix := map[string]string{"anonymous": "anon", "istest": "test"}[route]
			column := slices.Index(rows[0], shape+strconv.Itoa(major)+suffix)
			if column < 1 || legacy[column] != observation {
				t.Errorf("recapture disagrees with original Commerce observation: %v", row)
			}
		}
		visible := shape == "feature" && org.AllowsStandardObject(name) && major >= OrderManagementObjectMinimumAPI(name)
		if visible != (observation[0] == '1') {
			t.Errorf("%s %s %s %s: native describe %q, storage visibility %t", api, shape, route, name, observation, visible)
		}
	}
}
