package apextest

import (
	"slices"

	"github.com/glade-sh/glade/internal/apexast"
	"github.com/glade-sh/glade/internal/diagnostic"
)

// savedBodyDiagnostics returns compile errors with the positions Salesforce
// reports for the saved source, which starts at its first text. The input
// keeps the positions in the file, which editors and the check command use.
func savedBodyDiagnostics(diags []diagnostic.Diagnostic, sources *sourceCache) []diagnostic.Diagnostic {
	if sources == nil {
		return diags
	}
	var out []diagnostic.Diagnostic
	for i, d := range diags {
		if d.File == "" || d.Range == nil {
			continue
		}
		source, err := sources.read(d.File)
		if err != nil || source == "" || source[0] > ' ' {
			continue
		}
		if out == nil {
			out = slices.Clone(diags)
		}
		start := apexast.TrimmedBodyStart(source)
		out[i].Range = &diagnostic.Range{
			Start: apexast.SavedBodyPosition(d.Range.Start, start),
			End:   apexast.SavedBodyPosition(d.Range.End, start),
		}
		if d.NativePosition != nil {
			position := apexast.SavedBodyPosition(*d.NativePosition, start)
			out[i].NativePosition = &position
		}
		if d.NativeLine != nil && *d.NativeLine > 0 {
			line := *d.NativeLine - start.Line + 1
			out[i].NativeLine = &line
		}
	}
	if out == nil {
		return diags
	}
	return out
}

// trimmedBodyLines counts the lines of a class or trigger file before its
// first text.
func trimmedBodyLines(source string) int {
	if source == "" || source[0] > ' ' {
		return 0
	}
	return apexast.TrimmedBodyStart(source).Line - 1
}
