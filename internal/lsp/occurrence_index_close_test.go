package lsp

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/typesys"
)

func TestReferenceCandidatesIndexClosedBuffers(t *testing.T) {
	for _, tc := range []struct {
		name        string
		openText    string
		diskChanges bool
	}{
		{name: "unchanged", openText: "class Otherx {}"},
		{name: "dirty", openText: "class Unsaved {}"},
		{name: "disk changed while open", openText: "class Otherx {}", diskChanges: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "Otherx.cls")
			if err := os.WriteFile(path, []byte("class Otherx {}"), 0600); err != nil {
				t.Fatal(err)
			}
			h := NewHandler(typesys.Index{Types: []typesys.TypeSymbol{{File: path}}})
			uri := uriFromPath(path)
			h.applyOpen(DidOpenTextDocumentParams{TextDocument: TextDocumentItem{URI: uri, Text: tc.openText}})
			request := h.snapshot()
			if got := request.referenceCandidates("Missing").files; !reflect.DeepEqual(got, []string{path}) {
				t.Fatalf("open candidates = %v", got)
			}
			diskName := "Otherx"
			if tc.diskChanges {
				diskName = "Needle"
				if err := os.WriteFile(path, []byte("class Needle {}"), 0600); err != nil {
					t.Fatal(err)
				}
			}
			h.applyClose(uri)
			if got := request.referenceCandidates("Missing").files; len(got) != 0 {
				t.Errorf("closed nonmatching candidates = %v, want none", got)
			}
			if got := request.referenceCandidates("Unsaved").files; len(got) != 0 {
				t.Errorf("discarded buffer candidates = %v, want none", got)
			}
			if got := request.referenceLocations(diskName); len(got) != 1 || got[0].URI != uri {
				t.Errorf("closed references to %s = %v", diskName, got)
			}
		})
	}
}

func BenchmarkReferencesAfterClosingBuffers(b *testing.B) {
	dir := b.TempDir()
	declaration := filepath.Join(dir, "Needle.cls")
	if err := os.WriteFile(declaration, []byte("class Needle {}"), 0600); err != nil {
		b.Fatal(err)
	}
	index := typesys.Index{Types: []typesys.TypeSymbol{{Name: "Needle", File: declaration}}}
	const prefix, suffix = "class Other { /*", "*/ }"
	text := prefix + strings.Repeat(" ", (128<<10)-len(prefix)-len(suffix)) + suffix
	for i := range 100 {
		path := filepath.Join(dir, fmt.Sprintf("%03d.cls", i))
		if err := os.WriteFile(path, []byte(text), 0600); err != nil {
			b.Fatal(err)
		}
		index.Types = append(index.Types, typesys.TypeSymbol{File: path})
	}
	params := ReferenceParams{
		TextDocument: TextDocumentIdentifier{URI: uriFromPath(declaration)},
		Position:     Position{Character: len("class ")}, Context: ReferenceContext{IncludeDeclaration: true},
	}
	for _, state := range []string{"always_closed", "opened_then_closed"} {
		b.Run(state, func(b *testing.B) {
			h := NewHandler(index)
			if state == "opened_then_closed" {
				for _, file := range index.Types[1:] {
					h.applyOpen(DidOpenTextDocumentParams{TextDocument: TextDocumentItem{URI: uriFromPath(file.File), Text: text}})
				}
				h.References(params)
				for _, file := range index.Types[1:] {
					h.applyClose(uriFromPath(file.File))
				}
			}
			if got := h.References(params); len(got) != 1 {
				b.Fatalf("warm references = %v", got)
			}
			b.ReportAllocs()
			b.ResetTimer()
			for range b.N {
				if got := h.References(params); len(got) != 1 {
					b.Fatalf("references = %v", got)
				}
			}
		})
	}
}
