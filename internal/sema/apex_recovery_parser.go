package sema

import (
	"regexp"
	"strings"
)

// The native Apex compiler parses with an ANTLR 3 recursive descent parser and
// reports what that parser's error recovery does. apexRecoveryParser follows
// the same three rules over the tokens of one statement:
//
//   - A failed match looks one token ahead. If the wanted token is next, the
//     current token is dropped ("Extra 'X', at 'T'."). Otherwise, if the current
//     token may follow the wanted one, the wanted token is assumed ("Missing
//     'X' at 'T'"). Otherwise the rule fails ("Expecting 'X' but was: 'T'").
//   - A failed rule skips to a token that can follow any rule still open, and
//     the rule that called it continues from there.
//   - After a problem nothing is reported until a token matches again.
//
// It covers SOQL clauses and the statements that hold a query. Input outside
// that grammar sets unsupported, and the caller then ignores the result.
//
// NATIVE soql_semi_join_clause internal/apextest/testdata/conformance/soql_semi_join_clause/deploy.tsv deploy 50.0, 62.0, 68.0

type apexRecoveryToken struct {
	kind       string // upper-case keyword or operator, "IDENT", "LITERAL" or "DATE"
	text       string
	start, end int
	soft       bool // a keyword the grammar also accepts as a name
}

var apexRecoveryLexer = regexp.MustCompile(`(?s)^(?:` +
	`(\s+|/\*.*?\*/|//[^\r\n]*)` + // 1 trivia
	`|('(?:\\.|[^'\\])*')` + // 2 string
	`|(\d{4}-\d\d-\d\d(?:T[0-9:.]+(?:Z|[+-]\d\d:?\d\d)?)?)` + // 3 date
	`|(\d+(?:\.\d+)?[lLdD]?)` + // 4 number
	`|([A-Za-z_][A-Za-z0-9_]*)` + // 5 word
	`|(===|!==|==|!=|<>|<=|>=|=>|&&|\|\||\+\+|--|\+=|-=|\*=|/=|\?\.|\?\?|.))`) // 6 operator

var apexRecoverySoft = recoverySet("ORDER", "GROUP", "ALL", "ROWS", "OFFSET", "WITH", "VIEW", "REFERENCE")

var apexRecoveryReserved = recoverySet(
	"SELECT", "FROM", "WHERE", "HAVING", "BY", "LIMIT", "AND", "OR", "NOT", "IN", "LIKE", "ASC", "DESC", "NULLS",
	"FOR", "IF", "ELSE", "WHILE", "DO", "RETURN", "THROW", "TRY", "CATCH", "FINALLY", "BREAK", "CONTINUE", "SWITCH",
	"INSERT", "UPDATE", "UPSERT", "DELETE", "UNDELETE", "MERGE", "NEW", "THIS", "SUPER", "INSTANCEOF", "FINAL",
	"CLASS", "INTERFACE", "ENUM", "STATIC", "PUBLIC", "PRIVATE", "PROTECTED", "GLOBAL")

func apexRecoveryTokens(source string) []apexRecoveryToken {
	var tokens []apexRecoveryToken
	for at := 0; at < len(source); {
		m := apexRecoveryLexer.FindStringSubmatchIndex(source[at:])
		if m == nil {
			return tokens
		}
		end := at + m[1]
		if m[2] < 0 {
			token := apexRecoveryToken{text: source[at:end], start: at, end: end}
			switch word := strings.ToUpper(token.text); {
			case m[4] >= 0 || m[8] >= 0:
				token.kind = "LITERAL"
			case m[6] >= 0:
				token.kind = "DATE"
			case m[10] < 0:
				token.kind = word
			case word == "NULL" || word == "TRUE" || word == "FALSE":
				token.kind = "LITERAL"
			case apexRecoveryReserved[word]:
				token.kind = word
			case apexRecoverySoft[word]:
				token.kind, token.soft = word, true
			default:
				token.kind = "IDENT"
			}
			tokens = append(tokens, token)
		}
		at = end
	}
	return tokens
}

type recoveryTokenSet map[string]bool

func recoverySet(kinds ...string) recoveryTokenSet {
	set := make(recoveryTokenSet, len(kinds))
	for _, kind := range kinds {
		set[kind] = true
	}
	return set
}

func recoveryUnion(sets ...recoveryTokenSet) recoveryTokenSet {
	out := make(recoveryTokenSet)
	for _, set := range sets {
		for kind := range set {
			out[kind] = true
		}
	}
	return out
}

// recoveryName is an identifier or a soft keyword. recoveryRuleEnd marks a
// position where the current rule may end, so its caller's set applies too.
const (
	recoveryName    = "name"
	recoveryRuleEnd = "end of rule"
)

func (s recoveryTokenSet) has(token apexRecoveryToken) bool {
	return s[token.kind] || s[recoveryName] && token.isName()
}

func (t apexRecoveryToken) isName() bool { return t.kind == "IDENT" || t.soft }

var (
	recoveryEnd        = recoverySet(recoveryRuleEnd)
	recoveryExpression = recoverySet(recoveryName, "LITERAL", "(", "[", "NEW", "THIS", "SUPER", "+", "-", "!", "++", "--")
	recoveryStatement  = recoveryUnion(recoveryExpression, recoverySet("{", "FOR", "IF", "WHILE", "DO", "RETURN", "THROW", "TRY",
		"BREAK", "CONTINUE", "SWITCH", "FINAL", "INSERT", "UPDATE", "UPSERT", "DELETE", "UNDELETE", "MERGE"))
	recoveryAssignment = recoverySet("=", "+=", "-=", "*=", "/=")
	recoveryBinary     = recoverySet("==", "!=", "===", "!==", "<>", "<", ">", "<=", ">=", "&&", "||", "+", "-", "*", "/", "&", "|", "^", "??")
	recoveryOperators  = recoveryUnion(recoveryAssignment, recoveryBinary, recoverySet(".", "?.", "[", "?", "++", "--", "INSTANCEOF", recoveryRuleEnd))

	// Native finds no statement at all when one of these follows an expression.
	recoveryNotAfterStatement = recoverySet("BY", "LIKE", "ASC", "DESC", "NULLS", "HAVING", "WHERE", "FROM", "NOT")
)

type apexRecoveryProblem struct {
	message    string
	start, end int
}

// apexRecoveryNode is what survives of an expression. A rule that fails leaves
// nil where its value would be.
type apexRecoveryNode struct {
	kind  string // "name", "literal", "query", "assign", "operator" or "other"
	token apexRecoveryToken
	path  []apexRecoveryToken // the dotted parts of a name
	kids  []*apexRecoveryNode
}

type apexRecoveredStatement struct {
	start  int
	kind   string // "expression", "declaration", "return", "throw" or "other"
	values []*apexRecoveryNode
	failed bool
	broken bool // the parser reports a problem inside the statement
	ends   bool // the statement after it is never reached
	lost   bool // no path reaches the statement
}

type apexRecoveryEdit struct {
	offset int // the token to put ')' before, or the token to drop
	insert bool
}

// apexRecoveredQuery describes the query literal the parser was started for.
type apexRecoveredQuery struct {
	found         bool
	failed        bool
	clauseInSemi  bool // the first problem is the end of a semi-join subquery
	childGrouping bool
	childOffset   bool
	rootLimit     bool
	semiWith      bool   // a semi-join subquery has a WITH clause
	semiCategory  string // the object of a semi-join with a data category
	edits         []apexRecoveryEdit
}

type apexRecoveryFailure struct{}

type apexRecoveryStop struct{ unsupported bool }

type apexRecoveryParser struct {
	tokens     []apexRecoveryToken
	at, end    int
	other      int // where to start when the branches before cannot be read
	follow     []recoveryTokenSet
	recovering bool
	lastError  int

	problems   []apexRecoveryProblem
	statements []apexRecoveredStatement

	target  int // source offset of the query literal's '['
	query   apexRecoveredQuery
	inQuery bool
}

func (p *apexRecoveryParser) current() apexRecoveryToken {
	if p.at >= p.end || p.at >= len(p.tokens) {
		panic(apexRecoveryStop{})
	}
	return p.tokens[p.at]
}

func (p *apexRecoveryParser) ahead(n int) apexRecoveryToken {
	if p.at+n < len(p.tokens) {
		return p.tokens[p.at+n]
	}
	return apexRecoveryToken{}
}

func (p *apexRecoveryParser) is(kinds ...string) bool {
	kind := p.current().kind
	for _, want := range kinds {
		if kind == want {
			return true
		}
	}
	return false
}

func (p *apexRecoveryParser) unsupported() { panic(apexRecoveryStop{unsupported: true}) }

func (p *apexRecoveryParser) take() apexRecoveryToken {
	token := p.current()
	p.at++
	p.recovering = false
	return token
}

func (p *apexRecoveryParser) report(message string, token apexRecoveryToken) {
	if !p.recovering {
		p.problems = append(p.problems, apexRecoveryProblem{message, token.start, token.end})
	}
	p.recovering = true
}

func (p *apexRecoveryParser) fail() {
	p.failQuery()
	panic(apexRecoveryFailure{})
}

func (p *apexRecoveryParser) unexpected(token apexRecoveryToken) {
	p.report("Unexpected token '"+token.text+"'.", token)
	p.fail()
}

// match takes one token of the wanted kind. follow holds the tokens that can
// come after it in the same rule.
func (p *apexRecoveryParser) match(kind string, follow recoveryTokenSet) apexRecoveryToken {
	token := p.current()
	accepts := func(t apexRecoveryToken) bool {
		return t.kind == kind || kind == recoveryName && t.isName()
	}
	if accepts(token) {
		return p.take()
	}
	name := kind
	if kind == recoveryName || kind == "IDENT" {
		name = "IDENTIFIER"
	}
	if next := p.ahead(1); accepts(next) {
		p.report("Extra '"+name+"', at '"+token.text+"'.", token)
		p.edit(apexRecoveryEdit{offset: token.start})
		p.at += 2
		return next
	}
	if p.canFollow(follow, token) {
		p.report("Missing '"+name+"' at '"+token.text+"'", token)
		if kind == ")" {
			p.edit(apexRecoveryEdit{offset: token.start, insert: true})
		} else {
			p.failQuery()
		}
		return apexRecoveryToken{}
	}
	p.report("Expecting '"+name+"' but was: '"+token.text+"'", token)
	p.fail()
	return apexRecoveryToken{}
}

func (p *apexRecoveryParser) edit(edit apexRecoveryEdit) {
	if p.inQuery {
		p.query.edits = append(p.query.edits, edit)
	}
}

func (p *apexRecoveryParser) failQuery() {
	if p.inQuery {
		p.query.failed = true
	}
}

func (p *apexRecoveryParser) canFollow(follow recoveryTokenSet, token apexRecoveryToken) bool {
	if follow.has(token) {
		return true
	}
	for i := len(p.follow) - 1; i >= 0 && follow[recoveryRuleEnd]; i-- {
		follow = p.follow[i]
		if follow.has(token) {
			return true
		}
	}
	return false
}

// rule runs one grammar rule and recovers from its failure. follow holds the
// tokens that can come after the rule in its caller.
func (p *apexRecoveryParser) rule(follow recoveryTokenSet, body func()) (ok bool) {
	depth := len(p.follow)
	p.follow = append(p.follow, follow)
	defer func() {
		if caught := recover(); caught != nil {
			if _, failed := caught.(apexRecoveryFailure); !failed {
				panic(caught)
			}
			p.follow = p.follow[:depth+1]
			p.skip()
		}
		p.follow = p.follow[:depth]
	}()
	body()
	return true
}

func (p *apexRecoveryParser) skip() {
	if p.lastError == p.at {
		p.at++
	}
	p.lastError = p.at
	for {
		token := p.current()
		for _, set := range p.follow {
			if set.has(token) {
				return
			}
		}
		p.at++
	}
}

// runStatement runs the parser. When an earlier branch of the statement is
// outside the grammar, it starts again at the last branch.
func (p *apexRecoveryParser) runStatement(field bool) bool {
	again := *p
	if ok := p.run(field); p.other == 0 || ok && (len(p.problems) == 0 || p.problems[0].start >= p.tokens[p.other].start) {
		return ok
	}
	again.at = again.other
	*p = again
	return p.run(field)
}

// run parses statements until the end of the statement that holds the query.
func (p *apexRecoveryParser) run(field bool) (supported bool) {
	defer func() {
		if caught := recover(); caught != nil {
			stop, ok := caught.(apexRecoveryStop)
			if !ok {
				panic(caught)
			}
			supported = !stop.unsupported
		}
	}()
	p.lastError = -1
	if field {
		p.rule(recoverySet("}", recoveryName, "{", "STATIC", "PUBLIC", "PRIVATE", "PROTECTED", "GLOBAL", "FINAL", "CLASS", "INTERFACE", "ENUM"), func() {
			p.declarators(&apexRecoveredStatement{})
			p.match(";", recoveryEnd)
		})
		return true
	}
	p.statementList(func() bool { return p.at < p.end })
	return true
}

// statementList parses the statements of a block and returns whether one of
// them ends the block. Only the statement right after that one is lost.
func (p *apexRecoveryParser) statementList(more func() bool) (ends bool) {
	loop := recoveryUnion(recoveryStatement, recoverySet("}"))
	lost := false
	for more() {
		lost = p.statementAfter(loop, lost)
		ends = ends || lost
	}
	return ends
}

func (p *apexRecoveryParser) statement(follow recoveryTokenSet) (ends bool) {
	return p.statementAfter(follow, false)
}

func (p *apexRecoveryParser) statementAfter(follow recoveryTokenSet, lost bool) bool {
	statement := apexRecoveredStatement{start: p.current().start, kind: "other", lost: lost}
	defer func() { p.statements = append(p.statements, statement) }()
	statement.failed = true
	problems := len(p.problems)
	statement.failed = !p.rule(follow, func() { p.statementBody(&statement) })
	statement.broken = len(p.problems) > problems
	return statement.ends
}

// block parses a braced block and returns whether it ends its caller's list.
func (p *apexRecoveryParser) block() (ends bool) {
	p.match("{", recoveryUnion(recoveryStatement, recoverySet("}")))
	ends = p.statementList(func() bool { return !p.is("}") })
	p.match("}", recoveryEnd)
	return ends
}

func (p *apexRecoveryParser) statementBody(statement *apexRecoveredStatement) {
	token := p.current()
	semicolon := recoverySet(";")
	switch {
	case token.kind == "FOR":
		p.take()
		p.match("(", recoveryUnion(recoveryExpression, recoverySet("FINAL")))
		if name := p.declarationName(); name >= 0 {
			if p.tokens[name+1].kind == ":" {
				p.at = name + 1
				p.take()
				p.expression(recoverySet(")"))
				p.match(")", recoveryStatement)
				p.statement(recoveryEnd)
				return
			}
			p.at = name
			p.declarators(&apexRecoveredStatement{})
		} else if !p.is(";") {
			p.expression(semicolon)
		}
		p.match(";", recoveryUnion(recoveryExpression, semicolon))
		if !p.is(";") {
			p.expression(semicolon)
		}
		p.match(";", recoveryUnion(recoveryExpression, recoverySet(")")))
		if !p.is(")") {
			p.expression(recoverySet(")", ","))
			for p.is(",") {
				p.take()
				p.expression(recoverySet(")", ","))
			}
		}
		p.match(")", recoveryStatement)
		p.statement(recoveryEnd)
	case token.kind == "IF" || token.kind == "WHILE":
		p.take()
		p.match("(", recoveryExpression)
		p.expression(recoverySet(")"))
		p.match(")", recoveryStatement)
		if p.is(";") { // the end of do ... while
			p.take()
			return
		}
		ends := p.statement(recoverySet("ELSE", recoveryRuleEnd))
		if token.kind == "IF" && p.at < p.end && p.is("ELSE") {
			p.take()
			statement.ends = p.statement(recoveryEnd) && ends
		}
	case token.kind == "RETURN" || token.kind == "THROW":
		statement.kind = strings.ToLower(token.kind)
		statement.ends = true
		p.take()
		if !p.is(";") {
			statement.values = append(statement.values, p.expression(semicolon))
		}
		p.match(";", recoveryEnd)
	case recoverySet("INSERT", "UPDATE", "UPSERT", "DELETE", "UNDELETE", "MERGE")[token.kind]:
		p.take()
		if strings.EqualFold(p.current().text, "AS") && (strings.EqualFold(p.ahead(1).text, "USER") || strings.EqualFold(p.ahead(1).text, "SYSTEM")) {
			p.take()
			p.take()
		}
		p.expression(recoveryUnion(semicolon, recoverySet(recoveryName)))
		if (token.kind == "UPSERT" || token.kind == "MERGE") && !p.is(";") && recoveryExpression.has(p.current()) {
			p.expression(semicolon)
		}
		p.match(";", recoveryEnd)
	case token.kind == "{":
		statement.ends = p.block()
	case token.kind == "TRY":
		p.take()
		ends := p.block()
		for p.at < p.end && p.is("CATCH") {
			p.take()
			p.match("(", recoverySet(recoveryName))
			for !p.is(")") {
				p.take()
			}
			p.take()
			ends = p.block() && ends
		}
		if p.at < p.end && p.is("FINALLY") {
			p.take()
			p.block() // does not end the statement
		}
		statement.ends = ends
	case token.kind == "SWITCH" && strings.EqualFold(p.ahead(1).text, "ON"):
		// The query of a header is in the selector. The branches of an earlier
		// switch have no part in the recovery.
		p.take()
		p.take()
		p.expression(recoverySet("{"))
		p.match("{", recoveryEnd)
		p.unsupported()
	case token.kind == "SWITCH" || token.kind == "DO":
		p.unsupported()
	case token.kind == "BREAK" || token.kind == "CONTINUE":
		p.take()
		p.match(";", recoveryEnd)
	case !recoveryStatement.has(token):
		p.unexpected(token)
	default:
		if name := p.declarationName(); name >= 0 && p.tokens[name+1].kind != ":" {
			statement.kind = "declaration"
			p.at = name
			p.declarators(statement)
			p.match(";", recoveryEnd)
			return
		}
		statement.kind = "expression"
		statement.values = append(statement.values, p.expression(semicolon))
		if recoveryNotAfterStatement.has(p.current()) {
			p.unexpected(p.current())
		}
		p.match(";", recoveryEnd)
	}
}

func (p *apexRecoveryParser) declarators(statement *apexRecoveredStatement) {
	for {
		p.rule(recoverySet("=", ",", ";"), func() {
			token := p.current()
			if token.isName() {
				p.take()
				return
			}
			if token.kind == "(" && !p.recovering {
				p.report("Invalid character in identifier: "+token.text, token)
				p.recovering = false
			}
			p.unexpected(token)
		})
		if p.is("=") {
			p.take()
			statement.values = append(statement.values, p.expression(recoverySet(",", ";")))
		}
		if !p.is(",") {
			return
		}
		p.take()
	}
}

// declarationName returns the index of the declared name when the current
// tokens start a declaration, or -1.
func (p *apexRecoveryParser) declarationName() int {
	at := p.at
	if at < len(p.tokens) && p.tokens[at].kind == "FINAL" {
		at++
	}
	at = p.typeEnd(at)
	if at < 0 || at+1 >= len(p.tokens) || !p.tokens[at].isName() || !recoverySet("=", ";", ",", ":")[p.tokens[at+1].kind] {
		return -1
	}
	return at
}

// typeEnd returns the index after the type name at index at, or -1.
func (p *apexRecoveryParser) typeEnd(at int) int {
	kind := func() string {
		if at < len(p.tokens) {
			return p.tokens[at].kind
		}
		return ""
	}
	for {
		if at >= len(p.tokens) || !p.tokens[at].isName() {
			return -1
		}
		at++
		if kind() == "<" {
			for {
				if at = p.typeEnd(at + 1); at < 0 {
					return -1
				}
				if kind() != "," {
					break
				}
			}
			if kind() != ">" {
				return -1
			}
			at++
		}
		if kind() != "." {
			break
		}
		at++
	}
	for kind() == "[" && at+1 < len(p.tokens) && p.tokens[at+1].kind == "]" {
		at += 2
	}
	return at
}

func (p *apexRecoveryParser) expression(follow recoveryTokenSet) (node *apexRecoveryNode) {
	p.rule(follow, func() { node = p.assignment() })
	return node
}

func (p *apexRecoveryParser) assignment() *apexRecoveryNode {
	left := p.binary()
	if p.is("?") {
		p.take()
		kids := []*apexRecoveryNode{left, p.expression(recoverySet(":"))}
		p.match(":", recoveryExpression)
		return &apexRecoveryNode{kind: "other", kids: append(kids, p.expression(recoveryEnd))}
	}
	if recoveryAssignment.has(p.current()) {
		token := p.take()
		return &apexRecoveryNode{kind: "assign", token: token, kids: []*apexRecoveryNode{left, p.expression(recoveryEnd)}}
	}
	return left
}

func (p *apexRecoveryParser) binary() *apexRecoveryNode {
	left := p.unary()
	for {
		switch {
		case p.is("INSTANCEOF"):
			p.take()
			end := p.typeEnd(p.at)
			if end < 0 {
				p.unexpected(p.current())
			}
			p.at = end
			left = &apexRecoveryNode{kind: "other", kids: []*apexRecoveryNode{left}}
		case recoveryBinary.has(p.current()):
			token := p.take()
			for token.kind == ">" && p.is(">", ">=") { // >>, >>>
				p.take()
			}
			if token.kind == "<" && p.is("<") {
				p.take()
			}
			left = &apexRecoveryNode{kind: "operator", token: token, kids: []*apexRecoveryNode{left, p.unary()}}
		default:
			return left
		}
	}
}

func (p *apexRecoveryParser) unary() (node *apexRecoveryNode) {
	if p.is("+", "-", "!", "++", "--") {
		p.take()
		return &apexRecoveryNode{kind: "other", kids: []*apexRecoveryNode{p.unary()}}
	}
	if p.is("(") {
		if end := p.typeEnd(p.at + 1); end >= 0 && end+1 < len(p.tokens) && p.tokens[end].kind == ")" {
			if next := p.tokens[end+1]; next.isName() || recoverySet("LITERAL", "(", "[", "NEW", "THIS", "SUPER", "!")[next.kind] {
				p.at = end + 1
				return &apexRecoveryNode{kind: "other", kids: []*apexRecoveryNode{p.unary()}}
			}
		}
	}
	p.rule(recoveryOperators, func() { node = p.primary() })
	for {
		switch {
		case p.is(".", "?."):
			p.take()
			var part apexRecoveryToken
			if p.is("CLASS", "NEW", "THIS", "SUPER") || apexRecoveryReserved[p.current().kind] {
				part = p.take()
			} else {
				part = p.match(recoveryName, recoveryUnion(recoveryOperators, recoverySet("(")))
			}
			if node != nil && node.kind == "name" {
				node.path = append(node.path, part)
			} else {
				node = &apexRecoveryNode{kind: "other", kids: []*apexRecoveryNode{node}}
			}
		case p.is("(") && p.at > 0 && node != nil && (node.kind == "name" || p.tokens[p.at-1].kind != ")"):
			node = &apexRecoveryNode{kind: "other", kids: p.arguments()}
		case p.is("["):
			p.take()
			index := p.expression(recoverySet("]"))
			p.match("]", recoveryOperators)
			node = &apexRecoveryNode{kind: "other", kids: []*apexRecoveryNode{node, index}}
		case p.is("++", "--"):
			p.take()
			node = &apexRecoveryNode{kind: "other", kids: []*apexRecoveryNode{node}}
		default:
			return node
		}
	}
}

func (p *apexRecoveryParser) arguments() (values []*apexRecoveryNode) {
	p.rule(recoveryOperators, func() {
		p.take()
		if !p.is(")") {
			values = append(values, p.expression(recoverySet(",", ")")))
			for p.is(",") {
				p.take()
				values = append(values, p.expression(recoverySet(",", ")")))
			}
		}
		p.match(")", recoveryEnd)
	})
	return values
}

func (p *apexRecoveryParser) primary() *apexRecoveryNode {
	token := p.current()
	switch {
	case token.kind == "LITERAL":
		return &apexRecoveryNode{kind: "literal", token: p.take()}
	case token.isName():
		if p.ahead(1).kind == "<" || p.ahead(1).kind == "[" && p.ahead(2).kind == "]" {
			if end := p.typeEnd(p.at); end >= 0 && end < len(p.tokens) && p.tokens[end].kind == "." {
				p.at = end
				return &apexRecoveryNode{kind: "other"}
			}
		}
		p.take()
		return &apexRecoveryNode{kind: "name", token: token, path: []apexRecoveryToken{token}}
	case token.kind == "THIS" || token.kind == "SUPER":
		p.take()
		return &apexRecoveryNode{kind: "other", token: token}
	case token.kind == "(":
		p.take()
		node := p.expression(recoverySet(")"))
		p.match(")", recoveryEnd)
		return node
	case token.kind == "NEW":
		p.take()
		return p.creation()
	case token.kind == "[":
		return p.queryLiteral()
	}
	p.unexpected(token)
	return nil
}

func (p *apexRecoveryParser) creation() *apexRecoveryNode {
	end := p.typeEnd(p.at)
	if end < 0 {
		p.unsupported()
	}
	p.at = end
	switch {
	case p.is("("):
		p.arguments()
	case p.is("["):
		p.take()
		p.expression(recoverySet("]"))
		p.match("]", recoveryEnd)
	case p.is("{"):
		p.take()
		for !p.is("}") {
			p.expression(recoverySet(",", "}", "=>"))
			if p.is("=>") {
				p.take()
				p.expression(recoverySet(",", "}"))
			}
			if !p.is(",") {
				break
			}
			p.take()
		}
		p.match("}", recoveryEnd)
	default:
		p.unsupported()
	}
	return &apexRecoveryNode{kind: "other"}
}
