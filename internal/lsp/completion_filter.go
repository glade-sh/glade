package lsp

import (
	"unicode"
	"unicode/utf8"
)

func filterCompletionCatalog(catalog []CompletionItem, prefix string) ([]CompletionItem, bool) {
	limit := min(len(catalog), 2000)
	if prefix == "" {
		items := make([]CompletionItem, limit)
		copy(items, catalog)
		return items, len(catalog) > limit
	}

	items := make([]CompletionItem, 0, limit)
	for _, item := range catalog {
		if !completionSubsequence(item.Label, prefix) {
			continue
		}
		items = append(items, item)
		if len(items) == limit {
			break
		}
	}
	return items, true
}

// Fold runes as they are read so a completion request never needs to allocate
// a lowercased string for each catalog entry.
func completionSubsequence(label, prefix string) bool {
	if prefix == "" {
		return true
	}
	next, width := utf8.DecodeRuneInString(prefix)
	next = unicode.ToLower(next)
	for _, r := range label {
		if unicode.ToLower(r) != next {
			continue
		}
		prefix = prefix[width:]
		if prefix == "" {
			return true
		}
		next, width = utf8.DecodeRuneInString(prefix)
		next = unicode.ToLower(next)
	}
	return false
}
