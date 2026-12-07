package lsp

import (
	"reflect"
	"sync/atomic"
	"testing"

	"github.com/glade-sh/glade/internal/apexast"
	"github.com/glade-sh/glade/internal/typesys"
)

func TestDiagnosticsReuseCurrentDocumentParse(t *testing.T) {
	const broken = "public class Example { void run() { Integer n = ; } } @"
	const valid = "public class Example { void run() { Integer n = 1; } }"
	uri := DocumentURI("file:///Example.cls")
	h := NewHandler(typesys.Index{})
	defer h.parser.Close()
	var count atomic.Int32
	oldObserver := apexast.SetSourceObserver(func(source string) {
		if source == broken || source == valid {
			count.Add(1)
		}
	})
	defer apexast.SetSourceObserver(oldObserver)

	doc := h.applyOpen(DidOpenTextDocumentParams{TextDocument: TextDocumentItem{URI: uri, Version: 1, Text: broken}})
	want := h.documentDiagnostics(doc)
	published := h.documentDiagnostics(doc)
	if len(published) != 1 {
		t.Fatalf("published %v", published)
	}
	diagnostics := published[0].Params.(PublishDiagnosticsParams).Diagnostics
	if len(diagnostics) == 0 {
		t.Fatal("fixture produced no parser diagnostics")
	}
	diagnostics[0].Message = "changed by caller"
	if got := h.documentDiagnostics(doc); !reflect.DeepEqual(got, want) {
		t.Fatalf("cached diagnostics changed: %v / %v", got, want)
	}
	if got := count.Load(); got != 1 {
		t.Fatalf("parsed the same buffer %d times", got)
	}

	next, err := h.applyChange(DidChangeTextDocumentParams{
		TextDocument:   VersionedTextDocumentIdentifier{URI: uri, Version: 2},
		ContentChanges: []TextDocumentContentChangeEvent{{Text: valid}},
	})
	if err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if got, ok := h.parseDocument(next); !ok || len(got) != 0 {
			t.Fatalf("valid edit diagnostics = %v, parsed = %t", got, ok)
		}
	}
	if got := count.Load(); got != 2 {
		t.Fatalf("valid edit was parsed %d times", got-1)
	}

	h.applyClose(uri)
	reopened := h.applyOpen(DidOpenTextDocumentParams{TextDocument: TextDocumentItem{URI: uri, Version: 1, Text: valid}})
	if got, ok := h.parseDocument(reopened); !ok || len(got) != 0 || count.Load() != 3 {
		t.Fatalf("reopened buffer diagnostics = %v, parsed = %t, total parses = %d", got, ok, count.Load())
	}
}
