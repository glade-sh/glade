package lsp

import (
	"path/filepath"
	"testing"
)

func TestDocumentSymbolsFileURIForAmbiguousIndexedPath(t *testing.T) {
	const relative = "pkg:branch/Example.cls"
	absolute, err := filepath.Abs(filepath.FromSlash(relative))
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name    string
		indexed string
		uri     DocumentURI
	}{
		{"relative colon", relative, uriFromPath(absolute)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if !sameDocument(tc.indexed, string(tc.uri)) || !sameDocument(string(tc.uri), tc.indexed) {
				t.Errorf("expected %q and %q to identify the same document in both orders", tc.indexed, tc.uri)
			}
			idx := sampleIndex(t)
			idx.Types[0].File = tc.indexed
			handler := NewHandler(idx)
			t.Cleanup(handler.Close)
			types, _ := handler.snapshot().declarationsForDocument(tc.uri)
			if len(types) != 1 || types[0].Name != idx.Types[0].Name {
				t.Errorf("declaration lookup for %q indexed at %q = %+v", tc.uri, tc.indexed, types)
			}
			symbols := handler.DocumentSymbols(tc.uri)
			if len(symbols) != 1 || symbols[0].Name != idx.Types[0].Name {
				t.Fatalf("document symbols for %q indexed at %q = %+v", tc.uri, tc.indexed, symbols)
			}
		})
	}
}

func TestVirtualDocumentIdentitiesRemainDistinct(t *testing.T) {
	for _, pair := range [][2]string{
		{"x://workspace/A.cls", "x:/workspace/A.cls"},
		{"x:/workspace/../A.cls", "x:/A.cls"},
		{"scratch://workspace/A.cls", "scratch:/workspace/A.cls"},
		{"scratch:workspace/../A.cls", "scratch:A.cls"},
		{"C:/pkg/Example.cls", "file://remote.example/C:/pkg/Example.cls"},
		{"1:/pkg/Example.cls", "file:///1:/pkg/Example.cls"},
	} {
		if sameDocument(pair[0], pair[1]) || sameDocument(pair[1], pair[0]) {
			t.Errorf("unexpected document alias between %q and %q", pair[0], pair[1])
		}
	}
}
