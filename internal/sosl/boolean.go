package sosl

import (
	"errors"
	"fmt"
	"iter"
	"regexp"
	"strings"
	"unicode"
)

// Bound tokenizer work and parser recursion. Only nested groups recurse, so the
// depth limit counts parentheses and not the length of a flat AND or OR chain.
const (
	maxSearchExpressionBytes  = 64 << 10
	maxSearchExpressionTokens = 4096
	maxSearchExpressionDepth  = 128
)

var errSearchExpressionTooComplex = errors.New("SOSL FIND expression is too complex")

// SearchExpression retains Boolean structure without changing the flat Terms
// view used by snippet generation. Nodes are immutable after parsing.
type SearchExpression struct {
	Operator    string
	Term        SearchTerm
	Left, Right *SearchExpression
	// Implicit marks a conjunction written as whitespace adjacency.
	Implicit bool
}

// Nodes visits the expression in preorder, left to right. A flat chain is as
// deep as it is long, so every walk of the tree uses a loop.
func (e *SearchExpression) Nodes() iter.Seq[*SearchExpression] {
	return func(yield func(*SearchExpression) bool) {
		pending := []*SearchExpression{e}
		for len(pending) > 0 {
			node := pending[len(pending)-1]
			pending = pending[:len(pending)-1]
			if !yield(node) {
				return
			}
			if node.binary() {
				pending = append(pending, node.Right, node.Left)
			}
		}
	}
}

func (e *SearchExpression) binary() bool {
	return e.Operator == "AND" || e.Operator == "OR" || e.Operator == "AND NOT"
}

// Match evaluates the expression left to right and skips a right operand that
// cannot change the result. Operands that are not Boolean nodes go to match.
func (e *SearchExpression) Match(match func(*SearchExpression) (bool, error)) (bool, error) {
	type frame struct {
		node *SearchExpression
		// negate marks the right operand of AND NOT.
		negate bool
	}
	var pending []frame
	for node := e; ; {
		for node.binary() {
			pending = append(pending, frame{node: node})
			node = node.Left
		}
		value, err := match(node)
		if err != nil {
			return false, err
		}
		for node = nil; node == nil; {
			if len(pending) == 0 {
				return value, nil
			}
			parent := pending[len(pending)-1]
			pending = pending[:len(pending)-1]
			switch {
			case parent.negate:
				value = !value
			case value == (parent.node.Operator == "OR"):
				// The left operand decides the parent.
			default:
				if parent.node.Operator == "AND NOT" {
					pending = append(pending, frame{negate: true})
				}
				node = parent.node.Right
			}
		}
	}
}

// ImplicitOr reads a search written only as whitespace-adjacent terms as a
// disjunction. Documents search that way (sosl_search_matrix op_doc); any
// explicit operator, group or phrase leaves the expression unchanged.
func ImplicitOr(e *SearchExpression) *SearchExpression {
	if e == nil || e.Operator != "AND" {
		return e
	}
	var terms []*SearchExpression
	for node := range e.Nodes() {
		switch {
		case node.Operator == "TERM":
			terms = append(terms, node)
		case node.Operator != "AND" || !node.Implicit:
			return e
		}
	}
	node := terms[len(terms)-1]
	for i := len(terms) - 2; i >= 0; i-- {
		node = &SearchExpression{Operator: "OR", Left: terms[i], Right: node}
	}
	return node
}

type searchExpressionParser struct {
	tokens []string
	pos    int
	terms  []SearchTerm
}

// parseSearchExpression consumes the already decoded FIND text. Whitespace
// adjacency is conjunction, with the same precedence as explicit AND.
func parseSearchExpression(text string) ([]SearchTerm, *SearchExpression, error) {
	if len(text) > maxSearchExpressionBytes {
		return nil, nil, errSearchExpressionTooComplex
	}
	// Tagged escapes distinguish adjacent escaped stars from literal marker
	// runes. Replacement is one-pass so generated tags are never re-encoded.
	text = strings.NewReplacer(escapedSearchWildcardMarker, escapedSearchWildcardMarker+"m", `\*`, escapedSearchWildcardMarker+"w").Replace(text)
	var tokens []string
	start := -1
	quoted := false
	escaped := false
	flush := func(i int) bool {
		if start >= 0 {
			if len(tokens) >= maxSearchExpressionTokens {
				return false
			}
			tokens = append(tokens, text[start:i])
			start = -1
		}
		return true
	}
	for i, r := range text {
		if escaped {
			escaped = false
			continue
		}
		if r == '\\' {
			if start < 0 {
				start = i
			}
			escaped = true
			continue
		}
		if quoted {
			if r == '"' {
				if len(tokens) >= maxSearchExpressionTokens {
					return nil, nil, errSearchExpressionTooComplex
				}
				tokens = append(tokens, text[start:i+1])
				start, quoted = -1, false
			}
			continue
		}
		if r == '"' {
			if !flush(i) {
				return nil, nil, errSearchExpressionTooComplex
			}
			start, quoted = i, true
			continue
		}
		if unicode.IsSpace(r) || r == '(' || r == ')' {
			if !flush(i) {
				return nil, nil, errSearchExpressionTooComplex
			}
			if r == '(' || r == ')' {
				if len(tokens) >= maxSearchExpressionTokens {
					return nil, nil, errSearchExpressionTooComplex
				}
				tokens = append(tokens, string(r))
			}
		} else if start < 0 {
			start = i
		}
	}
	if quoted {
		return nil, nil, fmt.Errorf("unclosed SOSL search phrase")
	}
	if !flush(len(text)) {
		return nil, nil, errSearchExpressionTooComplex
	}
	p := searchExpressionParser{tokens: tokens}
	node, err := p.expression(1)
	if err != nil {
		return nil, nil, err
	}
	if p.pos != len(tokens) {
		return nil, nil, fmt.Errorf("unexpected SOSL search token %q", tokens[p.pos])
	}
	return p.terms, node, nil
}

// expression parses one group: conjunctions joined by OR, left to right.
func (p *searchExpressionParser) expression(depth int) (*SearchExpression, error) {
	if depth > maxSearchExpressionDepth {
		return nil, errSearchExpressionTooComplex
	}
	left, err := p.conjunction(depth)
	if err != nil {
		return nil, err
	}
	for p.pos < len(p.tokens) && p.tokens[p.pos] != ")" {
		// A conjunction ends only at OR, a closing group or the end of the text.
		p.pos++
		right, err := p.conjunction(depth)
		if err != nil {
			return nil, err
		}
		left = &SearchExpression{Operator: "OR", Left: left, Right: right}
	}
	return left, nil
}

func (p *searchExpressionParser) conjunction(depth int) (*SearchExpression, error) {
	// Each pending node is an AND that still needs its right operand.
	var pending []*SearchExpression
	node, err := p.primary(depth)
	if err != nil {
		return nil, err
	}
	for p.pos < len(p.tokens) && p.tokens[p.pos] != ")" {
		op := strings.ToUpper(p.tokens[p.pos])
		if op == "OR" {
			break
		}
		if op == "NOT" {
			return nil, &UnsupportedFeatureError{Message: "SOSL boolean search operator NOT"}
		}
		if op == "AND" {
			p.pos++
		}
		// AND NOT excludes only its own operand: a AND NOT b AND c keeps c as a
		// separate requirement (sosl_search_matrix pr_notchain).
		not := op == "AND" && p.pos < len(p.tokens) && strings.EqualFold(p.tokens[p.pos], "NOT")
		if not {
			p.pos++
		}
		operand, err := p.primary(depth)
		if err != nil {
			return nil, err
		}
		if not {
			node = &SearchExpression{Operator: "AND NOT", Left: node, Right: operand}
			continue
		}
		pending = append(pending, &SearchExpression{Operator: "AND", Left: node, Implicit: op != "AND"})
		node = operand
	}
	// AND associates right-to-left in FIND expressions.
	for i := len(pending) - 1; i >= 0; i-- {
		pending[i].Right = node
		node = pending[i]
	}
	return node, nil
}

func (p *searchExpressionParser) primary(depth int) (*SearchExpression, error) {
	if p.pos >= len(p.tokens) {
		return nil, fmt.Errorf("expected SOSL search operand")
	}
	item := p.tokens[p.pos]
	p.pos++
	if item == "(" {
		node, err := p.expression(depth + 1)
		if err != nil {
			return nil, err
		}
		if p.pos >= len(p.tokens) || p.tokens[p.pos] != ")" {
			return nil, fmt.Errorf("unclosed SOSL search group")
		}
		p.pos++
		return node, nil
	}
	switch strings.ToUpper(item) {
	case ")", "AND", "OR":
		return nil, fmt.Errorf("expected SOSL search operand, got %q", item)
	case "NOT":
		return nil, &UnsupportedFeatureError{Message: "SOSL boolean search operator NOT"}
	}
	prefix := strings.HasSuffix(item, "*")
	literal := item
	if prefix {
		literal = strings.TrimSuffix(literal, "*")
	}
	term := SearchTerm{Text: decodeSearchWildcardMarkers(literal), Prefix: prefix, NeedsMatcher: searchNeedsMatcher(literal)}
	term.PhoneDigits = phoneDigits.MatchString(item)
	if term.NeedsMatcher && !prefix {
		term.NameWordGlob = nameWordGlob.MatchString(literal)
	}
	if term.NeedsMatcher && prefix && wordGlobPrefix.MatchString(literal) {
		term.WordGlobPrefix = true
	}
	if !prefix && leadingStarWord.MatchString(item) {
		term.LeadingStar = true
		term.Text = item
	}
	if decoded, ok := escapedLiteral(item); ok {
		term.EscapedLiteral, term.Text, term.Prefix = true, decoded, false
	}
	if strings.HasPrefix(item, "\"") && strings.HasSuffix(item, "\"") {
		phrase := item[1 : len(item)-1]
		term = SearchTerm{Text: decodeSearchWildcardMarkers(phrase), Quoted: true, NeedsMatcher: searchNeedsMatcher(phrase)}
	}
	// Salesforce accepts a bare leading wildcard (`*`) as a search operand.
	// Keep the empty text with Prefix=true so runtime matching treats it as
	// the broad wildcard while still rejecting genuinely empty operands.
	if term.Text == "" && !term.Prefix {
		return nil, fmt.Errorf("empty SOSL search operand")
	}
	p.terms = append(p.terms, term)
	return &SearchExpression{Operator: "TERM", Term: term}, nil
}

func decodeSearchWildcardMarkers(text string) string {
	return strings.NewReplacer(escapedSearchWildcardMarker+"w", "*", escapedSearchWildcardMarker+"m", escapedSearchWildcardMarker).Replace(text)
}

func searchNeedsMatcher(text string) bool {
	for i := 0; i < len(text); i++ {
		if text[i] == '\\' && i+1 < len(text) {
			// R018-R030 prove accepted syntax with no candidates, not the
			// index's escape semantics. Preserve the literal until a matcher exists.
			return true
		}
		if text[i] == '?' || text[i] == '*' {
			return true
		}
	}
	return false
}

// Match only the interior wildcard forms established for ASCII name words.
// Check the undecoded token so escaped punctuation stays literal.
var nameWordGlob = regexp.MustCompile(`^[A-Za-z]+(\*|\?{1,2})[A-Za-z]+$`)

// A word with one interior ? or ?? and a trailing *: copp?r*.
var wordGlobPrefix = regexp.MustCompile(`^[A-Za-z]+\?{1,2}[A-Za-z]+$`)

// A leading * and ASCII letters: *opper.
var leadingStarWord = regexp.MustCompile(`^\*[A-Za-z]+$`)

// escapedLiteral decodes an unquoted term whose backslashes escape only
// { " : \ or ?, with no unescaped wildcard.
func escapedLiteral(item string) (string, bool) {
	// An escaped star arrives as a marker rune; that mix has no row.
	if !strings.Contains(item, `\`) || strings.Contains(item, "*") || strings.Contains(item, escapedSearchWildcardMarker) || strings.HasPrefix(item, `"`) {
		return "", false
	}
	var out strings.Builder
	for i := 0; i < len(item); i++ {
		switch c := item[i]; c {
		case '\\':
			if i+1 >= len(item) || !strings.ContainsRune(`{":\?`, rune(item[i+1])) {
				return "", false
			}
			i++
			out.WriteByte(item[i])
		case '?':
			return "", false
		default:
			out.WriteByte(c)
		}
	}
	return out.String(), out.Len() > 0
}

var phoneDigits = regexp.MustCompile(`^([0-9]{7}|[0-9]{10})$`)
