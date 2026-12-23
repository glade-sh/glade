//go:build cgo

package apexast

import "strings"

// The tree grammar predates FORMULA predicates. Give it a field operand with
// the same byte range; query validation continues to use the original source.
func normalizeInlineSOQLFormula(source string) string {
	var out []byte
	for i := 0; i < len(source); {
		switch {
		case source[i] == '\'':
			i = skipApexString(source, i)
		case hasPrefixAt(source, i, "//"):
			i = skipUntilNewline(source, i)
		case hasPrefixAt(source, i, "/*"):
			i = skipBlockComment(source, i)
		case source[i] == '[':
			start := nextSignificantIndex(source, i+1)
			if !hasWordAtFold(source, start, "SELECT") {
				i++
				continue
			}
			end := inlineSOSLEnd(source, start)
			if end < 0 {
				i++
				continue
			}
			normalizeSOQLFormulaPredicates(source, &out, start, end)
			if clause := inlineSOQLSetOptionsStart(source, start, end); clause >= 0 {
				blankInlineSOSL(source, &out, clause, end)
			}
			i = end + 1
		default:
			i++
		}
	}
	return normalizedSource(source, out)
}

// normalizeSOQLFormulaPredicates handles the query that starts at start and
// returns the offset it stopped at: the parenthesis that closes a nested query,
// or end. A child query or semi-join has clauses of its own.
func normalizeSOQLFormulaPredicates(source string, out *[]byte, start, end int) int {
	depth, opaqueDepth := 0, -1
	fromSeen, where, operand, qualified := false, false, false, false
	for i := start + len("SELECT"); i < end; {
		next := nextSignificantIndex(source, i)
		if next >= end {
			return end
		}
		i = next
		if source[i] == '\'' {
			i = skipApexString(source, i)
			operand, qualified = false, false
			continue
		}
		if source[i] == '(' {
			if nested := nextSignificantIndex(source, i+1); nested < end && hasWordAtFold(source, nested, "SELECT") {
				i = min(normalizeSOQLFormulaPredicates(source, out, nested, end)+1, end)
				operand, qualified = false, false
				continue
			}
			if where && !operand && opaqueDepth < 0 {
				opaqueDepth = depth
			}
			depth++
			qualified = false
			i++
			continue
		}
		if source[i] == ')' {
			if depth == 0 {
				return i
			}
			depth--
			if depth == opaqueDepth {
				opaqueDepth = -1
			}
			qualified = false
			i++
			continue
		}
		if !isIdentifierByte(source[i]) {
			operand = false
			qualified = source[i] == '.' || source[i] == ':'
			i++
			continue
		}
		wordEnd := i + 1
		for wordEnd < end && isIdentifierByte(source[wordEnd]) {
			wordEnd++
		}
		word := strings.ToUpper(source[i:wordEnd])
		switch {
		case depth == 0 && word == "FROM":
			fromSeen = true
		case depth == 0 && fromSeen && word == "WHERE":
			where, operand = true, true
		case depth == 0 && where && (word == "GROUP" || word == "HAVING" || word == "ORDER" || word == "LIMIT" || word == "OFFSET" || word == "WITH" || word == "FOR"):
			where, operand = false, false
		case where && opaqueDepth < 0 && !qualified && (word == "AND" || word == "OR"):
			operand = true
		case where && opaqueDepth < 0 && operand && word == "NOT":
		case where && opaqueDepth < 0 && operand && word == "FORMULA":
			if callEnd := inlineSOQLFormulaCallEnd(source, wordEnd, end); callEnd > wordEnd {
				blankInlineSOSL(source, out, i, callEnd)
				copy((*out)[i:callEnd], "Id")
				wordEnd = callEnd
			}
			operand = false
		default:
			operand = false
		}
		qualified = false
		i = wordEnd
	}
	return end
}

func inlineSOQLFormulaCallEnd(source string, afterName, end int) int {
	open := nextSignificantIndex(source, afterName)
	if open >= end || source[open] != '(' {
		return -1
	}
	argument := nextSignificantIndex(source, open+1)
	if argument >= end || source[argument] != '\'' {
		return -1
	}
	close := nextSignificantIndex(source, skipApexString(source, argument))
	if close >= end || source[close] != ')' {
		return -1
	}
	return close + 1
}
