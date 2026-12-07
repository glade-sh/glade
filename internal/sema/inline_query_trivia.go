package sema

import (
	"regexp"
	"strings"
)

// Parsed field paths can omit an alias or replace it with the corresponding
// relationship. For a diagnostic, locate the original path in the source.
func queryIdentifierInCode(source, identifier string, start int) int {
	spans := newSemaCodeSpans(source)
	leaf := identifier[strings.LastIndexByte(identifier, '.')+1:]
	suffixOffset := -1
	for i := max(start, 0); i < len(source); {
		if !spans.contains(i) || !isQueryIdentPart(source[i]) || (i > 0 && isQueryIdentPart(source[i-1])) {
			i++
			continue
		}
		end := i + 1
		for end < len(source) && isQueryIdentPart(source[end]) {
			end++
		}
		candidate := source[i:end]
		if strings.EqualFold(candidate, identifier) {
			return i
		}
		candidateLeaf := candidate[strings.LastIndexByte(candidate, '.')+1:]
		if suffixOffset < 0 && strings.EqualFold(candidateLeaf, leaf) {
			suffixOffset = i
		}
		i = end
	}
	return suffixOffset
}

// Match quoted values before trivia so their content survives normalization.
var queryExcerptTrivia = regexp.MustCompile(`(?s)'(?:\\.|''|[^'\\])*'|/\*.*?\*/|//[^\r\n]*|[ \t\r\n\f]+`)

func normalizeQueryExcerpt(source string) string {
	var normalized strings.Builder
	previous := 0
	space := false
	for _, span := range queryExcerptTrivia.FindAllStringIndex(source, -1) {
		start, end := span[0], span[1]
		if previous < start || source[start] == '\'' {
			if space && normalized.Len() > 0 {
				normalized.WriteByte(' ')
			}
			normalized.WriteString(source[previous:start])
			space = false
		}
		if source[start] == '\'' {
			normalized.WriteString(source[start:end])
		} else {
			space = true
		}
		previous = end
	}
	if space && normalized.Len() > 0 {
		normalized.WriteByte(' ')
	}
	normalized.WriteString(source[previous:])
	return normalized.String()
}
