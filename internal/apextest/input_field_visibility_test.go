package apextest

import (
	"path/filepath"
	"testing"
)

// NATIVE field_visibility/org.tsv:2-9, saved and anonymous Apex.
func TestInputFieldVisibilityNative(t *testing.T) {
	dir := filepath.Join("testdata", "conformance", "field_visibility")
	rows := readRouteRows(t, dir)
	inBothTiers(t, func(t *testing.T) {
		for _, api := range []string{"50.0", "62.0", "67.0", "68.0"} {
			t.Run(api, func(t *testing.T) {
				f := newRouteRowsFixture(t, dir, api)
				saved := routeRowFor(t, rows, "InputFieldsTest", api)
				anonymous := routeRowFor(t, rows, "inline", api)
				if got, want := f.istest("InputFieldsTest")["fields"], nativeTestMethods(saved.fields["outcome"])["fields"]; got != want || want == "" {
					t.Errorf("saved got %q, want %q", got, want)
				}
				if got, want := declaredTypeAnonymous(f, "inline.apex"), anonymous.fields["outcome"]; got != want || want == "" {
					t.Errorf("anonymous got %q, want %q", got, want)
				}
			})
		}
	})
}
