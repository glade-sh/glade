package apextest

import (
	"path/filepath"
	"testing"
)

// NATIVE parent_projection/org.tsv:2-9, saved and anonymous Apex.
func TestPolymorphicParentProjectionNative(t *testing.T) {
	dir := filepath.Join("testdata", "conformance", "parent_projection")
	rows := readRouteRows(t, dir)
	inBothTiers(t, func(t *testing.T) {
		for _, api := range []string{"50.0", "62.0", "67.0", "68.0"} {
			t.Run(api, func(t *testing.T) {
				f := newRouteRowsFixture(t, dir, api)
				saved := routeRowFor(t, rows, "ParentViewTest", api)
				anonymous := routeRowFor(t, rows, "inline", api)
				if got, want := f.istest("ParentViewTest")["parents"], nativeTestMethods(saved.fields["outcome"])["parents"]; got != want || want == "" {
					t.Errorf("saved got %q, want %q", got, want)
				}
				if got, want := declaredTypeAnonymous(f, "inline.apex"), anonymous.fields["outcome"]; got != want || want == "" {
					t.Errorf("anonymous got %q, want %q", got, want)
				}
			})
		}
	})
}
