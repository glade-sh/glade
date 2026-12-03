package sosl

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"unicode"
)

// Bound tokenizer work and every recursive parser, converter, and matcher path.
// The depth limit applies both to parse calls and to the resulting expression tree.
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
	// depth is retained so the parser cannot build a shallow-call, deep-match tree.
	depth int
}

// ImplicitOr reads a search written only as whitespace-adjacent terms as a
// disjunction. Documents search that way (sosl_search_matrix op_doc); any
// explicit operator, group or phrase leaves the expression unchanged.
func ImplicitOr(e *SearchExpression) *SearchExpression {
	if e == nil || !onlyImplicit(e) {
		return e
	}
	return convertImplicit(e)
}

func onlyImplicit(e *SearchExpression) bool {
	switch e.Operator {
	case "TERM":
		return true
	case "AND":
		return e.Implicit && onlyImplicit(e.Left) && onlyImplicit(e.Right)
	}
	return false
}

func convertImplicit(e *SearchExpression) *SearchExpression {
	if e.Operator != "AND" {
		return e
	}
	return &SearchExpression{Operator: "OR", Left: convertImplicit(e.Left), Right: convertImplicit(e.Right), depth: e.depth}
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
	node, err := p.expression(1, 1)
	if err != nil {
		return nil, nil, err
	}
	if p.pos != len(tokens) {
		return nil, nil, fmt.Errorf("unexpected SOSL search token %q", tokens[p.pos])
	}
	return p.terms, node, nil
}

func (p *searchExpressionParser) expression(minPrecedence, depth int) (*SearchExpression, error) {
	if depth > maxSearchExpressionDepth {
		return nil, errSearchExpressionTooComplex
	}
	left, err := p.primary(depth)
	if err != nil {
		return nil, err
	}
	for p.pos < len(p.tokens) && p.tokens[p.pos] != ")" {
		op := strings.ToUpper(p.tokens[p.pos])
		precedence := 1
		explicit := true
		consume := 1
		switch op {
		case "AND":
			precedence = 2
			if p.pos+1 < len(p.tokens) && strings.EqualFold(p.tokens[p.pos+1], "NOT") {
				op = "AND NOT"
				consume = 2
			}
		case "OR":
		case "NOT":
			return nil, &UnsupportedFeatureError{Message: "SOSL boolean search operator NOT"}
		default:
			op, explicit, precedence = "AND", false, 2
		}
		if precedence < minPrecedence {
			break
		}
		if explicit {
			p.pos += consume
		}
		nextPrecedence := precedence + 1
		if precedence == 2 && op != "AND NOT" {
			// AND associates right-to-left in FIND expressions. AND NOT excludes
			// only its own operand: a AND NOT b AND c keeps c as a separate
			// requirement (sosl_search_matrix pr_notchain).
			nextPrecedence = precedence
		}
		right, err := p.expression(nextPrecedence, depth+1)
		if err != nil {
			return nil, err
		}
		nodeDepth := max(left.depth, right.depth) + 1
		if nodeDepth > maxSearchExpressionDepth {
			return nil, errSearchExpressionTooComplex
		}
		left = &SearchExpression{Operator: op, Left: left, Right: right, Implicit: !explicit, depth: nodeDepth}
	}
	return left, nil
}

func (p *searchExpressionParser) primary(depth int) (*SearchExpression, error) {
	if p.pos >= len(p.tokens) {
		return nil, fmt.Errorf("expected SOSL search operand")
	}
	item := p.tokens[p.pos]
	p.pos++
	if item == "(" {
		node, err := p.expression(1, depth+1)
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
		term = SearchTerm{Text: decodeSearchWildcardMarkers(phrase), NeedsMatcher: searchNeedsMatcher(phrase)}
	}
	// Salesforce accepts a bare leading wildcard (`*`) as a search operand.
	// Keep the empty text with Prefix=true so runtime matching treats it as
	// the broad wildcard while still rejecting genuinely empty operands.
	if term.Text == "" && !term.Prefix {
		return nil, fmt.Errorf("empty SOSL search operand")
	}
	p.terms = append(p.terms, term)
	return &SearchExpression{Operator: "TERM", Term: term, depth: 1}, nil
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
