package apexast

import (
	"unicode"

	"github.com/glade-sh/glade/internal/diagnostic"
)

// MissingDeclarationDiagnostic reports the first qualified name in a saved
// compilation unit that parsed as statements alone. The shared parser also
// accepts Execute Anonymous bodies, where no declaration is necessary.
func MissingDeclarationDiagnostic(path, source string) *diagnostic.Diagnostic {
	tokens := annotationSyntaxTokens(source)
	if len(tokens) == 0 {
		return nil
	}
	start := tokens[0].offset
	end := start + len(tokens[0].text)
	for i := 1; i+1 < len(tokens) && tokens[i].text == "." && tokens[i].offset == end && tokens[i+1].offset == end+1; i += 2 {
		first := rune(tokens[i+1].text[0])
		if !unicode.IsLetter(first) && first != '_' {
			break
		}
		end = tokens[i+1].offset + len(tokens[i+1].text)
	}
	message := "Unexpected token '" + source[start:end] + "'."
	lines := NewLineMap(source)
	return &diagnostic.Diagnostic{
		Severity: diagnostic.Error, Code: "APEXPARSE001", File: path,
		Message: message, NativeMessage: message,
		Range: &diagnostic.Range{Start: lines.Position(start), End: lines.Position(end)},
	}
}
