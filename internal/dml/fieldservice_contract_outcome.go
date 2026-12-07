package dml

import (
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

func (e *Engine) validateFieldServiceContractInsert(record storage.Record) error {
	switch record.Object {
	case "ContractLineItem":
		if fieldServiceDatePresent(record, "EndDate") && !fieldServiceDatePresent(record, "StartDate") {
			return dmlErrorf("FIELD_INTEGRITY_EXCEPTION", []string{"StartDate"},
				"If you set an end date, you must also set a start date.")
		}
	case "ContractLineOutcome":
		return e.validateContractLineOutcomeInsert(record)
	}
	return nil
}

func (e *Engine) validateContractLineOutcomeInsert(record storage.Record) error {
	definition := e.Org.Objects[record.Object].Definition
	filterField, filterAvailable := definition.Fields["RecordsetFilterCriteriaId"]
	filterID := fieldServiceReference(record, "RecordsetFilterCriteriaId")
	if filterID != "" {
		filter, _, found := formulaParentRecord(*e.Org, filterField, filterID)
		source, _ := filter.GetField("SourceObject")
		if found && !strings.EqualFold(source.String, record.Object) {
			return dmlErrorf("FIELD_INTEGRITY_EXCEPTION", []string{"RecordsetFilterCriteriaId"},
				"The filter criteria isn't available for Contract Line Outcomes. Enter a different filter criteria, or remove it.")
		}
	}
	missingFilter := filterAvailable && filterID == ""
	filterError := Error{
		StatusCode: "FIELD_INTEGRITY_EXCEPTION",
		Message:    "The Recordset Filter Criteria field is required.",
		Fields:     []string{"RecordsetFilterCriteriaId"},
	}
	lineField := definition.Fields["ContractLineItemId"]
	line, _, found := formulaParentRecord(*e.Org, lineField, fieldServiceReference(record, "ContractLineItemId"))
	if found && fieldServiceReference(line, "AssetId") == "" {
		failure := dmlError{
			code:    "INVALID_INPUT",
			message: contractLineMissingAssetMessage(line),
			fields:  []string{"ContractLineItemId"},
		}
		if missingFilter {
			failure.additionalErrors = []Error{filterError}
		}
		return failure
	}
	if missingFilter {
		return dmlErrorf(filterError.StatusCode, filterError.Fields, "%s", filterError.Message)
	}
	return nil
}

func contractLineMissingAssetMessage(line storage.Record) string {
	var missing []string
	if !fieldServiceDatePresent(line, "StartDate") {
		missing = append(missing, "Start Date")
	}
	if !fieldServiceDatePresent(line, "EndDate") {
		missing = append(missing, "End Date")
	}
	if len(missing) == 0 {
		return "The selected Contract Line Item doesn't have an Asset Name."
	}
	return "The selected Contract Line Item is missing this information: " + strings.Join(append(missing, "Asset Name"), ", ")
}

func fieldServiceDatePresent(record storage.Record, field string) bool {
	value, present := record.GetField(field)
	return present && value.Kind != storage.ValueNull
}
