package apextest

import (
	"path/filepath"
	"strings"
	"testing"
)

// NATIVE partial_insert_neighbors/org.tsv:2-5 istest 50.0,62.0,67.0,68.0
func TestPartialInsertNeighborsNative(t *testing.T) {
	dir := filepath.Join("testdata", "conformance", "partial_insert_neighbors")
	rows := readRouteRows(t, dir)
	inBothTiers(t, func(t *testing.T) {
		for _, api := range []string{"50.0", "62.0", "67.0", "68.0"} {
			t.Run(api, func(t *testing.T) {
				f := newRouteRowsFixture(t, dir, api)
				native := routeRowFor(t, rows, "InsertNeighbors", api)
				want := nativeTestMethods(native.fields["outcome"])
				got := f.istest("InsertNeighbors")
				if len(want) != 10 || len(got) != len(want) {
					t.Fatalf("got %d methods, want %d: %v", len(got), len(want), got)
				}
				for method, answer := range want {
					t.Run(method, func(t *testing.T) {
						if got[method] != answer {
							t.Errorf("org.tsv:%d got %q, want %q", native.line, got[method], answer)
						}
					})
				}
				// Check the neighbor independently of the loaded row's outcome.
				if strings.Contains(want["accountAfter"], "RecordTypeId") {
					t.Run("master", func(t *testing.T) {
						_, second, ok := strings.Cut(got["accountAfter"], ";")
						if !ok || !strings.HasPrefix(second, "INVALID_CROSS_REFERENCE_KEY:(RecordTypeId)|") {
							t.Errorf("Master record type accepted or wrong error: %q", got["accountAfter"])
						}
					})
				}
			})
		}
	})
}

// NATIVE dynamic_child_projections/org.tsv:2-9 istest and anonymous 50.0,62.0,67.0,68.0
func TestDynamicChildProjectionsNative(t *testing.T) {
	dir := filepath.Join("testdata", "conformance", "dynamic_child_projections")
	rows := readRouteRows(t, dir)
	inBothTiers(t, func(t *testing.T) {
		for _, api := range []string{"50.0", "62.0", "67.0", "68.0"} {
			t.Run(api, func(t *testing.T) {
				f := newRouteRowsFixture(t, dir, api)
				saved := routeRowFor(t, rows, "NestedViews", api)
				anonymous := routeRowFor(t, rows, "views", api)
				if got, want := f.istest("NestedViews")["projections"], nativeTestMethods(saved.fields["outcome"])["projections"]; got != want || want == "" {
					t.Errorf("org.tsv:%d saved got %q, want %q", saved.line, got, want)
				}
				if got, want := declaredTypeAnonymous(f, "views.apex"), anonymous.fields["outcome"]; got != want || want == "" {
					t.Errorf("org.tsv:%d anonymous got %q, want %q", anonymous.line, got, want)
				}
			})
		}
	})
}
