package refactor

import (
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
)

func pos(line, column, offset int) diagnostic.Position {
	return diagnostic.Position{Line: line, Column: column, Offset: offset}
}

func TestOffsetForLineColumn(t *testing.T) {
	source := "ab\ncde\n"
	cases := []struct {
		line, column int
		want         int
		ok           bool
	}{
		{1, 1, 0, true},
		{1, 2, 1, true},
		{2, 1, 3, true},
		{2, 3, 5, true},
		{3, 1, len(source), true},
		{3, 2, 0, false},
		{4, 1, 0, false},
		{0, 1, 0, false},
		{1, 0, 0, false},
	}
	for _, tc := range cases {
		got, ok := offsetForLineColumn(source, tc.line, tc.column)
		if ok != tc.ok || (ok && got != tc.want) {
			t.Errorf("offsetForLineColumn(%d,%d) = %d,%v want %d,%v", tc.line, tc.column, got, ok, tc.want, tc.ok)
		}
	}
}

func TestPositionForOffsetClampsAndCountsLines(t *testing.T) {
	source := "ab\ncd"
	for offset, want := range map[int]diagnostic.Position{
		-5: pos(1, 1, 0),
		0:  pos(1, 1, 0),
		2:  pos(1, 3, 2),
		3:  pos(2, 1, 3),
		5:  pos(2, 3, 5),
		99: pos(2, 3, 5),
	} {
		if got := positionForOffset(source, offset); got != want {
			t.Errorf("positionForOffset(%d) = %+v, want %+v", offset, got, want)
		}
	}
	r := rangeFromOffsets(source, 1, 4)
	if r.Start != pos(1, 2, 1) || r.End != pos(2, 2, 4) {
		t.Fatalf("range = %+v", r)
	}
}

func TestEditOffsets(t *testing.T) {
	data := []byte("class Foo {\n  Foo f;\n}\n")
	cases := []struct {
		name       string
		r          diagnostic.Range
		wantStart  int
		wantEnd    int
		wantErrMsg string
	}{
		{"exact offsets", diagnostic.Range{Start: pos(1, 7, 6), End: pos(1, 10, 9)}, 6, 9, ""},
		{"offsets inside a wider window", diagnostic.Range{Start: pos(1, 1, 0), End: pos(1, 12, 11)}, 6, 9, ""},
		{"line and column fallback", diagnostic.Range{Start: pos(2, 3, 0), End: pos(2, 6, 0)}, 14, 17, ""},
		{"missing offset", diagnostic.Range{}, 0, 0, `missing offset for "Foo"`},
		{"range outside file", diagnostic.Range{Start: pos(9, 1, 0), End: pos(9, 4, 0)}, 0, 0, `range outside file for "Foo"`},
		{"text mismatch", diagnostic.Range{Start: pos(3, 1, 0), End: pos(3, 2, 0)}, 0, 0, `planned text "Foo" does not match file`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			start, end, err := editOffsets(data, tc.r, "Foo")
			if tc.wantErrMsg != "" {
				if err == nil || err.Error() != tc.wantErrMsg {
					t.Fatalf("error = %v, want %q", err, tc.wantErrMsg)
				}
				return
			}
			if err != nil || start != tc.wantStart || end != tc.wantEnd {
				t.Fatalf("got %d,%d err %v want %d,%d", start, end, err, tc.wantStart, tc.wantEnd)
			}
		})
	}
}

func TestEnsureNoOverlappingEdits(t *testing.T) {
	edit := func(file string, start, end int) FileEdit {
		return FileEdit{File: file, StartOffset: start, EndOffset: end}
	}
	if err := ensureNoOverlappingEdits([]FileEdit{edit("a", 10, 12), edit("a", 0, 5), edit("a", 5, 8), edit("b", 0, 20)}); err != nil {
		t.Fatalf("adjacent edits must be accepted: %v", err)
	}
	err := ensureNoOverlappingEdits([]FileEdit{edit("a", 0, 6), edit("a", 5, 8)})
	if err == nil || err.Error() != "overlapping edits in a" {
		t.Fatalf("overlap error = %v", err)
	}
}

func TestRangeContainsAndWidth(t *testing.T) {
	r := diagnostic.Range{Start: pos(2, 5, 0), End: pos(4, 3, 0)}
	cases := []struct {
		line, column int
		want         bool
	}{
		{1, 9, false}, {2, 4, false}, {2, 5, true}, {3, 100, true}, {4, 3, true}, {4, 4, false}, {5, 1, false},
	}
	for _, tc := range cases {
		if got := rangeContains(r, tc.line, tc.column); got != tc.want {
			t.Errorf("rangeContains(%d,%d) = %v", tc.line, tc.column, got)
		}
	}
	if rangeContains(diagnostic.Range{}, 1, 1) {
		t.Error("an empty range contains nothing")
	}
	open := diagnostic.Range{Start: pos(1, 1, 0), End: pos(1, 0, 0)}
	if !rangeContains(open, 1, 500) {
		t.Error("a zero end column leaves the range open")
	}
	if got := rangeWidth(diagnostic.Range{Start: pos(1, 1, 4), End: pos(1, 4, 9)}); got != 5 {
		t.Errorf("offset width = %d", got)
	}
	if got := rangeWidth(diagnostic.Range{Start: pos(1, 2, 0), End: pos(3, 5, 0)}); got != 2*10000+3 {
		t.Errorf("line width = %d", got)
	}
}

func TestRenamePathHelpers(t *testing.T) {
	root := filepath.Join(string(filepath.Separator), "proj")
	if got := sourcePath(root, "a/b.cls"); got != filepath.Join(root, "a", "b.cls") {
		t.Errorf("relative sourcePath = %q", got)
	}
	abs := filepath.Join(root, "x.cls")
	if sourcePath(root, abs) != abs || sourcePath("", "rel.cls") != "rel.cls" {
		t.Error("absolute paths and empty roots are returned unchanged")
	}
	if normalizeRenamePath("a/./b/../c.cls") != "a/c.cls" {
		t.Errorf("normalizeRenamePath = %q", normalizeRenamePath("a/./b/../c.cls"))
	}
	if !sameRenamePath(root, "force-app/A.cls", "force-app/A.cls") {
		t.Error("identical relative paths must match")
	}
	if !sameRenamePath(root, filepath.Join(root, "force-app", "A.cls"), "force-app/A.cls") {
		t.Error("an absolute candidate must match its project-relative query")
	}
	if sameRenamePath("", filepath.Join(root, "A.cls"), "A.cls") {
		t.Error("without a project root only direct equality matches")
	}
	if sameRenamePath(root, "other/B.cls", "force-app/A.cls") {
		t.Error("different files must not match")
	}
}

func TestMinMaxAndContentHash(t *testing.T) {
	if min(1, 2) != 1 || min(2, 1) != 1 || max(1, 2) != 2 || max(2, 1) != 2 {
		t.Fatal("min/max are wrong")
	}
	const emptyHash = "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
	if contentHash(nil) != emptyHash {
		t.Fatalf("contentHash(nil) = %s", contentHash(nil))
	}
}
