package dwgo

// An identifier between operands denotes a two-argument function. Scope and
// module lookup happen during evaluation, just as for a prefix call.
func (p *sourceParser) namedInfixAhead(op token) bool {
	if op.kind != tokenWord {
		return false
	}
	switch op.text {
	case "else", "case", "if", "at", "using", "input", "output", "import", "var", "fun", "annotation":
		return false
	}
	// A type or namespace directive after a declaration body starts the
	// next header item rather than an infix call.
	if p.syntaxDirectiveAhead() {
		return false
	}
	t := p.look(1)
	if t.kind == tokenWord || t.kind == tokenNumber || t.kind == tokenString ||
		t.kind == tokenInterpolationStart {
		return true
	}
	switch t.text {
	case "::", "{", "[", "(", "/", "-", "+", "!", "@":
		return true
	}
	_, ok := tokenValue(t)
	return ok
}

func (p *sourceParser) namedInfix(left *expression, rangeDelimiter bool) *expression {
	op := p.current()
	name := p.qualifiedName()
	if name == "update" && p.at("{") && (p.look(1).is("case") || p.look(1).is("}")) {
		return p.updateField(op, left)
	}
	right := p.exprWithRangeDelimiter(precMap+1, rangeDelimiter)
	return &expression{kind: exprInfixCall, at: op.at, text: name, args: []*expression{left, right}}
}

// Parse a case that selects a field and binds its value for the replacement.
func (p *sourceParser) updateField(op token, input *expression) *expression {
	unsupported := func() {
		err := unsupportedInfix("Only a single DataWeave update field case is supported")
		panic(&diagnostic{at: op.at, message: err.Error(), cause: err})
	}
	if !p.look(1).is("case") || p.look(2).kind != tokenWord ||
		!p.look(3).is("at") || !p.look(4).is(".") || p.look(5).kind != tokenWord || !p.look(6).is("->") {
		unsupported()
	}
	p.expect("{")
	p.expect("case")
	name := p.expectKind(tokenWord, "an update binding")
	p.expect("at")
	p.expect(".")
	field := p.expectKind(tokenWord, "a field name")
	p.expect("->")
	replacement := p.expr(0)
	if p.at("case") {
		unsupported()
	}
	p.expect("}")
	return &expression{kind: exprUpdateField, at: op.at, text: field.text,
		names: []string{name.text}, args: []*expression{input, replacement}}
}
