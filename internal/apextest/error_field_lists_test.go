package apextest

import (
	"maps"
	"path/filepath"
	"testing"
)

// NATIVE error_field_lists/org.tsv:2-9. Saved and anonymous Apex at
// 50.0, 62.0, 67.0 and 68.0 distinguish resizing from changing an item.
func TestErrorFieldListViewsNative(t *testing.T) {
	dir := filepath.Join("testdata", "conformance", "error_field_lists")
	rows := readRouteRows(t, dir)
	if len(rows) != 8 {
		t.Fatalf("got %d rows, want 8", len(rows))
	}
	inBothTiers(t, func(t *testing.T) {
		for _, api := range []string{"50.0", "62.0", "67.0", "68.0"} {
			t.Run(api, func(t *testing.T) {
				f := newRouteRowsFixture(t, dir, api)
				saved := routeRowFor(t, rows, "ErrorListsTest", api)
				want := nativeTestMethods(saved.fields["outcome"])
				if got := f.istest("ErrorListsTest"); len(want) != 8 || !maps.Equal(got, want) {
					t.Errorf("saved got %v, want %v", got, want)
				}
				anonymous := routeRowFor(t, rows, "inline", api)
				if got, want := declaredTypeAnonymous(f, "inline.apex"), anonymous.fields["outcome"]; got != want || want == "" {
					t.Errorf("anonymous got %q, want %q", got, want)
				}
			})
		}
	})
}
