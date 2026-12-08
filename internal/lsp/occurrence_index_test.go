package lsp

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
)

func TestReferencesReadOnlyCandidateFiles(t *testing.T) {
	dir := t.TempDir()
	idx := typesys.Index{}
	for i := 0; i < 200; i++ {
		p := filepath.Join(dir, fmt.Sprintf("%03d.cls", i))
		text := "class Other {}"
		if i < 2 {
			text = "class Needle {}"
		}
		if err := os.WriteFile(p, []byte(text), 0600); err != nil {
			t.Fatal(err)
		}
		idx.Types = append(idx.Types, typesys.TypeSymbol{File: p})
	}
	h := NewHandler(idx).snapshot()
	files := h.referenceCandidates("Needle").files
	if len(files) != 2 {
		t.Fatalf("got %d candidates, want 2", len(files))
	}
	if got := h.referenceLocations("Needle"); len(got) != 2 {
		t.Fatalf("got %d locations, want 2", len(got))
	}
	p := idx.Types[2].File
	if err := os.WriteFile(p, []byte("class Needle { Integer changed; }"), 0600); err != nil {
		t.Fatal(err)
	}
	if got := h.referenceLocations("Needle"); len(got) != 3 {
		t.Fatalf("external edit: got %d locations", len(got))
	}
}

func TestReferenceLocationsEqualFullScan(t *testing.T) {
	dir := t.TempDir()
	idx := typesys.Index{}
	for i := 0; i < 200; i++ {
		p := filepath.Join(dir, fmt.Sprintf("%03d.cls", i))
		text := fmt.Sprintf("class File%d { String needleSuffix; }", i)
		if i%10 == 0 {
			text += " NeEdLe NEEDLE"
		}
		if err := os.WriteFile(p, []byte(text), 0600); err != nil {
			t.Fatal(err)
		}
		idx.Types = append(idx.Types, typesys.TypeSymbol{File: p})
	}
	h := NewHandler(idx).snapshot()
	for _, name := range []string{"needle", "File42", "missing", "NeedleSuffix"} {
		var want []Location
		for _, p := range h.allReferenceSources().files {
			text, ok := h.documentText(p)
			if !ok {
				t.Fatal(p)
			}
			for _, r := range wordRanges(text, name) {
				want = append(want, Location{URI: uriFromPath(p), Range: r})
			}
		}
		got := h.referenceLocations(name)
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("%s: got %#v want %#v", name, got, want)
		}
	}
}

func TestReferencesSeeUnsavedAndExternalEdits(t *testing.T) {
	dir := t.TempDir()
	a := filepath.Join(dir, "A.cls")
	b := filepath.Join(dir, "B.cls")
	for _, p := range []string{a, b} {
		if err := os.WriteFile(p, []byte("class Other {}"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	h := NewHandler(typesys.Index{Types: []typesys.TypeSymbol{{File: a}, {File: b}}})
	h.snapshot().referenceCandidates("Needle")
	h.applyOpen(DidOpenTextDocumentParams{TextDocument: TextDocumentItem{URI: uriFromPath(a), Text: "class Needle {}"}})
	if err := os.WriteFile(b, []byte("class Needle { Integer x; }"), 0600); err != nil {
		t.Fatal(err)
	}
	if got := h.snapshot().referenceLocations("Needle"); len(got) != 2 {
		t.Fatalf("got %#v", got)
	}
}

func TestReferencesExcludeFieldDeclarationInAliasedBuffer(t *testing.T) {
	const source = "public class Buffer {\n    Integer needle;\n    Integer read() { return needle; }\n}"
	project, uris := overlayServeProject(t, map[string]string{"Buffer": source})
	index := typesys.Build(project, schema.Schema{})
	if index.HasErrors() {
		t.Fatal(index.Diagnostics)
	}
	h := NewHandler(index)
	defer h.parser.Close()
	alias := DocumentURI(strings.Replace(string(uris["Buffer"]), "file://", "file://localhost", 1))
	h.applyOpen(DidOpenTextDocumentParams{TextDocument: TextDocumentItem{URI: alias, Text: source}})
	decl := Location{URI: alias, Range: Range{Start: Position{Line: 1, Character: 12}, End: Position{Line: 1, Character: 18}}}
	use := Location{URI: alias, Range: Range{Start: Position{Line: 2, Character: 28}, End: Position{Line: 2, Character: 34}}}
	params := ReferenceParams{TextDocument: TextDocumentIdentifier{URI: alias}, Position: use.Range.Start}
	if got := h.References(params); !reflect.DeepEqual(got, []Location{use}) {
		t.Errorf("references excluding declaration = %#v, want %#v", got, []Location{use})
	}
	params.Context.IncludeDeclaration = true
	if got := h.References(params); !reflect.DeepEqual(got, []Location{decl, use}) {
		t.Errorf("references including declaration = %#v, want %#v", got, []Location{decl, use})
	}
}

func TestRenameWithConflictingAliasText(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "Needle.cls")
	if err := os.WriteFile(path, []byte("class Needle {}"), 0600); err != nil {
		t.Fatal(err)
	}
	h := NewHandler(typesys.Index{Types: []typesys.TypeSymbol{{Name: "Needle", File: path}}})
	defer h.parser.Close()
	uri := uriFromPath(filepath.Join(dir, "Buffer.cls"))
	alias := DocumentURI(strings.Replace(string(uri), "file://", "file://localhost", 1))
	const reference = "class Buffer { Needle value; }"
	h.applyOpen(DidOpenTextDocumentParams{TextDocument: TextDocumentItem{URI: uri, Text: "class Buffer {}"}})
	h.applyOpen(DidOpenTextDocumentParams{TextDocument: TextDocumentItem{URI: alias, Text: reference}})
	params := RenameParams{TextDocument: TextDocumentIdentifier{URI: uriFromPath(path)}, Position: Position{Character: 6}, NewName: "Replacement"}
	if got := h.Rename(params); got != nil {
		t.Errorf("rename with conflicting buffers = %#v, want nil", got)
	}
	_, err := h.applyChange(DidChangeTextDocumentParams{
		TextDocument:   VersionedTextDocumentIdentifier{URI: uri, Version: 2},
		ContentChanges: []TextDocumentContentChangeEvent{{Text: reference}},
	})
	if err != nil {
		t.Fatal(err)
	}
	want := &WorkspaceEdit{Changes: map[DocumentURI][]TextEdit{
		params.TextDocument.URI: {{Range: Range{Start: Position{Character: 6}, End: Position{Character: 12}}, NewText: params.NewName}},
		uri:                     {{Range: Range{Start: Position{Character: 15}, End: Position{Character: 21}}, NewText: params.NewName}},
	}}
	if got := h.Rename(params); !reflect.DeepEqual(got, want) {
		t.Errorf("rename with matching buffers = %#v, want %#v", got, want)
	}
}

func TestRenameIgnoresConflictingAliasesWithoutReferences(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "Needle.cls")
	if err := os.WriteFile(path, []byte("class Needle {}"), 0600); err != nil {
		t.Fatal(err)
	}
	h := NewHandler(typesys.Index{Types: []typesys.TypeSymbol{{Name: "Needle", File: path}}})
	defer h.parser.Close()
	uri := uriFromPath(filepath.Join(dir, "Buffer.cls"))
	alias := DocumentURI(strings.Replace(string(uri), "file://", "file://localhost", 1))
	h.applyOpen(DidOpenTextDocumentParams{TextDocument: TextDocumentItem{URI: uri, Text: "class Buffer {}"}})
	h.applyOpen(DidOpenTextDocumentParams{TextDocument: TextDocumentItem{URI: alias, Text: "class Buffer { Integer x; }"}})
	params := RenameParams{TextDocument: TextDocumentIdentifier{URI: uriFromPath(path)}, Position: Position{Character: 6}, NewName: "Replacement"}
	want := &WorkspaceEdit{Changes: map[DocumentURI][]TextEdit{
		params.TextDocument.URI: {{Range: Range{Start: Position{Character: 6}, End: Position{Character: 12}}, NewText: params.NewName}},
	}}
	if got := h.Rename(params); !reflect.DeepEqual(got, want) {
		t.Errorf("rename with unrelated conflicting buffers = %#v, want %#v", got, want)
	}
}

func TestRenameQualifiedNameScansAliasedIndexPathsOnce(t *testing.T) {
	// The declaration file is unavailable, so the cursor name comes from the
	// index and contains a dot, which scans every indexed file. The
	// referencing file is indexed under its path and under a localhost URI;
	// both resolve to one open buffer, which must be scanned once.
	dir := t.TempDir()
	declPath := filepath.Join(dir, "Owner.cls")
	refPath := filepath.Join(dir, "Ref.cls")
	refURI := uriFromPath(refPath)
	refAlias := strings.Replace(string(refURI), "file://", "file://localhost", 1)
	h := NewHandler(typesys.Index{Types: []typesys.TypeSymbol{
		{Name: "Owner.Inner", File: declPath, Range: definitionRange(0, 0)},
		{Name: "Ref", File: refPath},
		{Name: "RefAlias", File: refAlias},
	}})
	defer h.parser.Close()
	h.applyOpen(DidOpenTextDocumentParams{TextDocument: TextDocumentItem{URI: refURI, Text: "class Ref { Owner.Inner x; }"}})
	params := RenameParams{TextDocument: TextDocumentIdentifier{URI: uriFromPath(declPath)}, NewName: "Owner.Renamed"}
	want := &WorkspaceEdit{Changes: map[DocumentURI][]TextEdit{
		refURI: {{Range: Range{Start: Position{Character: 12}, End: Position{Character: 23}}, NewText: params.NewName}},
	}}
	if got := h.Rename(params); !reflect.DeepEqual(got, want) {
		t.Errorf("qualified rename = %#v, want %#v", got, want)
	}
}

func TestReferencesReadClosedFileAfterUnreadableAlias(t *testing.T) {
	// A closed file is indexed under a localhost URI, which cannot be read
	// from disk, and under a relative path, which can. The URI sorts first;
	// failing to read it must not mark the file scanned.
	dir := t.TempDir()
	t.Chdir(dir)
	if err := os.Mkdir("src", 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join("src", "Ref.cls"), []byte("class Ref { Owner.Inner x; }"), 0600); err != nil {
		t.Fatal(err)
	}
	refURI := uriFromPath(filepath.Join(dir, "src", "Ref.cls"))
	declPath := filepath.Join(dir, "Owner.cls")
	h := NewHandler(typesys.Index{Types: []typesys.TypeSymbol{
		{Name: "Owner.Inner", File: declPath, Range: definitionRange(0, 0)},
		{Name: "RefAlias", File: strings.Replace(string(refURI), "file://", "file://localhost", 1)},
		{Name: "Ref", File: filepath.Join("src", "Ref.cls")},
	}})
	defer h.parser.Close()
	refRange := Range{Start: Position{Character: 12}, End: Position{Character: 23}}
	if got, want := h.References(ReferenceParams{TextDocument: TextDocumentIdentifier{URI: uriFromPath(declPath)}}), []Location{{URI: refURI, Range: refRange}}; !reflect.DeepEqual(got, want) {
		t.Errorf("references = %#v, want %#v", got, want)
	}
	params := RenameParams{TextDocument: TextDocumentIdentifier{URI: uriFromPath(declPath)}, NewName: "Owner.Renamed"}
	want := &WorkspaceEdit{Changes: map[DocumentURI][]TextEdit{refURI: {{Range: refRange, NewText: params.NewName}}}}
	if got := h.Rename(params); !reflect.DeepEqual(got, want) {
		t.Errorf("rename = %#v, want %#v", got, want)
	}
}

func TestWordRangesShortTextDoesNotBuildLongWordTables(t *testing.T) {
	// A candidate with fewer bytes than the word has runes cannot hold it, so
	// scanning it must not allocate tables sized by the word.
	word := strings.Repeat("a", 4<<20)
	text := "class X { a }"
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	for i := 0; i < 10; i++ {
		if got := wordRanges(text, word); got != nil {
			t.Fatalf("wordRanges(short text) = %#v, want none", got)
		}
	}
	runtime.ReadMemStats(&after)
	if allocated := after.TotalAlloc - before.TotalAlloc; allocated > 1<<20 {
		t.Fatalf("10 short-text scans allocated %d bytes, want at most 1 MiB", allocated)
	}
}

func TestWordRangesKeepOffsetsAcrossLengthChangingCaseFolds(t *testing.T) {
	// İ and the Kelvin sign lowercase to fewer bytes and Ⱥ to more, so
	// offsets in a lowercased copy drift from the text whose boundaries are
	// checked.
	for _, text := range []string{
		"/* İ */ Needle NeedleX",
		"/* K */ Needle NeedleX",
		"/* K */ Needle NeedleX",
		"/* Ⱥ */ Needle NeedleX",
		"/*İİİİİİİİ*/ NeedleX a;} Needle",
		"/*ȺȺȺȺȺȺȺȺ*/ NeedleX a;} Needle",
	} {
		var want []Range
		for offset := 0; ; {
			i := strings.Index(text[offset:], "Needle")
			if i < 0 {
				break
			}
			start := offset + i
			end := start + len("Needle")
			if isIdentifierBoundary(text, start-1) && isIdentifierBoundary(text, end) {
				want = append(want, rangeForOffsets(text, start, end))
			}
			offset = end
		}
		if got := wordRanges(text, "needle"); !reflect.DeepEqual(got, want) {
			t.Errorf("wordRanges(%q) = %#v, want %#v", text, got, want)
		}
	}
}

func TestWordRangesSkipsIdentifierInteriorsLinearly(t *testing.T) {
	// A long run sharing the word's prefix must not be rescanned at every
	// byte: only identifier starts can begin a match. Compare against a run
	// of the same length that never matches the first letter, so machine load
	// cancels out.
	word := strings.Repeat("a", 254) + "Z"
	tail := " */ " + word + ";"
	shared := "/* " + strings.Repeat("a", 900_000) + tail
	control := "/* " + strings.Repeat("b", 900_000) + tail
	want := []Range{rangeForOffsets(shared, len(shared)-1-len(word), len(shared)-1)}
	if got := wordRanges(shared, word); !reflect.DeepEqual(got, want) {
		t.Fatalf("wordRanges(shared prefix) = %#v, want %#v", got, want)
	}
	fastest := func(text string) time.Duration {
		best := time.Duration(1<<63 - 1)
		for i := 0; i < 5; i++ {
			began := time.Now()
			wordRanges(text, word)
			if d := time.Since(began); d < best {
				best = d
			}
		}
		return best
	}
	base := fastest(control)
	if base < 50*time.Microsecond {
		base = 50 * time.Microsecond
	}
	if got := fastest(shared); got > 20*base {
		t.Fatalf("shared-prefix scan took %v, more than 20x the %v control", got, base)
	}
}

func TestWordRangesFindMatchOverlappingRejectedOne(t *testing.T) {
	// The Kelvin sign lowercases to k but is not an identifier byte, so the
	// occurrence starting there is rejected for the k after it while the kkk
	// that starts inside it is a whole word.
	text := "class Other { String a = 'ȺȺȺ Kkkk'; }"
	start := strings.Index(text, "K") + len("K")
	want := []Range{rangeForOffsets(text, start, start+len("kkk"))}
	if want[0].Start.Character != 31 || want[0].End.Character != 34 {
		t.Fatalf("expected range = %#v, want columns 31-34", want[0])
	}
	if got := wordRanges(text, "Kkk"); !reflect.DeepEqual(got, want) {
		t.Fatalf("wordRanges(%q, Kkk) = %#v, want %#v", text, got, want)
	}
}

func TestWordRangesScanUnicodeSharedPrefixLinearly(t *testing.T) {
	// Every Kelvin sign is a boundary that lowercases to k, so each one starts
	// a candidate sharing a long prefix with the word. Compare against a run
	// of the same byte length that never matches, so machine load cancels out.
	word := strings.Repeat("k", 16_384) + "z"
	shared := "/* " + strings.Repeat("K", 32_768) + " */"
	control := "/* " + strings.Repeat("℩", 32_768) + " */"
	if got := wordRanges(shared, word); got != nil {
		t.Fatalf("wordRanges(shared prefix) = %#v, want none", got)
	}
	fastest := func(text string) time.Duration {
		best := time.Duration(1<<63 - 1)
		for i := 0; i < 5; i++ {
			began := time.Now()
			wordRanges(text, word)
			if d := time.Since(began); d < best {
				best = d
			}
		}
		return best
	}
	base := fastest(control)
	if base < 50*time.Microsecond {
		base = 50 * time.Microsecond
	}
	if got := fastest(shared); got > 20*base {
		t.Fatalf("unicode shared-prefix scan took %v, more than 20x the %v control", got, base)
	}
}

func TestWordRangesMatchLowercaseNotSimpleFold(t *testing.T) {
	// Long s shares a simple fold cycle with s but does not lowercase to it,
	// so it is not an occurrence of S.
	for _, tc := range []struct{ text, word string }{
		{"String t = 'ſ';", "S"},
		{"String t = 'ſ';", "s"},
	} {
		if got := wordRanges(tc.text, tc.word); got != nil {
			t.Errorf("wordRanges(%q, %q) = %#v, want none", tc.text, tc.word, got)
		}
	}
}

func TestRenameLeavesSimpleFoldOnlyLiteralUnchanged(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "S.cls")
	if err := os.WriteFile(path, []byte("class S {}"), 0600); err != nil {
		t.Fatal(err)
	}
	other := filepath.Join(dir, "Other.cls")
	h := NewHandler(typesys.Index{Types: []typesys.TypeSymbol{{Name: "S", File: path}}})
	defer h.parser.Close()
	h.applyOpen(DidOpenTextDocumentParams{TextDocument: TextDocumentItem{URI: uriFromPath(other), Text: "class Other { String t = 'ſ'; }"}})
	uri := uriFromPath(path)
	params := RenameParams{TextDocument: TextDocumentIdentifier{URI: uri}, Position: Position{Character: 6}, NewName: "Renamed"}
	declaration := Range{Start: Position{Character: 6}, End: Position{Character: 7}}
	want := &WorkspaceEdit{Changes: map[DocumentURI][]TextEdit{uri: {{Range: declaration, NewText: params.NewName}}}}
	if got := h.Rename(params); !reflect.DeepEqual(got, want) {
		t.Errorf("rename = %#v, want %#v", got, want)
	}
	if got, want := h.References(ReferenceParams{TextDocument: params.TextDocument, Position: params.Position}), []Location{{URI: uri, Range: declaration}}; !reflect.DeepEqual(got, want) {
		t.Errorf("references = %#v, want %#v", got, want)
	}
}

func TestRenameChecksConflictingAliasesAfterLengthChangingCaseFolds(t *testing.T) {
	for _, tc := range []struct {
		name, draft string
		refuse      bool
	}{
		{"reference after dotted capital I", "class Buffer { /* İ */ Needle n; }", true},
		{"longer identifier after dotted capital I", "class Buffer { /*İİİİİİİİ*/ NeedleX a;}", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, "Needle.cls")
			if err := os.WriteFile(path, []byte("class Needle {}"), 0600); err != nil {
				t.Fatal(err)
			}
			h := NewHandler(typesys.Index{Types: []typesys.TypeSymbol{{Name: "Needle", File: path}}})
			defer h.parser.Close()
			uri := uriFromPath(filepath.Join(dir, "Buffer.cls"))
			alias := DocumentURI(strings.Replace(string(uri), "file://", "file://localhost", 1))
			h.applyOpen(DidOpenTextDocumentParams{TextDocument: TextDocumentItem{URI: uri, Text: "class Buffer {}"}})
			h.applyOpen(DidOpenTextDocumentParams{TextDocument: TextDocumentItem{URI: alias, Text: tc.draft}})
			params := RenameParams{TextDocument: TextDocumentIdentifier{URI: uriFromPath(path)}, Position: Position{Character: 6}, NewName: "Replacement"}
			var want *WorkspaceEdit
			if !tc.refuse {
				want = &WorkspaceEdit{Changes: map[DocumentURI][]TextEdit{
					params.TextDocument.URI: {{Range: Range{Start: Position{Character: 6}, End: Position{Character: 12}}, NewText: params.NewName}},
				}}
			}
			if got := h.Rename(params); !reflect.DeepEqual(got, want) {
				t.Errorf("rename = %#v, want %#v", got, want)
			}
		})
	}
}

func TestReferencesAndRenameScanOpenFileURIAliasOnce(t *testing.T) {
	const prefix = "class Buffer { Integer "
	const name = "needle"
	pos := Position{Character: len(prefix)}
	occurrence := Range{Start: pos, End: Position{Character: len(prefix + name)}}

	for _, tc := range []struct {
		name     string
		diskText string
		warm     bool
	}{
		{name: "cold", diskText: "class Buffer {}"},
		{name: "warm", diskText: "class Buffer {}", warm: true},
		{name: "warm_indexed_match", diskText: "class Buffer { Integer other, needle; }", warm: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "Buffer.cls")
			if err := os.WriteFile(path, []byte(tc.diskText), 0600); err != nil {
				t.Fatal(err)
			}
			index := typesys.Index{Types: []typesys.TypeSymbol{{
				Name: "Buffer", File: path, Members: []typesys.MemberSymbol{{Name: name}},
			}}}
			uri := uriFromPath(path)
			alias := DocumentURI(strings.TrimSuffix(string(uri), "Buffer.cls") + "%2E/Buffer.cls")
			doc := TextDocumentIdentifier{URI: alias}
			open := func() *Handler {
				h := NewHandler(index)
				if tc.warm {
					h.snapshot().referenceCandidates(name)
				}
				h.applyOpen(DidOpenTextDocumentParams{TextDocument: TextDocumentItem{URI: alias, Text: prefix + name + "; }"}})
				return h
			}
			// The range comes from the alias buffer, so it is reported there.
			refs := ReferenceParams{TextDocument: doc, Position: pos, Context: ReferenceContext{IncludeDeclaration: true}}
			wantRefs := []Location{{URI: alias, Range: occurrence}}
			if got := open().References(refs); !reflect.DeepEqual(got, wantRefs) {
				t.Errorf("references = %#v, want %#v", got, wantRefs)
			}
			rename := RenameParams{TextDocument: doc, Position: pos, NewName: "replacement"}
			wantEdit := &WorkspaceEdit{Changes: map[DocumentURI][]TextEdit{
				alias: {{Range: occurrence, NewText: rename.NewName}},
			}}
			if got := open().Rename(rename); !reflect.DeepEqual(got, wantEdit) {
				t.Errorf("rename = %#v, want %#v", got, wantEdit)
			}
		})
	}
}

func TestReferencesAndRenameKeepUnindexedFileAfterClosingOneAlias(t *testing.T) {
	dir := t.TempDir()
	declaration := filepath.Join(dir, "Needle.cls")
	buffer := filepath.Join(dir, "Buffer.cls")
	const text = "class Buffer { Needle value; }"
	for path, source := range map[string]string{declaration: "class Needle {}", buffer: text} {
		if err := os.WriteFile(path, []byte(source), 0600); err != nil {
			t.Fatal(err)
		}
	}
	index := typesys.Index{Types: []typesys.TypeSymbol{{Name: "Needle", File: declaration}}}
	doc := TextDocumentIdentifier{URI: uriFromPath(declaration)}
	position := Position{Character: len("class ")}
	uri := uriFromPath(buffer)
	alias := DocumentURI(strings.TrimSuffix(string(uri), "Buffer.cls") + "%2E/Buffer.cls")
	bufferRange := Range{Start: Position{Character: 15}, End: Position{Character: 21}}
	declarationRange := Range{Start: position, End: Position{Character: 12}}
	for _, tc := range []struct {
		name         string
		closed, open DocumentURI
	}{
		{name: "unselected", closed: uri, open: alias},
		{name: "selected", closed: alias, open: uri},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := NewHandler(index)
			for _, opened := range []DocumentURI{uri, alias} {
				h.DidOpen(DidOpenTextDocumentParams{TextDocument: TextDocumentItem{URI: opened, Text: text}})
			}
			h.DidClose(DidCloseTextDocumentParams{TextDocument: TextDocumentIdentifier{URI: tc.closed}})
			refs := ReferenceParams{TextDocument: doc, Position: position, Context: ReferenceContext{IncludeDeclaration: true}}
			// Ranges come from the surviving buffer and are reported there.
			wantRefs := []Location{{URI: tc.open, Range: bufferRange}, {URI: doc.URI, Range: declarationRange}}
			if got := h.References(refs); !reflect.DeepEqual(got, wantRefs) {
				t.Errorf("references = %#v, want %#v", got, wantRefs)
			}
			rename := RenameParams{TextDocument: doc, Position: position, NewName: "Replacement"}
			wantEdit := &WorkspaceEdit{Changes: map[DocumentURI][]TextEdit{
				tc.open: {{Range: bufferRange, NewText: rename.NewName}},
				doc.URI: {{Range: declarationRange, NewText: rename.NewName}},
			}}
			if got := h.Rename(rename); !reflect.DeepEqual(got, wantEdit) {
				t.Errorf("rename = %#v, want %#v", got, wantEdit)
			}
		})
	}
}

func TestReferencesAndRenameTargetSurvivingAliasBuffer(t *testing.T) {
	dir := t.TempDir()
	declaration := filepath.Join(dir, "Needle.cls")
	buffer := filepath.Join(dir, "Buffer.cls")
	// The disk file holds OtherX where the unsaved alias buffer holds Needle.
	for path, source := range map[string]string{declaration: "class Needle {}", buffer: "class Buffer { OtherX value; }"} {
		if err := os.WriteFile(path, []byte(source), 0600); err != nil {
			t.Fatal(err)
		}
	}
	h := NewHandler(typesys.Index{Types: []typesys.TypeSymbol{{Name: "Needle", File: declaration}}})
	uri := uriFromPath(buffer)
	alias := DocumentURI(strings.TrimSuffix(string(uri), "Buffer.cls") + "%2E/Buffer.cls")
	const unsaved = "class Buffer { Needle value; }"
	for _, opened := range []DocumentURI{uri, alias} {
		h.DidOpen(DidOpenTextDocumentParams{TextDocument: TextDocumentItem{URI: opened, Text: unsaved}})
	}
	h.DidClose(DidCloseTextDocumentParams{TextDocument: TextDocumentIdentifier{URI: uri}})

	doc := TextDocumentIdentifier{URI: uriFromPath(declaration)}
	position := Position{Character: len("class ")}
	bufferRange := Range{Start: Position{Character: 15}, End: Position{Character: 21}}
	declarationRange := Range{Start: position, End: Position{Character: 12}}
	refs := ReferenceParams{TextDocument: doc, Position: position, Context: ReferenceContext{IncludeDeclaration: true}}
	wantRefs := []Location{{URI: alias, Range: bufferRange}, {URI: doc.URI, Range: declarationRange}}
	if got := h.References(refs); !reflect.DeepEqual(got, wantRefs) {
		t.Errorf("references = %#v, want %#v", got, wantRefs)
	}
	rename := RenameParams{TextDocument: doc, Position: position, NewName: "Replacement"}
	wantEdit := &WorkspaceEdit{Changes: map[DocumentURI][]TextEdit{
		alias:   {{Range: bufferRange, NewText: rename.NewName}},
		doc.URI: {{Range: declarationRange, NewText: rename.NewName}},
	}}
	if got := h.Rename(rename); !reflect.DeepEqual(got, wantEdit) {
		t.Errorf("rename = %#v, want %#v (the closed URI would get buffer ranges over OtherX)", got, wantEdit)
	}
}

// Cursor lookup reads the most recently opened or edited alias buffer, so the
// occurrence scan has to read that same buffer rather than the file URI's.
func TestReferencesScanSelectedAliasOverFileURIBuffer(t *testing.T) {
	dir := t.TempDir()
	declaration := filepath.Join(dir, "Needle.cls")
	buffer := filepath.Join(dir, "Buffer.cls")
	for path, source := range map[string]string{declaration: "class Needle {}", buffer: "class Buffer {}"} {
		if err := os.WriteFile(path, []byte(source), 0600); err != nil {
			t.Fatal(err)
		}
	}
	h := NewHandler(typesys.Index{Types: []typesys.TypeSymbol{{Name: "Needle", File: declaration}}})
	defer h.parser.Close()
	uri := uriFromPath(buffer)
	alias := DocumentURI(strings.Replace(string(uri), "file://", "file://localhost", 1))
	const unsaved = "class Buffer { Needle value; }"
	h.DidOpen(DidOpenTextDocumentParams{TextDocument: TextDocumentItem{URI: uri, Text: "class Buffer {}"}})
	h.DidOpen(DidOpenTextDocumentParams{TextDocument: TextDocumentItem{URI: alias, Text: unsaved}})

	useRange := Range{Start: Position{Character: 15}, End: Position{Character: 21}}
	declURI := uriFromPath(declaration)
	declRange := Range{Start: Position{Character: 6}, End: Position{Character: 12}}
	want := []Location{{URI: declURI, Range: declRange}, {URI: alias, Range: useRange}}
	for _, from := range []Location{{URI: alias, Range: useRange}, {URI: declURI, Range: declRange}} {
		params := ReferenceParams{TextDocument: TextDocumentIdentifier{URI: from.URI}, Position: from.Range.Start, Context: ReferenceContext{IncludeDeclaration: true}}
		if got := h.References(params); !reflect.DeepEqual(got, want) {
			t.Errorf("references from %s = %#v, want %#v", from.URI, got, want)
		}
	}
	// The two buffers disagree, so one edit per file would be wrong.
	rename := RenameParams{TextDocument: TextDocumentIdentifier{URI: declURI}, Position: declRange.Start, NewName: "Replacement"}
	if got := h.Rename(rename); got != nil {
		t.Errorf("rename with conflicting buffers = %#v, want nil", got)
	}
}

func TestReferencesDetectSameSizeReplacementWithRestoredMtime(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "Example.cls")
	if err := os.WriteFile(path, []byte("class Otherx {}"), 0600); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	h := NewHandler(typesys.Index{Types: []typesys.TypeSymbol{{File: path}}}).snapshot()
	if got := h.referenceLocations("Needle"); len(got) != 0 {
		t.Fatalf("initial references: %#v", got)
	}
	if err := os.WriteFile(path, []byte("class Needle {}"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(path, info.ModTime(), info.ModTime()); err != nil {
		t.Fatal(err)
	}
	if got := h.referenceLocations("Needle"); len(got) != 1 {
		t.Fatalf("same-size replacement: got %#v, want one reference", got)
	}
}

func BenchmarkReferenceCandidatesWorkspace(b *testing.B) {
	dir := b.TempDir()
	idx := typesys.Index{}
	for i := 0; i < 200; i++ {
		path := filepath.Join(dir, fmt.Sprintf("%03d.cls", i))
		text := "class Other {\n" + strings.Repeat("  Integer value;\n", 120) + "}\n"
		if i < 2 {
			text += "// Needle\n"
		}
		if err := os.WriteFile(path, []byte(text), 0600); err != nil {
			b.Fatal(err)
		}
		idx.Types = append(idx.Types, typesys.TypeSymbol{File: path})
	}
	h := NewHandler(idx).snapshot()
	if len(h.referenceCandidates("Needle").files) != 2 {
		b.Fatal("unexpected candidates")
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if len(h.referenceCandidates("Needle").files) != 2 {
			b.Fatal("unexpected candidates")
		}
	}
}

func BenchmarkReferenceCandidatesLargeClosedFiles(b *testing.B) {
	dir := b.TempDir()
	index := typesys.Index{}
	const size = 34 << 10
	prefix, suffix := "class Other {\n/*", "*/\n}\n"
	text := []byte(prefix + strings.Repeat(" ", size-len(prefix)-len(suffix)) + suffix)
	for i := range 250 {
		path := filepath.Join(dir, fmt.Sprintf("%03d.cls", i))
		if err := os.WriteFile(path, text, 0600); err != nil {
			b.Fatal(err)
		}
		index.Types = append(index.Types, typesys.TypeSymbol{File: path})
	}
	h := NewHandler(index).snapshot()
	if got := h.referenceCandidates("Needle").files; len(got) != 0 {
		b.Fatalf("initial candidates = %v, want none", got)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		if got := h.referenceCandidates("Needle").files; len(got) != 0 {
			b.Fatalf("candidates = %v, want none", got)
		}
	}
}

func TestReferenceCandidateInvalidation(t *testing.T) {
	for _, scenario := range []string{"size", "mtime", "missing", "initially missing", "new generation"} {
		t.Run(scenario, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "Example.cls")
			if scenario != "initially missing" {
				if err := os.WriteFile(path, []byte("class Otherx {}"), 0600); err != nil {
					t.Fatal(err)
				}
			}
			index := typesys.Index{Types: []typesys.TypeSymbol{{File: path}}}
			handler := NewHandler(index)
			h := handler.snapshot()
			h.referenceCandidates("Needle")
			switch scenario {
			case "size":
				if err := os.WriteFile(path, []byte("class Needle { Integer x; }"), 0600); err != nil {
					t.Fatal(err)
				}
			case "mtime":
				info, err := os.Stat(path)
				if err != nil {
					t.Fatal(err)
				}
				if err := os.Chtimes(path, info.ModTime().Add(time.Second), info.ModTime().Add(time.Second)); err != nil {
					t.Fatal(err)
				}
			case "missing":
				if err := os.Remove(path); err != nil {
					t.Fatal(err)
				}
			case "initially missing":
				if err := os.WriteFile(path, []byte("class Needle {}"), 0600); err != nil {
					t.Fatal(err)
				}
			case "new generation":
				if err := os.WriteFile(path, []byte("class Needle {}"), 0600); err != nil {
					t.Fatal(err)
				}
				handler.refreshMu.Lock()
				handler.installBaseLocked(Base{Index: index}, func(g *generation) { handler.gen.Store(g) })
				handler.refreshMu.Unlock()
				h = handler.snapshot()
			}
			got := h.referenceCandidates("Needle").files
			if len(got) != 1 || got[0] != path {
				t.Fatalf("candidates = %#v", got)
			}
		})
	}
}

func TestReferenceAndRenameAfterMetadataPreservingReplacement(t *testing.T) {
	dir := t.TempDir()
	declaration := filepath.Join(dir, "Needle.cls")
	changed := filepath.Join(dir, "Other.cls")
	if err := os.WriteFile(declaration, []byte("class Needle {}"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(changed, []byte("class Otherx {}"), 0600); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(changed)
	if err != nil {
		t.Fatal(err)
	}
	h := NewHandler(typesys.Index{Types: []typesys.TypeSymbol{{Name: "Needle", File: declaration}, {Name: "Otherx", File: changed}}})
	uri := uriFromPath(declaration)
	params := ReferenceParams{TextDocument: TextDocumentIdentifier{URI: uri}, Position: Position{Character: 8}, Context: ReferenceContext{IncludeDeclaration: true}}
	if got := h.References(params); len(got) != 1 {
		t.Fatalf("initial references = %#v", got)
	}
	if err := os.WriteFile(changed, []byte("class Needle {}"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(changed, info.ModTime(), info.ModTime()); err != nil {
		t.Fatal(err)
	}
	if got := h.References(params); len(got) != 2 {
		t.Fatalf("references = %#v", got)
	}
	edit := h.Rename(RenameParams{TextDocument: params.TextDocument, Position: params.Position, NewName: "Replacement"})
	if edit == nil || len(edit.Changes[uriFromPath(changed)]) != 1 {
		t.Fatalf("rename = %#v", edit)
	}
}

func TestReferencesSeeSameSizeExternalEditWithRestoredTime(t *testing.T) {
	p := filepath.Join(t.TempDir(), "A.cls")
	if err := os.WriteFile(p, []byte("class Otherx {}"), 0600); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(p)
	if err != nil {
		t.Fatal(err)
	}
	h := NewHandler(typesys.Index{Types: []typesys.TypeSymbol{{File: p}}}).snapshot()
	if got := h.referenceLocations("Needle"); len(got) != 0 {
		t.Fatalf("initial references: %v", got)
	}
	if err := os.WriteFile(p, []byte("class Needle {}"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(p, info.ModTime(), info.ModTime()); err != nil {
		t.Fatal(err)
	}
	if got := h.referenceLocations("Needle"); len(got) != 1 {
		t.Fatalf("references after external edit: %v", got)
	}
}

func TestReferenceAndRenameUnicodeCaseAcrossBufferStates(t *testing.T) {
	dir := t.TempDir()
	declaration := filepath.Join(dir, "K.cls")
	other := filepath.Join(dir, "Other.cls")
	declText := "class K {}"
	oldText := "class Other { String value = '€'; }"
	newText := "class Other { String value = 'K'; }"
	for path, text := range map[string]string{declaration: declText, other: oldText} {
		if err := os.WriteFile(path, []byte(text), 0600); err != nil {
			t.Fatal(err)
		}
	}
	info, err := os.Stat(other)
	if err != nil {
		t.Fatal(err)
	}
	index := typesys.Index{Types: []typesys.TypeSymbol{{Name: "K", File: declaration}, {Name: "Other", File: other}}}
	primed := NewHandler(index)
	primed.snapshot().referenceCandidates("K")
	if err := os.WriteFile(other, []byte(newText), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(other, info.ModTime(), info.ModTime()); err != nil {
		t.Fatal(err)
	}
	uri := uriFromPath(declaration)
	otherURI := uriFromPath(other)
	params := ReferenceParams{TextDocument: TextDocumentIdentifier{URI: uri}, Position: Position{Character: 6}, Context: ReferenceContext{IncludeDeclaration: true}}
	rename := RenameParams{TextDocument: params.TextDocument, Position: params.Position, NewName: "Renamed"}
	var want []Location
	for _, path := range primed.snapshot().allReferenceSources().files {
		text, ok := primed.snapshot().documentText(path)
		if !ok {
			t.Fatal(path)
		}
		for _, r := range wordRanges(text, "K") {
			want = append(want, Location{URI: uriFromPath(path), Range: r})
		}
	}
	if len(want) != 2 {
		t.Fatalf("full scan: got %#v, want two locations", want)
	}
	wantEdit := &WorkspaceEdit{Changes: make(map[DocumentURI][]TextEdit)}
	for _, loc := range want {
		wantEdit.Changes[loc.URI] = append(wantEdit.Changes[loc.URI], TextEdit{Range: loc.Range, NewText: rename.NewName})
	}
	check := func(label string, h *Handler) {
		t.Helper()
		if got := h.References(params); !reflect.DeepEqual(got, want) {
			t.Errorf("%s references = %#v; full scan = %#v", label, got, want)
		}
		gotJSON, err := json.Marshal(h.Rename(rename))
		if err != nil {
			t.Fatal(err)
		}
		wantJSON, err := json.Marshal(wantEdit)
		if err != nil {
			t.Fatal(err)
		}
		if string(gotJSON) != string(wantJSON) {
			t.Errorf("%s rename = %s; full scan = %s", label, gotJSON, wantJSON)
		}
	}
	check("primed", primed)
	fresh := NewHandler(index)
	check("fresh", fresh)
	fresh.applyOpen(DidOpenTextDocumentParams{TextDocument: TextDocumentItem{URI: otherURI, Text: newText}})
	check("open", fresh)
	fresh.applyClose(otherURI)
	check("closed", fresh)
	check("restart", NewHandler(index))

	// The existing scanner must also remain the oracle for neighboring shapes.
	for _, name := range []string{"Other", "value", "missing", "Ksuffix"} {
		var full []Location
		for _, path := range fresh.snapshot().allReferenceSources().files {
			text, ok := fresh.snapshot().documentText(path)
			if !ok {
				t.Fatal(path)
			}
			for _, r := range wordRanges(text, name) {
				full = append(full, Location{URI: uriFromPath(path), Range: r})
			}
		}
		if got := fresh.snapshot().referenceLocations(name); !reflect.DeepEqual(got, full) {
			t.Errorf("neighbor %q = %#v; full scan = %#v", name, got, full)
		}
	}
}

func BenchmarkReferenceAndRenameUnicodeWorkspace(b *testing.B) {
	dir := b.TempDir()
	index := typesys.Index{}
	for i := 0; i < 1500; i++ {
		path := filepath.Join(dir, fmt.Sprintf("%04d.cls", i))
		text := "class Other { String value = 'ordinary'; }"
		if i == 0 {
			text = "class K {}"
		} else if i == 1 {
			text = "class Other { String value = '€'; }"
		}
		if err := os.WriteFile(path, []byte(text), 0600); err != nil {
			b.Fatal(err)
		}
		name := "Other"
		if i == 0 {
			name = "K"
		}
		index.Types = append(index.Types, typesys.TypeSymbol{Name: name, File: path})
	}
	h := NewHandler(index)
	h.snapshot().referenceCandidates("K")
	if err := os.WriteFile(index.Types[1].File, []byte("class Other { String value = 'K'; }"), 0600); err != nil {
		b.Fatal(err)
	}
	uri := uriFromPath(index.Types[0].File)
	params := ReferenceParams{TextDocument: TextDocumentIdentifier{URI: uri}, Position: Position{Character: 6}, Context: ReferenceContext{IncludeDeclaration: true}}
	rename := RenameParams{TextDocument: params.TextDocument, Position: params.Position, NewName: "Renamed"}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		refs := h.References(params)
		edit := h.Rename(rename)
		if len(refs) != 2 || edit == nil || len(edit.Changes) != 2 {
			b.Fatalf("references = %#v, edit = %#v", refs, edit)
		}
	}
}

func TestReferenceCandidateUnicodeContentChanges(t *testing.T) {
	for _, tc := range []struct {
		name, before, after string
	}{
		{"ascii to unicode", "abc", "K"},
		{"unicode to ascii", "K", "abc"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "Other.cls")
			write := func(value string) {
				t.Helper()
				if err := os.WriteFile(path, []byte("class Other { String s = '"+value+"'; }"), 0600); err != nil {
					t.Fatal(err)
				}
			}
			write(tc.before)
			info, err := os.Stat(path)
			if err != nil {
				t.Fatal(err)
			}
			h := NewHandler(typesys.Index{Types: []typesys.TypeSymbol{{File: path}}}).snapshot()
			h.referenceCandidates("K")
			write(tc.after)
			if err := os.Chtimes(path, info.ModTime(), info.ModTime()); err != nil {
				t.Fatal(err)
			}
			text, ok := h.documentText(path)
			if !ok {
				t.Fatal(path)
			}
			var want []Location
			for _, r := range wordRanges(text, "K") {
				want = append(want, Location{URI: uriFromPath(path), Range: r})
			}
			if got := h.referenceLocations("K"); !reflect.DeepEqual(got, want) {
				t.Fatalf("references = %#v; full scan = %#v", got, want)
			}
		})
	}
}

func TestReferenceAndRenameConcurrentUnicodeBuffers(t *testing.T) {
	dir := t.TempDir()
	declaration := filepath.Join(dir, "K.cls")
	other := filepath.Join(dir, "Other.cls")
	otherText := "class Other { String s = 'K'; }"
	for path, text := range map[string]string{declaration: "class K {}", other: otherText} {
		if err := os.WriteFile(path, []byte(text), 0600); err != nil {
			t.Fatal(err)
		}
	}
	h := NewHandler(typesys.Index{Types: []typesys.TypeSymbol{{Name: "K", File: declaration}, {Name: "Other", File: other}}})
	uri := uriFromPath(declaration)
	otherURI := uriFromPath(other)
	params := ReferenceParams{TextDocument: TextDocumentIdentifier{URI: uri}, Position: Position{Character: 6}, Context: ReferenceContext{IncludeDeclaration: true}}
	rename := RenameParams{TextDocument: params.TextDocument, Position: params.Position, NewName: "Renamed"}
	settled := make(chan struct{})
	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 20; j++ {
				refs := h.References(params)
				edit := h.Rename(rename)
				if edit == nil {
					// Opening or closing an edit target can invalidate an
					// in-flight rename. Retry against the settled buffers.
					<-settled
					edit = h.Rename(rename)
				}
				if len(refs) != 2 || edit == nil || len(edit.Changes) != 2 {
					t.Errorf("references = %#v, rename = %#v", refs, edit)
					return
				}
			}
		}()
	}
	for i := 0; i < 20; i++ {
		h.applyOpen(DidOpenTextDocumentParams{TextDocument: TextDocumentItem{URI: otherURI, Text: otherText}})
		h.applyClose(otherURI)
	}
	close(settled)
	wg.Wait()
}

func TestReferenceCandidateGenerationFiles(t *testing.T) {
	dir := t.TempDir()
	paths := make([]string, 4)
	for i, text := range []string{"class Other {}", "trigger Other on Account (before insert) { String s = 'K'; }", "class K {}", "trigger Other on Account (before insert) { String s = 'K'; }"} {
		paths[i] = filepath.Join(dir, fmt.Sprintf("%d.cls", i))
		if err := os.WriteFile(paths[i], []byte(text), 0600); err != nil {
			t.Fatal(err)
		}
	}
	first := typesys.Index{Types: []typesys.TypeSymbol{{File: paths[0]}}, Triggers: []typesys.TriggerSymbol{{File: paths[1]}}}
	h := NewHandler(first)
	if got, want := h.snapshot().referenceCandidates("K").files, []string{paths[1]}; !reflect.DeepEqual(got, want) {
		t.Fatalf("first generation = %#v, want %#v", got, want)
	}
	second := typesys.Index{Types: []typesys.TypeSymbol{{File: paths[2]}}, Triggers: []typesys.TriggerSymbol{{File: paths[3]}}}
	h.refreshMu.Lock()
	h.installBaseLocked(Base{Index: second}, func(g *generation) { h.gen.Store(g) })
	h.refreshMu.Unlock()
	if got, want := h.snapshot().referenceCandidates("K").files, []string{paths[2], paths[3]}; !reflect.DeepEqual(got, want) {
		t.Fatalf("second generation = %#v, want %#v", got, want)
	}
}

func TestReferenceGenerationMatchesFullScan(t *testing.T) {
	dir := t.TempDir()
	paths := []string{filepath.Join(dir, "Needle.cls"), filepath.Join(dir, "Other.cls"), filepath.Join(dir, "Link.cls")}
	if err := os.WriteFile(paths[0], []byte("class Needle {}"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(paths[1], []byte("class Otherx {}"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(paths[1], paths[2]); err != nil {
		t.Fatal(err)
	}
	idx := typesys.Index{Types: []typesys.TypeSymbol{{Name: "Needle", File: paths[0]}, {Name: "Otherx", File: paths[1]}, {Name: "Alias", File: paths[2]}}}
	h := NewHandler(idx)
	uri := uriFromPath(paths[0])
	params := ReferenceParams{TextDocument: TextDocumentIdentifier{URI: uri}, Position: Position{Character: 8}, Context: ReferenceContext{IncludeDeclaration: true}}
	rename := RenameParams{TextDocument: params.TextDocument, Position: params.Position, NewName: "Replacement"}
	check := func(label string) {
		t.Helper()
		var want []Location
		for _, path := range h.snapshot().allReferenceSources().files {
			text, ok := h.documentText(path)
			if !ok {
				continue
			}
			for _, r := range wordRanges(text, "Needle") {
				want = append(want, Location{URI: uriFromPath(path), Range: r})
			}
		}
		sort.Slice(want, func(i, j int) bool {
			if want[i].URI != want[j].URI {
				return want[i].URI < want[j].URI
			}
			if want[i].Range.Start.Line != want[j].Range.Start.Line {
				return want[i].Range.Start.Line < want[j].Range.Start.Line
			}
			return want[i].Range.Start.Character < want[j].Range.Start.Character
		})
		wantEdit := &WorkspaceEdit{Changes: map[DocumentURI][]TextEdit{}}
		for _, loc := range want {
			wantEdit.Changes[loc.URI] = append(wantEdit.Changes[loc.URI], TextEdit{Range: loc.Range, NewText: rename.NewName})
		}
		got, _ := json.Marshal(h.References(params))
		expected, _ := json.Marshal(want)
		if string(got) != string(expected) {
			t.Fatalf("%s references: %s != %s", label, got, expected)
		}
		got, _ = json.Marshal(h.Rename(rename))
		expected, _ = json.Marshal(wantEdit)
		if string(got) != string(expected) {
			t.Fatalf("%s rename: %s != %s", label, got, expected)
		}
	}
	install := func(index typesys.Index) {
		h.refreshMu.Lock()
		defer h.refreshMu.Unlock()
		h.installBaseLocked(Base{Index: index}, func(g *generation) { h.gen.Store(g) })
	}
	check("initial")
	info, err := os.Stat(paths[1])
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(paths[1], []byte("class Needle {}"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(paths[1], info.ModTime(), info.ModTime()); err != nil {
		t.Fatal(err)
	}
	install(idx)
	check("replacement")
	h.applyOpen(DidOpenTextDocumentParams{TextDocument: TextDocumentItem{URI: uriFromPath(paths[1]), Text: "class Otherx {}"}})
	install(idx)
	check("overlay")
	h.applyClose(uriFromPath(paths[1]))
	check("closed")
	if err := os.Remove(paths[2]); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(paths[0], paths[2]); err != nil {
		t.Fatal(err)
	}
	install(idx)
	check("retargeted alias")
	if err := os.Remove(paths[1]); err != nil {
		t.Fatal(err)
	}
	install(idx)
	check("missing")
	if err := os.WriteFile(paths[1], []byte("class Needle {}"), 0600); err != nil {
		t.Fatal(err)
	}
	install(idx)
	check("recreated")
	idx.Types = idx.Types[:2]
	install(idx)
	check("removed alias")
}

func BenchmarkReferenceAfterUnrelatedSave(b *testing.B) {
	dir := b.TempDir()
	idx := typesys.Index{}
	for i := 0; i < 1500; i++ {
		path := filepath.Join(dir, fmt.Sprintf("%04d.cls", i))
		text := fmt.Sprintf("class File%d {\n", i) + strings.Repeat(" Integer value; String text;\n", 40) + "}\n"
		if i == 0 {
			text = "class Needle {}"
		}
		if err := os.WriteFile(path, []byte(text), 0600); err != nil {
			b.Fatal(err)
		}
		idx.Types = append(idx.Types, typesys.TypeSymbol{Name: fmt.Sprintf("File%d", i), File: path})
	}
	idx.Types[0].Name = "Needle"
	h := NewHandler(idx)
	uri := uriFromPath(idx.Types[0].File)
	params := ReferenceParams{TextDocument: TextDocumentIdentifier{URI: uri}, Position: Position{Character: 8}, Context: ReferenceContext{IncludeDeclaration: true}}
	if len(h.References(params)) != 1 {
		b.Fatal("initial references")
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		b.StopTimer()
		if err := os.WriteFile(idx.Types[1].File, []byte(fmt.Sprintf("class File1 { Integer value%d; }", i)), 0600); err != nil {
			b.Fatal(err)
		}
		h.refreshMu.Lock()
		h.installBaseLocked(Base{Index: idx}, func(g *generation) { h.gen.Store(g) })
		h.refreshMu.Unlock()
		b.StartTimer()
		if len(h.References(params)) != 1 {
			b.Fatal("changed references")
		}
	}
}

func TestReferencePostingsConcurrentGenerations(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "Needle.cls")
	if err := os.WriteFile(path, []byte("class Needle {}"), 0600); err != nil {
		t.Fatal(err)
	}
	idx := typesys.Index{Types: []typesys.TypeSymbol{{Name: "Needle", File: path}}}
	h := NewHandler(idx)
	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 30; j++ {
				if got := h.snapshot().referenceLocations("Needle"); len(got) != 1 {
					t.Errorf("references = %#v", got)
					return
				}
			}
		}()
	}
	for i := 0; i < 30; i++ {
		h.refreshMu.Lock()
		h.installBaseLocked(Base{Index: idx}, func(g *generation) { h.gen.Store(g) })
		h.refreshMu.Unlock()
	}
	wg.Wait()
}

func BenchmarkReferenceWarmAfterUnrelatedSave(b *testing.B) {
	dir := b.TempDir()
	idx := typesys.Index{}
	for i := 0; i < 1500; i++ {
		path := filepath.Join(dir, fmt.Sprintf("%04d.cls", i))
		text := fmt.Sprintf("class File%d {\n", i) + strings.Repeat(" Integer value; String text;\n", 40) + "}\n"
		if i == 0 {
			text = "class Needle {}"
		}
		if err := os.WriteFile(path, []byte(text), 0600); err != nil {
			b.Fatal(err)
		}
		idx.Types = append(idx.Types, typesys.TypeSymbol{Name: fmt.Sprintf("File%d", i), File: path})
	}
	idx.Types[0].Name = "Needle"
	h := NewHandler(idx)
	uri := uriFromPath(idx.Types[0].File)
	params := ReferenceParams{TextDocument: TextDocumentIdentifier{URI: uri}, Position: Position{Character: 8}, Context: ReferenceContext{IncludeDeclaration: true}}
	if len(h.References(params)) != 1 {
		b.Fatal("initial references")
	}
	if err := os.WriteFile(idx.Types[1].File, []byte("class File1 { Integer changed; }"), 0600); err != nil {
		b.Fatal(err)
	}
	h.refreshMu.Lock()
	h.installBaseLocked(Base{Index: idx}, func(g *generation) { h.gen.Store(g) })
	h.refreshMu.Unlock()
	if len(h.References(params)) != 1 {
		b.Fatal("references after save")
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if len(h.References(params)) != 1 {
			b.Fatal("warm references")
		}
	}
}
