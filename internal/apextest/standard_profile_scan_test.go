package apextest

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// The default Developer seed reproduces one observed order. Neither query
// promises the same order across different orgs. Reuse the unmodified probe
// including the per-profile grants, runAs describes and both anti-joins.
// NATIVE standard-profile-scan standard_profile_scan/org.tsv:2 istest 50.0
// NATIVE standard-profile-scan standard_profile_scan/org.tsv:3 istest 51.0
// NATIVE standard-profile-scan standard_profile_scan/org.tsv:4 istest 52.0
// NATIVE standard-profile-scan standard_profile_scan/org.tsv:5 istest 53.0
// NATIVE standard-profile-scan standard_profile_scan/org.tsv:6 istest 54.0
// NATIVE standard-profile-scan standard_profile_scan/org.tsv:7 istest 55.0
// NATIVE standard-profile-scan standard_profile_scan/org.tsv:8 istest 56.0
// NATIVE standard-profile-scan standard_profile_scan/org.tsv:9 istest 57.0
// NATIVE standard-profile-scan standard_profile_scan/org.tsv:10 istest 58.0
// NATIVE standard-profile-scan standard_profile_scan/org.tsv:11 istest 59.0
// NATIVE standard-profile-scan standard_profile_scan/org.tsv:12 istest 60.0
// NATIVE standard-profile-scan standard_profile_scan/org.tsv:13 istest 61.0
// NATIVE standard-profile-scan standard_profile_scan/org.tsv:14 istest 62.0
// NATIVE standard-profile-scan standard_profile_scan/org.tsv:15 istest 63.0
// NATIVE standard-profile-scan standard_profile_scan/org.tsv:16 istest 64.0
// NATIVE standard-profile-scan standard_profile_scan/org.tsv:17 istest 65.0
// NATIVE standard-profile-scan standard_profile_scan/org.tsv:18 istest 66.0
// NATIVE standard-profile-scan standard_profile_scan/org.tsv:19 istest 67.0
// NATIVE standard-profile-scan standard_profile_scan/org.tsv:20 istest 68.0
func TestStandardProfileGrid(t *testing.T) {
	dir := filepath.Join("testdata", "conformance")
	rows := readProfileOrderTSV(t, filepath.Join(dir, "standard_profile_scan", "org.tsv"))
	if len(rows) != 23 {
		t.Fatalf("expected 19 default and 3 fresh rows, got %d", len(rows)-1)
	}
	source, err := os.ReadFile(filepath.Join(dir, "standard_profile_account", "ProfileProbe.cls"))
	if err != nil {
		t.Fatal(err)
	}
	for i, row := range rows[1:20] {
		api := fmt.Sprintf("%d.0", 50+i)
		t.Run(api, func(t *testing.T) {
			if !slices.Equal(row[:3], []string{api, "istest", "default"}) {
				t.Fatalf("wrong observation at line %d", i+2)
			}
			_, problem := runTier2SavedProbe(t, api, map[string]string{"ProfileProbe": string(source)}, "ProfileProbe", "capture")
			if problem == nil {
				t.Fatal("expected the assertion carrying the inventory")
			}
			_, got, ok := strings.Cut(problem.Message, "PROFILE_CAPTURE:")
			if !ok {
				t.Fatal(problem.Message)
			}
			if got != row[3] {
				at := 0
				for at < min(len(got), len(row[3])) && got[at] == row[3][at] {
					at++
				}
				t.Fatalf("org.tsv:%d first difference at byte %d: got %.115s, want %.115s", i+2, at, got[at:], row[3][at:])
			}
		})
	}
}

// NATIVE fresh-profile-scan standard_profile_scan/org.tsv:21 istest 50.0
// NATIVE fresh-profile-scan standard_profile_scan/org.tsv:22 istest 62.0
// NATIVE fresh-profile-scan standard_profile_scan/org.tsv:23 istest 68.0
func TestStandardProfileScanVariability(t *testing.T) {
	rows := readProfileOrderTSV(t, filepath.Join("testdata", "conformance", "standard_profile_scan", "org.tsv"))
	type observation struct {
		Profiles []map[string]any
		Matches  []string
		First    string
	}
	decode := func(row []string) observation {
		var v observation
		if err := json.Unmarshal([]byte(row[3]), &v); err != nil {
			t.Fatal(err)
		}
		if len(v.Profiles) != 18 || len(v.Matches) != 5 || v.First != v.Matches[0] {
			t.Fatalf("unexpected inventory or first match in %s %s", row[0], row[2])
		}
		return v
	}
	for i, major := range []int{50, 62, 68} {
		grid, fresh := rows[major-49], rows[i+20]
		if !slices.Equal(fresh[:3], []string{grid[0], "istest", "fresh"}) {
			t.Fatalf("invalid control at line %d", i+21)
		}
		a, b := decode(grid), decode(fresh)
		if !reflect.DeepEqual(a.Profiles, b.Profiles) || !slices.Equal(profileOrderSorted(a.Matches), profileOrderSorted(b.Matches)) || a.First == b.First {
			t.Errorf("API %s expected identical profiles but different anti-join first rows: %q vs %q", grid[0], a.Matches, b.Matches)
		}
	}
}
