package automation

import (
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

// flowDecisionCondition is a condition of a decision or of a Collection Filter.
func flowDecisionCondition(raw flowXML, condition flowConditionXML, formulas map[string]string, variables map[string]flowVariableXML, process bool) (storage.WorkflowCriteriaItem, bool) {
	left := firstNonBlank(flowVariableRecordField(condition.LeftValueReference, variables), flowRecordSourceFieldReference(condition.LeftValueReference), strings.TrimSpace(condition.LeftValueReference))
	if left == "" {
		return storage.WorkflowCriteriaItem{}, false
	}
	item := storage.WorkflowCriteriaItem{
		Field:     left,
		Operation: flowOperator(strings.TrimSpace(condition.Operator)),
		Value:     flowDecisionRightValue(condition.RightValue),
	}
	if value, ok := flowRecordStringConstantOperand(raw, condition); ok {
		item.Value = value
	}
	if !process {
		flowDecisionResources(&item, raw, condition, formulas)
	}
	flowVariableEmptyOperand(&item, condition, variables)
	return item, true
}

// flowDecisionResources gives a condition the resources that only the loader knows: the
// expression of a formula on either side, the value of a constant, and a label, which a
// formula can read (NATIVE flow_decisions/org.tsv, 62.0).
func flowDecisionResources(item *storage.WorkflowCriteriaItem, raw flowXML, condition flowConditionXML, formulas map[string]string) {
	left := strings.ToLower(strings.TrimSpace(condition.LeftValueReference))
	if expression, ok := formulas[left]; ok {
		item.FieldFormula = expression
	}
	reference := strings.TrimSpace(condition.RightValue.ElementReference)
	if reference == "" || item.Value != "{!"+reference+"}" {
		return
	}
	if expression, ok := formulas[strings.ToLower(reference)]; ok {
		item.Formula, item.Value = expression, ""
		return
	}
	if len(reference) > len("$Label.") && strings.EqualFold(reference[:len("$Label.")], "$Label.") {
		item.Formula, item.Value = reference, ""
		return
	}
	for name, value := range flowConstantMap(raw.Constants) {
		if strings.EqualFold(name, reference) {
			if literal := flowLiteralValue(value); literal != "" {
				item.Value = literal
			}
			return
		}
	}
}

func flowAllConditions(rule flowDecisionRuleXML) []int {
	all := make([]int, len(rule.Conditions))
	for i := range all {
		all[i] = i
	}
	return all
}

// flowOutcomeNeedsInterview reports an outcome that compares with a resource, tests the
// value of a formula, or has a logic with NOT. A flow of a save reads the globals on the
// left by themselves.
func flowOutcomeNeedsInterview(raw flowXML, rule flowDecisionRuleXML) bool {
	if _, ok := flowConditionLogicGroups(rule.ConditionLogic, len(rule.Conditions)); !ok && storage.FlowLogicValid(rule.ConditionLogic, len(rule.Conditions)) {
		return true
	}
	for i, condition := range rule.Conditions {
		if flowFormulaOnLeft(raw, condition) != nil && !flowTestsBooleanFormulas(raw, rule, []int{i}) {
			return true
		}
		left := strings.ToLower(strings.TrimSpace(condition.LeftValueReference))
		if flowDeclaresCollection(raw, left) {
			return true
		}
		if strings.TrimSpace(condition.RightValue.ElementReference) != "" && (!strings.HasPrefix(left, "$") || strings.HasPrefix(left, "$record.") || strings.HasPrefix(left, "$record__prior.")) {
			return true
		}
	}
	return false
}

func flowDeclaresCollection(raw flowXML, name string) bool {
	for _, variable := range raw.Variables {
		if variable.IsCollection && strings.EqualFold(strings.TrimSpace(variable.Name), name) {
			return true
		}
	}
	return false
}

func flowFormulaOnLeft(raw flowXML, condition flowConditionXML) *flowFormulaXML {
	for i := range raw.Formulas {
		if strings.EqualFold(strings.TrimSpace(raw.Formulas[i].Name), strings.TrimSpace(condition.LeftValueReference)) {
			return &raw.Formulas[i]
		}
	}
	return nil
}

// flowTestsOneFormula reports conditions that one formula can hold: a hierarchy setting
// against a field, or Boolean formulas alone.
func flowTestsOneFormula(raw flowXML, rule flowDecisionRuleXML, group []int) bool {
	for _, i := range group {
		if flowSetupFieldReference(rule.Conditions[i].LeftValueReference) != "" {
			return true
		}
	}
	return flowTestsBooleanFormulas(raw, rule, group)
}

// flowTestsBooleanFormulas reports conditions that all ask whether a Boolean formula is
// true or false.
func flowTestsBooleanFormulas(raw flowXML, rule flowDecisionRuleXML, group []int) bool {
	for _, i := range group {
		condition := rule.Conditions[i]
		formula := flowFormulaOnLeft(raw, condition)
		if formula == nil || !strings.EqualFold(strings.TrimSpace(formula.DataType), "Boolean") || strings.TrimSpace(condition.RightValue.BooleanValue) == "" {
			return false
		}
		if operator := strings.TrimSpace(condition.Operator); !strings.EqualFold(operator, "EqualTo") && !strings.EqualFold(operator, "NotEqualTo") {
			return false
		}
	}
	return true
}
