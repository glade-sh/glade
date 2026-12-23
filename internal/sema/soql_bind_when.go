package sema

import (
	"regexp"
	"strings"
)

var semaWhenTypeVariable = regexp.MustCompile(`(?i)\bwhen\s+([A-Za-z_][A-Za-z0-9_]*(?:\s*\.\s*[A-Za-z_][A-Za-z0-9_]*)*)\s+([A-Za-z_][A-Za-z0-9_]*)\s*\{`)

// semaWhenTypeBindings collects the variables that the branches
// `when Type name { ... }` of a switch declare between start and limit. Such a
// variable is visible in its own branch only.
//
// NATIVE a_when a_whenidx a_whencall a_whenfor a_whenself a_whenout s_when internal/apextest/testdata/conformance/soql_bind_operands/org.tsv anonymous 50.0, 62.0, 67.0, 68.0, saved 50.0, 62.0, 67.0, 68.0
func semaWhenTypeBindings(source string, start, limit int, spans semaCodeSpans) []semaScopedBinding {
	var bindings []semaScopedBinding
	for _, match := range semaWhenTypeVariable.FindAllStringSubmatchIndex(source[start:limit], -1) {
		brace := start + match[1] - 1
		end := semaMatchingCodeBrace(source, brace, spans)
		if end < 0 {
			end = limit
		}
		bindings = append(bindings, semaScopedBinding{
			name:     source[start+match[4] : start+match[5]],
			typeName: strings.TrimSpace(source[start+match[2] : start+match[3]]),
			start:    brace,
			end:      end,
		})
	}
	return bindings
}
