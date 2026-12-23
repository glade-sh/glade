package sema

import "strings"

// SOQL rules of apexRecoveryParser. For the Apex grammar a semi-join subquery
// ends after its WHERE and WITH clauses. Any later clause belongs to the query
// around it, once the parser has assumed the missing ')'.

var (
	recoveryQueryName = recoverySet("IDENT", "ORDER", "GROUP", "ALL", "ROWS", "OFFSET", "VIEW", "REFERENCE")

	recoveryAfterQuery = recoverySet("IDENT", recoveryRuleEnd)
	recoveryAfterFor   = recoveryUnion(recoverySet("ALL", "UPDATE"), recoveryAfterQuery)
	recoveryAfterLimit = recoveryUnion(recoverySet("OFFSET", "FOR"), recoveryAfterFor)
	recoveryAfterOrder = recoveryUnion(recoverySet("LIMIT"), recoveryAfterLimit)
	recoveryAfterGroup = recoveryUnion(recoverySet("ORDER"), recoveryAfterOrder)
	recoveryAfterWith  = recoveryUnion(recoverySet("GROUP"), recoveryAfterGroup)
	recoveryAfterWhere = recoveryUnion(recoverySet("WITH"), recoveryAfterWith)
	recoveryAfterFrom  = recoveryUnion(recoverySet("WHERE"), recoveryAfterWhere)
	recoveryAfterTerm  = recoverySet("AND", "OR", recoveryRuleEnd)

	recoveryClauseStart = recoverySet("WHERE", "WITH", "GROUP", "HAVING", "ORDER", "LIMIT", "OFFSET", "FOR", "ALL", "UPDATE")
)

func (p *apexRecoveryParser) queryLiteral() *apexRecoveryNode {
	open := p.take()
	node := &apexRecoveryNode{kind: "query", token: open}
	if strings.EqualFold(p.current().text, "FIND") {
		for depth := 0; depth > 0 || !p.is("]"); {
			switch p.take().kind {
			case "(", "{", "[":
				depth++
			case ")", "}", "]":
				depth--
			}
		}
		p.take()
		return node
	}
	target := open.start == p.target
	if target {
		p.inQuery, p.query.found = true, true
		defer func() { p.inQuery = false }()
	}
	if !p.rule(recoverySet("]"), func() { p.queryBody(false) }) {
		node.kind = "other"
	}
	p.match("]", recoveryEnd)
	return node
}

// queryBody parses one query. It returns true when it gave up on the query
// and its closing parenthesis.
func (p *apexRecoveryParser) queryBody(child bool) bool {
	if !p.is("SELECT") {
		p.unexpected(p.current())
	}
	p.take()
	for {
		if p.is("(") && p.ahead(1).kind == "SELECT" {
			p.rule(recoveryUnion(recoveryQueryName, recoverySet(",", "FROM")), func() {
				p.take()
				abandoned := false
				p.rule(recoverySet(")"), func() { abandoned = p.queryBody(true) })
				if !abandoned {
					p.match(")", recoveryEnd)
				}
			})
			if recoveryQueryName.has(p.current()) {
				p.take()
			}
		} else {
			p.selectItem()
		}
		if !p.is(",") {
			break
		}
		p.take()
	}
	p.rule(recoveryAfterFrom, p.fromClause)
	if p.is("WHERE") {
		p.take()
		p.rule(recoveryAfterWhere, p.condition)
	}
	if p.is("WITH") {
		p.take()
		p.takeClause()
	}
	if p.is("GROUP") {
		p.query.childGrouping = p.query.childGrouping || child && p.inQuery
		p.rule(recoveryAfterGroup, func() {
			p.take()
			p.match("BY", recoverySet(recoveryName))
			p.takeClause()
			if p.is("HAVING") {
				p.take()
				p.takeClause()
			}
		})
	}
	if p.is("ORDER") {
		p.rule(recoveryAfterOrder, func() {
			p.take()
			p.match("BY", recoverySet(recoveryName))
			p.takeClause()
		})
	}
	if p.is("LIMIT") {
		p.query.rootLimit = p.query.rootLimit || !child && p.inQuery
		p.rule(recoveryAfterLimit, p.window)
	}
	if p.is("OFFSET") {
		p.query.childOffset = p.query.childOffset || child && p.inQuery
		p.rule(recoveryAfterFor, p.window)
	}
	for p.is("FOR") {
		if child && p.ahead(1).kind == "UPDATE" {
			// A child query has no FOR UPDATE. Native reports the token after
			// it and leaves the whole child query there, still recovering.
			p.take()
			p.take()
			p.report("Unexpected token '"+p.current().text+"'.", p.current())
			p.failQuery()
			return true
		}
		p.rule(recoveryAfterFor, func() {
			p.take()
			if !p.is("UPDATE", "VIEW", "REFERENCE") {
				p.unexpected(p.current())
			}
			p.take()
		})
	}
	if p.is("UPDATE") {
		p.unsupported()
	}
	if !child && p.is("ALL") {
		p.take()
		p.match("ROWS", recoveryEnd)
	}
	if p.is("IDENT") {
		p.rule(recoveryEnd, func() {
			p.take()
			p.match("IDENT", recoveryEnd)
		})
	}
	return false
}

// selectItem takes one item that is not a child query.
func (p *apexRecoveryParser) selectItem() {
	for depth := 0; depth > 0 || !p.is(",", "FROM"); {
		switch token := p.current(); {
		case token.kind == "(":
			if p.ahead(1).kind == "SELECT" {
				p.unsupported()
			}
			depth++
		case token.kind == ")":
			depth--
		case !token.isName() && token.kind != "." && token.kind != "," && token.kind != "LITERAL" && token.kind != "ELSE":
			p.unsupported()
		}
		if depth < 0 {
			p.unsupported()
		}
		p.take()
	}
}

func (p *apexRecoveryParser) fromClause() {
	p.match("FROM", recoveryQueryName)
	for {
		p.queryPath()
		if p.is("IDENT") && !strings.EqualFold(p.current().text, "USING") {
			p.take()
		}
		if !p.is(",") {
			break
		}
		p.take()
	}
	if p.is("IDENT") {
		p.take()
		for range 2 {
			if !p.is("IDENT") {
				p.unsupported()
			}
			p.take()
		}
	}
}

func (p *apexRecoveryParser) queryPath() {
	p.match(recoveryName, recoveryUnion(recoverySet("."), recoveryEnd))
	for p.is(".") {
		p.take()
		p.match(recoveryName, recoveryUnion(recoverySet("."), recoveryEnd))
	}
}

// takeClause takes the rest of a clause whose content cannot hold a subquery.
func (p *apexRecoveryParser) takeClause() {
	for depth := 0; ; {
		token := p.current()
		switch {
		case token.kind == "(":
			depth++
		case token.kind == ")" && depth > 0:
			depth--
		case depth == 0 && (token.kind == ")" || token.kind == "]" || recoveryClauseStart[token.kind]):
			return
		case token.kind == ";" || token.kind == "SELECT" || token.kind == "[" || token.kind == "]":
			p.unsupported()
		}
		p.take()
	}
}

func (p *apexRecoveryParser) window() {
	p.take()
	p.queryValue()
}

func (p *apexRecoveryParser) queryValue() {
	switch token := p.current(); {
	case token.kind == ":":
		p.take()
		p.bind()
	case token.kind == "LITERAL" || token.kind == "DATE":
		p.take()
	case token.kind == "-" || token.kind == "+":
		p.take()
		p.queryValue()
	case token.isName():
		p.take()
		if p.is(":") {
			p.take()
			p.queryValue()
		}
	default:
		p.unsupported()
	}
}

func (p *apexRecoveryParser) bind() {
	// A bind takes no top-level assignment or comparison in practice, so
	// unary is enough and leaves the query's own tokens alone.
	p.unary()
	for p.is("+", "-", "*", "/") {
		p.take()
		p.unary()
	}
}

func (p *apexRecoveryParser) condition() {
	for {
		if p.is("NOT") {
			p.take()
		}
		p.rule(recoveryAfterTerm, p.term)
		if !p.is("AND", "OR") {
			return
		}
		p.take()
		if p.is("NOT") {
			p.unsupported()
		}
	}
}

func (p *apexRecoveryParser) term() {
	if p.is("(") {
		p.take()
		p.rule(recoverySet(")"), p.condition)
		p.match(")", recoveryEnd)
		return
	}
	if !p.current().isName() {
		p.unsupported()
	}
	p.queryPath()
	if p.is("(") {
		for depth := 0; ; {
			switch p.take().kind {
			case "(":
				depth++
			case ")":
				depth--
			case "SELECT", "[", "]", ";":
				p.unsupported()
			}
			if depth == 0 {
				break
			}
		}
	}
	token := p.current()
	switch {
	case token.kind == "IN" || token.kind == "NOT" && p.ahead(1).kind == "IN":
		if token.kind == "NOT" {
			p.take()
		}
		p.take()
		if p.is("(") && p.ahead(1).kind == "SELECT" {
			p.rule(recoveryEnd, p.semiJoin)
			return
		}
	case recoverySet("=", "!=", "<>", "<", ">", "<=", ">=", "LIKE")[token.kind],
		strings.EqualFold(token.text, "INCLUDES"), strings.EqualFold(token.text, "EXCLUDES"):
		p.take()
	default:
		p.unsupported()
	}
	if !p.is("(") {
		p.queryValue()
		return
	}
	p.take()
	for !p.is(")") {
		p.queryValue()
		if !p.is(",", ")") {
			p.unsupported()
		}
		if p.is(",") {
			p.take()
		}
	}
	p.take()
}

func (p *apexRecoveryParser) semiJoin() {
	p.take()
	p.take()
	p.queryPath()
	object := p.ahead(1).text
	p.rule(recoverySet("WHERE", "WITH", ")"), p.fromClause)
	if p.is("WHERE") {
		p.take()
		p.rule(recoverySet("WITH", ")"), p.condition)
	}
	if p.is("WITH") {
		p.query.semiWith = p.query.semiWith || p.inQuery
		p.take()
		if p.inQuery && p.query.semiCategory == "" && strings.EqualFold(p.current().text, "DATA") && strings.EqualFold(p.ahead(1).text, "CATEGORY") {
			p.query.semiCategory = object
		}
		p.takeClause()
	}
	if !p.recovering && p.inQuery && recoveryClauseStart.has(p.current()) {
		p.query.clauseInSemi = true
	}
	p.match(")", recoveryEnd)
}
