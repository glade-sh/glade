package automation

import (
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

// flowApexActionLiteral completes an input of an Apex action: a constant stands
// for its value, and a text stays marked as text, so that "007" or "true" is not
// read as a number or a Boolean.
func flowApexActionLiteral(update *storage.WorkflowFieldUpdate, value flowValueXML, constants []flowConstantXML) {
	reference := strings.TrimSpace(value.ElementReference)
	constant, isConstant := flowConstantMap(constants)[strings.ToLower(reference)]
	switch {
	case reference != "" && isConstant:
		value = constant
		update.SourceField, update.Formula, update.LiteralValue = "", "", flowLiteralValue(value)
		// A constant 7.0 arrives as 7, a literal 7.0 as 7.0.
		// NATIVE flow_action_inputs Decimal_const, Decimal_lit istest 62.0.
		if value.NumberValue != "" && strings.Contains(update.LiteralValue, ".") {
			update.LiteralValue = strings.TrimRight(strings.TrimRight(update.LiteralValue, "0"), ".")
		}
	case reference != "" || update.SourceField != "" || strings.TrimSpace(update.Formula) != "":
		return
	}
	update.FlowLiteralString = value.StringValue != "" || value.EmptyStringValue
}
