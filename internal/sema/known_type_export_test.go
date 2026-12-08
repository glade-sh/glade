package sema

import (
	"maps"
	"slices"
	"testing"

	"github.com/glade-sh/glade/internal/typesys"
)

func TestExportKnownTypesMatchesSortedProjection(t *testing.T) {
	analyzer := NewAnalyzer()
	result := analyzer.AnalyzeWithOptions(typesys.Index{Types: []typesys.TypeSymbol{
		{Name: "Account", File: "Account.cls"},
		{Name: "aCcOuNt", File: "aCcOuNt.cls"},
		{Name: "Customer", Namespace: "Example", File: "Customer.cls"},
	}}, AnalyzeOptions{ExportTypes: true})
	keys := slices.Sorted(maps.Keys(analyzer.known))
	want := make(map[string]TypeReference, len(keys))
	for _, key := range keys {
		ref := analyzer.known[key]
		if normalized := normalizeName(ref.Name); normalized != key {
			t.Fatalf("type %q indexed by %q, want %q", ref.Name, key, normalized)
		}
		want[ref.Name] = ref
	}
	got := result.Types
	if !maps.Equal(got, want) {
		t.Fatal("export differs from canonical-key-ordered projection")
	}
	if len(got) != len(keys) {
		t.Fatal("export merged entries")
	}
	if got["Account"].Source != "Account.cls" || got["Example.Customer"].Source != "Customer.cls" {
		t.Fatal("export changed workspace precedence or namespace spelling")
	}
	delete(got, "Account")
	if analyzer.exportKnownTypes()["Account"] != want["Account"] {
		t.Fatal("caller mutation changed the analyzer")
	}

	t.Run("only result map allocates", func(t *testing.T) {
		// Eight names fit in one map group but require a heap allocation if
		// the export collects the keys in a slice before sorting them.
		names := []string{"Account", "Case", "Contact", "Lead", "Opportunity", "Order", "Task", "Example.Customer"}
		analyzer := &Analyzer{known: make(map[string]TypeReference, len(names))}
		for _, name := range names {
			analyzer.known[normalizeName(name)] = TypeReference{Name: name}
		}

		mapAllocs := testing.AllocsPerRun(100, func() {
			out := make(map[string]TypeReference, len(names))
			for _, name := range names {
				out[name] = TypeReference{Name: name}
			}
			exportedTypesSink = out
		})
		exportAllocs := testing.AllocsPerRun(100, func() {
			exportedTypesSink = analyzer.exportKnownTypes()
		})
		if exportAllocs > mapAllocs {
			t.Fatalf("export allocated %g times, result map alone allocated %g", exportAllocs, mapAllocs)
		}
	})
}

var exportedTypesSink map[string]TypeReference

func BenchmarkExportKnownTypes(b *testing.B) {
	analyzer := NewAnalyzer()
	index := typesys.Index{Types: []typesys.TypeSymbol{
		{Name: "Account", File: "Account.cls"},
		{Name: "Customer", Namespace: "Example", File: "Customer.cls"},
	}}
	want := analyzer.AnalyzeWithOptions(index, AnalyzeOptions{ExportTypes: true}).Types

	b.ReportAllocs()
	var got map[string]TypeReference
	for b.Loop() {
		got = analyzer.exportKnownTypes()
	}
	if !maps.Equal(want, got) {
		b.Fatal("exported type references changed")
	}
}
