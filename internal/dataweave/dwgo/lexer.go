package dwgo

import (
	"fmt"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf16"
	"unicode/utf8"
)

type tokenKind uint8

const (
	tokenEOF tokenKind = iota
	tokenWord
	tokenNumber
	tokenString
	tokenInterpolationStart
	tokenInterpolationMiddle
	tokenInterpolationEnd
	tokenTemporal
	tokenRegex
	tokenSymbol
)

type token struct {
	kind       tokenKind
	text       string
	at         position
	start, end int
}

type sourceLexer struct {
	source string
	offset int
	at     position
}

func newSourceLexer(source string) sourceLexer {
	l := sourceLexer{source: source, at: position{line: 1, column: 1}}
	if strings.HasPrefix(source, "\uFEFF") {
		l.offset = len("\uFEFF")
	}
	return l
}

func (l *sourceLexer) next() token {
	l.skipSpace()
	if l.offset == len(l.source) {
		return token{kind: tokenEOF, at: l.at, start: l.offset, end: l.offset}
	}
	t := token{at: l.at, start: l.offset}
	rest := l.source[l.offset:]
	r, _ := utf8.DecodeRuneInString(rest)
	switch {
	case wordStart(r):
		t.kind = tokenWord
		l.advance()
		for wordPart(l.peek()) {
			l.advance()
		}
	case digit(r):
		t.kind = tokenNumber
		l.number()
	case r == '"' || r == '\'':
		l.advance()
		return l.quoted(t, r, tokenString, tokenInterpolationStart, t.at)
	default:
		t.kind = tokenSymbol
		l.symbol(r)
	}
	t.end = l.offset
	t.text = l.source[t.start:t.end]
	return t
}

func (l *sourceLexer) temporal(open token) token {
	l.offset, l.at = open.end, open.at
	l.at.column++
	for l.offset < len(l.source) && l.peek() != '|' && l.peek() != '\n' && l.peek() != '\r' {
		l.advance()
	}
	if l.peek() != '|' || l.offset == open.end {
		parseError(open.at, "invalid or unterminated temporal literal")
	}
	open.kind = tokenTemporal
	open.text = l.source[open.end:l.offset]
	l.advance()
	open.end = l.offset
	return open
}

func (l *sourceLexer) regex(open token) token {
	result := l.regexLiteral(open)
	if result.kind != tokenRegex {
		parseError(open.at, "unterminated regex literal")
	}
	return result
}

func (l *sourceLexer) regexLiteral(open token) token {
	l.offset, l.at = open.end, open.at
	l.at.column++
	for l.offset < len(l.source) && l.peek() != '\n' && l.peek() != '\r' {
		switch l.advance() {
		case '/':
			return token{kind: tokenRegex, text: l.source[open.end : l.offset-1], at: open.at, start: open.start, end: l.offset}
		case '\\':
			if l.offset < len(l.source) && l.peek() != '\n' && l.peek() != '\r' {
				l.advance()
			}
		}
	}
	return token{}
}

func (l *sourceLexer) skipSpace() {
	for l.offset < len(l.source) {
		rest := l.source[l.offset:]
		switch {
		case unicode.IsSpace(l.peek()):
			l.advance()
		case strings.HasPrefix(rest, "//"):
			for l.offset < len(l.source) && l.peek() != '\n' && l.peek() != '\r' {
				l.advance()
			}
		case strings.HasPrefix(rest, "/*"):
			at := l.at
			l.advance()
			l.advance()
			for !strings.HasPrefix(l.source[l.offset:], "*/") {
				if l.offset == len(l.source) {
					parseError(at, "unterminated block comment")
				}
				l.advance()
			}
			l.advance()
			l.advance()
		default:
			return
		}
	}
}

func (l *sourceLexer) number() {
	for digit(l.peek()) {
		l.advance()
	}
	if l.peek() == '.' && l.offset+1 < len(l.source) && digit(rune(l.source[l.offset+1])) {
		l.advance()
		for digit(l.peek()) {
			l.advance()
		}
	}
	if l.peek() == 'e' || l.peek() == 'E' {
		at := l.at
		l.advance()
		if l.peek() == '+' || l.peek() == '-' {
			l.advance()
		}
		if !digit(l.peek()) {
			parseError(at, "expected digits in number exponent")
		}
		for digit(l.peek()) {
			l.advance()
		}
	}
}

func (l *sourceLexer) quoted(t token, quote rune, end, more tokenKind, at position) token {
	var b strings.Builder
	for l.offset < len(l.source) {
		r := l.advance()
		switch r {
		case quote:
			t.kind, t.text, t.end = end, b.String(), l.offset
			return t
		case '\n', '\r':
			parseError(at, "unterminated string")
		case '$':
			if l.peek() == '(' {
				l.advance()
				t.kind, t.text, t.end = more, b.String(), l.offset
				return t
			}
			b.WriteRune(r)
		case '\\':
			if l.offset == len(l.source) {
				parseError(at, "unterminated string")
			}
			b.WriteRune(l.escape())
		default:
			b.WriteRune(r)
		}
	}
	parseError(at, "unterminated string")
	return token{}
}

func (l *sourceLexer) escape() rune {
	at := l.at
	switch r := l.advance(); r {
	case '\\', '\'', '"', '/', '$':
		return r
	case 'b':
		return '\b'
	case 'f':
		return '\f'
	case 'n':
		return '\n'
	case 'r':
		return '\r'
	case 't':
		return '\t'
	case 'u':
		first := l.hexEscape(at)
		if !utf16.IsSurrogate(first) {
			return first
		}
		if strings.HasPrefix(l.source[l.offset:], "\\u") {
			l.advance()
			l.advance()
			second := l.hexEscape(at)
			if decoded := utf16.DecodeRune(first, second); decoded != utf8.RuneError {
				return decoded
			}
		}
		parseError(at, "invalid Unicode surrogate pair")
	default:
		parseError(at, "invalid string escape %q", r)
	}
	return 0
}

func (l *sourceLexer) hexEscape(at position) rune {
	end := l.offset + 4
	if end > len(l.source) {
		parseError(at, "incomplete Unicode escape")
	}
	digits := l.source[l.offset:end]
	n, err := strconv.ParseUint(digits, 16, 16)
	if err != nil || strings.HasPrefix(digits, "+") {
		parseError(at, "invalid Unicode escape")
	}
	l.offset = end
	l.at.column += 4
	return rune(n)
}

func (l *sourceLexer) symbol(r rune) {
	rest := l.source[l.offset:]
	for _, symbol := range [...]string{"---", "--", "..", "::", "->", "++", "==", "!=", "~=", "<=", ">=", ">>", "<<", "&&", "||"} {
		if strings.HasPrefix(rest, symbol) {
			l.offset += len(symbol)
			l.at.column += len(symbol)
			return
		}
	}
	if !strings.ContainsRune("()[]{},.:;%=!<>+-*/?@#&^|~", r) {
		parseError(l.at, "unexpected character %q", r)
	}
	l.advance()
}

func (l *sourceLexer) peek() rune {
	if l.offset == len(l.source) {
		return 0
	}
	r, _ := utf8.DecodeRuneInString(l.source[l.offset:])
	return r
}

func (l *sourceLexer) advance() rune {
	r, width := utf8.DecodeRuneInString(l.source[l.offset:])
	l.offset += width
	switch r {
	case '\r':
		l.at.line++
		l.at.column = 1
		if l.offset < len(l.source) && l.source[l.offset] == '\n' {
			l.offset++
		}
	case '\n':
		l.at.line++
		l.at.column = 1
	default:
		l.at.column++
	}
	return r
}

func wordStart(r rune) bool {
	return unicode.IsLetter(r) || r == '_' || r == '$'
}

func wordPart(r rune) bool {
	return wordStart(r) || unicode.IsDigit(r) || unicode.IsMark(r)
}

func digit(r rune) bool {
	return r >= '0' && r <= '9'
}

func parseError(at position, message string, args ...any) {
	panic(&diagnostic{at: at, message: fmt.Sprintf(message, args...)})
}
