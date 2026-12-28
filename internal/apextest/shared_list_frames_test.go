package apextest

import (
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

// Compare the values on their own, then verify the heap at every statement.
// NATIVE testdata/conformance/cross_version_list_alias/org.tsv:2-3 istest and anonymous 68.0, helpers 45.0 to 68.0
func TestSharedListsAcrossSourceVersions(t *testing.T) {
	dir := filepath.Join("testdata", "conformance", "cross_version_list_alias")
	rows := readRouteRows(t, dir)
	inBothTiers(t, func(t *testing.T) {
		for _, mode := range []string{"values", "heap"} {
			t.Run(mode, func(t *testing.T) {
				defer vm.SetHeapFullWalkVerification(mode == "heap", false)()
				f := newRouteRowsFixture(t, dir, "68.0")
				saved := routeRowFor(t, rows, "WishVersionsTest", f.api)
				declaredTypeMethods(t, f, saved.cite("shared lists", dir), saved.fields["id"], f.api, saved.fields["outcome"],
					func(t *testing.T, cite, id, api, got, want string) {
						if got != want {
							t.Errorf("%s: got %q, want %q", cite, got, want)
						}
					})
				anon := routeRowFor(t, rows, "wishAnonymous", f.api)
				if got, want := declaredTypeAnonymous(f, "wishAnonymous.apex"), anon.fields["outcome"]; got != want {
					t.Errorf("%s: got %q, want %q", anon.cite("shared lists", dir), got, want)
				}
			})
		}
	})
}
