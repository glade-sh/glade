package vm

import (
	"strings"

	"github.com/glade-sh/glade/internal/apexversion"
)

// SOSL takes a dotted field path as a single token. The Apex lexer produces
// separate identifiers and dots, so preserve the paths when emitting SOSL.
func compactInlineReturningPaths(parts []string, tokens []token, api string) []string {
	if !apexversion.AtLeast(api, 50) || apexversion.AtLeast(api, 69) || len(parts) != len(tokens) {
		return parts
	}
	var out []string
	returning := false
	for i, part := range parts {
		if strings.EqualFold(part, "RETURNING") && tokens[i].kind == tokenIdent {
			returning = true
		}
		if returning && i >= 2 && tokens[i-2].kind == tokenIdent &&
			tokens[i-1].text == "." && tokens[i].kind == tokenIdent &&
			tokens[i-2].pos+len(tokens[i-2].text) == tokens[i-1].pos &&
			tokens[i-1].pos+1 == tokens[i].pos {
			if out == nil {
				out = append([]string(nil), parts[:i]...)
			}
			out = out[:len(out)-1]
			out[len(out)-1] += "." + part
			continue
		}
		if out != nil {
			out = append(out, part)
		}
	}
	if out == nil {
		return parts
	}
	return out
}
