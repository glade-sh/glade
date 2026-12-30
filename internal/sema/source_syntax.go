package sema

import (
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/typesys"
)

var parameterizedClassMemberAccessPattern = regexp.MustCompile(`(?i)\b([a-z][a-z0-9_]*(?:\s*\.\s*[a-z][a-z0-9_]*)*)\s*<[a-z0-9_.,<>\[\]\s]+>\s*\.\s*class\s*\.`)
var anonymousSystemModeQueryPattern = regexp.MustCompile(`(?i)\bWITH\s+SYSTEM_MODE\b`)

const anonymousSystemModeMessage = "Cannot use SYSTEM_MODE access level in anonymous execution of Apex."

var sourceSyntaxTokenPattern = regexp.MustCompile(`[a-zA-Z_][a-zA-Z_0-9]*|[^\s]`)

func sourceSyntaxDiagnostics(typ typesys.TypeSymbol, body string, bodyOffset int, source string, anonymous bool) []diagnostic.Diagnostic {
	var diagnostics []diagnostic.Diagnostic
	if diagnostics := singleQuotedStringLineBreakDiagnostics(typ, body, bodyOffset, source); len(diagnostics) != 0 {
		return diagnostics
	}
	code := sourceSyntaxCodeText(body)
	diagnostics = append(diagnostics, sourceSyntaxStatementDiagnostics(typ, code, bodyOffset, source)...)
	// R071/R072 reject direct member access on a parameterized .class literal.
	// The standalone literals used by JSON.deserialize remain valid.
	for _, match := range semaParameterizedClassMemberAccessMatches(code) {
		name := strings.TrimSpace(body[match[2]:match[3]])
		diagnostics = append(diagnostics, diagnostic.Diagnostic{Severity: diagnostic.Error, Code: "GLADESEMA_SOURCE_SYNTAX", Message: "Unexpected token '" + name + "'.", File: typ.File, Range: semaRange(source, bodyOffset+match[2], bodyOffset+match[3])})
	}
	if anonymous {
		// C040: the source restriction belongs to anonymous SOQL, not named Apex.
		matches := anonymousSystemModeQueryPattern.FindAllStringIndex(code, -1)
		if len(matches) != 0 {
			for _, query := range semaSOQLLiterals(body, newSemaCodeSpans(body)) {
				for _, match := range matches {
					if match[0] < query.queryOffset || match[1] > query.queryOffset+len(query.text) {
						continue
					}
					// The mode of a child query or a semi-join has an error of its own.
					// NATIVE soql_access_mode_order/org.tsv aTwoSysUser anonymous 50.0-68.0
					if before := code[query.queryOffset:match[0]]; strings.Count(before, "(") > strings.Count(before, ")") {
						continue
					}
					diagnostics = append(diagnostics, diagnostic.Diagnostic{Severity: diagnostic.Error, Code: "GLADESEMA_SOURCE_SYNTAX", Message: anonymousSystemModeMessage, File: typ.File, Range: semaRange(source, bodyOffset+match[0], bodyOffset+match[1])})
				}
			}
		}
	}
	return diagnostics
}

// bodyWithoutSystemMode gives the body with each refused access mode replaced,
// position for position, when nothing else in it was refused. The clause is
// found where the refusal found it, in the code without comments, so that
// nothing of it can be left for the second pass to refuse again.
func bodyWithoutSystemMode(body string, diagnostics []diagnostic.Diagnostic) (string, bool) {
	for _, d := range diagnostics {
		if d.Message != anonymousSystemModeMessage {
			return "", false
		}
	}
	out := []byte(body)
	for _, match := range anonymousSystemModeQueryPattern.FindAllStringIndex(sourceSyntaxCodeText(body), -1) {
		copy(out[match[1]-len("SYSTEM_MODE"):match[1]], "USER_MODE  ")
	}
	return string(out), true
}

// R078/R079/R081/R095 and G001-G013 distinguish rejected empty statements
// and unbraced do bodies from accepted loop delimiters and empty loop bodies.
func sourceSyntaxStatementDiagnostics(typ typesys.TypeSymbol, code string, bodyOffset int, source string) []diagnostic.Diagnostic {
	var diagnostics []diagnostic.Diagnostic
	add := func(message string, start, end int) {
		diagnostics = append(diagnostics, diagnostic.Diagnostic{Severity: diagnostic.Error, Code: "GLADESEMA_SOURCE_SYNTAX", Message: message, File: typ.File, Range: semaRange(source, bodyOffset+start, bodyOffset+end)})
	}
	tokens := sourceSyntaxTokens(code)
	var parens []string
	var blocks []bool
	previous := ""
	previousBlock, previousIf := false, false
	for i, token := range tokens {
		text := strings.ToLower(code[token[0]:token[1]])
		closedBlock, closedIf := false, false
		switch text {
		case "(":
			parens = append(parens, previous)
		case ")":
			if len(parens) > 0 {
				closedIf = parens[len(parens)-1] == "if"
				parens = parens[:len(parens)-1]
			}
		case "{":
			// Collection and array literals need their terminating semicolon.
			blocks = append(blocks, previous != ">" && previous != "]")
		case "}":
			if len(blocks) > 0 {
				closedBlock = blocks[len(blocks)-1]
				blocks = blocks[:len(blocks)-1]
			}
		case ";":
			empty := previous == "" || previous == ";" || previous == "{" || previous == "else"
			empty = empty || previous == "}" && previousBlock || previous == ")" && previousIf
			if len(parens) == 0 && empty {
				add("Unexpected token ';'.", token[0], token[1])
			}
		case "do":
			if i+1 < len(tokens) {
				next := tokens[i+1]
				if code[next[0]:next[1]] != "{" {
					add("Missing '{' at '"+code[next[0]:next[1]]+"'", next[0], next[1])
				}
			}
		}
		previous, previousBlock, previousIf = text, closedBlock, closedIf
	}
	return diagnostics
}

// Keep byte positions while removing quoted data and comments from syntax scans.
func sourceSyntaxCodeText(source string) string {
	code := []byte(source)
	for i := 0; i < len(source); {
		var end int
		switch {
		case source[i] == '\'':
			end = min(len(source), skipSemaString(source, i)+1)
		case strings.HasPrefix(source[i:], "//"):
			end = i + 2
			for end < len(source) && source[end] != '\n' && source[end] != '\r' {
				end++
			}
		case strings.HasPrefix(source[i:], "/*"):
			end = len(source)
			if close := strings.Index(source[i+2:], "*/"); close >= 0 {
				end = i + 2 + close + 2
			}
		default:
			i++
			continue
		}
		for j := i; j < end; j++ {
			if code[j] != '\n' && code[j] != '\r' {
				code[j] = ' '
			}
		}
		i = end
	}
	return string(code)
}

// sourceSyntaxTokens splits code exactly as sourceSyntaxTokenPattern does: an
// ASCII identifier run, or otherwise one character that is not RE2 whitespace
// (an invalid UTF-8 byte counts as one character, as the pattern treats it).
func sourceSyntaxTokens(code string) [][]int {
	tokens := make([][]int, 0, len(code)/4)
	for i := 0; i < len(code); {
		value := code[i]
		switch {
		case value == '_' || value >= 'a' && value <= 'z' || value >= 'A' && value <= 'Z':
			end := i + 1
			for end < len(code) && (code[end] == '_' || code[end] >= 'a' && code[end] <= 'z' || code[end] >= 'A' && code[end] <= 'Z' || code[end] >= '0' && code[end] <= '9') {
				end++
			}
			tokens = append(tokens, []int{i, end})
			i = end
		case value == ' ' || value == '\t' || value == '\n' || value == '\f' || value == '\r':
			i++
		case value < utf8.RuneSelf:
			tokens = append(tokens, []int{i, i + 1})
			i++
		default:
			_, size := utf8.DecodeRuneInString(code[i:])
			tokens = append(tokens, []int{i, i + size})
			i += size
		}
	}
	return tokens
}
