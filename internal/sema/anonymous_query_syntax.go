package sema

import (
	"errors"
	"strings"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/soql"
)

// AnonymousQuerySyntaxDiagnostic returns the error of the first query in
// anonymous Apex that does not parse. The source includes its type declarations,
// so a query in a declared class reports the first word of the declaration.
// NATIVE soql_excerpt_columns/org.tsv aTokRet, kCls, kPub anonymous 50.0-68.0
func AnonymousQuerySyntaxDiagnostic(source string) (diagnostic.Diagnostic, bool) {
	spans := newSemaCodeSpans(source)
	var locator semaSourceLocator
	for i, literal := range semaSOQLLiterals(source, spans) {
		if i == 0 {
			locator = newSemaSourceLocator(source)
		}
		_, err := soql.Parse(literal.text)
		if err == nil {
			continue
		}
		ctx := queryTextContext{queryText: literal.text, writtenQuery: literal.written, queryOffset: literal.queryOffset, openingBracket: literal.openingBracket, locator: locator, codeSpans: spans}
		if message := anonymousQuerySyntaxMessage(ctx, err); message != "" {
			item := ctx.openingBracketDiagnostic("GLADESEMA_QUERY_PARSE", message)
			item.NativeMessage = message
			return item, true
		}
	}
	return diagnostic.Diagnostic{}, false
}

// anonymousQuerySyntaxMessage returns the compile error of anonymous Apex for a
// query that does not parse. Salesforce reads a statement that fails again as a
// class member, so an expression or declaration statement at the top level
// reports the token after its first name. Every other statement, and every
// statement in a block, reports the error of the query.
// NATIVE soql_excerpt_columns/org.tsv t*, k*, iLim* anonymous 50.0-68.0
func anonymousQuerySyntaxMessage(ctx queryTextContext, err error) string {
	message := ""
	var join *soql.SemiJoinError
	var syntax *soql.QueryError
	switch {
	case errors.As(err, &join):
		message = join.CompileMessage
	case errors.As(err, &syntax) && syntax.CompileSyntax:
		message = syntax.InlineMessage
	}
	if message == "" && (syntax == nil || !syntax.CompileSyntax) {
		return ""
	}
	if token := anonymousStatementToken(ctx.locator.source, ctx.codeSpans, ctx.openingBracket); token != "" {
		return "Unexpected token '" + token + "'."
	}
	return message
}

// anonymousStatementToken returns the first token that is not a class member in
// the top-level statement around the offset, or "" for a statement that only
// starts with a statement keyword.
func anonymousStatementToken(source string, spans semaCodeSpans, offset int) string {
	if offset < 0 || offset > len(source) {
		return ""
	}
	start, depth := 0, 0
	for i := 0; i < offset; i++ {
		if !spans.contains(i) {
			continue
		}
		switch source[i] {
		case '(', '{', '[':
			depth++
		case ')', ']':
			depth--
		case '}':
			if depth--; depth == 0 {
				start = i + 1
			}
		case ';':
			if depth == 0 {
				start = i + 1
			}
		}
	}
	next := func(i int) int {
		for i <= offset && i < len(source) && (isWhitespace(source[i]) || !spans.contains(i) && source[i] != '\'') {
			i++
		}
		return i
	}
	word := func(i int) string {
		end := i
		for end < len(source) && isQueryIdentPart(source[end]) {
			end++
		}
		return source[i:end]
	}
	i := next(start)
	if i > offset || i >= len(source) {
		return ""
	}
	if source[i] == '\'' {
		if end := strings.IndexByte(source[i+1:], '\''); end > 0 {
			return source[i+1 : i+1+end]
		}
		return ""
	}
	name := word(i)
	switch strings.ToLower(name) {
	case "if", "else", "for", "while", "do", "try", "catch", "finally", "switch", "return", "throw", "break", "continue",
		"insert", "update", "upsert", "delete", "undelete", "merge":
		return ""
	case "new", "final", "static", "transient", "public", "private", "protected", "global", "abstract", "virtual",
		"class", "interface", "enum", "with", "without", "inherited":
		return name
	}
	path := name
	for name != "" {
		i = next(i + len(name))
		if i >= len(source) || source[i] != '.' {
			break
		}
		i = next(i + 1)
		name = word(i)
		path += "." + name
	}
	if i >= len(source) || i > offset {
		return ""
	}
	if source[i] == '{' {
		return ""
	}
	if source[i] == '(' && strings.EqualFold(path, "System.runAs") {
		return ""
	}
	if name = word(i); name != "" {
		return name
	}
	end := i + 1
	if strings.IndexByte("+-*/&|^<>=!", source[i]) >= 0 {
		for end < len(source) && source[end] == '=' {
			end++
		}
	}
	return source[i:end]
}
