package dml

import (
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

// This file holds the comparisons of release 0.5.4 for the filters of Get, Update and
// Delete Records, taken from the tag v0.5.4 (internal/dml/automation.go and
// flow_lookup_id_comparison.go) as they were.
//
// Why it is here: 0.5.5 compares many filters as the captured rows of Salesforce say.
// Where no row proves a combination of element, field type, operator and kind of value
// (flowFilterProven in flow_filter_proven.go), the new comparison could find more
// records than 0.5.4 did, and a flow would change or delete them. So every combination
// without a row is answered here, exactly as 0.5.4 answered it, and no flow touches a
// record that it did not touch before without a row that says so.
//
// Each function also reports whether the value that it compared with was empty. 0.5.4
// took a value that it could not read for an empty one. The caller fails the element
// when a record matches only through such a value (flowFilterTainted).
//
// The functions differ from the tag in these ways only. They have new names. They
// report the empty value. The shared comparison of a checkbox with a fixed true or
// false is repaired for both (workflowCheckboxCriteria). And these helpers are those of
// this release, because no difference in them lets a filter find more records:
//
//   - storage.ResolveFieldName: a prefix of a package that the project declares no
//     longer resolves to a field of the project itself, so fewer names resolve.
//   - the relationship names of a parent (dmlRelationshipNameMatches,
//     flowLookupParentReferenceValue, flowRefsRelationshipValue) match with regard to
//     the namespace of the org.
//   - flowFrameReferenceValue also reads a field of a record of an Apex-defined type,
//     which 0.5.4 did not hold.
//
// The helpers that read a stored field or compare a fixed value are copies of the tag,
// here below: this release also finds a field that an older package version stored under
// another name, or loses one, and either could change what a filter finds.
//
// This file goes away in 0.5.6, when each remaining combination has its row.

// flowFilter054Value reads the value that a filter of Get or Update Records compares
// with, as flowRecordUpdateSourceValue of 0.5.4.
func (e *Engine) flowFilter054Value(sourceField string, source storage.Record, sourceDefinition storage.ObjectDefinition, frame *flowFrame) (storage.Value, bool) {
	if value, ok := e.flowFrameReferenceValue(sourceField, frame); ok {
		return value, true
	}
	if frame != nil && frame.saveDecisions {
		if value, ok := e.flowRefsRelationshipValue(sourceField, source, sourceDefinition); ok {
			return value, true
		}
	}
	return flowFilter054ResolvedFieldValue(source, sourceDefinition, e.Org.Namespace, sourceField)
}

// flowFilter054ResolvedFieldValue is sourceRecordResolvedFieldValue of 0.5.4.
func flowFilter054ResolvedFieldValue(source storage.Record, definition storage.ObjectDefinition, namespace, sourceField string) (storage.Value, bool) {
	sourceField = strings.TrimSpace(sourceField)
	if field, ok := storage.ResolveFieldName(definition, namespace, sourceField); ok {
		value, ok := sourceRecordFieldValue(source, field)
		if !ok {
			return storage.NullValue(), true
		}
		return value.Clone(), true
	}
	if value, ok := flowFilter054RelationshipValue(source, definition, namespace, sourceField); ok {
		return value, true
	}
	return storage.Value{}, false
}

// flowFilter054RelationshipValue is sourceRecordRelationshipValue of 0.5.4.
func flowFilter054RelationshipValue(source storage.Record, definition storage.ObjectDefinition, namespace, sourceField string) (storage.Value, bool) {
	dot := strings.LastIndex(sourceField, ".")
	if dot <= 0 || dot == len(sourceField)-1 {
		return storage.Value{}, false
	}
	relationship := strings.TrimSpace(sourceField[:dot])
	field := strings.TrimSpace(sourceField[dot+1:])
	if strings.EqualFold(field, "Id") {
		relationshipNames := []string{relationship}
		if colon := strings.Index(relationship, ":"); colon > 0 {
			relationshipNames = append(relationshipNames, strings.TrimSpace(relationship[:colon]))
		}
		for apiName, fieldDef := range definition.Fields {
			if fieldDef.Type != storage.FieldReference {
				continue
			}
			matched := false
			for _, relationshipName := range relationshipNames {
				if dmlRelationshipNameMatches(namespace, storage.ParentRelationshipName(fieldDef), relationshipName) {
					matched = true
					break
				}
			}
			if !matched {
				continue
			}
			value, ok := sourceRecordFieldValue(source, apiName)
			if !ok {
				return storage.NullValue(), true
			}
			return value.Clone(), true
		}
	}
	return storage.Value{}, false
}

// flowFilter054CoreLookupCriteria is evaluateFlowCoreLookupCriteria of 0.5.4, with its
// evaluateFlowCoreStringCriteria.
func flowFilter054CoreLookupCriteria(item storage.WorkflowCriteriaItem, record storage.Record, definition storage.ObjectDefinition, namespace string) (bool, bool) {
	operation := strings.ToLower(strings.TrimSpace(item.Operation))
	if (operation == "startswith" || operation == "endswith") && strings.TrimSpace(item.SourceField) == "" {
		fieldName, ok := storage.ResolveFieldName(definition, namespace, strings.TrimSpace(item.Field))
		if ok && definition.Fields[fieldName].Type == storage.FieldString {
			if value, present := record.Fields[fieldName]; present && value.Kind == storage.ValueString {
				want := trimFormulaLiteral(item.Value)
				if operation == "startswith" {
					return strings.HasPrefix(value.String, want), true
				}
				return strings.HasSuffix(value.String, want), true
			}
		}
	}
	return flowFilter054Criteria(item, record, definition, namespace)
}

// flowFilter054FieldValue is formulaFieldValue of 0.5.4.
func flowFilter054FieldValue(record storage.Record, field string) formulaValue {
	if field == "Id" {
		if record.ID == "" {
			return formulaValue{kind: formulaNull}
		}
		return formulaValue{kind: formulaString, text: string(record.ID)}
	}
	if record.ExplicitNulls[field] {
		return formulaValue{kind: formulaNull}
	}
	value, ok := workflowStoredField(record, field)
	if !ok || value.Kind == storage.ValueNull {
		return formulaValue{kind: formulaNull}
	}
	return formulaStorageValue(value)
}

// flowFilter054Criteria is evaluateWorkflowCriteria of 0.5.4 for a filter of a flow: the
// comparison of a field with a fixed value. Is Changed, which no filter has, is left
// out.
func flowFilter054Criteria(item storage.WorkflowCriteriaItem, record storage.Record, definition storage.ObjectDefinition, namespace string) (bool, bool) {
	field, ok := storage.ResolveFieldName(definition, namespace, strings.TrimSpace(item.Field))
	if !ok || field == "" {
		return false, false
	}
	want := trimFormulaLiteral(item.Value)
	if matches, compared := workflowCheckboxCriteria(item.Operation, definition.Fields[field], record, field, want); compared {
		return matches, true
	}
	text := formulaValue{kind: formulaString, text: want}
	switch strings.ToLower(strings.TrimSpace(item.Operation)) {
	case "", "equals", "equal", "eq":
		return compareFormulaValues(flowFilter054FieldValue(record, field), text, "="), true
	case "notequal", "not equal", "notequals", "not equals", "ne":
		if want == "" && flowFilter054FieldValue(record, field).blank() {
			return false, true
		}
		return !compareFormulaValues(flowFilter054FieldValue(record, field), text, "="), true
	case "greaterthan", "greater than", "gt":
		return compareFormulaValues(flowFilter054FieldValue(record, field), text, ">"), true
	case "greaterthanorequalto", "greater than or equal", "greater than or equal to", "gte", "ge":
		return compareFormulaValues(flowFilter054FieldValue(record, field), text, ">="), true
	case "lessthan", "less than", "lt":
		return compareFormulaValues(flowFilter054FieldValue(record, field), text, "<"), true
	case "lessthanorequalto", "less than or equal", "less than or equal to", "lte", "le":
		return compareFormulaValues(flowFilter054FieldValue(record, field), text, "<="), true
	case "contains":
		value, ok := record.Fields[field]
		return ok && strings.Contains(workflowValueString(value), want), true
	case "notcontain", "doesnotcontain":
		value, ok := record.Fields[field]
		return !ok || !strings.Contains(workflowValueString(value), want), true
	case "isnull", "isblank", "isempty":
		blank := flowFilter054FieldValue(record, field).blank()
		if strings.EqualFold(want, "false") {
			return !blank, true
		}
		return blank, true
	case "in":
		value := record.Fields[field]
		for _, part := range strings.Split(want, ";") {
			if strings.EqualFold(workflowValueString(value), strings.TrimSpace(part)) {
				return true, true
			}
		}
		return false, true
	case "notin":
		value := record.Fields[field]
		for _, part := range strings.Split(want, ";") {
			if strings.EqualFold(workflowValueString(value), strings.TrimSpace(part)) {
				return false, true
			}
		}
		return true, true
	default:
		return false, false
	}
}

// flowFilter054Blank reports a value that the text comparisons of 0.5.4 took for empty.
func flowFilter054Blank(value storage.Value) bool {
	return workflowValueString(value) == ""
}

// flowFilter054Get is evaluateFlowLookupCriteriaCached of 0.5.4 for a criterion without a
// formula.
func (e *Engine) flowFilter054Get(item *storage.WorkflowCriteriaItem, target storage.Record, targetDefinition storage.ObjectDefinition, source storage.Record, sourceDefinition storage.ObjectDefinition, frame *flowFrame, cache *flowLookupSourceCache) (matches, ok, blank bool) {
	if strings.TrimSpace(item.SourceField) == "" {
		matches, ok = flowFilter054CoreLookupCriteria(*item, target, targetDefinition, e.Org.Namespace)
		return matches, ok, trimFormulaLiteral(item.Value) == ""
	}
	var resolved flowLookupSourceCache
	if cache != nil && cache.done {
		resolved = *cache
	} else {
		resolved.done = true
		resolved.targetField, resolved.fieldOK = storage.ResolveFieldName(targetDefinition, e.Org.Namespace, strings.TrimSpace(item.Field))
		if resolved.fieldOK && resolved.targetField != "" {
			resolved.value, resolved.valueOK = e.flowFilter054Value(item.SourceField, source, sourceDefinition, frame)
			if !resolved.valueOK && frame != nil && frame.saveDecisions {
				// Create and Update after-save frames agree, with a missing parent
				// reading as null (flow_record_lookup_parent_ref/org.tsv, 62.0 and 67.0).
				resolved.value, resolved.valueOK = e.flowLookupParentReferenceValue(item.SourceField, source, sourceDefinition, frame.apiVersion)
			}
		}
		if cache != nil {
			*cache = resolved
		}
	}
	targetField := resolved.targetField
	if !resolved.fieldOK || targetField == "" || !resolved.valueOK {
		return false, false, false
	}
	sourceValue := resolved.value
	targetValue, targetOK := sourceRecordFieldValue(target, targetField)
	if !targetOK {
		targetValue = storage.NullValue()
	}
	field := targetDefinition.Fields[targetField]
	none := sourceValue.Kind == "" || sourceValue.Kind == storage.ValueNull
	switch strings.ToLower(strings.TrimSpace(item.Operation)) {
	case "in", "notin", "not in":
		if !flowCapturedVariable(frame, item.SourceField, true) {
			return false, false, false
		}
		if sourceValue.Kind != storage.ValueList && sourceValue.Kind != storage.ValueNull {
			return false, false, false
		}
		if !flowLookupCollectionFieldSupported(field) {
			return false, false, false
		}
		found := false
		for _, element := range sourceValue.List {
			equal, supported := flowLookupCollectionValuesEqual(field, targetValue, element)
			if !supported {
				return false, false, false
			}
			if equal {
				found = true
				break
			}
		}
		if strings.EqualFold(strings.ReplaceAll(strings.TrimSpace(item.Operation), " ", ""), "notin") {
			return !found, true, none
		}
		return found, true, none
	case "", "equals", "equal", "eq":
		return e.flowFilter054IDValuesEqual(targetDefinition, targetField, targetValue, sourceValue), true, none
	case "notequal", "not equal", "notequals", "not equals", "ne":
		return !e.flowFilter054IDValuesEqual(targetDefinition, targetField, targetValue, sourceValue), true, none
	case "contains":
		return strings.Contains(workflowValueString(targetValue), workflowValueString(sourceValue)), true, flowFilter054Blank(sourceValue)
	case "notcontain", "doesnotcontain":
		return !strings.Contains(workflowValueString(targetValue), workflowValueString(sourceValue)), true, flowFilter054Blank(sourceValue)
	case "isnull", "isblank":
		return targetValue.Kind == storage.ValueNull, true, none
	case "lessthanorequalto", "less than or equal", "less than or equal to", "lte", "le":
		if targetValue.Kind == storage.ValueNull && (sourceValue.Kind == storage.ValueInteger || sourceValue.Kind == storage.ValueDecimal) {
			return false, true, false
		}
		if (targetValue.Kind != storage.ValueInteger && targetValue.Kind != storage.ValueDecimal) || (sourceValue.Kind != storage.ValueInteger && sourceValue.Kind != storage.ValueDecimal) {
			return false, false, false
		}
		return compareFormulaValues(formulaStorageValue(targetValue), formulaStorageValue(sourceValue), "<="), true, false
	default:
		return false, false, false
	}
}

// flowFilter054Update is evaluateFlowRecordUpdateCriterion of 0.5.4.
func (e *Engine) flowFilter054Update(item storage.WorkflowCriteriaItem, candidate storage.Record, targetDefinition storage.ObjectDefinition, source storage.Record, sourceDefinition storage.ObjectDefinition, frame *flowFrame) (matches, ok, blank bool) {
	if strings.TrimSpace(item.SourceField) == "" {
		matches, ok = flowFilter054Criteria(item, candidate, targetDefinition, e.Org.Namespace)
		return matches, ok, trimFormulaLiteral(item.Value) == ""
	}
	fieldName, ok := storage.ResolveFieldName(targetDefinition, e.Org.Namespace, strings.TrimSpace(item.Field))
	if !ok || fieldName == "" {
		return false, false, false
	}
	targetValue, ok := sourceRecordFieldValue(candidate, fieldName)
	if !ok {
		targetValue = storage.NullValue()
	}
	sourceValue, ok := e.flowFilter054Value(item.SourceField, source, sourceDefinition, frame)
	if !ok {
		return false, false, false
	}
	field := targetDefinition.Fields[fieldName]
	none := sourceValue.Kind == "" || sourceValue.Kind == storage.ValueNull
	switch strings.ToLower(strings.TrimSpace(item.Operation)) {
	case "", "equals", "equal", "eq":
		if fieldName == "Id" {
			return e.flowFilter054IDValuesEqual(targetDefinition, fieldName, targetValue, sourceValue), true, none
		}
		return storageValuesEqual(field, targetValue, sourceValue), true, none
	case "notequal", "not equal", "notequals", "not equals", "ne":
		if fieldName == "Id" {
			return !e.flowFilter054IDValuesEqual(targetDefinition, fieldName, targetValue, sourceValue), true, none
		}
		return !storageValuesEqual(field, targetValue, sourceValue), true, none
	case "contains":
		return strings.Contains(workflowValueString(targetValue), workflowValueString(sourceValue)), true, flowFilter054Blank(sourceValue)
	case "notcontain", "doesnotcontain":
		return !strings.Contains(workflowValueString(targetValue), workflowValueString(sourceValue)), true, flowFilter054Blank(sourceValue)
	case "isnull", "isblank":
		return targetValue.Kind == storage.ValueNull, true, none
	default:
		return false, false, false
	}
}

// flowFilter054Delete is one criterion of evaluateFlowRecordDeleteCriteria of 0.5.4.
func (e *Engine) flowFilter054Delete(del storage.FlowRecordDelete, item storage.WorkflowCriteriaItem, candidate storage.Record, targetDefinition, sourceDefinition storage.ObjectDefinition, source storage.Record, frame *flowFrame, namespace string) (matches, ok, blank bool) {
	if frame != nil && item.SourceField != "" && (flowCoreDeleteCriteriaShape(del, targetDefinition, namespace) || flowExplicitIDDeleteCriteria(del, item, frame)) {
		if _, scalar := frame.scalars[flowFrameKey(item.SourceField)]; scalar {
			return e.flowFilter054Get(&item, candidate, targetDefinition, source, sourceDefinition, frame, nil)
		}
	}
	if item.SourceField != "" {
		if frame != nil {
			if sourceValue, ok := e.flowFrameReferenceValue(item.SourceField, frame); ok {
				itemCopy := item
				itemCopy.Value = workflowValueString(sourceValue)
				itemCopy.SourceField = ""
				matches, ok := flowFilter054Criteria(itemCopy, candidate, targetDefinition, namespace)
				return matches, ok, itemCopy.Value == ""
			}
		}
		fieldName, ok := storage.ResolveFieldName(sourceDefinition, namespace, item.SourceField)
		if !ok {
			return false, false, false
		}
		sourceValue, ok := source.Fields[fieldName]
		// A self-delete filter reads $Record.Id from the stored record identity.
		selfIDFilter := strings.EqualFold(targetDefinition.APIName, source.Object) && strings.EqualFold(item.Field, "Id") && strings.EqualFold(item.Operation, "equals")
		if (selfIDFilter || e.capturedBranchedAfterSave) && strings.EqualFold(fieldName, "Id") && source.ID != "" {
			sourceValue, ok = sourceRecordFieldValue(source, fieldName)
		}
		if !ok {
			sourceValue = storage.NullValue()
		}
		itemCopy := item
		itemCopy.Value = workflowValueString(sourceValue)
		itemCopy.SourceField = ""
		matches, ok := flowFilter054Criteria(itemCopy, candidate, targetDefinition, namespace)
		return matches, ok, itemCopy.Value == ""
	}
	matches, ok = flowFilter054Criteria(item, candidate, targetDefinition, namespace)
	return matches, ok, trimFormulaLiteral(item.Value) == ""
}

// flowFilter054IDValuesEqual is flowLookupIDValuesEqual of 0.5.4.
func (e *Engine) flowFilter054IDValuesEqual(definition storage.ObjectDefinition, fieldName string, left, right storage.Value) bool {
	field := definition.Fields[fieldName]
	if fieldName == "Id" || field.Type == storage.FieldID {
		leftID, rightID := idFromStorageValue(left), idFromStorageValue(right)
		if storage.ValidateID(leftID) == nil && storage.ValidateID(rightID) == nil {
			if leftID == rightID {
				return true
			}
			if fieldName == "Id" {
				if _, exact := e.Org.Objects[definition.APIName].Records[rightID]; exact {
					return false
				}
			}
			return leftID == flowAlternateRecordID(rightID)
		}
	}
	return storageValuesEqual(field, left, right)
}
