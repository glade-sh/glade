package sema

import (
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
)

// Positions count bytes, one by one: the reference for the faster search.
func TestSourcePositionsMatchByteCount(t *testing.T) {
	position := func(source string, offset int) diagnostic.Position {
		at := diagnostic.Position{Line: 1, Column: 1, Offset: offset}
		for i := range offset {
			if at.Column++; source[i] == '\n' {
				at.Line, at.Column = at.Line+1, 1
			}
		}
		return at
	}
	for _, source := range []string{"", "a", "\n", "\n\n", "a\nb", "class A {\r\n\tString s = 'é';\r\n\n}\n", "no line break"} {
		for start := range len(source) + 1 {
			if got, want := semaPosition(source, start), position(source, start); got != want {
				t.Errorf("%q at %d: %+v, want %+v", source, start, got, want)
			}
			for end := start; end <= len(source); end++ {
				if got, want := semaRange(source, start, end), (diagnostic.Range{Start: position(source, start), End: position(source, end)}); got == nil || *got != want {
					t.Errorf("%q from %d to %d: %+v, want %+v", source, start, end, got, want)
				}
			}
		}
		end := position(source, len(source))
		if got := semaRange(source, 0, len(source)+5); got == nil || got.End != end {
			t.Errorf("%q beyond its end: %+v, want %+v", source, got, end)
		}
	}
	if semaRange("abc", -1, 2) != nil || semaRange("abc", 2, 1) != nil || semaRange("abc", 4, 5) != nil {
		t.Error("a range outside the source is not refused")
	}
	if got := semaPosition("a\nb", -3); got != (diagnostic.Position{Line: 1, Column: 1}) {
		t.Errorf("before the source: %+v", got)
	}
}
