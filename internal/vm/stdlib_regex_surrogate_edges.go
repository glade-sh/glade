package vm

import (
	"regexp/syntax"
	"strings"

	"github.com/glade-sh/glade/internal/apexversion"
)

func (vm *VM) regexSurrogateEdgesCapturedAPI() bool {
	api := vm.currentSourceExecutionPolicy().APIVersion
	switch api {
	case "50.0", "62.0", "67.0", "68.0":
		return true
	}
	// The remaining versions have native observations for Execute Anonymous.
	if !vm.toolingExecuteAnonymous || !vm.inTopLevelAnonymousSource() {
		return false
	}
	major, ok := apexversion.Major(api)
	return ok && major >= 50 && major <= 68
}

// The Tooling executeAnonymous capture extends the dot-lookahead restart
// for direct String.replaceAll across API 50.0 through 68.0.
func (vm *VM) stringReplaceAllAssertionCaptured(args []Value) bool {
	if vm.regexSurrogateEdgesCapturedAPI() {
		return true
	}
	if !vm.toolingExecuteAnonymous || !vm.inTopLevelAnonymousSource() || len(args) != 2 || args[0].Kind != ValueString {
		return false
	}
	major, ok := apexversion.Major(vm.currentSourceExecutionPolicy().APIVersion)
	return ok && major >= 50 && major <= 68 && dotLookaheadReplacementRestart(args[0].Text)
}

// The regional rows cover a single unit, a surrogate property followed by a
// literal (including an empty fallback), and a greedy wildcard before a
// literal. Classify the parsed expression so the literal's value is immaterial.
// A terminal positive lookahead can inspect beyond the region when transparent.
func surrogateLookingAtShape(source string) (supported, lookahead bool) {
	body, assertion, ahead := stripTerminalPositiveLookahead(source)
	if ahead {
		test, err := syntax.Parse(assertion, syntax.Perl)
		if err != nil || !regexSingleLiteral(test) {
			return false, false
		}
	}
	tree, err := syntax.Parse(body, syntax.Perl)
	if err != nil {
		return false, false
	}
	if ahead {
		return regexSurrogateProperty(tree), true
	}
	switch tree.Op {
	case syntax.OpCharClass:
		return regexSurrogateProperty(tree), false
	case syntax.OpAnyCharNotNL:
		return true, false
	case syntax.OpConcat:
		if len(tree.Sub) == 2 {
			head, tail := tree.Sub[0], tree.Sub[1]
			if regexSurrogateProperty(head) {
				if tail.Op == syntax.OpAlternate && len(tail.Sub) == 2 && tail.Sub[1].Op == syntax.OpEmptyMatch {
					tail = tail.Sub[0]
				}
				return regexSingleLiteral(tail), false
			}
			greedyDot := head.Op == syntax.OpStar && head.Flags&syntax.NonGreedy == 0 && head.Sub[0].Op == syntax.OpAnyCharNotNL
			return greedyDot && regexSingleLiteral(tail), false
		}
	}
	return false, false
}

func regexSingleLiteral(tree *syntax.Regexp) bool {
	return tree.Op == syntax.OpLiteral && len(tree.Rune) == 1 && tree.Flags&syntax.FoldCase == 0
}

func regexSurrogateProperty(tree *syntax.Regexp) bool {
	return tree.Op == syntax.OpCharClass && len(tree.Rune) == 2 && tree.Rune[0] == 0xd800 && tree.Rune[1] == 0xdfff
}

// The string search sees each invalid UTF-8 byte as one replacement rune.
// Its pattern literals and its grapheme table must use that same view.
func (p *regexp2Plan) forRawRegion(input string) (*regexp2Plan, error) {
	source := p.originalSource
	if hasLoneSurrogate(source) {
		source = string([]rune(source))
	} else if p.grapheme == nil {
		return p, nil
	}
	var table *graphemeBoundaryTable
	if p.grapheme != nil {
		table = graphemeBoundariesForView(input, input)
	}
	return compileRegexp2PlanForInputWithException("Pattern.compile", source, input, "StringException", table)
}

// Each of these forms always matches at the split low unit. The existing
// empty/literal-star predicate handles the other captured direct String forms.
func directReplacementAssertionRestart(source string) bool {
	return source == "^|." || dotLookaheadReplacementRestart(source)
}

func dotLookaheadReplacementRestart(source string) bool {
	first, alternative, branched := strings.Cut(source, "|")
	assertion, ok := wholePositiveLookahead(first)
	return ok && assertion == "." && (!branched || alternative == "$" || alternative == ".")
}

// Matcher also restarts between surrogate halves when a dot lookahead
// precedes a literal fallback or follows the start anchor.
func matcherReplacementAssertionRestart(source string) bool {
	if directReplacementAssertionRestart(source) {
		return true
	}
	first, alternative, branched := strings.Cut(source, "|")
	if !branched {
		return false
	}
	if first == "^" {
		return alternative == "(?=.)"
	}
	if first != "(?=.)" {
		return false
	}
	tree, err := syntax.Parse(alternative, syntax.Perl)
	return err == nil && regexSingleLiteral(tree)
}
