package soql

import (
	"slices"
	"strings"
	"time"
)

// A bind of an inline query is a whole Apex expression without parentheses
// around it. It ends before the first word or sign that cannot go on with the
// expression, such as AND, ORDER, LIMIT, a comma or a closing parenthesis. The
// scanner here finds that end only: the Apex compiler applies the precedence.
//
// A dynamic query has no such binds. The query lexer does not know them, so it
// reads every dynamic query as it always did, and an inline query reaches it in
// a lowered form with parentheses around these binds.
//
// NATIVE a_mul a_muld a_mulr a_div a_muland a_mullim a_add a_sub a_shr s_bindshift s_bindand internal/apextest/testdata/conformance/soql_bind_operands/org.tsv anonymous and saved 50.0, 62.0, 67.0, 68.0

// inlineBindOperators lists the binary operators, a longer one before its prefix.
var inlineBindOperators = []string{
	"===", "!==", ">>>", "<<", ">>", "&&", "||", "??", "==", "!=", "<>", "<=", ">=",
	"+", "-", "*", "/", "&", "|", "^", "<", ">",
}

// inlineBindOperator returns the binary operator at the offset, or "".
func inlineBindOperator(text string, at int) string {
	rest := text[min(at, len(text)):]
	if strings.HasPrefix(rest, "++") || strings.HasPrefix(rest, "--") {
		return ""
	}
	for _, operator := range inlineBindOperators {
		if strings.HasPrefix(rest, operator) {
			return operator
		}
	}
	return ""
}

// spacedOperatorEnd extends < and > at an offset over the signs after a space
// that Salesforce reads as one operator with them, as in > = and > >.
//
// NATIVE a_gtsp a_ltsp a_shrsp s_gtsp s_ltsp s_shrsp internal/apextest/testdata/conformance/soql_bind_operands/org.tsv anonymous and saved 50.0, 62.0, 67.0, 68.0
func spacedOperatorEnd(text string, at, end int) int {
	if text[at] != '<' && text[at] != '>' || strings.HasSuffix(text[at:end], "=") {
		return end
	}
	next := skipInlineBindSpace(text, end)
	switch {
	case next >= len(text):
		return end
	case text[next] == '=' && end == at+1:
		return next + 1
	case text[next] == '>' && text[at] == '>' && strings.Count(text[at:end], ">") < 3:
		return spacedOperatorEnd(text, at, next+1)
	}
	return end
}

// JoinSpacedOperators writes these operators without the space, for the Apex
// compiler, and keeps the length of the bind.
func JoinSpacedOperators(bind string) string {
	if !strings.ContainsAny(bind, "<>") {
		return bind
	}
	out := []byte(bind)
	for i := 0; i < len(bind); i++ {
		switch bind[i] {
		case '\'':
			end, ok := inlineBindString(bind, i)
			if !ok {
				return bind
			}
			i = end - 1
		case '<', '>':
			end := spacedOperatorEnd(bind, i, i+1)
			joined := strings.Join(strings.Fields(bind[i:end]), "")
			copy(out[i:end], strings.Repeat(" ", end-i-len(joined))+joined)
			i = end - 1
		}
	}
	return string(out)
}

func skipInlineBindSpace(text string, at int) int {
	for at < len(text) && strings.IndexByte(" \t\r\n", text[at]) >= 0 {
		at++
	}
	return at
}

// inlineBindScanner reads Apex expressions of a text without comments. It sets
// wide when it meets a form outside parentheses that the query lexer does not
// take. An operator without an operand belongs to the bind too: the Apex
// compiler refuses it.
type inlineBindScanner struct {
	text string
	wide bool
	// fault is the native text for an operator without an operand.
	fault string
}

// inlineBindReserved lists the words of a query that no Apex variable can have
// as its name.
var inlineBindReserved = []string{"and", "or", "not", "in", "like", "limit", "group", "having"}

// expression returns the end of the expression at an offset.
func (s *inlineBindScanner) expression(start int) (int, bool) {
	end, ok := s.operand(start)
	if !ok {
		return start, false
	}
	for {
		at := skipInlineBindSpace(s.text, end)
		if operator := inlineBindOperator(s.text, at); operator != "" {
			next := skipInlineBindSpace(s.text, spacedOperatorEnd(s.text, at, at+len(operator)))
			operand, ok := s.operand(next)
			if !ok || slices.Contains(inlineBindReserved, strings.ToLower(inlineBindWord(s.text, next))) {
				s.wide, s.fault = true, unexpectedInlineToken(s.text, next)
				return at + len(operator), true
			}
			s.wide = s.wide || operator != "+" && operator != "-"
			end = operand
			continue
		}
		if word := inlineBindWord(s.text, at); strings.EqualFold(word, "instanceof") {
			typeEnd, ok := inlineBindTypeEnd(s.text, skipInlineBindSpace(s.text, at+len(word)))
			if !ok {
				return end, true
			}
			s.wide, end = true, typeEnd
			continue
		}
		if at < len(s.text) && s.text[at] == '?' {
			whole, ok := s.conditional(at)
			if !ok {
				return end, true
			}
			return whole, true
		}
		return end, true
	}
}

// conditional returns the end of the two values after a question mark.
func (s *inlineBindScanner) conditional(question int) (int, bool) {
	end, ok := s.expression(skipInlineBindSpace(s.text, question+1))
	if !ok {
		return question, false
	}
	colon := skipInlineBindSpace(s.text, end)
	if colon >= len(s.text) || s.text[colon] != ':' {
		return question, false
	}
	return s.expression(skipInlineBindSpace(s.text, colon+1))
}

// operand returns the end of one operand with its signs, its cast and its
// members, calls and indexes.
func (s *inlineBindScanner) operand(start int) (int, bool) {
	text, at := s.text, start
	for at < len(text) && (text[at] == '!' || text[at] == '-' || text[at] == '+') {
		s.wide = s.wide || text[at] == '+'
		at = skipInlineBindSpace(text, at+1)
	}
	if at >= len(text) {
		return start, false
	}
	end, literal := at, false
	switch ch := text[at]; {
	case ch == '(':
		if closed, ok := inlineBindCast(text, at); ok {
			if operand, ok := s.operand(skipInlineBindSpace(text, closed)); ok {
				return operand, true
			}
		}
		closed, ok := inlineBindBalanced(text, at)
		if !ok {
			return start, false
		}
		if _, cast := scanSOQLCastBind(text, at); cast {
			s.wide = true // The query lexer takes (n < 3) AND for a cast.
		}
		end = closed
	case ch == '\'':
		closed, ok := inlineBindString(text, at)
		if !ok {
			return start, false
		}
		end = closed
	case ch == '[':
		return inlineBindBalanced(text, at)
	case ch >= '0' && ch <= '9':
		for end < len(text) && (soqlBindIdentifierPart(text[end]) || text[end] == '.') {
			end++
		}
		return end, true
	case soqlBindIdentifierStart(ch):
		word := inlineBindWord(text, at)
		end = at + len(word)
		if strings.EqualFold(word, "new") {
			typeEnd, ok := inlineBindTypeEnd(text, skipInlineBindSpace(text, end))
			if !ok {
				return start, false
			}
			end = typeEnd
			for next := skipInlineBindSpace(text, end); next < len(text) && strings.IndexByte("([{", text[next]) >= 0; next = skipInlineBindSpace(text, end) {
				literal = literal || text[next] == '{'
				if end, ok = inlineBindBalanced(text, next); !ok {
					return start, false
				}
			}
		}
	default:
		return start, false
	}
	constructed := end
	for {
		// The query lexer ends a collection at its closing brace.
		s.wide = s.wide || literal && end > constructed
		at := skipInlineBindSpace(text, end)
		switch {
		case at < len(text) && (text[at] == '(' || text[at] == '['):
			closed, ok := inlineBindBalanced(text, at)
			if !ok {
				return end, true
			}
			end = closed
		case strings.HasPrefix(text[at:], "++"), strings.HasPrefix(text[at:], "--"):
			s.wide, end = true, at+2
		case strings.HasPrefix(text[at:], "."), strings.HasPrefix(text[at:], "?."):
			member := skipInlineBindSpace(text, at+1+strings.IndexByte(text[at:], '.'))
			word := inlineBindWord(text, member)
			if word == "" {
				return end, true
			}
			end = member + len(word)
		default:
			return end, true
		}
	}
}

func inlineBindWord(text string, at int) string {
	end := at
	if end < len(text) && soqlBindIdentifierStart(text[end]) {
		for end < len(text) && soqlBindIdentifierPart(text[end]) {
			end++
		}
	}
	return text[at:end]
}

// inlineBindTypeEnd returns the end of a type name with its type arguments. The
// brackets of an array are left to the caller.
func inlineBindTypeEnd(text string, start int) (int, bool) {
	end := start
	for {
		word := inlineBindWord(text, end)
		if word == "" {
			return start, false
		}
		end += len(word)
		at := skipInlineBindSpace(text, end)
		if at < len(text) && text[at] == '.' {
			end = skipInlineBindSpace(text, at+1)
			continue
		}
		if at >= len(text) || text[at] != '<' {
			return end, true
		}
		for depth := 0; at < len(text); at++ {
			switch ch := text[at]; {
			case ch == '<':
				depth++
			case ch == '>':
				if depth--; depth == 0 {
					return at + 1, true
				}
			case !soqlBindIdentifierPart(ch) && strings.IndexByte("., \t\r\n[]", ch) < 0:
				return start, false
			}
		}
		return start, false
	}
}

// inlineBindCast returns the end of parentheses that hold a type name only.
func inlineBindCast(text string, start int) (int, bool) {
	end, ok := inlineBindTypeEnd(text, skipInlineBindSpace(text, start+1))
	if !ok {
		return start, false
	}
	for end = skipInlineBindSpace(text, end); end < len(text) && (text[end] == '[' || text[end] == ']'); {
		end = skipInlineBindSpace(text, end+1)
	}
	return end + 1, end < len(text) && text[end] == ')'
}

func inlineBindString(text string, start int) (int, bool) {
	for i := start + 1; i < len(text); i++ {
		switch text[i] {
		case '\\':
			i++
		case '\'':
			if i+1 < len(text) && text[i+1] == '\'' {
				i++
				continue
			}
			return i + 1, true
		}
	}
	return start, false
}

func inlineBindBalanced(text string, start int) (int, bool) {
	var open []byte
	for i := start; i < len(text); i++ {
		switch ch := text[i]; ch {
		case '\'':
			end, ok := inlineBindString(text, i)
			if !ok {
				return start, false
			}
			i = end - 1
		case '(', '[', '{':
			open = append(open, ch)
		case ')', ']', '}':
			if strings.IndexByte("([{", open[len(open)-1]) != strings.IndexByte(")]}", ch) {
				return start, false
			}
			if open = open[:len(open)-1]; len(open) == 0 {
				return i + 1, true
			}
		}
	}
	return start, false
}

// maskInlineComments blanks the comments of a query and keeps its offsets.
func maskInlineComments(text string) string {
	if !strings.Contains(text, "//") && !strings.Contains(text, "/*") {
		return text
	}
	out := []byte(text)
	for i := 0; i < len(text); i++ {
		end := i
		switch {
		case text[i] == '\'':
			if closed, ok := inlineBindString(text, i); ok {
				i = closed - 1
			}
			continue
		case strings.HasPrefix(text[i:], "//"):
			if end = strings.IndexAny(text[i:], "\r\n"); end < 0 {
				end = len(text) - i
			}
		case strings.HasPrefix(text[i:], "/*"):
			if end = strings.Index(text[i+2:], "*/"); end < 0 {
				return string(out) // The lexer reports it.
			}
			end += 4
		default:
			continue
		}
		for j := i; j < i+end; j++ {
			if out[j] != '\r' && out[j] != '\n' {
				out[j] = ' '
			}
		}
		i += end - 1
	}
	return string(out)
}

// inlineBind is a bind that the query lexer cannot read without parentheses.
type inlineBind struct{ colon, start, end int }

// literalColon reports a colon of a literal: one in a time, such as those of
// 2020-01-01T00:00:00.000+01:00, or one after the name of a date literal.
func literalColon(text string, colon int) bool {
	end := colon
	for end > 0 && strings.IndexByte(" \t\r\n", text[end-1]) >= 0 {
		end--
	}
	start := end
	for start > 0 && (soqlBindIdentifierPart(text[start-1]) || text[start-1] == '.') {
		start--
	}
	return start < end && (text[start] >= '0' && text[start] <= '9' || hasNumberedDateLiteralPrefix(text[start:end]))
}

// wideInlineBinds finds these binds in a query without comments.
func wideInlineBinds(text string) []inlineBind {
	var binds []inlineBind
	for i := 0; i < len(text); i++ {
		switch ch := text[i]; {
		case ch == '\'':
			end, ok := inlineBindString(text, i)
			if !ok {
				return binds
			}
			i = end - 1
		case ch == ':':
			start := skipInlineBindSpace(text, i+1)
			if literalColon(text, i) {
				continue
			}
			scanner := inlineBindScanner{text: text}
			end, ok := scanner.expression(start)
			if !ok {
				continue
			}
			if scanner.wide || startsWithLiteral(text[start:end]) {
				binds = append(binds, inlineBind{i, start, end})
			}
			i = end - 1
		}
	}
	return binds
}

// startsWithLiteral reports an operator after a number or a string.
func startsWithLiteral(bind string) bool {
	return strings.IndexByte("'0123456789", bind[0]) >= 0 && SearchBindExpression(bind)
}

// lowerInlineBinds puts these binds in parentheses and returns them. A
// comparison gets two pairs: the lexer takes (n < i) for a cast.
func lowerInlineBinds(query string) (string, []inlineBind) {
	binds := wideInlineBinds(query)
	if len(binds) == 0 {
		return query, nil
	}
	var out strings.Builder
	copied := 0
	for _, bind := range binds {
		out.WriteString(query[copied:bind.start])
		out.WriteString("((" + JoinSpacedOperators(query[bind.start:bind.end]) + "))")
		copied = bind.end
	}
	out.WriteString(query[copied:])
	return out.String(), binds
}

// LowerInlineBinds gives an inline query the form that the query parser reads:
// :i * 2 becomes :((i * 2)).
func LowerInlineBinds(query string) string {
	if !strings.Contains(query, ":") {
		return query
	}
	lowered, _ := lowerInlineBinds(maskInlineComments(query))
	return lowered
}

// LoweredBindEnd returns the end of a bind in this form at the start of a text.
func LoweredBindEnd(text string) (int, bool) {
	if !strings.HasPrefix(text, "((") {
		return 0, false
	}
	scanner := inlineBindScanner{text: text}
	end, ok := scanner.expression(0)
	return end, ok && scanner.fault == ""
}

// lexInline reads an inline query with the query lexer and gives its tokens the
// text and the offsets that they have in the query.
func lexInline(query string) ([]token, error) {
	lowered, binds := lowerInlineBinds(maskInlineComments(query))
	tokens, err := lex(lowered)
	if err != nil || len(binds) == 0 {
		return tokens, err
	}
	const added = len("(())")
	passed := 0
	for i := range tokens {
		at := tokens[i].offset - passed*added
		if passed < len(binds) && at == binds[passed].colon {
			bind := binds[passed]
			tokens[i].text = ":" + query[bind.start:bind.end]
			passed++
		}
		tokens[i].offset = at
	}
	return tokens, nil
}

// ParseInline parses an inline query, whose binds are Apex expressions.
func ParseInline(query string) (Query, error) {
	if LowerInlineBinds(query) == query {
		return Parse(query)
	}
	tokens, err := lexInline(query)
	if err != nil {
		return Query{}, err
	}
	p := parser{tokens: tokens, now: dateLiteralNow(time.Now(), "UTC"), fiscalYearStartMonth: 1, dateLiteralTimeZoneID: "UTC"}
	parsed, err := p.parseQuery()
	if err != nil {
		return Query{}, err
	}
	parsed.TimeZoneID = "UTC"
	return parsed, nil
}

// InlineBindColumns is BindColumns for an inline query.
func InlineBindColumns(query string) (map[int]BindColumn, error) {
	tokens, err := lexInline(query)
	if err != nil {
		return nil, err
	}
	return bindColumnsOf(tokens)
}

// InlineBindExpressions returns the binds of an inline query with their text and
// the offset of their colon.
func InlineBindExpressions(query string) ([]BindExpression, error) {
	tokens, err := lexInline(query)
	if err != nil {
		return nil, err
	}
	return bindExpressionsOf(tokens, func(first byte) bool {
		return soqlBindIdentifierStart(first) || first >= '0' && first <= '9' || slices.Contains([]byte("(!-+"), first)
	}), nil
}

// ScanSearchBind returns the end of the expression after FIND: in an inline
// search that has a binary operator or starts with a parenthesis. A name in
// parentheses reads as a cast of the word after it, which Salesforce refuses.
//
// NATIVE a_soslexp a_soslplus a_soslpp a_soslq a_soslter a_soslterp s_soslexp s_soslplus internal/apextest/testdata/conformance/soql_bind_operands/org.tsv anonymous 50.0, 62.0, 67.0, 68.0, saved 50.0, 62.0, 68.0
// NATIVE inline_paren_name internal/apextest/testdata/conformance/soql_quoted_numeric_binds/org.tsv anonymous 50.0-68.0
func ScanSearchBind(text string, start int) (int, bool) {
	if start < len(text) && text[start] == '(' {
		if _, cast := inlineBindCast(text, start); cast {
			return start, false
		}
	}
	scanner := inlineBindScanner{text: text}
	end, ok := scanner.expression(start)
	return end, ok && SearchBindExpression(text[start:end])
}

// ScanClauseBind returns the end of a bind with a binary operator after FIND and
// its search expression. The lowered form starts with two parentheses.
//
// NATIVE a_where a_wheremul s_where s_wheremul internal/apextest/testdata/conformance/soql_bind_operands/org.tsv anonymous and saved 50.0, 62.0, 67.0, 68.0
func ScanClauseBind(text string, start int) (int, bool) {
	scanner := inlineBindScanner{text: text}
	end, ok := scanner.expression(start)
	if !ok || scanner.fault != "" || literalColon(text, strings.LastIndexByte(text[:start], ':')) {
		return start, false
	}
	return end, strings.HasPrefix(text[start:], "((") || text[start] != '(' && SearchBindExpression(text[start:end])
}

// searchBindRange returns the bind after FIND with the comments after it.
func searchBindRange(query string) (start, end int, ok bool) {
	colon := strings.IndexByte(query, ':')
	if colon < 0 || !strings.EqualFold(strings.TrimSpace(query[:colon]), "FIND") {
		return 0, 0, false
	}
	masked := maskInlineComments(query)
	scanner := inlineBindScanner{text: masked}
	start = skipInlineBindSpace(query, colon+1)
	if end, ok = scanner.expression(start); !ok {
		return 0, 0, false
	}
	for end < len(query) && skipInlineBindSpace(masked[:end+1], end) > end {
		end++
	}
	return start, end, true
}

// MaskSearchBindComments blanks the comments of the bind after FIND.
//
// NATIVE s_soslcmt s_soslcmtin s_soslcmtln s_soslcmtp internal/apextest/testdata/conformance/soql_bind_operands/org.tsv saved 50.0, 62.0, 67.0, 68.0
func MaskSearchBindComments(query string) string {
	_, end, ok := searchBindRange(query)
	if !ok {
		return query
	}
	return maskInlineComments(query)[:end] + query[end:]
}

// SearchBindProblem returns the native text for a safe navigation in a search
// bind, which only a SOQL bind can have, and in anonymous Apex for a comment.
//
// NATIVE a_soslsafe a_soslcmt a_soslpsafe a_soslcmtin a_soslcmtln a_soslcmtp a_soslsafep internal/apextest/testdata/conformance/soql_bind_operands/org.tsv anonymous and saved 50.0, 62.0, 67.0, 68.0
func SearchBindProblem(query string, anonymous bool) string {
	start, end, _ := searchBindRange(query)
	for i := start; i < end; i++ {
		switch rest := query[i:]; {
		case query[i] == '\'':
			closed, ok := inlineBindString(query, i)
			if !ok {
				return ""
			}
			i = closed - 1
		case strings.HasPrefix(rest, "/*") || strings.HasPrefix(rest, "//"):
			if anonymous {
				return "unexpected token: '" + query[i+1:i+2] + "'"
			}
			query = maskInlineComments(query)
		case strings.HasPrefix(rest, "?."):
			return "unexpected token: '.'"
		}
	}
	return ""
}

func unexpectedInlineToken(text string, at int) string {
	if at >= len(text) {
		return "Unexpected token ']'."
	}
	token := inlineBindWord(text, at)
	if token == "" {
		if token = inlineBindOperator(text, at); token == "" {
			token = text[at : at+1]
		}
	}
	return "Unexpected token '" + token + "'."
}

// BindSyntaxMessage returns the text that a saved class gets for a bind that is
// not an Apex expression. The compiler names the token it did not expect.
//
// NATIVE s_soqlbad s_soqlbad2 s_soqlbad3 s_soqlbad4 s_soslbad s_soslbad2 s_eqgap s_andgap internal/apextest/testdata/conformance/soql_bind_operands/org.tsv saved 50.0, 62.0, 67.0, 68.0
func BindSyntaxMessage(query string, start int) string {
	masked := maskInlineComments(query)
	start = skipInlineBindSpace(masked, start)
	if fault := bindFault(masked, start); fault != "" {
		return fault
	}
	scanner := inlineBindScanner{text: masked}
	end, ok := scanner.expression(start)
	if !ok {
		end = start
	}
	return unexpectedInlineToken(masked, skipInlineBindSpace(masked, end))
}

// SearchBindFault is BindSyntaxMessage for the bind after FIND of a search that
// the Apex parser refuses, or "" when it finds no fault there.
func SearchBindFault(query string) string {
	start, _, ok := searchBindRange(query)
	if !ok {
		return ""
	}
	return bindFault(maskInlineComments(query), start)
}

func bindFault(masked string, start int) string {
	if start < len(masked) && masked[start] == '(' {
		if closed, ok := inlineBindBalanced(masked, start); ok {
			inner := inlineBindScanner{text: masked[:closed]}
			from := skipInlineBindSpace(masked, start+1)
			end, ok := inner.expression(from)
			if !ok {
				return unexpectedInlineToken(masked, from)
			}
			if inner.fault != "" {
				return inner.fault
			}
			if at := skipInlineBindSpace(masked, end); at != closed-1 {
				if word := inlineBindWord(masked, at); word != "" {
					return "Extra ')', at '" + word + "'."
				}
				return unexpectedInlineToken(masked, at)
			}
		}
	}
	scanner := inlineBindScanner{text: masked}
	scanner.expression(start)
	return scanner.fault
}

// BindFollowedBySign reports a sign after a bind that no query can have there,
// such as the first one of :i = = 1.
func BindFollowedBySign(query string, start int) bool {
	masked := maskInlineComments(query)
	scanner := inlineBindScanner{text: masked}
	end, ok := scanner.expression(skipInlineBindSpace(masked, start))
	at := skipInlineBindSpace(masked, end)
	return ok && at < len(masked) && strings.IndexByte("=!&|^*/%<>+-", masked[at]) >= 0
}

// SearchBindExpression reports a search bind of the forms ScanSearchBind takes.
func SearchBindExpression(operand string) bool {
	if strings.HasPrefix(operand, "(") {
		return true
	}
	scanner := inlineBindScanner{text: operand}
	first, ok := scanner.operand(0)
	return ok && first < len(strings.TrimSpace(operand))
}
