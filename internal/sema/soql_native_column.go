package sema

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// Native deployment numbers a query problem's column in its own printed form
// of the query, then puts the caret under that column of the written line.
// The printed form has:
//   - one space between tokens, none inside parentheses or before a comma;
//   - one pair of parentheses around each AND/OR group, whether or not the
//     source writes them, and none around a single condition;
//   - NOT operands in parentheses;
//   - each bind as :tmpVar1, :tmpVar2 and so on;
//   - datetime literals in UTC with milliseconds;
//   - ORDER BY keys with their direction and null order.
//
// SOSL columns count the written text.
//
// NATIVE soql_query_problem internal/apextest/testdata/conformance/soql_query_problem/deploy.tsv deploy 50.0, 62.0, 68.0

type soqlPrintToken struct {
	text   string
	offset int // -1 for a token the printed form adds
	end    int
}

var soqlPrintLexer = regexp.MustCompile(`(?s)^(?:` +
	`(\s+|/\*.*?\*/|//[^\r\n]*)` + // 1 trivia
	`|('(?:\\.|[^'\\])*')` + // 2 string
	`|(\d{4}-\d\d-\d\d(?:T[0-9:.]+(?:Z|[+-]\d\d:?\d\d)?)?)` + // 3 date
	`|([A-Za-z_][A-Za-z0-9_.]*(?::\d+)?|[-+]?\d[\w.]*)` + // 4 word or number
	`|(:)` + // 5 bind
	`|(<=|>=|!=|<>|.))`) // 6 operator

func soqlPrintTokens(query string) []soqlPrintToken {
	var tokens []soqlPrintToken
	for at := 0; at < len(query); {
		m := soqlPrintLexer.FindStringSubmatchIndex(query[at:])
		if m == nil {
			return tokens
		}
		end := at + m[1]
		if m[2] >= 0 {
			at = end
			continue
		}
		text := query[at:end]
		switch {
		case m[10] >= 0:
			end = soqlBindEnd(query, end)
			text = ":"
		case m[6] >= 0 && len(text) > len("2006-01-02T15:04:05"):
			text = text[:len("2006-01-02T15:04:05")] + ".000Z"
		}
		tokens = append(tokens, soqlPrintToken{text: text, offset: at, end: end})
		at = end
	}
	return tokens
}

// soqlBindEnd returns the end of the bind expression that starts after a colon.
func soqlBindEnd(query string, at int) int {
	for at < len(query) && isWhitespace(query[at]) {
		at++
	}
	for depth := 0; at < len(query); at++ {
		switch char := query[at]; {
		case char == '\'':
			for at++; at < len(query) && query[at] != '\''; at++ {
				if query[at] == '\\' {
					at++
				}
			}
		case char == '(' || char == '[' || char == '{':
			depth++
		case char == ')' || char == ']' || char == '}':
			if depth == 0 {
				return at
			}
			depth--
		case depth == 0 && char != '.' && !isApexIdentifierChar(char):
			return at
		}
	}
	return at
}

func soqlPrintClose(tokens []soqlPrintToken, open int) int {
	depth := 0
	for i := open; i < len(tokens); i++ {
		switch tokens[i].text {
		case "(":
			depth++
		case ")":
			if depth--; depth == 0 {
				return i
			}
		}
	}
	return len(tokens) - 1
}

// soqlPrintIndex finds the first of the words outside parentheses.
func soqlPrintIndex(tokens []soqlPrintToken, start int, words ...string) int {
	for i := start; i < len(tokens); i++ {
		if tokens[i].text == "(" {
			i = soqlPrintClose(tokens, i)
			continue
		}
		if tokens[i].is(words...) {
			return i
		}
	}
	return len(tokens)
}

func (t soqlPrintToken) is(words ...string) bool {
	for _, word := range words {
		if strings.EqualFold(t.text, word) {
			return true
		}
	}
	return false
}

func soqlPrintAdded(words ...string) []soqlPrintToken {
	added := make([]soqlPrintToken, len(words))
	for i, word := range words {
		added[i] = soqlPrintToken{text: word, offset: -1}
	}
	return added
}

func soqlPrintClauses(tokens []soqlPrintToken) []soqlPrintToken {
	var out []soqlPrintToken
	for i := 0; i < len(tokens); {
		switch {
		case tokens[i].text == "(":
			end := soqlPrintClose(tokens, i)
			if end <= i {
				return append(out, tokens[i:]...)
			}
			out = append(out, tokens[i])
			out = append(out, soqlPrintClauses(tokens[i+1:end])...)
			out = append(out, tokens[end])
			i = end + 1
		case tokens[i].is("WHERE", "HAVING"):
			end := soqlPrintIndex(tokens, i+1, "GROUP", "ORDER", "LIMIT", "OFFSET", "FOR", "WITH", "HAVING", "ALL", "UPDATE")
			out = append(out, tokens[i])
			out = append(out, soqlPrintCondition(tokens[i+1:end])...)
			i = end
		case tokens[i].is("ORDER") && i+1 < len(tokens) && tokens[i+1].is("BY"):
			end := soqlPrintIndex(tokens, i+2, "LIMIT", "OFFSET", "FOR", "ALL", "UPDATE")
			out = append(out, tokens[i], tokens[i+1])
			for i += 2; i < end; {
				comma := min(end, soqlPrintIndex(tokens, i, ","))
				out = append(out, soqlPrintOrderKey(tokens[i:comma])...)
				if comma < end {
					out = append(out, tokens[comma])
				}
				i = comma + 1
			}
			i = end
		default:
			out = append(out, tokens[i])
			i++
		}
	}
	return out
}

func soqlPrintOrderKey(key []soqlPrintToken) []soqlPrintToken {
	nulls := soqlPrintIndex(key, 0, "NULLS")
	out := soqlPrintClauses(key[:nulls])
	if soqlPrintIndex(key, 0, "ASC", "DESC") == len(key) {
		out = append(out, soqlPrintAdded("ASC")...)
	}
	if nulls == len(key) {
		return append(out, soqlPrintAdded("NULLS", "FIRST")...)
	}
	return append(out, key[nulls:]...)
}

func soqlPrintCondition(tokens []soqlPrintToken) []soqlPrintToken {
	if len(tokens) == 0 {
		return nil
	}
	if end := soqlPrintIndex(tokens, 0, "AND", "OR"); end < len(tokens) {
		out := soqlPrintAdded("(")
		for start := 0; ; {
			out = append(out, soqlPrintCondition(tokens[start:end])...)
			if end == len(tokens) {
				return append(out, soqlPrintAdded(")")...)
			}
			out = append(out, tokens[end])
			start = end + 1
			end = soqlPrintIndex(tokens, start, "AND", "OR")
		}
	}
	if tokens[0].is("NOT") {
		out := append([]soqlPrintToken{tokens[0]}, soqlPrintAdded("(")...)
		out = append(out, soqlPrintCondition(tokens[1:])...)
		return append(out, soqlPrintAdded(")")...)
	}
	if tokens[0].text == "(" && len(tokens) > 1 && soqlPrintClose(tokens, 0) == len(tokens)-1 {
		return soqlPrintCondition(tokens[1 : len(tokens)-1])
	}
	return soqlPrintClauses(tokens)
}

// nativeSOQLColumn returns the one-based column of the token at offset in the
// printed query.
func nativeSOQLColumn(query string, offset int) int {
	if startsWithQueryKeyword(query, "FIND") {
		return offset + 1
	}
	length, binds, previous := 0, 0, soqlPrintToken{text: "("}
	for _, token := range soqlPrintClauses(soqlPrintTokens(query)) {
		text := token.text
		if text == ":" {
			binds++
			text = ":tmpVar" + strconv.Itoa(binds)
		}
		call := text == "(" && isApexIdentifierChar(previous.text[len(previous.text)-1]) &&
			!previous.is("SELECT", "FROM", "WHERE", "AND", "OR", "NOT", "IN", "BY", "HAVING", "LIKE", "INCLUDES", "EXCLUDES", "LIMIT", "OFFSET", "THEN", "ELSE", "WITH")
		if previous.text != "(" && text != ")" && text != "," && !call {
			length++
		}
		if token.offset <= offset && offset < token.end {
			return length + 1
		}
		length += len(text)
		previous = token
	}
	return offset + 1
}

var soqlComment = regexp.MustCompile(`(?s)'(?:\\.|[^'\\])*'|/\*.*?\*/|//[^\r\n]*`)

// nativeQueryProblemText renders one query problem as deployment prints it.
// The caret line shows the first line of the bracket content with its comments
// removed, cut at a space or comma. The column still counts the printed query,
// so a problem past the end of that line has no excerpt.
func nativeQueryProblemText(query, written string, offset int, message string) string {
	if offset < 0 {
		return message
	}
	line := soqlComment.ReplaceAllStringFunc(written, func(part string) string {
		if part[0] == '\'' {
			return part
		}
		return strings.Repeat("\n", strings.Count(part, "\n"))
	})
	if at := strings.IndexAny(line, "\r\n"); at >= 0 {
		line = line[:at]
	}
	boundary := func(char byte) bool { return char == ',' || isWhitespace(char) }
	column := nativeSOQLColumn(query, offset)
	start := max(0, column-31)
	if start >= len(line) {
		return message
	}
	for start > 0 && !boundary(line[start-1]) {
		start--
	}
	end := min(len(line), column+30)
	for end < len(line) && !boundary(line[end]) {
		end++
	}
	return fmt.Sprintf("%s\n%s^\nERROR at Row:1:Column:%d\n%s", strings.TrimLeft(line[start:end], " \t"), strings.Repeat(" ", max(0, column-1-start)), column, message)
}
