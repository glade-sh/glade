package apextest

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

// In the captures of declared types the bound tier answers as Salesforce does,
// or as the interpreter, whose wrong answers stand in gaps.tsv. bound_better.tsv
// names the rows where it is right and the interpreter is not, or where it gives
// a third answer that is right in more places.
//
// This ends when the interpreter chooses by declared types as well. The list is
// empty then, and docs/RELEASE_NOTES.md loses its sentence on coverage, trigger
// bodies and anonymous Apex, which still have the interpreter's answers.
func TestBoundTierAnswersTheCaptures(t *testing.T) {
	defer vm.SetBoundTier(true)()
	captures := append(slices.Clone(declaredTypeCaptures), "child_rows_by_name", "child_rows_by_name_notes", "unnamed_child_relationship", "runas_other_changes", "widened_collection_copies")
	better, seen := make(map[string]string), make(map[string]bool)
	for _, row := range readNativeTSV(t, filepath.Join("testdata", "bound_better.tsv")) {
		for _, api := range strings.Fields(row["api"]) {
			better[row["id"]+"/"+api] = row["answer"]
		}
	}
	for _, behavior := range captures {
		t.Run(behavior, func(t *testing.T) {
			dir := filepath.Join("testdata", "conformance", behavior)
			gaps := make(map[string][]string)
			if _, err := os.Stat(filepath.Join(dir, "gaps.tsv")); err == nil {
				for _, gap := range readNativeTSV(t, filepath.Join(dir, "gaps.tsv")) {
					for _, api := range strings.Fields(gap["api"]) {
						gaps[gap["id"]+"/"+api] = append(gaps[gap["id"]+"/"+api], gap["glade"])
					}
				}
			}
			check := func(t *testing.T, cite, id, api, got, native string) {
				got = declaredTypeHeapCheck.ReplaceAllString(strings.ReplaceAll(got, "\n", `\n`), "incremental heap size != full walk")
				native = strings.ReplaceAll(native, "\n", `\n`)
				known, row := gaps[id+"/"+api], behavior+"/"+id+"/"+api
				want, listed := better[row]
				if want == "native" {
					want = native
				}
				seen[row] = true
				switch {
				case listed && len(known) == 0:
					t.Errorf("the interpreter is right as well now, remove from bound_better.tsv: %s", row)
				case listed && got != want:
					t.Errorf("%s is listed with another answer\nbound tier  %q\nlisted      %q\ninterpreter %q\nnative      %q", row, got, want, known, native)
				case !listed && got == native && len(known) == 1:
					t.Errorf("the bound tier is right and the interpreter is not, add to bound_better.tsv: %s", row)
				case !listed && got != native && !slices.Contains(known, got):
					t.Errorf("%s\nbound tier  %q\ninterpreter %q\nnative      %q", cite, got, known, native)
				}
			}
			fixtures := make(map[string]*routeRowsFixture)
			for _, row := range readRouteRows(t, dir) {
				id, api := row.fields["id"], row.fields["api"]
				if row.fields["route"] != "istest" || !strings.EqualFold(row.fields["compiled"], "true") {
					continue // Anonymous Apex runs in the interpreter.
				}
				if fixtures[api] == nil {
					fixtures[api] = newRouteRowsFixture(t, dir, api)
				}
				declaredTypeMethods(t, fixtures[api], row.cite(behavior, dir), id, api, row.fields["outcome"], check)
			}
		})
	}
	for row := range better {
		if !seen[row] {
			t.Errorf("bound_better.tsv names %s, which has no row", row)
		}
	}
}
