package dml

import (
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

func (e *Engine) applyOpportunityLineItemDerivedFields(record *storage.Record, input, prior storage.Record) (derivedField string, bothPricesChanged bool) {
	if e == nil || e.Org == nil || record == nil || !strings.EqualFold(record.Object, "OpportunityLineItem") {
		return "", false
	}
	unit, unitPresent := input.GetField("UnitPrice")
	total, totalPresent := input.GetField("TotalPrice")
	unitPresent = unitPresent && unit.Kind != storage.ValueNull
	totalPresent = totalPresent && total.Kind != storage.ValueNull
	definition := e.Org.Objects["OpportunityLineItem"].Definition
	if unitPresent && totalPresent {
		if prior.ID == "" {
			return "", false
		}
		priorUnit, _ := prior.GetField("UnitPrice")
		priorTotal, _ := prior.GetField("TotalPrice")
		unitChanged := !opportunityLineItemPricesEqual(definition.Fields["UnitPrice"], unit, priorUnit)
		totalChanged := !opportunityLineItemPricesEqual(definition.Fields["TotalPrice"], total, priorTotal)
		if unitChanged && totalChanged {
			return "", true
		}
		if !unitChanged && !totalChanged {
			quantity, quantityPresent := input.GetField("Quantity")
			priorQuantity, _ := prior.GetField("Quantity")
			if !quantityPresent || opportunityLineItemPricesEqual(definition.Fields["Quantity"], quantity, priorQuantity) {
				return "", false
			}
			totalPresent = true
		} else {
			totalPresent = totalChanged
		}
	} else if !unitPresent && !totalPresent {
		quantity, quantityPresent := input.GetField("Quantity")
		if !quantityPresent || quantity.Kind == storage.ValueNull {
			return "", false
		}
		total, totalPresent = record.GetField("TotalPrice")
		if !totalPresent || total.Kind == storage.ValueNull {
			return "", false
		}
	}
	name, formula := "TotalPrice", "Quantity * UnitPrice"
	if totalPresent {
		name, formula = "UnitPrice", "TotalPrice / Quantity"
	}
	field := storage.Field{APIName: name, Type: storage.FieldCalculated, DisplayType: "CURRENCY", Formula: formula, Scale: 2, ScaleSpecified: true}
	if value, _, resolved := EvaluateRecordFormulaValueInOrgWithOptions(formula, field, e.Org, definition, *record, e.formulaEvaluationOptions()); resolved {
		if record.Fields == nil {
			record.Fields = make(map[string]storage.Value)
		}
		record.Fields[name] = value
		return name, false
	}
	return "", false
}

// A queried currency value can have more trailing zeros than the stored value.
func opportunityLineItemPricesEqual(field storage.Field, left, right storage.Value) bool {
	if storage.FieldValuesEqual(field, left, right) {
		return true
	}
	leftPrice, leftOK := summaryNumericRat(left)
	rightPrice, rightOK := summaryNumericRat(right)
	return leftOK && rightOK && leftPrice.Cmp(rightPrice) == 0
}
