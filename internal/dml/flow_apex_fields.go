package dml

import (
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

// FlowApexInstance identifies an Apex value in this interview.
const FlowApexInstance = "\x00apexInstance"

// FlowApexObjects keeps Apex references in the VM. Only a selected field
// crosses the interpreter boundary. An empty collection has non-nil Items.
type FlowApexObjects interface {
	Read(storage.Record, string) (FlowApexField, bool)
	Write(storage.Record, string, FlowApexField) (storage.Record, bool)
	Copy(storage.Record) storage.Record
	Names(storage.Record) []string
}

type FlowApexField struct {
	Scalar storage.Value
	Object storage.Record
	Items  []storage.Record
}

func (input *FlowInterviewInput) SetApexObjects(objects FlowApexObjects) {
	input.apex = objects
}

func flowApexRecord(record storage.Record) bool {
	_, ok := record.Fields[FlowApexInstance]
	return ok
}

// A frame can hold an SObject or a handle into this interview's Apex heap.
// Never project a handle's private key as a user field.
func (f *flowFrame) readField(record storage.Record, path string) (FlowApexField, bool) {
	if flowApexRecord(record) {
		if f.apex == nil {
			return FlowApexField{}, false
		}
		return f.apex.Read(record, path)
	}
	value, ok := record.Fields[path]
	return FlowApexField{Scalar: value}, ok
}

func (f *flowFrame) writeField(record storage.Record, path string, value FlowApexField) (storage.Record, bool) {
	if flowApexRecord(record) {
		if f.apex == nil {
			return record, false
		}
		return f.apex.Write(record, path, value)
	}
	if value.Scalar.Kind == "" {
		return record, false
	}
	if record.Fields == nil {
		record.Fields = make(map[string]storage.Value)
	}
	record.Fields[path] = value.Scalar.Clone()
	delete(record.ExplicitNulls, path)
	return record, true
}

func (f *flowFrame) scalarField(record storage.Record, path string) (storage.Value, bool) {
	field, ok := f.readField(record, path)
	return field.Scalar, ok && field.Scalar.Kind != ""
}

func (f *flowFrame) apexPath(target string) (string, string, bool) {
	if f == nil || f.apex == nil {
		return "", "", false
	}
	root, path, dotted := strings.Cut(strings.TrimSpace(target), ".")
	key := flowFrameKey(root)
	return key, path, dotted && flowApexRecord(f.records[key])
}

func (f *flowFrame) apexField(reference string) (FlowApexField, bool) {
	key, path, ok := f.apexPath(reference)
	if !ok {
		return FlowApexField{}, false
	}
	return f.readField(f.records[key], path)
}

func (f *flowFrame) apexFormulaReference(reference string) (formulaValue, bool, bool) {
	if field, ok := f.apexField(reference); ok && field.Scalar.Kind != "" {
		return formulaStorageValue(field.Scalar), true, true
	}
	return formulaValue{}, false, false
}

func (f *flowFrame) setApexField(target string, field FlowApexField) bool {
	key, path, apex := f.apexPath(target)
	if !apex {
		return false
	}
	updated, ok := f.writeField(f.records[key], path, field)
	if ok {
		f.records[key] = updated
		f.assigned[key] = true
		f.assigned[flowFrameKey(target)] = true
	}
	// An unresolved Apex path must never become a dotted scalar.
	return true
}

func (f *flowFrame) setScalar(target string, value storage.Value) {
	if !f.setApexField(target, FlowApexField{Scalar: value}) {
		f.scalars[flowFrameKey(target)] = value
	}
}

func (f *flowFrame) setCollection(target string, records []storage.Record) {
	if records == nil {
		records = []storage.Record{}
	}
	if !f.setApexField(target, FlowApexField{Items: records}) {
		f.collections[flowFrameKey(target)] = records
	}
}

func (f *flowFrame) mapRecords(source []storage.Record, mappings []storage.WorkflowFieldUpdate) []storage.Record {
	mapped := make([]storage.Record, 0, len(source))
	for _, row := range source {
		out := row.Clone()
		for _, mapping := range mappings {
			var field FlowApexField
			if mapping.SourceField != "" {
				var ok bool
				field, ok = f.readField(row, mapping.SourceField)
				if !ok {
					continue
				}
			} else if mapping.LiteralValue != "" {
				field.Scalar = storage.StringValue(mapping.LiteralValue)
			} else {
				continue
			}
			out, _ = f.writeField(out, mapping.Field, field)
		}
		mapped = append(mapped, out)
	}
	return mapped
}

func (f *flowFrame) mergeRecords(left, right storage.Record) storage.Record {
	merged := left.Clone()
	var names []string
	if flowApexRecord(right) {
		names = f.apex.Names(right)
	} else {
		for name := range right.Fields {
			names = append(names, name)
		}
	}
	for _, name := range names {
		if field, ok := f.readField(right, name); ok {
			merged, _ = f.writeField(merged, name, field)
		}
	}
	return merged
}

func (f *flowFrame) assignmentSource(reference string) (storage.Record, bool) {
	if r, ok := f.records[flowFrameKey(reference)]; ok {
		return r, true
	}
	field, ok := f.apexField(reference)
	return field.Object, ok && flowApexRecord(field.Object)
}

func (f *flowFrame) assignmentRecord(record storage.Record) storage.Record {
	if f.apex != nil && flowApexRecord(record) {
		return f.apex.Copy(record)
	}
	return record.Clone()
}

// Whole-list assignment copies each element independently. Adding one
// element copies just that operand, even if a list contains it twice.
func (f *flowFrame) assignmentRecords(records []storage.Record) []storage.Record {
	items := make([]storage.Record, len(records))
	for i, record := range records {
		items[i] = f.assignmentRecord(record)
	}
	return items
}

func (e *Engine) assignFlowApexField(assignment storage.FlowAssignment, frame *flowFrame) bool {
	if _, _, apex := frame.apexPath(assignment.Target); !apex {
		return false
	}
	var field FlowApexField
	if items, ok := frame.flowCollection(assignment.SourceField); ok {
		field.Items = frame.assignmentRecords(items)
	} else if child, found := frame.assignmentSource(assignment.SourceField); found && flowApexRecord(child) {
		field.Object = frame.assignmentRecord(child)
	} else {
		value, found := e.flowFrameValue(assignment, frame)
		if !found {
			return false
		}
		field.Scalar = value
	}
	return frame.setApexField(assignment.Target, field)
}

// ApexObjects returns the heap shared by the interview and its subflows.
func (c FlowActionContext) ApexObjects() FlowApexObjects {
	if c.frame == nil {
		return nil
	}
	return c.frame.apex
}

// ApexInput resolves whole objects, collections and paths for an action.
// SObject inputs still use their database projections.
func (c FlowActionContext) ApexInput(reference string) (FlowApexField, bool) {
	if c.ApexObjects() == nil {
		return FlowApexField{}, false
	}
	if field, ok := c.frame.apexField(reference); ok {
		return field, true
	}
	key := flowFrameKey(reference)
	if r, ok := c.Records[key]; ok && flowApexRecord(r) {
		return FlowApexField{Object: r}, true
	}
	if rows, ok := c.Collections[key]; ok && (strings.EqualFold(c.frame.variables[key].DataType, "Apex") || len(rows) > 0 && flowApexRecord(rows[0])) {
		return FlowApexField{Items: rows}, true
	}
	return FlowApexField{}, false
}

// SetApexOutput binds a returned object or list to its declared destination.
func (c FlowActionContext) SetApexOutput(target string, objects FlowApexObjects, field FlowApexField) {
	if c.frame == nil || c.frame.setApexField(target, field) {
		return
	}
	key := flowFrameKey(target)
	variable := c.frame.variables[key]
	if !strings.EqualFold(variable.DataType, "Apex") {
		return
	}
	// A record or event start can receive its first Apex value here.
	if c.frame.apex == nil {
		c.frame.apex = objects
	}
	delete(c.frame.scalars, key)
	if variable.IsCollection {
		c.frame.setCollection(target, field.Items)
	} else {
		c.frame.records[key] = field.Object
	}
	c.frame.assigned[key] = true
}
