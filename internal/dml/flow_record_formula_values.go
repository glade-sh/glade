package dml

import "strings"

func flowFormulaUsesRecordVariables(expression string, frame *flowFrame) bool {
	if frame == nil {
		return false
	}
	for _, token := range tokenizeFormula(expression) {
		if token.typ != formulaTokenIdent {
			continue
		}
		root, _, dotted := strings.Cut(token.text, ".")
		if !dotted {
			continue
		}
		// Get Records also supplies a record variable. Its value belongs to
		// this interview, not the triggering record's relationship graph.
		key := flowFrameKey(root)
		if _, found := frame.lookupOutputs[key]; found {
			return true
		}
		variable, declared := frame.variables[key]
		if declared && !variable.IsCollection && strings.EqualFold(variable.DataType, "SObject") {
			return true
		}
	}
	return false
}
