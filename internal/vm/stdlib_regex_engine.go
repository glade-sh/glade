package vm

import (
	"errors"
	"fmt"
	"strings"
	"sync/atomic"
	"time"
	"unicode/utf8"

	"github.com/dlclark/regexp2"
	"github.com/dlclark/regexp2/syntax"
)

const regexp2MatchTimeout = 2 * time.Second

func compileRegexp2Pattern(callee, source string) (string, *regexp2.Regexp, error) {
	return compileRegexp2PatternWithException(callee, source, "StringException")
}

func compileRegexp2PatternWithException(callee, source, exceptionType string) (string, *regexp2.Regexp, error) {
	if err := validateJavaRegexSource(source, exceptionType); err != nil {
		return "", nil, err
	}
	effective := regexNormalizeExtended(source)
	regexp2Source, err := compileRegexp2Source(callee, effective)
	if err != nil {
		return "", nil, err
	}
	compileSource := escapeEncodedLoneSurrogates(regexp2CompileSourceForSyntax(regexp2Source))
	re, err := regexp2.Compile(compileSource, regexp2.None)
	if err != nil {
		return "", nil, newRegexSyntaxError(exceptionType, source, err)
	}
	re.MatchTimeout = regexp2MatchTimeout
	return regexp2Source, re, nil
}

func compileRegexp2Source(callee, source string) (string, error) {
	return compileRegexp2SourceFor(callee, source, regexTraitsAll)
}

func compileRegexp2SourceFor(callee, source string, traits regexTraits) (string, error) {
	translated, _, err := compileRegexp2SourceLoops(callee, source, traits)
	return translated, err
}

// compileRegexp2SourceLoops also returns the private captures that count the
// iterations of recursive loop groups when the subject text is long.
func compileRegexp2SourceLoops(callee, source string, traits regexTraits) (string, []string, error) {
	converted := javaRegexRemoveQuoting(source)
	var loopNames []string
	if traits.longText {
		converted, loopNames = instrumentJavaLoopGroups(converted)
	}
	converted = normalizeJavaRegexEscapesForGo(converted)
	regexp2Source := rewriteJavaStackedQuantifiersForRegexp2(rewriteJavaNumericEscapesForRegexp2(converted))
	unicodeCharacterClass := false
	regexp2Source, unicodeCharacterClass = rewriteInlineUnicodeCharacterClassFlagForRegexp2(regexp2Source, unicodeCharacterClass)
	regexp2Source = rewriteJavaRegexFlagsForRegexp2(regexp2Source, traits, unicodeCharacterClass)
	regexp2Source = rewriteJavaRegexEscapesForRegexp2(regexp2Source)
	regexp2Source = rewriteJavaUnicodeClassesForRegexp2(regexp2Source, unicodeCharacterClass, regexSourceHasInlineFlag(source, 'i'))
	regexp2Source = rewriteJavaShorthandClassesForRegexp2(regexp2Source, unicodeCharacterClass)
	regexp2Source, err := rewriteJavaClassAlgebraForRegexp2(regexp2Source)
	if err != nil {
		return "", nil, unsupportedCallError(callee + " " + err.Error())
	}
	regexp2Source = rewriteSimplePossessiveQuantifiersForRegexp2(regexp2Source)
	if feature := unsupportedRegexp2JavaRegexFeature(regexp2Source); feature != "" {
		return "", nil, unsupportedCallError(callee + " " + feature)
	}
	return regexp2Source, loopNames, nil
}

func unsupportedRegexp2JavaRegexFeature(source string) string {
	inClass := false
	for i := 0; i < len(source); i++ {
		switch source[i] {
		case '\\':
			if i+1 < len(source) {
				next := source[i+1]
				if next == 'Q' || next == 'E' {
					return "Java regex quote escapes"
				}
				if (next == 'p' || next == 'P') && i+2 < len(source) && source[i+2] == '{' {
					end := strings.IndexByte(source[i+3:], '}')
					if end >= 0 {
						className := source[i+3 : i+3+end]
						if javaOnlyUnicodeClass(className) {
							return "Java regex Unicode character classes"
						}
					}
				}
				i++
			}
		case '[':
			inClass = true
		case ']':
			inClass = false
		case '&':
			if inClass && i+1 < len(source) && source[i+1] == '&' {
				return "Java regex character-class intersections"
			}
		case '(':
			if inClass {
				continue
			}
			if i+2 >= len(source) || source[i+1] != '?' {
				continue
			}
			switch source[i+2] {
			case 'P':
				if i+3 < len(source) && source[i+3] == '<' {
					return "Java regex named groups"
				}
			default:
				if unsupportedInlineJavaRegexFlags(source[i+2:]) {
					return "Java regex inline flags"
				}
			}
		case '*', '+', '?':
			if !inClass && i+1 < len(source) && source[i+1] == '+' {
				return "Java regex possessive quantifiers"
			}
		case '}':
			if !inClass && i+1 < len(source) && source[i+1] == '+' && regexQuantifierStart(source, i) >= 0 {
				return "Java regex possessive quantifiers"
			}
		}
	}
	return ""
}

func rewriteJavaRegexEscapesForRegexp2(source string) string {
	const horizontal = `\t \u00A0\u1680\u180E\u2000-\u200A\u202F\u205F\u3000`
	const vertical = `\n\v\f\r\x85\u2028\u2029`
	var out strings.Builder
	inClass := false
	for i := 0; i < len(source); i++ {
		ch := source[i]
		switch ch {
		case '\\':
			if i+1 >= len(source) {
				out.WriteByte(ch)
				continue
			}
			next := source[i+1]
			switch next {
			case 'R':
				if inClass {
					out.WriteString(`R`)
				} else {
					out.WriteString(`(?:\r\n|[` + vertical + `])`)
				}
				i++
			case 'X':
				out.WriteByte(ch)
				i++
				out.WriteByte(source[i])
			case 'h':
				if inClass {
					out.WriteString(horizontal)
				} else {
					out.WriteString(`[` + horizontal + `]`)
				}
				i++
			case 'H':
				if inClass {
					out.WriteString(`\H`)
				} else {
					out.WriteString(`[^` + horizontal + `]`)
				}
				i++
			case 'v':
				if inClass {
					out.WriteString(vertical)
				} else {
					out.WriteString(`[` + vertical + `]`)
				}
				i++
			case 'V':
				if inClass {
					out.WriteString(`\V`)
				} else {
					out.WriteString(`[^` + vertical + `]`)
				}
				i++
			default:
				out.WriteByte(ch)
				i++
				out.WriteByte(source[i])
			}
		case '[':
			inClass = true
			out.WriteByte(ch)
		case ']':
			inClass = false
			out.WriteByte(ch)
		default:
			out.WriteByte(ch)
		}
	}
	return out.String()
}

func rewriteInlineUnicodeCharacterClassFlagForRegexp2(source string, enabled bool) (string, bool) {
	var out strings.Builder
	inClass := false
	for i := 0; i < len(source); i++ {
		ch := source[i]
		if ch == '\\' {
			out.WriteByte(ch)
			if i+1 < len(source) {
				i++
				out.WriteByte(source[i])
			}
			continue
		}
		switch ch {
		case '[':
			inClass = true
		case ']':
			inClass = false
		case '(':
			if !inClass && strings.HasPrefix(source[i:], "(?U)") {
				enabled = true
				i += len("(?U)") - 1
				continue
			}
		}
		out.WriteByte(ch)
	}
	return out.String(), enabled
}

func rewriteJavaUnicodeClassesForRegexp2(source string, unicodeCharacterClass, caseInsensitive bool) string {
	var out strings.Builder
	for i := 0; i < len(source); i++ {
		if source[i] != '\\' || i+2 >= len(source) || (source[i+1] != 'p' && source[i+1] != 'P') || source[i+2] != '{' {
			out.WriteByte(source[i])
			if source[i] == '\\' && i+1 < len(source) {
				i++
				out.WriteByte(source[i])
			}
			continue
		}
		end := strings.IndexByte(source[i+3:], '}')
		if end < 0 {
			out.WriteByte(source[i])
			continue
		}
		name := source[i+3 : i+3+end]
		if rewritten, ok := javaUnicodeClassEscapeForRegexp2(name, source[i+1] == 'p', unicodeCharacterClass, caseInsensitive); ok {
			out.WriteString(rewritten)
			i += 3 + end
			continue
		}
		out.WriteString(source[i : i+4+end])
		i += 3 + end
	}
	return out.String()
}

func javaUnicodeClassEscapeForRegexp2(name string, positive bool, unicodeCharacterClass, caseInsensitive bool) (string, bool) {
	if javaNativeCategoryNames[name] {
		prefix := `\p`
		if !positive {
			prefix = `\P`
		}
		return prefix + "{" + name + "}", true
	}
	set, perr := javaPropertySet(name, unicodeCharacterClass, caseInsensitive)
	if perr != nil {
		return "", false
	}
	if !positive {
		set = set.complement()
	}
	return runeSetClass(set), true
}

var javaNativeCategoryNames = map[string]bool{
	"L": true, "Lu": true, "Ll": true, "Lt": true, "Lm": true, "Lo": true, "M": true, "Mn": true, "Mc": true, "Me": true,
	"N": true, "Nd": true, "Nl": true, "No": true, "P": true, "Pc": true, "Pd": true, "Ps": true, "Pe": true, "Pi": true,
	"Pf": true, "Po": true, "S": true, "Sm": true, "Sc": true, "Sk": true, "So": true, "Z": true, "Zs": true, "Zl": true,
	"Zp": true, "C": true, "Cc": true, "Cf": true, "Cs": true, "Co": true, "Cn": true,
}

func rewriteJavaShorthandClassesForRegexp2(source string, unicodeCharacterClass bool) string {
	var out strings.Builder
	inClass := false
	for i := 0; i < len(source); i++ {
		ch := source[i]
		if ch != '\\' || i+1 >= len(source) {
			switch ch {
			case '[':
				inClass = true
			case ']':
				inClass = false
			}
			out.WriteByte(ch)
			continue
		}
		next := source[i+1]
		replacement := javaShorthandClassForRegexp2(next, unicodeCharacterClass, inClass)
		if replacement == "" {
			out.WriteByte(ch)
			i++
			out.WriteByte(next)
			continue
		}
		// A shorthand denotes a set, not a range endpoint. Keep it as a
		// nested union operand so a following hyphen cannot bind to the last
		// character of its expansion (for example, \w-: becoming _-:).
		if inClass && i+2 < len(source) && source[i+2] == '-' {
			out.WriteByte('[')
			out.WriteString(replacement)
			out.WriteByte(']')
		} else {
			out.WriteString(replacement)
		}
		i++
	}
	return out.String()
}

func javaShorthandClassForRegexp2(ch byte, unicodeCharacterClass bool, inClass bool) string {
	if inClass {
		switch ch {
		case 'w':
			if unicodeCharacterClass {
				return `\p{L}\p{M}\p{Nd}\p{Pc}`
			}
			return `A-Za-z0-9_`
		case 'd':
			if unicodeCharacterClass {
				return `\p{Nd}`
			}
			return `0-9`
		case 's':
			if unicodeCharacterClass {
				return `\t\n\v\f\r\x{1C}-\x{1F}\x85\u2028\u2029\p{Zs}`
			}
			return ` \t\n\v\f\r`
		}
		return ""
	}
	if unicodeCharacterClass {
		switch ch {
		case 'w':
			return `[\p{L}\p{M}\p{Nd}\p{Pc}]`
		case 'W':
			return `[^\p{L}\p{M}\p{Nd}\p{Pc}]`
		case 'd':
			return `\p{Nd}`
		case 'D':
			return `\P{Nd}`
		case 's':
			return `[\t\n\v\f\r\x{1C}-\x{1F}\x85\u2028\u2029\p{Zs}]`
		case 'S':
			return `[^\t\n\v\f\r\x{1C}-\x{1F}\x85\u2028\u2029\p{Zs}]`
		}
		return ""
	}
	switch ch {
	case 'w':
		return `[A-Za-z0-9_]`
	case 'W':
		return `[^A-Za-z0-9_]`
	case 'd':
		return `[0-9]`
	case 'D':
		return `[^0-9]`
	case 's':
		return `[ \t\n\v\f\r]`
	case 'S':
		return `[^ \t\n\v\f\r]`
	}
	return ""
}

func rewriteSimplePossessiveQuantifiersForRegexp2(source string) string {
	var out strings.Builder
	last := 0
	inClass := false
	for i := 0; i < len(source)-1; i++ {
		ch := source[i]
		if ch == '\\' {
			i++
			continue
		}
		switch ch {
		case '[':
			inClass = true
			continue
		case ']':
			inClass = false
			continue
		}
		if inClass || source[i+1] != '+' {
			continue
		}
		quantStart := i
		if ch == '}' {
			start := regexQuantifierStart(source, i)
			if start < 0 {
				continue
			}
			quantStart = start
		} else if ch != '*' && ch != '+' && ch != '?' {
			continue
		}
		atomStart := regexAtomStart(source, quantStart)
		if atomStart < 0 {
			continue
		}
		out.WriteString(source[last:atomStart])
		out.WriteString("(?>")
		out.WriteString(source[atomStart : i+1])
		out.WriteByte(')')
		i++
		last = i + 1
	}
	out.WriteString(source[last:])
	return out.String()
}

func regexQuantifierStart(source string, end int) int {
	depth := 0
	for i := end - 1; i >= 0; i-- {
		if isEscapedRegexByte(source, i) {
			continue
		}
		switch source[i] {
		case '}':
			depth++
		case '{':
			if depth > 0 {
				depth--
				continue
			}
			if !isRegexCountQuantifier(source[i+1 : end]) {
				return -1
			}
			return i
		}
	}
	return -1
}

func isRegexCountQuantifier(body string) bool {
	sawDigit := false
	for i := 0; i < len(body); i++ {
		ch := body[i]
		if ch >= '0' && ch <= '9' {
			sawDigit = true
			continue
		}
		if ch == ',' {
			continue
		}
		return false
	}
	return sawDigit
}

func regexAtomStart(source string, quantStart int) int {
	if quantStart <= 0 {
		return -1
	}
	end := quantStart - 1
	switch source[end] {
	case ']':
		return regexCharClassStart(source, end)
	case ')':
		return regexGroupStart(source, end)
	}
	if isEscapedRegexByte(source, end) {
		return end - 1
	}
	return end
}

func regexCharClassStart(source string, end int) int {
	nested := 0
	for i := end - 1; i >= 0; i-- {
		if isEscapedRegexByte(source, i) {
			continue
		}
		switch source[i] {
		case ']':
			nested++
		case '[':
			if nested > 0 {
				nested--
				continue
			}
			return i
		}
	}
	return -1
}

func regexGroupStart(source string, end int) int {
	depth := 0
	inClass := false
	for i := end - 1; i >= 0; i-- {
		if isEscapedRegexByte(source, i) {
			continue
		}
		switch source[i] {
		case ']':
			inClass = true
		case '[':
			inClass = false
		case ')':
			if !inClass {
				depth++
			}
		case '(':
			if inClass {
				continue
			}
			if depth > 0 {
				depth--
				continue
			}
			return i
		}
	}
	return -1
}

func matcherRegexp2Source(matcher Value) (string, error) {
	if source, ok := matcher.Fields["regexp2Source"]; ok {
		if source.Kind != ValueString {
			return "", fmt.Errorf("Matcher stored invalid regexp2 source")
		}
		return source.Text, nil
	}
	return matcherSourceOnly(matcher)
}

func matcherRegexp2PlanForInput(matcher Value, input string) (*regexp2Plan, error) {
	source, err := matcherOriginalRegexSource(matcher)
	if err != nil {
		return nil, err
	}
	return compileRegexp2PlanForInput("Pattern.compile", source, input)
}

func matcherOriginalRegexSource(matcher Value) (string, error) {
	if source, ok := matcher.Fields["patternSource"]; ok {
		if source.Kind != ValueString {
			return "", fmt.Errorf("Matcher stored invalid Pattern source")
		}
		return source.Text, nil
	}
	return matcherSourceOnly(matcher)
}

func patternRegexp2Source(pattern Value) (string, error) {
	if source, ok := pattern.Fields["regexp2Source"]; ok {
		if source.Kind != ValueString {
			return "", fmt.Errorf("Pattern stored invalid regexp2 source")
		}
		return source.Text, nil
	}
	source, ok := pattern.Fields["source"]
	if !ok || source.Kind != ValueString {
		return "", fmt.Errorf("Pattern missing source")
	}
	regexp2Source, _, err := compileRegexp2Pattern("Pattern.compile", source.Text)
	return regexp2Source, err
}

func patternSourceOnly(pattern Value) (string, error) {
	source, ok := pattern.Fields["source"]
	if !ok || source.Kind != ValueString {
		return "", fmt.Errorf("Pattern missing source")
	}
	return source.Text, nil
}

func matcherSourceOnly(receiver Value) (string, error) {
	source, ok := receiver.Fields["source"]
	if !ok || source.Kind != ValueString {
		return "", fmt.Errorf("Matcher missing Pattern source")
	}
	return source.Text, nil
}

func regexp2GroupCount(re *regexp2.Regexp) int {
	count := 0
	for _, number := range re.GetGroupNumbers() {
		if number > 0 {
			count++
		}
	}
	return count
}

func regexp2MatchByteIndices(input string, match *regexp2.Match, runeOffset int) ([]int, error) {
	groups := match.Groups()
	indices := make([]int, 0, len(groups)*2)
	for _, group := range groups {
		if len(group.Captures) == 0 {
			indices = append(indices, -1, -1)
			continue
		}
		startRune := runeOffset + group.Index
		endRune := startRune + group.Length
		startByte, err := byteIndexForUTF8RuneIndex(input, startRune)
		if err != nil {
			return nil, err
		}
		endByte, err := byteIndexForUTF8RuneIndex(input, endRune)
		if err != nil {
			return nil, err
		}
		indices = append(indices, startByte, endByte)
	}
	return indices, nil
}

func matcherRegexp2MatchIndices(matcher Value, input string, region matcherRegionBounds, op matcherOp, capturedEdgeAPI bool) ([]int, bool, bool, error) {
	if indices, hitEnd, requiresEnd, handled, err := matcherLoneSurrogateIndices(matcher, input, region, op); handled {
		return indices, hitEnd, requiresEnd, err
	}
	return matcherRegexp2MatchIndicesInBounds(matcher, input, region, op, capturedEdgeAPI)
}

// regexp2SearchInput keeps the engine's rune offsets aligned with the Apex
// byte offsets used by Matcher regions, groups and cursors.
type regexp2SearchInput struct {
	text    string
	decoded *preparedMatcherInput
}

func matcherRegexp2SearchWindow(matcher Value, input string, region matcherRegionBounds) (regexp2SearchInput, *regexp2Plan, int, error) {
	baseByte := 0
	text := input
	if !matcherUsesFullInputBounds(matcher) {
		baseByte = region.startByte
		text = input[baseByte:region.endByte]
	}
	plan, err := matcherRegexp2PlanForInput(matcher, text)
	if err != nil {
		return regexp2SearchInput{}, nil, 0, err
	}
	subject := regexp2SearchInput{text: text}
	// Grapheme plans use this window even for whole-input searches. Their
	// escaped surrogate literals need the same decoded units as regional searches.
	regional := region.startByte != 0 || region.endByte != len(input)
	if (plan.grapheme != nil || regional && plan.linear == nil) && hasLoneSurrogate(text) {
		subject.decoded = prepareLoneSurrogateMatcherInput(text)
	}
	return subject, plan, baseByte, nil
}

func (s regexp2SearchInput) runeAtByte(offset int) int {
	if s.decoded == nil {
		return utf8.RuneCountInString(s.text[:offset])
	}
	// Region boundaries and saved search cursors are Apex rune boundaries.
	index, _ := s.decoded.runeAtByte(offset)
	return index
}

func (s regexp2SearchInput) runeToByte() func(string, int) (int, error) {
	if s.decoded != nil {
		return byteIndexForRuneIndex
	}
	return byteIndexForUTF8RuneIndex
}

func (s regexp2SearchInput) search(re *regexp2.Regexp, startByte int) (*regexp2.Match, error) {
	return searchRegexp2(re, s.text, func() (*regexp2.Match, error) {
		if s.decoded == nil {
			return re.FindStringMatchStartingAt(s.text, startByte)
		}
		return re.FindRunesMatchStartingAt(s.decoded.runes, s.runeAtByte(startByte))
	})
}

func (s regexp2SearchInput) matchResult(p *regexp2Plan, match *regexp2.Match, baseByte int) ([]int, bool, error) {
	if s.decoded != nil {
		indices := p.preparedMatchByteIndices(s.decoded, match)
		offsetRegexIndices(indices, baseByte)
		return indices, p.matchRequiresEndRunes(s.decoded.runes, match), nil
	}
	indices, err := p.matchByteIndices(s.text, match, 0)
	offsetRegexIndices(indices, baseByte)
	return indices, p.matchRequiresEnd(s.text, match), err
}

func matcherRegexp2MatchIndicesInBounds(matcher Value, input string, region matcherRegionBounds, op matcherOp, capturedEdgeAPI bool) ([]int, bool, bool, error) {
	subject, plan, baseByte, err := matcherRegexp2SearchWindow(matcher, input, region)
	if err != nil {
		return nil, false, false, err
	}
	startByte := region.startByte - baseByte
	endByte := region.endByte - baseByte
	full := op == matcherOpMatches
	limitEnd := full
	// The edge rows cover a one-unit region with more input after the
	// surrogate. Wider regions and other expressions use the base string view.
	// No row covers an empty region, where a transparent match could consume
	// the surrogate after it; the base string view decides.
	emptyRegion := !full && subject.decoded != nil && region.endByte < len(input) && endByte == startByte
	if emptyRegion || (!full && subject.decoded != nil && region.endByte < len(input) && endByte-startByte >= 3 && isLoneSurrogateAt(subject.text, endByte-3)) {
		var supported, lookahead bool
		if !emptyRegion && capturedEdgeAPI && region.endIndex-region.startIndex == 1 {
			supported, lookahead = surrogateLookingAtShape(plan.originalSource)
		}
		switch {
		case !supported:
			// No regional observation for this expression. Use the base string
			// search and its UTF-8 offsets for the decision, groups and end flags.
			subject.decoded = nil
			plan, err = plan.forRawRegion(subject.text)
			if err != nil {
				return nil, false, false, err
			}
		case lookahead && matcherBoolField(matcher, "transparentBounds", false):
			limitEnd = true
		case endByte < len(subject.text):
			// The engine and its hitEnd observer must see the same consuming
			// boundary, including attempted reads on abandoned alternatives.
			end := subject.runeAtByte(endByte)
			clipped := *subject.decoded
			clipped.runes = clipped.runes[:end]
			clipped.bytes = clipped.bytes[:end+1]
			clipped.units = clipped.units[:end+1]
			subject = regexp2SearchInput{text: subject.text[:endByte], decoded: &clipped}
		}
	}
	var requiredStart, requiredEnd int
	if subject.decoded == nil {
		// Region rune offsets are already known; do not recount a long BMP input.
		requiredStart, requiredEnd = region.startRune, region.endRune
		if baseByte != 0 {
			requiredStart, requiredEnd = 0, region.endRune-region.startRune
		}
	} else {
		requiredStart = subject.runeAtByte(startByte)
		requiredEnd = subject.runeAtByte(endByte)
	}
	runesAfterRegion := 0
	if limitEnd && endByte < len(subject.text) {
		runesAfterRegion = subject.runeAtByte(len(subject.text)) - requiredEnd
	}
	match, err := plan.matchStartingAt(subject, startByte, runesAfterRegion, full)
	if err != nil {
		return nil, false, false, err
	}
	hitEnd, err := plan.operationHitEnd(subject, startByte, requiredEnd, true, full)
	if err != nil || match == nil {
		return nil, hitEnd, false, err
	}
	if match.Index != requiredStart {
		return nil, hitEnd, false, nil
	}
	if full && match.Index+match.Length != requiredEnd {
		return nil, hitEnd, false, nil
	}
	indices, requiresEnd, err := subject.matchResult(plan, match, baseByte)
	return indices, hitEnd || requiresEnd, requiresEnd, err
}

// matcherLoneSurrogateIndices decides matches() and lookingAt() over the whole
// of a text that holds a lone surrogate by its code units, with the end state
// read from the same view. handled is false for every other text, region or
// plan, and the string path decides.
func matcherLoneSurrogateIndices(matcher Value, input string, region matcherRegionBounds, op matcherOp) (indices []int, hitEnd, requiresEnd, handled bool, err error) {
	if region.startByte != 0 || region.endByte != len(input) || !mayHoldLoneSurrogate(input) {
		return nil, false, false, false, nil
	}
	plan, err := matcherRegexp2PlanForInput(matcher, input)
	if err != nil {
		return nil, false, false, false, err
	}
	match, offsets, runes, ok, err := plan.loneSurrogateMatch(input, op == matcherOpMatches)
	if !ok || err != nil {
		// Backend failures retry with the ordinary matcher. An Apex exception
		// from the decoded match already decides the operation.
		_, thrown := err.(*apexThrowError)
		return nil, false, false, thrown, err
	}
	observed, err := plan.operationHitEndRunes(runes, true, op == matcherOpMatches)
	if err != nil {
		return nil, false, false, false, err
	}
	if match == nil || match.Index != 0 || (op == matcherOpMatches && match.Length != len(runes)) {
		return nil, observed, false, true, nil
	}
	requiresEnd = plan.matchRequiresEndRunes(runes, match)
	return plan.loneSurrogateIndices(match, offsets), observed || requiresEnd, requiresEnd, true, nil
}

// requireEndProbe returns what a failed find keeps so requireEnd can be
// computed when it is read; nil when the pattern has no end-sensitive node.
func (p *regexp2Plan) requireEndProbe(subject regexp2SearchInput, start, endRune int) *requireEndProbe {
	if len(p.endAssertionGroups) == 0 {
		return nil
	}
	return &requireEndProbe{text: subject.text, start: start, endRune: endRune, decoded: subject.decoded != nil}
}

// requireEndProbe is what a failed find keeps so requireEnd can be computed
// when (and if) it is read.
type requireEndProbe struct {
	text           string
	start, endRune int
	decoded        bool
}

func matcherRegexp2FindIndices(matcher Value, input string, region matcherRegionBounds, startByte int) ([]int, bool, bool, *requireEndProbe, error) {
	subject, plan, baseByte, err := matcherRegexp2SearchWindow(matcher, input, region)
	if err != nil {
		return nil, false, false, nil, err
	}
	startByte = max(startByte, region.startByte) - baseByte
	endRune := subject.runeAtByte(region.endByte - baseByte)
	var match *regexp2.Match
	if subject.decoded != nil {
		match, err = plan.findValidRunesStartingAt(subject.text, subject.decoded.runes, subject.runeAtByte(startByte))
	} else {
		match, err = plan.findValidStartingAt(subject.text, startByte)
	}
	if err != nil {
		return nil, false, false, nil, err
	}
	hitEnd, err := plan.operationHitEnd(subject, startByte, endRune, false, false)
	if err != nil {
		return nil, hitEnd, false, nil, err
	}
	for match != nil && match.Index <= endRune {
		if match.Index+match.Length <= endRune {
			indices, requiresEnd, err := subject.matchResult(plan, match, baseByte)
			return indices, hitEnd || requiresEnd, requiresEnd, nil, err
		}
		match, err = plan.findNextValidWithOffsets(subject.text, match, subject.runeToByte())
		if err != nil {
			return nil, hitEnd, false, nil, err
		}
	}
	return nil, plan.failedFindHitEnd(hitEnd), false, plan.requireEndProbe(subject, startByte, endRune), nil
}

func splitRegexRegexp2(name, pattern, text string, limit int64) ([]string, error) {
	plan, err := compileRegexp2PlanForInput(name, pattern, text)
	if err != nil {
		return nil, err
	}
	if limit == 1 {
		return []string{text}, nil
	}
	if parts, ok := splitLiteralRegexPlan(plan, text, limit); ok {
		return parts, nil
	}
	// Plan searches retry premature timeouts in searchRegexp2. Native
	// ipv4_validation/literal_splits/org.tsv:2-5 pin the escaped-dot results.
	loneInput := hasLoneSurrogate(text)
	var textRunes []rune
	runeToByte := byteIndexForUTF8RuneIndex
	if loneInput {
		textRunes = apexCodeUnitRunes(text)
		runeToByte = byteIndexForRuneIndex
	} else {
		textRunes = []rune(text)
	}
	find := func(previous *regexp2.Match) (*regexp2.Match, error) {
		if previous == nil {
			if loneInput {
				return plan.findValidRunesStartingAt(text, textRunes, 0)
			}
			return plan.findValidStartingAt(text, 0)
		}
		return plan.findNextValidWithOffsets(text, previous, runeToByte)
	}
	part := func(start, end int) string {
		runes := textRunes[start:end]
		if !loneInput {
			return string(runes)
		}
		var out strings.Builder
		writeApexRunes(&out, runes, true)
		return out.String()
	}
	var parts []string
	lastEnd := 0
	splits := int64(0)
	// No native row covers a first search that exhausts its budget; keep the
	// base result (unsplit input). A premature timeout never reaches this
	// point: searchRegexp2 retries it until it succeeds or the budget is spent.
	match, err := find(nil)
	for match != nil {
		if limit > 0 && splits >= limit-1 {
			break
		}
		matchStart := match.Index
		matchEnd := match.Index + match.Length
		if match.Length == 0 && matchStart == 0 {
			match, err = find(match)
			if err != nil {
				return nil, err
			}
			continue
		}
		if matchStart < lastEnd {
			match, err = find(match)
			if err != nil {
				return nil, err
			}
			continue
		}
		parts = append(parts, part(lastEnd, matchStart))
		lastEnd = matchEnd
		splits++
		if matchStart == len(textRunes) {
			break
		}
		match, err = find(match)
		if err != nil {
			return nil, err
		}
	}
	parts = append(parts, part(lastEnd, len(textRunes)))
	if splits == 0 {
		parts = []string{text}
	}
	if limit == 0 && splits > 0 {
		for len(parts) > 0 && parts[len(parts)-1] == "" {
			parts = parts[:len(parts)-1]
		}
	}
	return parts, nil
}

// regexp2SearchFault lets tests model a premature timeout from regexp2's
// approximate clock for one input without suspending the process. Production
// code leaves it nil.
var regexp2SearchFault func(input string) error

// searchRegexp2 runs one regexp2 search for every regex plan route (split,
// matches, find, replace, hitEnd). A resumed process can advance regexp2's
// approximate clock between deadline creation and its first check, so a
// premature timeout is retried; a search that spent its budget is unchanged.
func searchRegexp2(re *regexp2.Regexp, input string, search func() (*regexp2.Match, error)) (*regexp2.Match, error) {
	return retryPrematureRegexTimeout(re.MatchTimeout, func() (*regexp2.Match, error) {
		if fault := regexp2SearchFault; fault != nil {
			if err := fault(input); err != nil {
				return nil, err
			}
		}
		return search()
	})
}

// retryPrematureRegexTimeout reruns search when a regexp2 timeout did not
// come from the search spending its budget. Two cases are premature:
//
//   - The timeout fired before half the budget of wall time: regexp2's
//     approximate clock jumped after a host resume. Wait one clock period so
//     the clock's pending update lands, and rerun, up to one budget's worth
//     of clock periods.
//   - The search ran past half the budget of wall time, but the process used
//     less than half a budget of CPU meanwhile: the host suspended the process
//     while the search was in flight. Rerun once, with a fresh stale-clock
//     allowance, since the clock can still be catching up after the resume.
//
// A search that spent its budget, and every other error, is returned
// unchanged, so genuine timeouts keep their error text and handling.
type regexRetryRuntime struct {
	now    func() time.Time
	sleep  func(time.Duration)
	sample func(time.Time) *regexCPUSample
	cpu    func() (time.Duration, bool)
}

func retryPrematureRegexTimeout(budget time.Duration, search func() (*regexp2.Match, error)) (*regexp2.Match, error) {
	return retryPrematureRegexTimeoutWithRuntime(budget, search, regexRetryRuntime{
		now: regexClock.now, sleep: regexClock.sleep, sample: recentRegexCPUSample, cpu: regexClock.cpuTime,
	})
}

func retryPrematureRegexTimeoutWithRuntime(budget time.Duration, search func() (*regexp2.Match, error), rt regexRetryRuntime) (*regexp2.Match, error) {
	// Count stale-clock reruns instead of timing them, so a suspension during
	// the wait cannot use up the allowance.
	maxStaleRetries := max(int(budget/regexp2.DefaultClockPeriod), 1)
	staleRetries := 0
	suspendedRetry := false
	for {
		started := rt.now()
		sample := rt.sample(started)
		match, err := search()
		if err == nil || !strings.HasPrefix(err.Error(), "match timeout after ") {
			return match, err
		}
		if rt.now().Sub(started) < budget/2 {
			if staleRetries >= maxStaleRetries {
				return match, err
			}
			staleRetries++
			rt.sleep(regexp2.DefaultClockPeriod)
			continue
		}
		if suspendedRetry || !regexSearchWasSuspendedWithCPU(sample, budget, rt.cpu) {
			return match, err
		}
		suspendedRetry = true
		staleRetries = 0
	}
}

// regexTimeSource is the wall and CPU clock behind the premature-timeout
// retry. Production uses the real clocks; tests swap in a virtual one so the
// suspension boundaries are crossed without sleeping. It never changes a
// timeout budget.
type regexTimeSource struct {
	now     func() time.Time
	sleep   func(time.Duration)
	cpuTime func() (time.Duration, bool)
}

var regexClock = regexTimeSource{now: time.Now, sleep: time.Sleep, cpuTime: regexProcessCPUTime}

// regexCPUSample pairs a wall time with the process CPU time read then.
type regexCPUSample struct {
	wall time.Time
	cpu  time.Duration
}

var regexCPUSampleCache atomic.Pointer[regexCPUSample]

// recentRegexCPUSample returns a sample taken at most one clock period before
// now, reading process CPU time at most once per period so successful
// searches stay cheap. It returns nil when CPU time is unavailable.
func recentRegexCPUSample(now time.Time) *regexCPUSample {
	sample := regexCPUSampleCache.Load()
	if sample != nil && !now.Before(sample.wall) && now.Sub(sample.wall) < regexp2.DefaultClockPeriod {
		return sample
	}
	cpu, ok := regexClock.cpuTime()
	if !ok {
		return nil
	}
	sample = &regexCPUSample{wall: now, cpu: cpu}
	regexCPUSampleCache.Store(sample)
	return sample
}

// regexSearchWasSuspended reports whether the whole process used less than
// half a budget of CPU since sample, taken no later than the search started.
// A genuine timeout spins one goroutine for the full budget, so it always
// reads as not suspended.
func regexSearchWasSuspended(sample *regexCPUSample, budget time.Duration) bool {
	return regexSearchWasSuspendedWithCPU(sample, budget, regexClock.cpuTime)
}

func regexSearchWasSuspendedWithCPU(sample *regexCPUSample, budget time.Duration, readCPU func() (time.Duration, bool)) bool {
	if sample == nil {
		return false
	}
	cpu, ok := readCPU()
	return ok && cpu-sample.cpu < budget/2
}

// Only unescaped, printable ASCII literals can bypass the full matcher. Use
// the original pattern: Go literal parsing and translated sources can disagree
// with the matcher's Unicode folding, octal escapes and private assertions.
func splitLiteralRegexPlan(plan *regexp2Plan, text string, limit int64) ([]string, bool) {
	literal := plan.originalSource
	if len(plan.internalGroupNames) != 0 || regexContainsNumericBackreference(plan.source) ||
		literal == "" || literal != plan.source || !utf8.ValidString(text) {
		return nil, false
	}
	for i := 0; i < len(literal); i++ {
		c := literal[i]
		if c < 0x20 || c > 0x7e || strings.ContainsRune(`\.^$|?*+()[]{}`, rune(c)) {
			return nil, false
		}
	}
	n := -1
	if limit > 0 && limit <= int64(len(text)) {
		n = int(limit)
	}
	parts := strings.SplitN(text, literal, n)
	if limit == 0 && len(parts) > 1 {
		for len(parts) > 0 && parts[len(parts)-1] == "" {
			parts = parts[:len(parts)-1]
		}
	}
	return parts, true
}

func regexContainsNumericBackreference(source string) bool {
	inClass := false
	for i := 0; i < len(source); i++ {
		switch source[i] {
		case '\\':
			if i+1 >= len(source) {
				continue
			}
			next := source[i+1]
			if !inClass && next >= '1' && next <= '9' {
				return true
			}
			i++
		case '[':
			inClass = true
		case ']':
			inClass = false
		}
	}
	return false
}

// regexp2 errors identify the syntax failure but do not expose its offset.
// On this error path only, parse original-source prefixes to find the offending
// quantifier. This preserves offsets through quoting and length-changing rewrites.
func danglingRegexQuantifierDescription(pattern string, err error) (string, bool) {
	var parseErr *syntax.Error
	if !errors.As(err, &parseErr) || parseErr.Code != syntax.ErrMissingRepeatArgument {
		return "", false
	}
	for i := 0; i < len(pattern); i++ {
		if !strings.ContainsRune("*+?", rune(pattern[i])) {
			continue
		}
		source, sourceErr := compileRegexp2Source("Pattern.compile", pattern[:i+1])
		if sourceErr != nil {
			continue
		}
		_, prefixErr := regexp2.Compile(regexp2CompileSourceForSyntax(source), regexp2.None)
		var prefixParseErr *syntax.Error
		if errors.As(prefixErr, &prefixParseErr) && prefixParseErr.Code == syntax.ErrMissingRepeatArgument {
			return javaRegexSyntaxMessage(pattern, fmt.Sprintf("Dangling meta character '%c'", pattern[i]), apexStringLength(pattern[:i])), true
		}
	}
	return "", false
}
