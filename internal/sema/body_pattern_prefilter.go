package sema

import (
	"regexp"
	"strings"
)

// The body checks run a fixed set of patterns over every method body. Most
// bodies cannot match most of them, and the regexp engine still pays its full
// setup cost to find that out. Each helper below first tests for text the
// pattern cannot match without, then runs the unchanged pattern. A skipped
// search returns nil, which is what the pattern itself returns when it finds
// nothing, so callers see identical results.
//
// A case-insensitive keyword is only used as a prefilter when none of its
// letters has a non-ASCII case fold. That excludes k (Kelvin sign) and s (long
// s); TestBodyPatternPrefilterKeywordFolds enforces it.

// semaContainsFoldASCII reports whether s contains lower, an all-lowercase
// ASCII letter keyword, ignoring ASCII case.
func semaContainsFoldASCII(s, lower string) bool {
	if len(lower) == 0 {
		return true
	}
	first := lower[0]
	for i := 0; i+len(lower) <= len(s); i++ {
		if s[i]|0x20 != first {
			continue
		}
		j := 1
		for j < len(lower) && s[i+j]|0x20 == lower[j] {
			j++
		}
		if j == len(lower) {
			return true
		}
	}
	return false
}

func semaHasByte(s string, c byte) bool {
	return strings.IndexByte(s, c) >= 0
}

// enhancedForLocalPattern needs "for", "(" and ":".
func semaEnhancedForLocalMatches(body string) [][]int {
	if !semaHasByte(body, ':') || !semaHasByte(body, '(') || !semaContainsFoldASCII(body, "for") {
		return nil
	}
	return enhancedForLocalPattern.FindAllStringSubmatchIndex(body, -1)
}

// forHeaderPattern needs "for" and "(".
func semaForHeaderCanMatch(body string) bool {
	return semaHasByte(body, '(') && semaContainsFoldASCII(body, "for")
}

func semaForHeaderSubmatches(body string) [][]int {
	if !semaForHeaderCanMatch(body) {
		return nil
	}
	return forHeaderPattern.FindAllStringSubmatchIndex(body, -1)
}

func semaForHeaderMatches(body string) [][]int {
	if !semaForHeaderCanMatch(body) {
		return nil
	}
	return forHeaderPattern.FindAllStringIndex(body, -1)
}

// catchLocalPattern needs "catch", "(" and ")".
func semaCatchLocalMatches(body string) [][]int {
	if !semaHasByte(body, '(') || !semaHasByte(body, ')') || !semaContainsFoldASCII(body, "catch") {
		return nil
	}
	return catchLocalPattern.FindAllStringSubmatchIndex(body, -1)
}

// assignmentPattern needs "=".
func semaAssignmentMatches(body string) [][]int {
	if !semaHasByte(body, '=') {
		return nil
	}
	return assignmentPattern.FindAllStringSubmatchIndex(body, -1)
}

// dottedAssignmentPattern needs "." and "=".
func semaDottedAssignmentMatches(body string) [][]int {
	if !semaHasByte(body, '=') || !semaHasByte(body, '.') {
		return nil
	}
	return dottedAssignmentPattern.FindAllStringSubmatchIndex(body, -1)
}

// callPattern needs "(".
func semaCallMatches(body string) [][]int {
	if !semaHasByte(body, '(') {
		return nil
	}
	return callPattern.FindAllStringSubmatchIndex(body, -1)
}

// constructorPattern needs "new" and "(".
func semaConstructorMatches(body string) [][]int {
	if !semaHasByte(body, '(') || !semaContainsFoldASCII(body, "new") {
		return nil
	}
	return constructorPattern.FindAllStringSubmatchIndex(body, -1)
}

// returnPattern needs "return" and ";".
func semaReturnMatches(body string) [][]int {
	if !semaHasByte(body, ';') || !semaContainsFoldASCII(body, "return") {
		return nil
	}
	return returnPattern.FindAllStringSubmatchIndex(body, -1)
}

// parameterizedClassMemberAccessPattern needs "<", ">" and ".".
func semaParameterizedClassMemberAccessMatches(code string) [][]int {
	if !semaHasByte(code, '<') || !semaHasByte(code, '>') || !semaHasByte(code, '.') {
		return nil
	}
	return parameterizedClassMemberAccessPattern.FindAllStringSubmatchIndex(code, -1)
}

// semaFallbackLocalDeclMatches runs one of the line-oriented fallback
// declaration patterns used by collectBodyScopesWithLocalDeclMatches.
func semaFallbackLocalDeclMatches(pattern *regexp.Regexp, body string) [][]int {
	switch pattern {
	case wrappedLocalDeclPattern:
		// Needs a line break between the type and the name, then "=".
		if !semaHasByte(body, '\n') || !semaHasByte(body, '=') {
			return nil
		}
	case noSpaceGenericLocalDeclPattern:
		// Needs type arguments or array brackets directly before the name.
		if !semaHasByte(body, '>') && !semaHasByte(body, ']') {
			return nil
		}
	}
	return pattern.FindAllStringSubmatchIndex(body, -1)
}
