package sema

import (
	"regexp"
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/soql"
)

var semiJoinSubqueryStart = regexp.MustCompile(`(?i)\bIN\b[^()]*\(\s*(?:/[^()]*)?SELECT\b`)

// apexRecoveryState is what the queries of one file share.
type apexRecoveryState struct {
	tokens   []apexRecoveryToken
	reported int // end of the last statement whose problems are reported
}

// queryObjectHasDataCategories reports whether records of the object belong to
// data categories: knowledge articles and answers questions.
func queryObjectHasDataCategories(object string) bool {
	name := strings.ToLower(object)
	return name == "knowledgearticleversion" || name == "question" || strings.HasSuffix(name, "__kav")
}

// semiJoinClauseProblems reports a query whose semi-join subquery ends before
// a clause such as LIMIT. The problems include what the parser finds in the
// rest of the statement. When the parser still built a query, repaired is the
// query it built, with every character that stays at its written offset.
// ok is false when no semi-join subquery holds such a clause.
func (c querySemanticsChecker) semiJoinClauseProblems(facts *sourceFacts, recovery *apexRecoveryState, literal semaQueryLiteral, ctx queryTextContext, resolver *semaBindingResolver) (problems []diagnostic.Diagnostic, repaired string, ok bool) {
	if !c.savedApexClass || c.anonymousRoute || !semiJoinSubqueryStart.MatchString(literal.text) {
		return nil, "", false
	}
	source := facts.sourceText()
	if recovery.tokens == nil {
		recovery.tokens = apexRecoveryTokens(source)
	}
	// The statement of an earlier query is reported as a whole.
	reported := literal.openingBracket < recovery.reported
	parser, method, field, found := newApexRecoveryParser(source, recovery.tokens, literal.openingBracket)
	if !found || !parser.runStatement(field) || !parser.query.clauseInSemi && !reported && (len(parser.problems) > 0 || !parser.query.semiWith) {
		return nil, "", reported
	}
	add := func(message string, start, end int) {
		rng := ctx.locator.rangeFor(start, end)
		problems = append(problems, diagnostic.Diagnostic{Severity: diagnostic.Error, Code: "GLADESEMA_QUERY_PARSE", Message: message, NativeMessage: message, File: ctx.file, Range: &rng})
	}
	statements := parser.statements
	if reported {
		statements = nil
	} else {
		if len(parser.problems) > 0 {
			recovery.reported = recovery.tokens[parser.end-1].end
		}
		for _, problem := range parser.problems {
			add(problem.message, problem.start, problem.end)
		}
	}
	bindings := resolver.bindingsAt(literal.queryOffset)
	for _, statement := range statements {
		// The ordinary rules cover the statements before the query.
		if statement.lost && statement.start > literal.openingBracket {
			add("Unreachable statement", statement.start, statement.start+1)
			// It is the first unreachable statement of its list, so the written
			// statement after it is not named too (HeR17).
			if parser.end < len(recovery.tokens) {
				c.replaceStatementProblems(ctx.file, recovery.tokens[parser.end].start)
			}
		}
		if statement.kind == "throw" && statement.broken {
			c.replaceStatementProblems(ctx.file, statement.start)
		}
		if statement.kind == "return" && method != "" && (statement.failed || len(statement.values) == 1 && statement.values[0] == nil) {
			add("Missing return statement required return type: "+method, statement.start, statement.start+len("return"))
		}
		if statement.failed {
			continue
		}
		for _, value := range statement.values {
			c.recoveredExpressionProblems(value, statement.kind == "expression", bindings, add)
		}
	}
	if parser.query.failed {
		return problems, "", true
	}
	message := ""
	switch {
	case parser.query.semiCategory != "" && !queryObjectHasDataCategories(parser.query.semiCategory):
		message = "Invalid entity provided: " + parser.query.semiCategory + ". The provided entity is not categorizable, the WITH DATA CATEGORY is not supported."
	case parser.query.semiWith:
		message = "unexpected token: ')'"
	case parser.query.childGrouping:
		message = "only root queries support aggregate expressions"
	case parser.query.childOffset && !parser.query.rootLimit:
		message = soql.ChildOffsetMessage
	}
	if message != "" {
		add(message, literal.openingBracket, literal.openingBracket+1)
		return problems, "", true
	}
	text := []byte(literal.text)
	for _, edit := range parser.query.edits {
		at := edit.offset - literal.queryOffset
		if !edit.insert {
			text[at] = ' '
			continue
		}
		if at--; at < 0 || !isWhitespace(text[at]) {
			return problems, "", true
		}
		text[at] = ')'
	}
	return problems, string(text), true
}

// replaceStatementProblems drops the reachability and throw problems of the
// statement at offset: the parser's recovery already accounts for it.
func (c querySemanticsChecker) replaceStatementProblems(file string, offset int) {
	if c.recoveredStatements == nil {
		return
	}
	if c.recoveredStatements[file] == nil {
		c.recoveredStatements[file] = make(map[int]bool)
	}
	c.recoveredStatements[file][offset] = true
}

func (a *Analyzer) dropRecoveredStatementProblems(diagnostics []diagnostic.Diagnostic) []diagnostic.Diagnostic {
	if len(a.recoveredStatements) == 0 {
		return diagnostics
	}
	return slices.DeleteFunc(diagnostics, func(d diagnostic.Diagnostic) bool {
		return d.Range != nil && a.recoveredStatements[d.File][d.Range.Start.Offset] &&
			(d.NativeMessage == "Unreachable statement" || strings.HasPrefix(d.NativeMessage, "Throw expression must be of type exception: "))
	})
}

// recoveredExpressionProblems checks an expression in the text the parser read
// as statements after it left the query.
func (c querySemanticsChecker) recoveredExpressionProblems(node *apexRecoveryNode, statement bool, bindings map[string]string, add func(string, int, int)) {
	if node == nil {
		return
	}
	token := node.token
	binding := func(name *apexRecoveryNode) (string, bool) {
		typeName, bound := bindings[strings.ToLower(name.token.text)]
		return typeName, bound
	}
	switch node.kind {
	case "literal", "query":
		if statement {
			add("Expression cannot be a statement.", token.start, token.end)
		}
	case "name":
		_, bound := binding(node)
		switch {
		case bound && statement:
			add("Expression cannot be a statement.", token.start, token.end)
		case !bound && (len(node.path) == 1 || !c.queryTypeName(token.text)):
			add("Variable does not exist: "+token.text, token.start, token.end)
		}
	case "assign":
		target, value := node.kids[0], node.kids[1]
		if target != nil && target.kind == "query" {
			add("Expression cannot be assigned", target.token.start, target.token.end)
			return
		}
		if target != nil && target.kind == "name" {
			typeName, bound := binding(target)
			if last := target.path[len(target.path)-1]; !bound && len(target.path) == 2 && c.queryTypeName(target.token.text) {
				add("A value cannot be stored to "+last.text+" in type "+target.token.text, last.start, last.end)
				return
			}
			if bound && len(target.path) == 1 && value != nil && value.kind == "literal" && strings.HasPrefix(value.token.text, "'") {
				switch strings.ToLower(typeName) {
				case "integer", "long", "double", "decimal", "boolean":
					add("Illegal assignment from String to "+typeName, target.token.start, target.token.end)
				}
				return
			}
		}
		c.recoveredExpressionProblems(target, false, bindings, add)
		c.recoveredExpressionProblems(value, false, bindings, add)
	default:
		for _, kid := range node.kids {
			c.recoveredExpressionProblems(kid, false, bindings, add)
		}
	}
}

// newApexRecoveryParser returns a parser placed at the statement or field that
// holds the bracket at offset. method is the return type of the method whose
// block directly holds that statement, if it has one.
func newApexRecoveryParser(source string, tokens []apexRecoveryToken, bracket int) (parser *apexRecoveryParser, method string, field, found bool) {
	type block struct {
		kind  string
		class bool
		start int // first token of the current statement or member
		other int // first token after the last ELSE of that statement
		head  int // first token of the block's header
		open  int
	}
	blocks := []block{{kind: "{", class: true}}
	at := 0
	for ; at < len(tokens) && tokens[at].start < bracket; at++ {
		top := &blocks[len(blocks)-1]
		switch kind := tokens[at].kind; kind {
		case "(", "[":
			blocks = append(blocks, block{kind: kind})
		case "{":
			if top.kind != "{" || recoveryInitializer(tokens, top.start, at) {
				blocks = append(blocks, block{kind: "("})
				continue
			}
			class := false
			if top.class {
				for _, token := range tokens[top.start:at] {
					class = class || recoverySet("CLASS", "INTERFACE", "ENUM")[token.kind]
				}
			}
			blocks = append(blocks, block{kind: "{", class: class, start: at + 1, head: top.start, open: at})
		case ")", "]", "}":
			if len(blocks) == 1 {
				return nil, "", false, false
			}
			blocks = blocks[:len(blocks)-1]
			if top := &blocks[len(blocks)-1]; kind == "}" && top.kind == "{" {
				if next := at + 1; next < len(tokens) && !recoverySet(";", ",", ")", ".", "ELSE", "CATCH", "FINALLY")[tokens[next].kind] {
					top.start = next
				}
			}
		case ";":
			if top.kind == "{" && (at+1 >= len(tokens) || tokens[at+1].kind != "ELSE") {
				top.start = at + 1
			}
		case "ELSE":
			if top.kind == "{" {
				top.other = at + 1
			}
		}
	}
	level := len(blocks) - 1
	for level > 0 && blocks[level].kind != "{" {
		level--
	}
	if at >= len(tokens) || level == 0 {
		return nil, "", false, false
	}
	holder := blocks[level]
	parser = &apexRecoveryParser{tokens: tokens, at: holder.start, target: bracket}
	parser.end = recoveryStatementEnd(tokens, at, len(blocks)-1-level)
	if holder.class {
		for parser.at < at && tokens[parser.at].kind != "=" {
			parser.at++
		}
		parser.at--
		return parser, "", true, parser.at > holder.start && parser.end > at
	}
	if holder.other > holder.start {
		parser.other = holder.other
	}
	for parser.at < at && tokens[parser.at].kind == "DO" {
		parser.at++
	}
	for level > 1 && !blocks[level-1].class {
		level--
	}
	body := blocks[level]
	if blocks[level-1].class {
		method = recoveryMethodType(source, tokens[body.head:body.open])
		if method == "" && level+1 < len(blocks) && blocks[level+1].kind == "{" {
			accessor := blocks[level+1]
			if slices.ContainsFunc(tokens[accessor.head:accessor.open], func(token apexRecoveryToken) bool { return strings.EqualFold(token.text, "get") }) {
				method = recoveryPropertyType(source, tokens[body.head:body.open])
			}
		}
	}
	return parser, method, false, parser.end > at
}

// recoveryPropertyType returns the declared type in a property header.
func recoveryPropertyType(source string, header []apexRecoveryToken) string {
	types := &apexRecoveryParser{tokens: header}
	for start := range header {
		if last := len(header) - 1; types.typeEnd(start) == last && !recoveryModifier(header[start]) {
			return source[header[start].start:header[last-1].end]
		}
	}
	return ""
}

func recoveryModifier(token apexRecoveryToken) bool {
	return token.kind != "IDENT" && !token.soft || recoverySet("OVERRIDE", "VIRTUAL", "ABSTRACT", "TESTMETHOD", "WEBSERVICE", "TRANSIENT")[strings.ToUpper(token.text)]
}

// recoveryInitializer reports whether the brace at open starts the values of a
// new collection or array rather than a block.
func recoveryInitializer(tokens []apexRecoveryToken, start, open int) bool {
	for i := open - 1; i >= start; i-- {
		switch token := tokens[i]; {
		case token.kind == "NEW":
			return true
		case !token.isName() && !recoverySet("<", ">", ",", ".", "[", "]")[token.kind]:
			return false
		}
	}
	return false
}

// recoveryStatementEnd returns the index after the ';' or control header that
// ends the statement whose brackets are depth deep at index at.
func recoveryStatementEnd(tokens []apexRecoveryToken, at, depth int) int {
	for ; at < len(tokens); at++ {
		switch tokens[at].kind {
		case "(", "[":
			depth++
		case "{":
			if depth == 0 {
				return at
			}
			depth++
		case ")", "]", "}":
			if depth--; depth < 0 {
				return -1
			}
		case ";":
			if depth == 0 {
				return at + 1
			}
		}
	}
	return -1
}

// recoveryMethodType returns the declared return type in a method header, or
// "" for void methods, constructors and other blocks.
func recoveryMethodType(source string, header []apexRecoveryToken) string {
	for i, token := range header {
		if token.kind != "(" || i < 2 || !header[i-1].isName() || i >= 3 && header[i-3].kind == "@" {
			continue
		}
		types := &apexRecoveryParser{tokens: header}
		for start := range i - 1 {
			if !recoveryModifier(header[start]) && types.typeEnd(start) == i-1 {
				if text := source[header[start].start:header[i-2].end]; !strings.EqualFold(text, "void") {
					return text
				}
				return ""
			}
		}
	}
	return ""
}

func (c querySemanticsChecker) queryTypeName(name string) bool {
	_, object := c.object(name)
	return object || c.isKnownType(strings.ToLower(name))
}
