package dwgo

import (
	"fmt"
	"maps"
	"slices"
	"unicode"

	"github.com/glade-sh/glade/internal/dataweave"
)

func unsupportedSyntax(at position, feature string) {
	host := unsupportedDataWeaveFeature(feature)
	panic(&diagnostic{at: at, message: host.Detail, cause: host})
}

func unsupportedDataWeaveFeature(feature string) *dataweave.HostError {
	return &dataweave.HostError{Kind: "unsupported-feature", Detail: fmt.Sprintf("DataWeave %s are unsupported", feature)}
}

func (p *sourceParser) syntaxDirectiveAhead() bool {
	switch {
	case p.at("type"):
		return p.look(1).kind == tokenWord && (p.look(2).is("=") || p.look(2).is("<"))
	case p.at("ns"):
		name := p.look(1)
		return name.kind == tokenWord && precedence(name) == 0
	default:
		return false
	}
}

func (p *sourceParser) syntaxDirective(keyword token) {
	name := p.expectKind(tokenWord, "a directive name")
	if keyword.is("ns") {
		// Read the URI as source text so its // is never a line comment.
		for p.lexer.peek() == ' ' || p.lexer.peek() == '\t' {
			p.lexer.advance()
		}
		start := p.lexer.offset
		for r := p.lexer.peek(); r != 0 && r != ';' && !unicode.IsSpace(r); r = p.lexer.peek() {
			p.lexer.advance()
		}
		if p.lexer.offset == start {
			parseError(name.at, "expected a namespace URI")
		}
		if p.namespaces == nil {
			p.namespaces = make(map[string]bool)
		}
		p.namespaces[name.text] = true
		return
	}
	if p.at("<") {
		unsupportedSyntax(name.at, "parameterized type aliases")
	}
	p.expect("=")
	p.signatureType()
	if p.typeAliases == nil {
		p.typeAliases = make(map[string]bool)
	}
	if use := p.typeUses[name.text]; use.line != 0 {
		unsupportedSyntax(use, "runtime uses of type aliases")
	}
	p.typeAliases[name.text] = true
}

func (p *sourceParser) typeParameters() {
	if !p.take("<") {
		return
	}
	p.delimited(">", func() {
		p.typeParams = append(p.typeParams, p.expectKind(tokenWord, "a type parameter").text)
		if p.at("<") {
			unsupportedSyntax(p.current().at, "bound type parameters")
		}
	})
}

func (p *sourceParser) runtimeTypeName(parameter bool) string {
	at := p.current().at
	name := p.qualifiedName()
	switch {
	case slices.Contains(p.typeParams, name):
		if parameter {
			return name
		}
		unsupportedSyntax(at, "generic type parameters in casts and type tests")
	case p.typeAliases[name] && parameter:
		unsupportedSyntax(at, "type aliases in parameter signatures")
	case p.typeAliases[name]:
		unsupportedSyntax(at, "type aliases in casts and type tests")
	}
	if p.typeUses == nil {
		p.typeUses = make(map[string]position)
	}
	p.typeUses[name] = at
	return name
}

func (p *sourceParser) scanTemporal() token {
	t := p.current()
	if t.is("|") {
		t = p.lexer.temporal(t)
		p.tokens = append(p.tokens[:p.index], t)
	}
	return t
}

// Reject non-arrays before executing a function with an Array<T> parameter.
func checkArrayParameters(body *expression, names []string) *expression {
	for _, name := range slices.Backward(names) {
		at := body.at
		argument := &expression{kind: exprName, at: at, text: name}
		condition := binary(at, "is", argument, literal(at, evalText("Array")))
		failure := &expression{kind: exprCast, at: at, text: "Array", args: []*expression{argument}}
		body = &expression{kind: exprIf, at: at, args: []*expression{condition, body, failure}}
	}
	return body
}

// Signature types are parsed separately from casts, where a following < can
// be an infix comparison and a following object can be a coercion option.
func (p *sourceParser) signatureType() {
	if p.depth >= maxDepth {
		parseError(p.current().at, "type nesting limit exceeded")
	}
	p.depth++
	defer func() { p.depth-- }()
	p.signatureTypeAtom()
	for p.take("|") {
		p.signatureTypeAtom()
	}
	if p.at("&") {
		unsupportedSyntax(p.current().at, "intersection types")
	}
}

func (p *sourceParser) signatureTypeAtom() {
	switch {
	case p.take("{"):
		at := p.tokens[p.index-1].at
		if p.take("|") {
			unsupportedSyntax(at, "closed object types")
		}
		p.delimited("}", func() {
			t := p.next()
			if t.kind != tokenWord && t.kind != tokenString {
				parseError(t.at, "expected an object type field, found %s", t.description())
			}
			p.take("?")
			if p.at("*") || p.at("@") {
				unsupportedSyntax(t.at, "repeated or attributed object type fields")
			}
			p.expect(":")
			p.signatureType()
		})
	case p.take("("):
		count, named := 0, false
		p.delimited(")", func() {
			count++
			if p.current().kind == tokenWord && p.look(1).is(":") {
				p.next()
				p.next()
				named = true
			}
			p.signatureType()
		})
		if count != 1 || named || p.at("->") {
			p.expect("->")
			p.signatureType()
		}
	default:
		t := p.current()
		if t.kind == tokenString || t.kind == tokenNumber || t.is("true") || t.is("false") {
			unsupportedSyntax(t.at, "literal types")
		}
		p.qualifiedName()
		if p.take("<") {
			for {
				p.signatureType()
				if p.take(">") {
					break
				}
				if p.at(">>") {
					// The lexer shares >> with infix expressions. In type
					// context the second angle closes the containing type.
					token := &p.tokens[p.index]
					token.text = ">"
					token.start++
					token.at.column++
					break
				}
				p.expect(",")
			}
		}
		// Preserve the previously accepted optional generic argument syntax.
		p.take("?")
	}
}

func (p *sourceParser) usingBlock(rangeDelimiter bool) *expression {
	start := p.expect("using")
	result := &expression{kind: exprDo, at: start.at}
	p.expect("(")
	p.delimited(")", func() {
		name := p.expectKind(tokenWord, "a binding name")
		p.expect("=")
		key := literal(name.at, evalText(name.text))
		result.items = append(result.items, objectItem{key: key, value: p.expr(0)})
	})
	result.args = []*expression{p.exprWithRangeDelimiter(0, rangeDelimiter)}
	return result
}

func (p *sourceParser) arrayElement() *expression {
	start := p.current()
	element := p.expr(0)
	if start.is("(") && p.take("if") {
		condition := p.expr(0)
		return &expression{kind: exprConditionalElement, at: start.at, args: []*expression{condition, element}}
	}
	return element
}

func (p *sourceParser) parenthesizedItem(allowAttributes bool) objectItem {
	var item objectItem
	start := p.current()
	if (start.kind == tokenWord || start.kind == tokenString) && (p.look(1).is(":") || p.look(1).is("@")) {
		item = p.objectItem(allowAttributes)
		p.expect(")")
	} else {
		key := p.expr(0)
		p.expect(")")
		if p.at(":") || p.at("@") {
			return p.objectItemValue(key, allowAttributes)
		}
		item = objectItem{value: key, spread: true}
	}
	if p.take("if") {
		item.condition = p.expr(0)
	}
	return item
}

func (p *sourceParser) pairSelector(dot token, target *expression) *expression {
	name := p.selectorKey()
	p.checkCollectionSelectorSuffix()
	return &expression{kind: exprKeyPair, at: dot.at, text: name, args: []*expression{target}}
}

func (p *sourceParser) descendantSelector(dot token, target *expression) *expression {
	if p.at("&") || p.at("@") {
		unsupportedSyntax(dot.at, "combined descendant selectors")
	}
	result := &expression{kind: exprDescendant, at: dot.at, args: []*expression{target}}
	multi := p.take("*")
	key := p.current()
	missingName := key.kind != tokenWord && key.kind != tokenString
	nextExpression := precedence(key) != 0 || key.is("else") || key.is("case") || key.is("if")
	if missingName || !multi && key.start != dot.end && nextExpression {
		unsupportedSyntax(dot.at, "unnamed descendant selectors")
	}
	result.text = p.selectorKey()
	result.multi = multi
	p.checkCollectionSelectorSuffix()
	return result
}

func (p *sourceParser) selectorKey() string {
	key := p.current()
	if key.kind != tokenWord && key.kind != tokenString {
		parseError(key.at, "expected a selector name, found %s", key.description())
	}
	return p.next().text
}

func (p *sourceParser) checkCollectionSelectorSuffix() {
	switch t := p.current(); {
	case t.is("#"):
		unsupportedSyntax(t.at, "namespace selectors")
	case t.is("?"), t.is("!"):
		unsupportedSyntax(t.at, "presence or assertion on collection selectors")
	}
}

func (p *sourceParser) collectionPattern(at position) *expression {
	var names []string
	switch {
	case p.at("[") && p.look(1).kind == tokenWord && p.look(2).is("~"):
		p.next()
		names = append(names, p.next().text)
	case p.at("{") && p.look(1).kind == tokenWord && p.look(2).is(":") &&
		p.look(3).kind == tokenWord && p.look(4).is("~"):
		p.next()
		key := p.next().text
		p.next()
		names = append(names, key, p.next().text)
	default:
		return nil
	}
	p.expect("~")
	if p.current().kind != tokenWord {
		unsupportedSyntax(at, "non-binding collection deconstructors")
	}
	names = append(names, p.next().text)
	close := "]"
	if len(names) == 3 {
		close = "}"
	}
	if !p.take(close) {
		unsupportedSyntax(at, "nested collection deconstructors")
	}
	return &expression{kind: exprCollectionPattern, at: at, names: names}
}

func (p *sourceParser) regexPattern(at position) (*expression, bool) {
	var names []string
	offset := 1
	if p.current().kind == tokenWord && p.look(1).is("matches") {
		names = []string{p.current().text}
		offset++
	} else if !p.at("matches") {
		return nil, false
	}
	open := p.look(offset)
	if !open.is("/") || !regexCaseArrow(p.lexer, open) {
		return nil, false
	}
	// In an unnamed case, matches can also name the dividend. A slash
	// and arrow inside its operand may look like a pattern delimiter.
	if len(names) == 0 {
		if division := p.divisionCase(); division != nil {
			return division, false
		}
	}
	p.index += offset
	return &expression{kind: exprRegexPattern, at: at, names: names, args: []*expression{p.expr(0)}}, true
}

func regexCaseArrow(lexer sourceLexer, open token) (found bool) {
	defer discardLookaheadDiagnostic()
	return lexer.regexLiteral(open).kind == tokenRegex && lexer.next().is("->")
}

func (p *sourceParser) divisionCase() *expression {
	defer discardLookaheadDiagnostic()
	probe := *p
	probe.tokens = slices.Clone(p.tokens[p.index:])
	probe.index = 0
	probe.typeUses = maps.Clone(p.typeUses)
	condition := probe.expr(0)
	if !probe.at("->") {
		return nil
	}
	// Keep the successful parse so nested cases are only parsed once.
	p.lexer = probe.lexer
	p.tokens = append(p.tokens[:p.index], probe.tokens...)
	p.index += probe.index
	p.typeUses = probe.typeUses
	return condition
}

func discardLookaheadDiagnostic() {
	if failure := recover(); failure != nil {
		if _, ok := failure.(*diagnostic); !ok {
			panic(failure)
		}
	}
}

func (p *sourceParser) indexAssertion(expr *expression) {
	if p.take("!") {
		if expr.kind != exprIndex || len(expr.args) != 2 {
			unsupportedSyntax(expr.at, "assertions on range or filter selectors")
		}
		expr.text = "!"
	}
}

func signatureLookaheadToken(t token) bool {
	return t.kind == tokenWord || t.kind == tokenString || t.is(",") ||
		t.is(":") || t.is("::") || t.is("<") || t.is(">") || t.is(">>") ||
		t.is("?") || t.is("|") || t.is("&") || t.is("*") || t.is("@") || t.is("->")
}
