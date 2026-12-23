package apextest

import (
	"encoding/csv"
	"encoding/json"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// laterNativeSetCounts reads the counts of the later capture, which lists the
// standard permission sets Salesforce added after permission_set_inventory.
func laterNativeSetCounts(t *testing.T, api string) (all, other int) {
	t.Helper()
	for _, row := range readNativeTSV(t, "testdata/conformance/standard_catalog_additions/org.tsv") {
		if row["api"] != api {
			continue
		}
		_, rest, ok := strings.Cut(row["outcome"], "SETS|all=")
		allText, rest, okAll := strings.Cut(rest, "|profile=")
		_, rest, okOther := strings.Cut(rest, "|other=")
		end := strings.IndexFunc(rest, func(r rune) bool { return r < '0' || r > '9' })
		if !ok || !okAll || !okOther || end < 0 {
			t.Fatalf("API %s: no permission set counts in the later capture", api)
		}
		var err error
		if all, err = strconv.Atoi(allText); err != nil {
			t.Fatal(err)
		}
		if other, err = strconv.Atoi(rest[:end]); err != nil {
			t.Fatal(err)
		}
		return all, other
	}
	t.Fatalf("API %s: not in the later capture", api)
	return 0, 0
}

// laterNativeSetLabel gives the label of a standard set in the later capture
// when Salesforce has renamed it since the earlier one: two sets lost their
// "(Beta)" suffix. Every other set keeps the earlier label.
func laterNativeSetLabel(t *testing.T, api, name, earlier string) string {
	t.Helper()
	if name != "PagesCreator" && name != "PagesViewer" {
		return earlier
	}
	label, beta := strings.CutSuffix(earlier, " (Beta)")
	if !beta {
		t.Fatalf("%s: earlier native label %q has no (Beta) suffix", name, earlier)
	}
	for _, row := range readNativeTSV(t, "testdata/conformance/standard_catalog_additions/org.tsv") {
		if row["api"] == api && strings.Contains(row["outcome"], "|"+name+"|"+label+"|") {
			return label
		}
	}
	t.Fatalf("API %s: the later capture does not list %s as %q", api, name, label)
	return ""
}

// The query headers are native unsaturated counts, captured independently for
// both API versions and routes in permission_set_inventory/org.tsv. Salesforce
// has added sets since, so the seed holds the count of the later capture.
func TestPermissionSetInventoryNativeCounts(t *testing.T) {
	f, err := os.Open("testdata/conformance/permission_set_inventory/org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	r := csv.NewReader(f)
	r.Comma = '\t'
	r.LazyQuotes = true
	rows, err := r.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	org := storage.NewOrgState()
	storage.EnsureDeterministicPlatformData(&org)
	observations := 0
	for _, row := range rows[1:] {
		if row[5] != "queryHeader" {
			continue
		}
		var header struct {
			QueryID string `json:"queryId"`
			Count   int    `json:"reportedCount"`
		}
		if err := json.Unmarshal([]byte(row[8]), &header); err != nil {
			t.Fatal(err)
		}
		if header.QueryID != "all" {
			continue
		}
		observations++
		all, _ := laterNativeSetCounts(t, row[2])
		if header.Count != 88 || all != 92 {
			t.Fatalf("API %s %s: native counts %d and later %d, want 88 and 92", row[2], row[3], header.Count, all)
		}
		if got := len(org.Objects["PermissionSet"].Records); got != all {
			t.Errorf("API %s %s: permission sets = %d, native = %d", row[2], row[3], got, all)
		}
	}
	if observations != 4 {
		t.Fatalf("expected four native observations, got %d", observations)
	}
}
