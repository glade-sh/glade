package vm

import (
	"maps"
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/dml"
	"github.com/glade-sh/glade/internal/storage"
)

// The interview holds references into the Apex heap. A record in a Flow
// collection is just a handle, including when its value is null.
type flowApexObjects struct {
	vm     *VM
	values []Value
	refs   map[uint64]int
}

func (o *flowApexObjects) record(v Value) storage.Record {
	if o.refs == nil {
		o.refs = make(map[uint64]int)
	}
	index, found := o.refs[v.Ref]
	if !found || v.Ref == 0 {
		index = len(o.values)
		o.values = append(o.values, v)
		if v.Ref != 0 {
			o.refs[v.Ref] = index
		}
	}
	return storage.Record{Object: v.Type, Fields: map[string]storage.Value{
		dml.FlowApexInstance: storage.IntegerValue(int64(index)),
	}}
}

func (o *flowApexObjects) value(r storage.Record) (Value, bool) {
	ref, ok := r.Fields[dml.FlowApexInstance]
	if o == nil || !ok || ref.Integer < 0 || ref.Integer >= int64(len(o.values)) {
		return Null, false
	}
	return o.values[ref.Integer], true
}

// A write replaces just the objects on the path to the edited field.
// Siblings and existing list elements keep their original references.
func copyFlowApexObject(v Value) Value {
	if v.Kind == ValueObject {
		v.Ref = newValueRef()
		v.Fields = maps.Clone(v.Fields)
	}
	return v
}

func (o *flowApexObjects) Copy(r storage.Record) storage.Record {
	v, _ := o.value(r)
	return o.record(copyFlowApexObject(v))
}

func (o *flowApexObjects) field(v Value, name string) (string, Value, string) {
	if field, owner, ok := o.vm.lookupField(v.Type, name); ok {
		slot := o.vm.instanceFieldStorageName(v.Type, owner, field)
		value, found := v.Fields[slot]
		if !found {
			value = Null
		}
		return slot, value, field.Type
	}
	slot, value, found := objectFieldValue(v, name)
	if !found {
		return name, Null, ""
	}
	return slot, value, value.Type
}

func (o *flowApexObjects) Read(r storage.Record, path string) (dml.FlowApexField, bool) {
	v, _ := o.value(r)
	var typ string
	for part := range strings.SplitSeq(path, ".") {
		if v.Kind != ValueObject {
			return dml.FlowApexField{}, false
		}
		_, v, typ = o.field(v, part)
	}
	if v.Kind == ValueList || v.Kind == ValueNull && (strings.HasPrefix(strings.ToLower(typ), "list<") || strings.HasSuffix(typ, "[]")) {
		items := make([]storage.Record, len(v.Coll.GetList()))
		for i, item := range v.Coll.GetList() {
			items[i] = o.record(item)
		}
		return dml.FlowApexField{Items: items}, true
	}
	// Dates and other boxed scalars still use their storage representation.
	if value, err := storageValueFromVM(v); err == nil {
		return dml.FlowApexField{Scalar: value}, true
	}
	if v.Kind == ValueObject {
		return dml.FlowApexField{Object: o.record(v)}, true
	}
	return dml.FlowApexField{}, false
}

func (o *flowApexObjects) Write(r storage.Record, path string, field dml.FlowApexField) (storage.Record, bool) {
	root, _ := o.value(r)
	root, ok := o.replace(root, path, field)
	if !ok {
		return r, false
	}
	return o.record(root), true
}

func (o *flowApexObjects) replace(v Value, path string, field dml.FlowApexField) (Value, bool) {
	if v.Kind != ValueObject {
		return Null, false
	}
	name, rest, nested := strings.Cut(path, ".")
	slot, old, typ := o.field(v, name)
	var updated Value
	switch {
	case nested:
		child, ok := o.replace(old, rest, field)
		if !ok {
			return Null, false
		}
		updated = child
	case field.Items != nil:
		items := make([]Value, len(field.Items))
		for i, item := range field.Items {
			items[i], _ = o.value(item)
		}
		updated = List(items...)
		updated.Type = typ
	case field.Object.Fields != nil:
		updated, _ = o.value(field.Object)
	default:
		updated = vmValueFromStorage(field.Scalar)
		if updated.Kind == ValueString {
			switch canonicalApexScalarType(typ) {
			case "Integer", "Long", "Decimal", "Double", "Boolean":
				if literal, err := parseLiteral(updated.Text); err == nil {
					updated = literal
				}
			}
		}
		if typed, err := coerceAssignable(typ, updated); err == nil {
			updated = typed
		}
	}
	out := copyFlowApexObject(v)
	if out.Fields == nil {
		out.Fields = make(map[string]Value)
	}
	out.Fields[slot] = updated
	return out, true
}

func (o *flowApexObjects) Names(record storage.Record) []string {
	v, _ := o.value(record)
	return slices.Sorted(maps.Keys(v.Fields))
}

func (o *flowApexObjects) actionValue(field dml.FlowApexField) Value {
	if field.Items != nil {
		values := make([]Value, len(field.Items))
		for i, item := range field.Items {
			values[i], _ = o.value(item)
		}
		return List(values...)
	}
	if value, ok := o.value(field.Object); ok {
		return value
	}
	return vmValueFromStorage(field.Scalar)
}

func (o *flowApexObjects) actionOutput(value Value) dml.FlowApexField {
	if value.Kind == ValueList {
		records := make([]storage.Record, len(value.Coll.GetList()))
		for i, item := range value.Coll.GetList() {
			records[i] = o.record(item)
		}
		return dml.FlowApexField{Items: records}
	}
	return dml.FlowApexField{Object: o.record(value)}
}
