package dwgo

import "strings"

func (p *sourceParser) interpolationParts(open token) []*expression {
	quote := rune(p.lexer.source[open.start])
	var parts []*expression
	for chunk := open; ; {
		if chunk.text != "" {
			parts = append(parts, literal(chunk.at, evalText(chunk.text)))
		}
		if chunk.kind == tokenInterpolationEnd {
			return parts
		}

		embedded := p.expr(0)
		parts = append(parts, &expression{
			kind: exprCast, at: embedded.at, text: "String", args: []*expression{embedded},
		})
		close := p.next()
		if !close.is(")") {
			parseError(close.at, "expected %q to close string interpolation, found %s", ")", close.description())
		}
		chunk = p.interpolationContinuation(open, close, quote)
	}
}

func (p *sourceParser) interpolationContinuation(open, close token, quote rune) token {
	// A speculative parse can revisit a string. Reuse the continuation if it
	// was already scanned. Otherwise resume at the closing delimiter and
	// discard any lookahead taken in expression mode.
	if p.index < len(p.tokens) {
		next := p.tokens[p.index]
		if next.kind == tokenInterpolationMiddle || next.kind == tokenInterpolationEnd {
			return p.next()
		}
	}
	p.lexer.offset, p.lexer.at = close.end, close.at
	p.lexer.at.column++
	start := token{at: p.lexer.at, start: close.end}
	next := p.lexer.quoted(start, quote, tokenInterpolationEnd, tokenInterpolationMiddle, open.at)
	p.tokens = append(p.tokens[:p.index], next)
	return p.next()
}

func (e *evaluator) interpolate(parts []*expression, scope *evalScope) (value, error) {
	var result strings.Builder
	for _, part := range parts {
		text, err := e.eval(part, scope)
		if err != nil {
			return value{}, err
		}
		if len(text.text) > evalMaxBytes-result.Len() {
			return value{}, e.diagnostic(part.at, evalOutputLimit())
		}
		if err := e.allocate(len(text.text), 1); err != nil {
			return value{}, e.diagnostic(part.at, err)
		}
		result.WriteString(text.text)
	}
	return evalText(result.String()), nil
}
