package dml

import "github.com/glade-sh/glade/internal/storage"

// flowTextID is an Id as a flow writes it to a text field or compares it with one:
// 18 characters. Text is compared as text, so the 15 characters of the same Id do
// not match. NATIVE flow_id_in_text/org.tsv istest 50.0 62.0 67.0 68.0. Apex saved
// before API 50 keeps the answer of v0.5.4.
func (e *Engine) flowTextID(field storage.Field, value storage.Value) storage.Value {
	if value.Kind != storage.ValueID || field.Type != storage.FieldString || field.APIName == "Id" || e.EarlierRefusalsOnly {
		return value
	}
	return storage.StringValue(storage.ID18(string(value.ID)))
}

func (e *Engine) flowTextIDNamed(definition storage.ObjectDefinition, name string, value storage.Value) storage.Value {
	namespace := ""
	if e.Org != nil {
		namespace = e.Org.Namespace
	}
	if field, ok := storage.ResolveFieldName(definition, namespace, name); ok {
		return e.flowTextID(definition.Fields[field], value)
	}
	return value
}

// flowRecordID is the Id of a flow's record as the value of a field, if sourceField
// is the Id. NATIVE flow_id_in_text/org.tsv istest 50.0 62.0 67.0 68.0.
func flowRecordID(field storage.Field, record storage.Record, sourceField string, options ...FormulaEvaluationOptions) (storage.Value, bool) {
	if sourceField != "Id" || record.ID == "" || !firstFormulaOptions(options).FlowRecordID {
		return storage.Value{}, false
	}
	if field.Type == storage.FieldString {
		return storage.StringValue(storage.ID18(string(record.ID))), true
	}
	return storage.IDValue(record.ID), true
}

// flowFormulaIDs gives a formula of a flow the Ids of its records as text with 18
// characters. NATIVE flow_id_in_text/org.tsv lenRec, lenGet and ByFormula__c.
func (e *Engine) flowFormulaIDs(record *storage.Record, frame *flowFrame) {
	if e.EarlierRefusalsOnly || frame == nil {
		return
	}
	for name, value := range record.Fields {
		if value.Kind == storage.ValueID {
			record.Fields[name] = storage.StringValue(storage.ID18(string(value.ID)))
		}
	}
	if own := frame.records[flowFrameKey("$Record")]; record.ID == "" && own.ID != "" && !flowApexRecord(own) {
		record.ID = storage.ID(storage.ID18(string(own.ID)))
	}
}
