package apexast

import (
	"strings"

	"github.com/glade-sh/glade/internal/diagnostic"
)

// TrimmedBodyStart returns the position of the first text of an Apex class or
// trigger file. Salesforce drops the white space before it when it saves the
// body, so the lines and columns it reports count from there.
// NATIVE leading white space internal/apextest/testdata/conformance/saved-body-start/org.tsv
func TrimmedBodyStart(source string) diagnostic.Position {
	offset := len(source) - len(strings.TrimLeftFunc(source, func(r rune) bool { return r <= ' ' }))
	blank := source[:offset]
	return diagnostic.Position{
		Line:   strings.Count(blank, "\n") + 1,
		Column: offset - strings.LastIndexByte(blank, '\n'),
		Offset: offset,
	}
}

// SavedBodyPosition converts a position in the file to the one Salesforce
// reports for the saved body that starts at start.
func SavedBodyPosition(p, start diagnostic.Position) diagnostic.Position {
	if p.Line == start.Line {
		p.Column -= start.Column - 1
	}
	p.Line -= start.Line - 1
	return p
}
