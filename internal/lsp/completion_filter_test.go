package lsp

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/apexast"
	"github.com/glade-sh/glade/internal/typesys"
)

func TestDefaultCompletionFiltersByPrefix(t *testing.T) {
	idx := typesys.Index{}
	for i := 0; i < 3000; i++ {
		idx.Types = append(idx.Types, typesys.TypeSymbol{Name: fmt.Sprintf("Latency%04d", i), Kind: apexast.DeclarationClass})
	}
	h := NewHandler(idx)
	uri := DocumentURI("file:///completion.cls")
	h.applyOpen(DidOpenTextDocumentParams{TextDocument: TextDocumentItem{URI: uri, Text: "Latency12"}})
	result := h.Completion(CompletionParams{TextDocument: TextDocumentIdentifier{URI: uri}, Position: Position{Character: 9}})
	if !result.IsIncomplete || len(result.Items) == 0 || len(result.Items) >= 2000 {
		t.Fatalf("unexpected completion: incomplete=%v count=%d", result.IsIncomplete, len(result.Items))
	}
	for _, item := range result.Items {
		remaining := item.Label
		for _, char := range "Latency12" {
			_, rest, found := strings.Cut(remaining, string(char))
			if !found {
				t.Fatalf("unexpected item %q", item.Label)
			}
			remaining = rest
		}
	}
}

func TestDefaultCompletionEmptyPrefixIsCapped(t *testing.T) {
	idx := typesys.Index{}
	for i := 0; i < 3000; i++ {
		idx.Types = append(idx.Types, typesys.TypeSymbol{Name: fmt.Sprintf("Type%04d", i)})
	}
	result := NewHandler(idx).Completion(CompletionParams{})
	if !result.IsIncomplete || len(result.Items) != 2000 {
		t.Fatalf("incomplete=%v count=%d", result.IsIncomplete, len(result.Items))
	}
}

func TestCompletionFilterEqualsCatalogSubset(t *testing.T) {
	catalog := NewHandler(benchmarkLSPIndex(20)).defaultCompletionCatalog(completionContextDefault)
	for _, prefix := range []string{"lat", "LS2", "zZ", ""} {
		var want []CompletionItem
		for _, item := range catalog {
			chars := []rune(strings.ToLower(prefix))
			for _, r := range strings.ToLower(item.Label) {
				if len(chars) > 0 && chars[0] == r {
					chars = chars[1:]
				}
			}
			if len(chars) == 0 {
				want = append(want, item)
				if len(want) == 2000 {
					break
				}
			}
		}
		got, _ := filterCompletionCatalog(catalog, prefix)
		if len(got) != len(want) {
			t.Fatalf("%q: got %d want %d", prefix, len(got), len(want))
		}
		for i := range got {
			if got[i] != want[i] {
				t.Fatalf("%q: item %d differs", prefix, i)
			}
		}
	}
}

func TestCompletionFilterPreservesFoldedMatchesOrderAndOwnership(t *testing.T) {
	var catalog []CompletionItem
	for i := range 2100 {
		catalog = append(catalog, CompletionItem{Label: "KİΣ", Detail: fmt.Sprint(i)})
	}
	for _, label := range []string{"ſcope", "Scope", "Σcope", "ςcope", "q\xffz", "q\xf0\xffz", "Q🙂Z"} {
		catalog = append(catalog, CompletionItem{Label: label})
	}
	for _, prefix := range []string{"", "kİσ", "KΣ", "sC", "σ", "ςC", "q\xffz", "\xff\xffz", "🙂", "missing"} {
		folded := []rune(strings.ToLower(prefix))
		want := make([]CompletionItem, 0, min(len(catalog), 2000))
		wantIncomplete := prefix != ""
		for _, item := range catalog {
			remaining := folded
			for _, r := range strings.ToLower(item.Label) {
				if len(remaining) > 0 && r == remaining[0] {
					remaining = remaining[1:]
				}
			}
			if len(remaining) != 0 {
				continue
			}
			if len(want) == 2000 {
				wantIncomplete = true
				break
			}
			want = append(want, item)
		}
		got, incomplete := filterCompletionCatalog(catalog, prefix)
		if !slices.Equal(got, want) || incomplete != wantIncomplete || cap(got) != cap(want) {
			t.Fatalf("%q: got (%d, %v), want (%d, %v); items, capacity, or incomplete differ", prefix, len(got), incomplete, len(want), wantIncomplete)
		}
		if len(got) != 0 {
			first := got[0]
			got[0].Label = "changed"
			again, _ := filterCompletionCatalog(catalog, prefix)
			if again[0] != first {
				t.Fatalf("%q: mutating the result affected the catalog", prefix)
			}
		}
	}

	t.Run("allocations", func(t *testing.T) {
		// The only match is the last entry. Allow a result allocation,
		// and enforce that scanning the catalog adds none.
		allocs := testing.AllocsPerRun(10, func() {
			items, incomplete := filterCompletionCatalog(catalog, "Q🙂z")
			if !incomplete || len(items) != 1 || items[0].Label != "Q🙂Z" {
				t.Fatal("expected the final catalog entry to match")
			}
		})
		if allocs > 1 {
			t.Fatalf("completion filtering allocated %v times, want at most one result allocation", allocs)
		}
	})
}
