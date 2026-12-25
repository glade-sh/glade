package apextest

import "strings"

// Starting a run reads every Apex source of the project for a handful of small
// patterns, and the regular expressions took most of that time. The scanners
// here find exactly what the pattern named in their comment finds.
// TestSourceScannersMatchPatterns compares them on random token sequences.

func isApexSpace(c byte) bool {
	return c == ' ' || c == '\t' || c == '\n' || c == '\f' || c == '\r'
}

func skipApexSpace(source string, i int) int {
	for i < len(source) && isApexSpace(source[i]) {
		i++
	}
	return i
}

func apexWordEnd(source string, i int) int {
	for i < len(source) && isApexIdentifierPart(source[i]) {
		i++
	}
	return i
}

// eachApexWord calls visit with each run of identifier characters. visit
// returns where the search goes on, end or later.
func eachApexWord(source string, visit func(start, end int) int) {
	for i := 0; i < len(source); {
		if !isApexIdentifierPart(source[i]) {
			i++
			continue
		}
		i = visit(i, apexWordEnd(source, i))
	}
}

// hasFoldedLetters reports the two letters outside ASCII that a
// case-insensitive pattern takes for an s or a k.
func hasFoldedLetters(source string) bool {
	return strings.Contains(source, "\u017f") || strings.Contains(source, "\u212a")
}

// identifierAfterSpace returns the identifier that follows at least one space.
func identifierAfterSpace(source string, i int) (start, end int, ok bool) {
	start = skipApexSpace(source, i)
	if start == i || start >= len(source) || !isApexIdentifierStart(source[start]) {
		return 0, 0, false
	}
	return start, apexWordEnd(source, start), true
}

func isTypedVariableModifier(word string) bool {
	switch len(word) {
	case 4, 5, 6, 7, 9, 10, 11:
	default:
		return false
	}
	switch strings.ToLower(word) {
	case "public", "private", "protected", "global", "static", "final", "transient", "testvisible", "with", "without", "inherited", "sharing":
		return true
	}
	return false
}

// typedVariableOffsets is apexTypedVariablePattern.FindAllStringSubmatchIndex.
func typedVariableOffsets(source string) [][]int {
	if hasFoldedLetters(source) {
		return apexTypedVariablePattern.FindAllStringSubmatchIndex(source, -1)
	}
	var out [][]int
	eachApexWord(source, func(start, end int) int {
		if !isApexIdentifierStart(source[start]) {
			return end
		}
		typeStart, typeEnd := start, end
		nameStart, nameEnd, ok := identifierAfterSpace(source, typeEnd)
		if !ok {
			return end
		}
		for isTypedVariableModifier(source[typeStart:typeEnd]) {
			nextStart, nextEnd, more := identifierAfterSpace(source, nameEnd)
			if !more {
				break
			}
			typeStart, typeEnd, nameStart, nameEnd = nameStart, nameEnd, nextStart, nextEnd
		}
		out = append(out, []int{start, nameEnd, typeStart, typeEnd, nameStart, nameEnd})
		return nameEnd
	})
	return out
}

// argumentsAfter returns the text between the parentheses that open at or
// after spaces from i, up to the first closing one.
func argumentsAfter(source string, i int) (start, end int, ok bool) {
	open := skipApexSpace(source, i)
	if open >= len(source) || source[open] != '(' {
		return 0, 0, false
	}
	length := strings.IndexByte(source[open+1:], ')')
	if length < 0 {
		return 0, 0, false
	}
	return open + 1, open + 1 + length, true
}

// sObjectLiteralMatches is apexSObjectLiteralPattern.FindAllStringSubmatchIndex.
func sObjectLiteralMatches(source string) [][]int {
	var out [][]int
	eachApexWord(source, func(start, end int) int {
		if !isApexIdentifierStart(source[start]) {
			return end
		}
		argStart, argEnd, ok := argumentsAfter(source, end)
		if !ok {
			return end
		}
		out = append(out, []int{start, argEnd + 1, start, end, argStart, argEnd})
		return argEnd + 1
	})
	return out
}

// explicitParentRelationshipMatches is
// apexExplicitParentChildRelationshipFromPattern.FindAllStringSubmatchIndex.
func explicitParentRelationshipMatches(source string) [][]int {
	if !strings.Contains(source, "__r") {
		return nil
	}
	var out [][]int
	eachApexWord(source, func(start, end int) int {
		if end-start != len("from") || !strings.EqualFold(source[start:end], "from") {
			return end
		}
		parentStart, parentEnd, ok := identifierAfterSpace(source, end)
		if !ok {
			return end
		}
		dot := skipApexSpace(source, parentEnd)
		if dot >= len(source) || source[dot] != '.' {
			return end
		}
		childStart := skipApexSpace(source, dot+1)
		childEnd := apexWordEnd(source, childStart)
		if childEnd-childStart <= len("__r") || !isApexIdentifierStart(source[childStart]) || !strings.HasSuffix(source[childStart:childEnd], "__r") {
			return end
		}
		out = append(out, []int{start, childEnd, parentStart, parentEnd, childStart, childEnd})
		return childEnd
	})
	return out
}

// newSObjectLiteralMatches is apexNewSObjectLiteralPattern.FindAllStringSubmatchIndex.
func newSObjectLiteralMatches(source string) [][]int {
	var out [][]int
	eachApexWord(source, func(start, end int) int {
		if source[start:end] != "new" {
			return end
		}
		typeStart, typeEnd, ok := identifierAfterSpace(source, end)
		if !ok {
			return end
		}
		argStart, argEnd, ok := argumentsAfter(source, typeEnd)
		if !ok {
			return end
		}
		out = append(out, []int{start, argEnd + 1, typeStart, typeEnd, argStart, argEnd})
		return argEnd + 1
	})
	return out
}

// getAllMatches is apexCustomSettingGetAllPattern.FindAllStringSubmatchIndex.
func getAllMatches(source string) [][]int {
	var out [][]int
	eachApexWord(source, func(start, end int) int {
		dot := skipApexSpace(source, end)
		if !isApexIdentifierStart(source[start]) || dot >= len(source) || source[dot] != '.' {
			return end
		}
		method := skipApexSpace(source, dot+1)
		methodEnd := apexWordEnd(source, method)
		open := skipApexSpace(source, methodEnd)
		if !strings.EqualFold(source[method:methodEnd], "getAll") || open >= len(source) || source[open] != '(' {
			return end
		}
		out = append(out, []int{start, open + 1, start, end})
		return open + 1
	})
	return out
}

// variableFieldAt reads variable.field at i. The field starts with a letter.
func variableFieldAt(source string, i int) (offsets [4]int, ok bool) {
	if i >= len(source) || !isApexIdentifierStart(source[i]) {
		return offsets, false
	}
	dot := apexWordEnd(source, i)
	field := dot + 1
	if field >= len(source) || source[dot] != '.' || !isApexIdentifierStart(source[field]) || source[field] == '_' {
		return offsets, false
	}
	return [4]int{i, dot, field, apexWordEnd(source, field)}, true
}

func isBooleanLiteral(word string) bool {
	return strings.EqualFold(word, "true") || strings.EqualFold(word, "false")
}

// booleanRightMatches is apexVariableFieldBooleanRightLiteralPattern.FindAllStringSubmatchIndex.
func booleanRightMatches(source string) [][]int {
	if hasFoldedLetters(source) {
		return apexVariableFieldBooleanRightLiteralPattern.FindAllStringSubmatchIndex(source, -1)
	}
	return variableComparisons(source, "==", "!=", "=", func(i int) (int, bool) {
		end := apexWordEnd(source, i)
		return end, isBooleanLiteral(source[i:end])
	})
}

// numericRightMatches is apexVariableFieldNumericRightLiteralPattern.FindAllStringSubmatchIndex.
func numericRightMatches(source string) [][]int {
	return variableComparisons(source, "==", "!=", "<=", ">=", "<", ">", "=", func(i int) (int, bool) {
		if i < len(source) && source[i] == '-' {
			i++
		}
		digits := func(from int) int {
			for from < len(source) && source[from] >= '0' && source[from] <= '9' {
				from++
			}
			return from
		}
		boundary := func(at int) bool { return at >= len(source) || !isApexIdentifierPart(source[at]) }
		whole := digits(i)
		if whole < len(source) && source[whole] == '.' {
			if fraction := digits(whole + 1); fraction > whole+1 && boundary(fraction) {
				return fraction, true
			}
		}
		// Without its fraction, 1.5x still matches up to the dot.
		return whole, whole > i && boundary(whole)
	})
}

// variableComparisons finds variable.field, one of the operators, and the
// literal that literal accepts. The operators come longest first.
func variableComparisons(source string, operatorsAndLiteral ...any) [][]int {
	literal := operatorsAndLiteral[len(operatorsAndLiteral)-1].(func(int) (int, bool))
	operators := operatorsAndLiteral[:len(operatorsAndLiteral)-1]
	var out [][]int
	eachApexWord(source, func(start, end int) int {
		offsets, ok := variableFieldAt(source, start)
		if !ok {
			return end
		}
		at := skipApexSpace(source, offsets[3])
		for _, operator := range operators {
			if !strings.HasPrefix(source[at:], operator.(string)) {
				continue
			}
			if literalEnd, ok := literal(skipApexSpace(source, at+len(operator.(string)))); ok {
				out = append(out, []int{start, literalEnd, offsets[0], offsets[1], offsets[2], offsets[3]})
				return literalEnd
			}
		}
		return end
	})
	return out
}

// booleanLeftMatches is apexVariableFieldBooleanLeftLiteralPattern.FindAllStringSubmatchIndex.
func booleanLeftMatches(source string) [][]int {
	if hasFoldedLetters(source) {
		return apexVariableFieldBooleanLeftLiteralPattern.FindAllStringSubmatchIndex(source, -1)
	}
	var out [][]int
	eachApexWord(source, func(start, end int) int {
		at := skipApexSpace(source, end)
		if at+2 > len(source) || source[at+1] != '=' || source[at] != '=' && source[at] != '!' || !isBooleanLiteral(source[start:end]) {
			return end
		}
		offsets, ok := variableFieldAt(source, skipApexSpace(source, at+2))
		if !ok {
			return end
		}
		out = append(out, []int{start, offsets[3], offsets[0], offsets[1], offsets[2], offsets[3]})
		return offsets[3]
	})
	return out
}

// booleanNegationMatches is apexVariableFieldBooleanNegationPattern.FindAllStringSubmatchIndex.
func booleanNegationMatches(source string) [][]int {
	var out [][]int
	for i := 0; i < len(source); {
		at := strings.IndexByte(source[i:], '!')
		if at < 0 {
			break
		}
		at += i
		offsets, ok := variableFieldAt(source, skipApexSpace(source, at+1))
		if !ok {
			i = at + 1
			continue
		}
		out = append(out, []int{at, offsets[3], offsets[0], offsets[1], offsets[2], offsets[3]})
		i = offsets[3]
	}
	return out
}

// numericLeftMatches is apexVariableFieldNumericLeftLiteralPattern.FindAllStringSubmatchIndex.
// A number on the left of a comparison is rare, so the pattern itself only
// runs on a source that has one.
func numericLeftMatches(source string) [][]int {
	for i := 0; i < len(source); i++ {
		if source[i] < '0' || source[i] > '9' {
			continue
		}
		if at := skipApexSpace(source, i+1); at < len(source) && strings.IndexByte("=!<>", source[at]) >= 0 {
			return apexVariableFieldNumericLeftLiteralPattern.FindAllStringSubmatchIndex(source, -1)
		}
	}
	return nil
}

// mayContainFolded reports whether a case-insensitive pattern that needs one of
// the lowercase texts can match source, whose lowercase form is lowered.
func mayContainFolded(source, lowered string, texts ...string) bool {
	for _, text := range texts {
		if strings.Contains(lowered, text) {
			return true
		}
	}
	return hasFoldedLetters(source)
}

// recordTypeInfoCallMatches is apexRecordTypeInfoCallRE.FindAllStringSubmatch.
func recordTypeInfoCallMatches(source string) [][]string {
	if !mayContainFolded(source, strings.ToLower(source), "getrecordtypeinfosby") {
		return nil
	}
	return apexRecordTypeInfoCallRE.FindAllStringSubmatch(source, -1)
}

// getSObjectTypeReturnMatch is apexGetSObjectTypeReturnRE.FindStringSubmatch.
func getSObjectTypeReturnMatch(source string) []string {
	if !mayContainFolded(source, strings.ToLower(source), "getsobjecttype") {
		return nil
	}
	return apexGetSObjectTypeReturnRE.FindStringSubmatch(source)
}
