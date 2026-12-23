package apextest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// NATIVE profile_creation_order/org.tsv:2-20 istest 50.0-68.0. Queries of the
// standard profiles with several filters and windows. ORDER BY Id is left
// out: Glade's seeded profile IDs do not follow the creation order.
func TestProfileScanFollowsCreationOrder(t *testing.T) {
	base := filepath.Join("testdata", "conformance", "profile_creation_order")
	source, err := os.ReadFile(filepath.Join(base, "L2Prof.cls"))
	if err != nil {
		t.Fatal(err)
	}
	rows := readProfileOrderTSV(t, filepath.Join(base, "org.tsv"))
	if len(rows) != 20 {
		t.Fatalf("rows = %d, want 19 and a header", len(rows))
	}
	answers := func(message string) map[string]string {
		_, message, _ = strings.Cut(message, "PROF|")
		out := map[string]string{}
		for _, line := range strings.Split(strings.ReplaceAll(message, "\\n", "\n"), "\n") {
			query, names, ok := strings.Cut(line, " -> ")
			var kept []string
			for _, name := range strings.Split(names, "|") {
				if !strings.HasPrefix(name, "Perm") { // the request's own profiles
					kept = append(kept, name)
				}
			}
			if ok && !strings.Contains(query, "ORDER BY Id") {
				out[query] = strings.Join(kept, "|")
			}
		}
		return out
	}
	for _, row := range rows[1:] {
		t.Run(row[0], func(t *testing.T) {
			t.Parallel()
			_, problem := runTier2SavedProbe(t, row[0], map[string]string{"L2Prof": string(source)}, "L2Prof", "order")
			if problem == nil {
				t.Fatal("no observation")
			}
			got, want := answers(problem.Message), answers(row[2])
			if len(want) < 6 {
				t.Fatalf("native queries = %d", len(want))
			}
			for query, names := range want {
				if !strings.HasPrefix(got[query], names) {
					t.Errorf("%s\ngot  %s\nwant %s", query, got[query], names)
				}
			}
		})
	}
}
