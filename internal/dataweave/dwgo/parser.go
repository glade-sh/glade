package dwgo

import (
	"strconv"
	"strings"
)

type sourceParser struct {
	lexer       sourceLexer
	tokens      []token
	index       int
	apiVersion  string
	depth       int
	matchHeader bool
	typeAliases map[string]bool
	typeUses    map[string]position
	typeParams  []string
	namespaces  map[string]bool
}

func parse(source, apiVersion string) (result *program, err error) {
	// A syntax error unwinds the current production to this entry point.
	// Unexpected panics still surface as programming errors.
	defer func() {
		if failure := recover(); failure != nil {
			if d, ok := failure.(*diagnostic); ok {
				result, err = nil, &gapError{err: d}
				return
			}
			panic(failure)
		}
	}()
	p := sourceParser{lexer: newSourceLexer(source), apiVersion: apiVersion}
	return p.program(), nil
}

func (p *sourceParser) program() *program {
	result := &program{legacy: p.legacyAnnotationLevel(), inputs: make(map[string]format)}
	var metadataDeclaration position
	hasHeader := p.take("%")
	if hasHeader {
		p.expect("dw")
		p.expectKind(tokenNumber, "a DataWeave version")
	}
	for p.headerAhead() {
		hasHeader = true
		keyword := p.current()
		switch keyword.text {
		case "input":
			p.next()
			name := p.expectKind(tokenWord, "an input name")
			result.inputs[name.text] = p.format()
		case "output":
			p.next()
			result.outputAt = p.current().at
			result.output = p.format()
		case "import":
			p.next()
			result.imports = append(result.imports, p.imports()...)
		case "var", "fun":
			result.declarations = append(result.declarations, p.declaration(p.next()))
		case "@":
			if at := p.annotations(); at.line != 0 && metadataDeclaration.line == 0 && p.at("annotation") {
				metadataDeclaration = at
			}
		case "type", "ns":
			p.syntaxDirective(p.next())
		case "annotation":
			p.next()
			p.expectKind(tokenWord, "an annotation name")
			p.parameters()
		}
		p.take(";")
	}

	if p.take("---") {
		result.body = p.body()
	} else if !hasHeader {
		result.body = p.body()
	} else if p.current().kind != tokenEOF {
		p.expect("---")
	}
	p.expectKind(tokenEOF, "end of source")
	result.hasTypeAliases = len(p.typeAliases) != 0
	// Keep the existing expression diagnostic when a script uses both forms.
	if metadataDeclaration.line != 0 && p.legacyAnnotationLevel() {
		parseError(metadataDeclaration, "Metadata annotation declarations require a newer DataWeave language level")
	}
	return result
}

func (p *sourceParser) unsupportedNamespace() {
	message := "XML namespace declarations are unavailable in Glade"
	panic(&diagnostic{at: p.current().at, message: message, cause: unsupportedCoreFeature(message)})
}

func (p *sourceParser) headerAhead() bool {
	switch {
	case p.syntaxDirectiveAhead():
		return true
	case p.at("input"), p.at("output"), p.at("fun"), p.at("var"), p.at("annotation"):
		return p.look(1).kind == tokenWord
	case p.at("import"):
		return p.look(1).kind == tokenWord || p.look(1).is("*")
	case p.at("@"):
		// A leading annotation belongs to an expression unless a declaration
		// follows the decorators. Parse their arguments so regex metacharacters
		// cannot be mistaken for expression delimiters.
		start := p.index
		p.annotations()
		t := p.current()
		p.index = start
		return t.is("annotation") || t.is("var") || t.is("fun")
	}
	return false
}

func (p *sourceParser) format() format {
	start := p.expectKind(tokenWord, "a media type")
	p.expect("/")
	part := p.expectKind(tokenWord, "a media subtype")
	mime := start.text + "/" + part.text
	for p.current().start == part.end && (p.at("-") || p.at("+") || p.at(".")) {
		separator := p.next()
		part = p.next()
		if part.kind != tokenWord && part.kind != tokenNumber {
			parseError(part.at, "expected a media subtype component")
		}
		mime += separator.text + part.text
	}
	result := format{mime: mime}
	for p.current().kind == tokenWord && p.look(1).is("=") {
		name := p.next().text
		p.expect("=")
		negative := p.take("-")
		p.scanTemporal()
		t := p.next()
		v, ok := tokenValue(t)
		if !ok || (negative && t.kind != tokenNumber) {
			parseError(t.at, "expected a literal value for format option %q", name)
		}
		if negative {
			v.text = "-" + v.text
		}
		if result.options == nil {
			result.options = make(map[string]value)
		}
		result.options[name] = v
		if p.take(",") && (p.current().kind != tokenWord || !p.look(1).is("=")) {
			parseError(p.current().at, "expected a format option after ','")
		}
	}
	return result
}

func (p *sourceParser) imports() []importDecl {
	if p.take("*") {
		p.expect("from")
		return []importDecl{{module: p.qualifiedName(), name: "*"}}
	}
	first := importDecl{name: p.qualifiedName(), alias: p.alias()}
	if !p.at("from") && !p.at(",") {
		return []importDecl{{module: first.name, alias: first.alias}}
	}
	items := []importDecl{first}
	for p.take(",") {
		items = append(items, importDecl{name: p.expectKind(tokenWord, "an imported name").text, alias: p.alias()})
	}
	p.expect("from")
	module := p.qualifiedName()
	for i := range items {
		items[i].module = module
	}
	return items
}

func (p *sourceParser) alias() string {
	if p.take("as") {
		return p.expectKind(tokenWord, "an import alias").text
	}
	return ""
}

func (p *sourceParser) declaration(keyword token) declaration {
	var arrayParameters []string
	d := declaration{name: p.expectKind(tokenWord, "a declaration name").text, isFunc: keyword.is("fun")}
	if d.isFunc {
		outerTypes := len(p.typeParams)
		defer func() { p.typeParams = p.typeParams[:outerTypes] }()
		p.typeParameters()
		d.params, d.paramTypes, d.defaults, arrayParameters = p.parameters()
	}
	if p.take(":") {
		p.signatureType()
	}
	p.expect("=")
	d.body = checkArrayParameters(p.expr(0), arrayParameters)
	return d
}

// Parameter types and defaults are aligned with the names. An empty type is
// unannotated, and defaults is nil when no parameter declares a default.
// arrayParameters names the parameters declared with a parameterized Array type.
func (p *sourceParser) parameters() (names, types []string, defaults []*expression, arrayParameters []string) {
	p.expect("(")
	if !p.take(")") {
		for {
			name := p.expectKind(tokenWord, "a parameter name").text
			names = append(names, name)
			var typ string
			if p.take(":") {
				typ = p.readTypeName(true)
				outer, _, generic := strings.Cut(typ, "<")
				if generic && strings.EqualFold(outer, "Array") {
					arrayParameters = append(arrayParameters, name)
				}
			}
			types = append(types, typ)
			if p.take("=") {
				if defaults == nil {
					defaults = make([]*expression, len(names)-1, len(names))
				}
				defaults = append(defaults, p.expr(0))
			} else if defaults != nil {
				defaults = append(defaults, nil)
			}
			if p.take(")") {
				break
			}
			p.expect(",")
		}
	}
	return names, types, defaults, arrayParameters
}

func (p *sourceParser) legacyAnnotationLevel() bool {
	api, err := strconv.ParseFloat(strings.TrimSpace(p.apiVersion), 64)
	return err == nil && api <= 61
}

func (p *sourceParser) annotations() (metadata position) {
	for p.at("@") {
		at := p.next().at
		name := p.qualifiedName()
		if metadata.line == 0 && (name == "Metadata" || name == "dw::Core::Metadata") {
			metadata = at
		}
		if p.take("(") {
			p.delimited(")", func() {
				if p.current().kind == tokenWord && p.look(1).is("=") {
					p.next()
					p.next()
				}
				p.expr(0)
			})
		}
	}
	return metadata
}

func (p *sourceParser) body() *expression {
	start := p.current()
	// The body may use the single-level object syntax without outer braces.
	switch {
	case start.is("(") && (p.matchHeader || !p.lambdaAhead()):
		p.next()
		key := p.expr(0)
		p.expect(")")
		if p.at(":") || p.at("@") {
			return p.bodyObject(start.at, p.objectItemValue(key, true))
		}
		return p.infix(p.postfix(key), 0, false)
	case start.kind == tokenWord || start.kind == tokenString:
		if t := p.look(1); t.is(":") || t.is("@") {
			return p.bodyObject(start.at, p.objectItem(true))
		}
	}
	return p.expr(0)
}

func (p *sourceParser) bodyObject(at position, first objectItem) *expression {
	result := &expression{kind: exprObject, at: at, items: []objectItem{first}}
	for p.take(",") && !p.at("}") && p.current().kind != tokenEOF {
		result.items = append(result.items, p.objectItem(true))
	}
	return result
}

const (
	precMap = iota + 1
	precOr
	precAnd
	precEquality
	precCompare
	precRange
	precAdd
	precMultiply
	precCast
	precUnary
)

func precedence(t token) int {
	if t.kind != tokenWord && t.kind != tokenSymbol {
		return 0
	}
	switch t.text {
	case "default", "match", "map", "mapObject", "filter", "flatMap", "filterObject", "groupBy", "orderBy", "reduce",
		"splitBy", "joinBy", "contains", "matches", "scan", "appendIfMissing", "prependIfMissing", "orElse":
		return precMap
	case "or", "||":
		return precOr
	case "and", "&&":
		return precAnd
	case "==", "!=", "~=":
		return precEquality
	case ">", ">=", "<", "<=", "is":
		return precCompare
	case "to":
		return precRange
	case "+", "-", "++", ">>", "<<":
		return precAdd
	case "*", "/", "mod":
		return precMultiply
	case "as":
		return precCast
	}
	return corePrecedence(t.text)
}

func corePrecedence(operator string) int {
	switch operator {
	// Other word operators such as replace, with and pluck are named infix
	// calls, so namedInfix resolves them and wraps implicit callbacks.
	// onNull stays an operator because its fallback is evaluated lazily.
	case "onNull":
		return precMap
	case "startsWith":
		return precCompare
	case "--":
		return precAdd
	case "pow":
		return precMultiply
	default:
		return 0
	}
}

func (p *sourceParser) expr(minimum int) *expression {
	return p.exprWithRangeDelimiter(minimum, false)
}

func (p *sourceParser) exprWithRangeDelimiter(minimum int, rangeDelimiter bool) *expression {
	p.depth++
	defer func() { p.depth-- }()
	if p.depth > 512 {
		parseError(p.current().at, "expression nesting exceeds the parser limit")
	}
	return p.infix(p.postfix(p.prefix(rangeDelimiter)), minimum, rangeDelimiter)
}

func (p *sourceParser) infix(left *expression, minimum int, rangeDelimiter bool) *expression {
	for {
		op := p.current()
		level := precedence(op)
		if level == 0 {
			if minimum <= precMap && p.namedInfixAhead(op) {
				left = p.namedInfix(left, rangeDelimiter)
				continue
			}
			return left
		}
		if level < minimum || (rangeDelimiter && op.is("to")) {
			return left
		}
		p.next()
		switch {
		case op.is("as"):
			cast := &expression{kind: exprCast, at: op.at, text: p.typeName(), args: []*expression{left}}
			if p.at("{") {
				cast.args = append(cast.args, p.object())
			}
			left = p.postfix(cast)
		case op.is("is"):
			left = p.typeCheck(op.at, left)
		case op.is("match") && p.at("{"):
			left = p.postfix(p.match(op, left))
		default:
			right := p.exprWithRangeDelimiter(level+1, rangeDelimiter)
			left = binary(op.at, op.text, left, right)
		}
	}
}

func (p *sourceParser) prefix(rangeDelimiter bool) *expression {
	t := p.current()
	switch {
	case t.kind == tokenInterpolationStart:
		p.next()
		return &expression{kind: exprInterpolation, at: t.at, args: p.interpolationParts(t)}
	case t.is("|"):
		t = p.scanTemporal()
	case t.is("/"):
		// Here the grammar needs an operand. Everywhere else the lexer leaves
		// slash as a symbol for division or media types.
		t = p.lexer.regex(t)
		p.tokens = append(p.tokens[:p.index], t)
	case t.is("("):
		if !p.matchHeader && p.lambdaAhead() {
			names, _, defaults, arrayParameters := p.parameters()
			p.expect("->")
			body := checkArrayParameters(p.exprWithRangeDelimiter(0, rangeDelimiter), arrayParameters)
			return &expression{kind: exprLambda, at: t.at, names: names, defaults: defaults, args: []*expression{body}}
		}
		p.next()
		nested := p.expr(0)
		p.expect(")")
		if p.at(":") || p.at("@") {
			return &expression{kind: exprObject, at: t.at, items: []objectItem{p.objectItemValue(nested, true)}}
		}
		return nested
	case t.is("["):
		p.next()
		e := &expression{kind: exprArray, at: t.at}
		p.delimited("]", func() { e.args = append(e.args, p.arrayElement()) })
		return e
	case t.is("{"):
		return p.object()
	case t.is("if"):
		p.next()
		p.expect("(")
		condition := p.expr(0)
		p.expect(")")
		yes := p.expr(0)
		p.expect("else")
		no := p.exprWithRangeDelimiter(0, rangeDelimiter)
		return &expression{kind: exprIf, at: t.at, args: []*expression{condition, yes, no}}
	case t.is("using") && p.look(1).is("(") && p.look(2).kind == tokenWord && p.look(3).is("="):
		return p.usingBlock(rangeDelimiter)
	case t.is("do"):
		return p.doBlock()
	case t.is("not"):
		p.next()
		argument := p.exprWithRangeDelimiter(precOr, rangeDelimiter)
		return &expression{kind: exprUnary, at: t.at, text: t.text, args: []*expression{argument}}
	case t.is("!"), t.is("-"), t.is("+"):
		p.next()
		argument := p.exprWithRangeDelimiter(precUnary, rangeDelimiter)
		return &expression{kind: exprUnary, at: t.at, text: t.text, args: []*expression{argument}}
	case t.is("@"):
		if p.legacyAnnotationLevel() {
			parseError(t.at, "Metadata annotations in expressions are not supported when your version level is `2.5.0`")
		}
		p.annotations()
		return p.exprWithRangeDelimiter(precUnary, rangeDelimiter)
	}
	if v, ok := tokenValue(t); ok {
		p.next()
		return literal(t.at, v)
	}
	if t.kind == tokenWord {
		if p.namespaces[t.text] && !p.look(1).is("::") {
			panic(&diagnostic{at: t.at, message: "DataWeave namespace values are unsupported", cause: unsupportedCoreFeature("DataWeave namespace values are unsupported")})
		}
		return &expression{kind: exprName, at: t.at, text: p.qualifiedName()}
	}
	parseError(t.at, "expected an expression, found %s", t.description())
	return nil
}

func (p *sourceParser) postfix(left *expression) *expression {
	for {
		t := p.current()
		switch {
		case p.take("("):
			e := &expression{kind: exprCall, at: t.at, args: []*expression{left}}
			p.delimited(")", func() { e.args = append(e.args, p.expr(0)) })
			left = e
		case p.take(".."):
			left = p.descendantSelector(t, left)
		case p.take("."):
			left = p.selector(t, left)
		case t.is("#"):
			unsupportedSyntax(t.at, "namespace selectors")
		case p.take("["):
			if p.take("?") {
				left = binary(t.at, "filter", left, p.expr(0))
			} else {
				// Slice bounds are normalized against the target by the evaluator.
				args := []*expression{left, p.exprWithRangeDelimiter(0, true)}
				if p.take("to") {
					args = append(args, p.exprWithRangeDelimiter(0, true))
				}
				left = &expression{kind: exprIndex, at: t.at, args: args}
			}
			p.expect("]")
			p.indexAssertion(left)
		default:
			return left
		}
	}
}

func (p *sourceParser) selector(dot token, target *expression) *expression {
	if p.take("&") {
		return p.pairSelector(dot, target)
	}
	var text string
	if p.take("*") {
		text = "*"
	}
	if p.take("@") {
		text += "@"
	}
	key := p.current()
	attached := key.start == p.tokens[p.index-1].end
	if (key.kind == tokenWord || key.kind == tokenString) && (attached || !strings.HasSuffix(text, "@")) {
		text += p.next().text
	} else if !strings.HasSuffix(text, "@") {
		parseError(key.at, "expected a selector name, found %s", key.description())
	}
	if p.at("?") || p.at("!") {
		text += p.next().text
	}
	return &expression{kind: exprSelect, at: dot.at, text: text, args: []*expression{target}}
}

func (p *sourceParser) object() *expression {
	start := p.expect("{")
	e := &expression{kind: exprObject, at: start.at}
	p.delimited("}", func() { e.items = append(e.items, p.objectItem(true)) })
	return e
}

func (p *sourceParser) objectItem(allowAttributes bool) objectItem {
	t := p.next()
	var key *expression
	switch {
	case t.is("("):
		return p.parenthesizedItem(allowAttributes)
	case t.kind == tokenWord || t.kind == tokenString:
		key = literal(t.at, value{kind: "string", text: t.text})
	default:
		parseError(t.at, "expected an object key, found %s", t.description())
	}
	return p.objectItemValue(key, allowAttributes)
}

func (p *sourceParser) objectItemValue(key *expression, allowAttributes bool) objectItem {
	item := objectItem{key: key}
	if allowAttributes && p.take("@") {
		p.expect("(")
		p.delimited(")", func() { item.attrs = append(item.attrs, p.objectItem(false)) })
	}
	p.expect(":")
	item.value = p.expr(0)
	return item
}

func (p *sourceParser) doBlock() *expression {
	start := p.expect("do")
	p.expect("{")
	result := &expression{kind: exprDo, at: start.at}
	for p.at("var") || p.at("fun") {
		keyword := p.next()
		d := p.declaration(keyword)
		body := d.body
		if d.isFunc {
			body = &expression{kind: exprLambda, at: keyword.at, names: d.params, defaults: d.defaults, args: []*expression{body}}
		}
		result.items = append(result.items, objectItem{key: literal(keyword.at, value{kind: "string", text: d.name}), value: body})
		p.take(";")
	}
	p.expect("---")
	result.args = []*expression{p.body()}
	p.expect("}")
	return result
}

func (p *sourceParser) match(keyword token, target *expression) *expression {
	p.expect("{")
	type matchCase struct {
		condition, result *expression
		alias             string
		guard             bool
	}
	start := p.index
	var cases []matchCase
	usesScope, hasPattern := false, false
	for p.at("case") {
		keyword := p.next()
		condition, alias, guard := p.matchCondition(keyword.at)
		p.expect("->")
		cases = append(cases, matchCase{condition, p.expr(0), alias, guard})
		usesScope = usesScope || alias != "" || guard
		hasPattern = hasPattern || condition.kind == exprCollectionPattern || condition.kind == exprRegexPattern
		p.take(",")
	}
	var fallback *expression
	if !hasPattern {
		fallback = literal(p.current().at, evalNull())
	}
	if p.take("else") {
		p.expect("->")
		fallback = p.expr(0)
		p.take(",")
	}
	p.expect("}")

	for i := start; i < p.index && !usesScope; i++ {
		usesScope = p.tokens[i].is("$")
	}
	if !usesScope {
		result := &expression{kind: exprMatch, at: keyword.at, args: []*expression{target}}
		for _, item := range cases {
			result.args = append(result.args, item.condition, item.result)
		}
		result.args = append(result.args, nil, fallback)
		return result
	}

	// Bind the scrutinee once for cases that use a guard, a name, or $.
	// The nested match dispatches on the truth of each condition.
	dispatch := &expression{kind: exprMatch, at: keyword.at, args: []*expression{
		literal(keyword.at, value{kind: "boolean", flag: true}),
	}}
	for _, item := range cases {
		condition := item.condition
		if !item.guard {
			input := &expression{kind: exprName, at: condition.at, text: "$"}
			condition = binary(condition.at, "==", input, condition)
		}
		dispatch.args = append(dispatch.args, bindMatchAlias(condition, item.alias), bindMatchAlias(item.result, item.alias))
	}
	if fallback != nil {
		dispatch.args = append(dispatch.args, nil, fallback)
	}
	scoped := &expression{kind: exprLambda, at: keyword.at, names: []string{"$"}, args: []*expression{dispatch}}
	return &expression{kind: exprCall, at: keyword.at, args: []*expression{scoped, target}}
}

func (p *sourceParser) matchCondition(at position) (*expression, string, bool) {
	outer := p.matchHeader
	p.matchHeader = true
	defer func() { p.matchHeader = outer }()
	if pattern := p.collectionPattern(at); pattern != nil {
		return pattern, "", true
	}
	var alias string
	if p.current().kind == tokenWord && (p.look(1).is(":") || p.look(1).is("if") || p.look(1).is("is")) {
		alias = p.next().text
		p.take(":")
	}
	switch {
	case p.take("if"):
		return p.expr(0), alias, true
	case p.take("is"):
		target := &expression{kind: exprName, at: at, text: "$"}
		return p.typeCheck(at, target), alias, true
	default:
		if alias == "" {
			if condition, pattern := p.regexPattern(at); condition != nil {
				return condition, "", pattern
			}
		}
		return p.expr(0), alias, false
	}
}

func bindMatchAlias(e *expression, alias string) *expression {
	if alias == "" {
		return e
	}
	return &expression{
		kind: exprDo,
		at:   e.at,
		items: []objectItem{{
			key:   literal(e.at, value{kind: "string", text: alias}),
			value: &expression{kind: exprName, at: e.at, text: "$"},
		}},
		args: []*expression{e},
	}
}

func (p *sourceParser) typeCheck(at position, target *expression) *expression {
	typeAt := p.current().at
	name := literal(typeAt, value{kind: "string", text: p.typeName()})
	return binary(at, "is", target, name)
}

func (p *sourceParser) typeName() string {
	return p.readTypeName(false)
}

func (p *sourceParser) readTypeName(parameter bool) string {
	var text strings.Builder
	start := p.current()
	if start.is("{") || start.is("(") {
		if parameter {
			unsupportedSyntax(start.at, "structural and function parameter types")
		}
		unsupportedSyntax(start.at, "structural types in casts and type tests")
	}
	name := p.runtimeTypeName(parameter)
	text.WriteString(name)
	if parameter && p.at("<") && p.current().start != p.tokens[p.index-1].end {
		unsupportedSyntax(start.at, "parameterized collection signatures")
	}
	// Require an attached opening angle to distinguish a generic type from
	// a comparison following a coercion.
	if p.at("<") && p.current().start == p.tokens[p.index-1].end {
		p.next()
		angles := 1
		text.WriteByte('<')
		for angles > 0 {
			t := p.current()
			switch {
			case t.kind == tokenWord:
				text.WriteString(p.runtimeTypeName(parameter))
			case t.is("?"), t.is("::"), t.is(","):
				text.WriteString(p.next().text)
			case t.is("<"):
				angles++
				text.WriteString(p.next().text)
			case t.is(">"):
				angles--
				text.WriteString(p.next().text)
			case t.is(">>") && angles > 1:
				angles -= 2
				text.WriteString(p.next().text)
			default:
				parseError(t.at, "expected a type argument or closing '>'")
			}
		}
	}
	if parameter && (p.at("|") || p.at("&")) {
		unsupportedSyntax(start.at, "union and intersection parameter types")
	}
	if p.at("|") {
		unsupportedSyntax(p.current().at, "union types in casts and type tests")
	}
	return text.String()
}

func (p *sourceParser) qualifiedName() string {
	name := p.expectKind(tokenWord, "a name")
	if name.is("java") && p.at("!") {
		parseError(name.at, "Java interop is unavailable")
	}
	if !p.at("::") {
		return name.text
	}
	var text strings.Builder
	text.WriteString(name.text)
	for p.take("::") {
		text.WriteString("::")
		text.WriteString(p.expectKind(tokenWord, "a qualified name component").text)
	}
	return text.String()
}

func (p *sourceParser) lambdaAhead() bool {
	first := p.look(1)
	if first.is(")") {
		return p.look(2).is("->")
	}
	if first.kind != tokenWord {
		return false
	}
	second := p.look(2)
	if !second.is(")") && !second.is(",") && !second.is(":") && !second.is("=") {
		return false
	}
	// Parameter lists contain names, type syntax, separators, and default
	// value expressions.
	nestedType := 0
	for ahead := 2; ; ahead++ {
		t := p.look(ahead)
		switch {
		case t.is("("), t.is("{"):
			nestedType++
		case t.is("}"):
			nestedType--
			if nestedType < 0 {
				return false
			}
		case t.is(")"):
			if nestedType == 0 {
				return p.look(ahead + 1).is("->")
			}
			nestedType--
		case t.is("="):
			end := p.defaultValueEnd(ahead + 1)
			if end < 0 {
				return false
			}
			ahead = end - 1
		case signatureLookaheadToken(t):
		default:
			return false
		}
	}
}

// defaultValueEnd returns the lookahead index of the "," or ")" that ends a
// parameter default starting at ahead, or -1 when the source ends first.
func (p *sourceParser) defaultValueEnd(ahead int) int {
	nesting := 0
	for ; ; ahead++ {
		t := p.look(ahead)
		switch {
		case t.kind == tokenEOF:
			return -1
		case t.is("(") || t.is("[") || t.is("{"):
			nesting++
		case t.is(")") || t.is("]") || t.is("}"):
			if nesting == 0 {
				return ahead
			}
			nesting--
		case t.is(",") && nesting == 0:
			return ahead
		}
	}
}

func (p *sourceParser) delimited(close string, add func()) {
	for !p.take(close) {
		add()
		if p.take(close) {
			return
		}
		p.expect(",")
	}
}

func (p *sourceParser) current() token { return p.look(0) }

func (p *sourceParser) look(ahead int) token {
	index := p.index + ahead
	for len(p.tokens) <= index {
		if n := len(p.tokens); n > 0 && p.tokens[n-1].kind == tokenEOF {
			return p.tokens[n-1]
		}
		p.tokens = append(p.tokens, p.lexer.next())
	}
	return p.tokens[index]
}

func (p *sourceParser) next() token {
	t := p.current()
	if t.kind != tokenEOF {
		p.index++
	}
	return t
}

func (p *sourceParser) at(text string) bool { return p.current().is(text) }

func (p *sourceParser) take(text string) bool {
	if p.at(text) {
		p.next()
		return true
	}
	return false
}

func (p *sourceParser) expect(text string) token {
	t := p.next()
	if !t.is(text) {
		parseError(t.at, "expected %q, found %s", text, t.description())
	}
	return t
}

func (p *sourceParser) expectKind(kind tokenKind, description string) token {
	t := p.next()
	if t.kind != kind {
		parseError(t.at, "expected %s, found %s", description, t.description())
	}
	return t
}

func (t token) is(text string) bool {
	return (t.kind == tokenWord || t.kind == tokenSymbol) && t.text == text
}

func (t token) description() string {
	if t.kind == tokenEOF {
		return "end of source"
	}
	return strconv.Quote(t.text)
}

func literal(at position, v value) *expression {
	return &expression{kind: exprLiteral, at: at, value: v}
}

func binary(at position, op string, left, right *expression) *expression {
	return &expression{kind: exprBinary, at: at, text: op, args: []*expression{left, right}}
}

func tokenValue(t token) (value, bool) {
	switch t.kind {
	case tokenString:
		return value{kind: "string", text: t.text}, true
	case tokenRegex:
		return value{kind: "regex", text: t.text}, true
	case tokenNumber:
		kind := "integer"
		if strings.ContainsAny(t.text, ".eE") {
			kind = "decimal"
		}
		return value{kind: kind, text: t.text}, true
	case tokenTemporal:
		kind := "date"
		switch {
		case strings.HasPrefix(t.text, "P"), strings.HasPrefix(t.text, "-P"):
			kind = "period"
		case strings.ContainsRune(t.text, 'T'):
			kind = "datetime"
		case strings.ContainsRune(t.text, ':'):
			kind = "time"
		}
		return value{kind: kind, text: t.text}, true
	case tokenWord:
		switch t.text {
		case "true", "false":
			return value{kind: "boolean", flag: t.text == "true"}, true
		case "null":
			return value{kind: "null"}, true
		}
	}
	return value{}, false
}
