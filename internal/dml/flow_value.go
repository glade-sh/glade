package dml

import (
	"encoding/json"
	"strings"
	"time"

	"github.com/glade-sh/glade/internal/storage"
)

// A flow names its values by reference: a field of a record, a variable, the output of
// an element, a global variable. This file is the one place that says what a reference
// stands for when a filter compares with it or an element writes it: a value, nothing
// (null), or a value that exists and that Glade cannot read. Get, Update and Delete
// Records, Update Records on $Record, the inputs of a subflow and the assignments to
// $Record all ask flowReadReference.
//
// Taken for an empty text, a value that Glade cannot read would find every record that
// has a value with Not Equal To, Contains and the comparisons, and Update Records would
// empty the field. A written value and an input of a subflow fail the element before it
// changes anything (flowBindWrites). A filter never compares with such a value: it fails
// the element for a record that its other filters leave open (flow_filter.go). The error
// names the flow, the element and the resource. This holds for every API version.
//
// The other readers of the engine are as they were. Where they hold a null for a value
// that is not empty, the null carries what it stands for (flowStandIn, flowKept): they
// see a null as before, a copy takes the mark along, any new value replaces it, and
// flowReadReference reads it.

type flowReadState uint8

const (
	// flowUnsaid: nothing here reads the reference. The element goes its own way, which
	// is an error of its own for most.
	flowUnsaid flowReadState = iota
	flowNull
	flowKnown
	// flowUnread: the value exists, and Glade does not have it.
	flowUnread
)

type flowRead struct {
	state    flowReadState
	value    storage.Value // For flowKnown.
	resource string        // For flowUnread: what Glade cannot read.
	note     string        // For flowUnread: where the flow holds it, such as "the default of key".
	// base marks a value or a null that the readers of the engine give by themselves.
	base bool
	// fails marks an unread value whose use fails in Salesforce too. The uses that go
	// on with other unread values, as up to 0.5.5, fail with it as well.
	fails bool
}

func flowReadOf(value storage.Value) flowRead {
	if value.Kind == "" || value.Kind == storage.ValueNull {
		return flowRead{state: flowNull}
	}
	return flowRead{state: flowKnown, value: value}
}

func flowUnreadOf(resource string) flowRead {
	return flowRead{state: flowUnread, resource: resource}
}

// what names an unread value in an error.
func (read flowRead) what() string {
	if read.note == "" {
		return read.resource
	}
	return read.resource + " (" + read.note + ")"
}

const (
	flowStandInMark = "\x00flow stands for "
	flowKeptMark    = "\x00flow keeps "
)

// flowFormulaResource begins the name of a formula that has no answer (flowFormulaUnread).
const flowFormulaResource = "the formula "

// flowStandIn is a null that stands for a resource: the default of a variable, or what a
// variable was assigned. note says which, for an error.
func flowStandIn(resource, note string) storage.Value {
	return storage.Value{Kind: storage.ValueNull, String: flowStandInMark + resource + "\x00" + note}
}

// flowKept is a null that stands for a value which the other readers took for empty.
func flowKept(value storage.Value) storage.Value {
	text, err := json.Marshal(value)
	if err != nil {
		return storage.NullValue()
	}
	return storage.Value{Kind: storage.ValueNull, String: flowKeptMark + string(text)}
}

// flowStoodFor reads the mark of a null: the value that it keeps, or the resource that it
// stands for with its note.
func flowStoodFor(value storage.Value) (resource, note string, kept *storage.Value, ok bool) {
	if value.Kind != storage.ValueNull || value.String == "" {
		return "", "", nil, false
	}
	if text, found := strings.CutPrefix(value.String, flowKeptMark); found {
		var held storage.Value
		if json.Unmarshal([]byte(text), &held) != nil {
			return "", "", nil, false
		}
		return "", "", &held, true
	}
	text, ok := strings.CutPrefix(value.String, flowStandInMark)
	resource, note, _ = strings.Cut(text, "\x00")
	return resource, note, nil, ok
}

// flowPlain is a value without what it stands for, as a record stores it.
func flowPlain(value storage.Value) storage.Value {
	if _, _, _, stands := flowStoodFor(value); stands {
		return storage.NullValue()
	}
	return value
}

// flowSeedDefault gives a variable that the interview starts with a null the mark of its
// default, when Glade has no value for that default.
func flowSeedDefault(variable storage.FlowVariable, frame *flowFrame) {
	key := flowFrameKey(variable.Name)
	if value, set := frame.scalars[key]; set && value.Kind == storage.ValueNull && value.String == "" && variable.UnreadReference != "" && !variable.IsCollection {
		frame.scalars[key] = flowStandIn(variable.UnreadReference, "the default of "+variable.Name)
	}
}

// neverRead reports a global variable that the interview does not hold, such as $Label,
// $Organization, $Profile, $Setup and $Api. flowGlobalValue reads some of them. The list
// is closed.
func neverRead(reference string) bool {
	root, path, _ := strings.Cut(strings.ToLower(strings.TrimSpace(reference)), ".")
	switch root {
	case "$record", "$record__prior", "$user", "$globalconstant":
		return false
	case "$flow":
		return path == "interviewguid" || path == "interviewstarttime"
	}
	return strings.HasPrefix(root, "$")
}

// flowReadReference says what a filter value, a written value or an input stands for.
// marked is the reference for which the loader has no source, source the one that the
// readers of the engine know. own is set for the filter of an update of the record
// itself, which reads the fields of that record as they are now.
func (e *Engine) flowReadReference(marked, source string, record storage.Record, definition storage.ObjectDefinition, frame *flowFrame, own bool) flowRead {
	if record.Object == "Case" || record.Object == "Task" || record.Object == "Opportunity" {
		record = e.flowStatusFlagsAt(record, frame != nil && frame.beforeSave)
	}
	if marked = strings.TrimSpace(marked); marked != "" {
		return e.flowReadResource(marked, record, definition, frame)
	}
	if source = strings.TrimSpace(source); source == "" {
		return flowRead{}
	}
	if flowCapturedVariable(frame, source, true) {
		key := flowFrameKey(source)
		if _, set := frame.scalars[key]; !set && !frame.assigned[key] {
			return flowRead{state: flowNull, base: true}
		}
	}
	if own {
		if read, field := e.flowReadOwnField(source, record, definition, frame); field {
			return read
		}
	}
	value, ok := e.flowRecordUpdateSourceValue(source, record, definition, frame)
	if !ok && frame != nil && frame.saveDecisions {
		// A parent that is not there reads as null (flow_record_lookup_parent_ref/org.tsv).
		if _, variable := frame.variables[flowFrameKey(source)]; !variable {
			value, ok = e.flowLookupParentReferenceValue(source, record, definition, frame.apiVersion)
		}
	}
	if ok && value.Kind != "" && value.Kind != storage.ValueNull {
		return flowRead{state: flowKnown, value: value, base: true}
	}
	if resource, note, kept, stands := flowStoodFor(value); ok && stands {
		if kept != nil {
			return flowReadOf(*kept)
		}
		if strings.HasPrefix(resource, flowFormulaResource) {
			return flowRead{state: flowUnread, resource: resource, note: note}
		}
		read := e.flowReadResource(resource, record, definition, frame)
		read.note = note
		return read
	}
	if read := e.flowReadSource(source, record, definition, frame); read.state != flowUnsaid {
		return read
	}
	if ok {
		return flowRead{state: flowNull, base: true}
	}
	return flowRead{}
}

// flowReadOwnField reads a field of the record that the element filters, as a query
// answers it. field is false for a reference to something else.
func (e *Engine) flowReadOwnField(reference string, record storage.Record, definition storage.ObjectDefinition, frame *flowFrame) (read flowRead, field bool) {
	name, prefixed := reference, false
	if len(reference) > 8 && strings.EqualFold(reference[:8], "$Record.") {
		name, prefixed = reference[8:], true
	}
	if !prefixed && frame != nil {
		// A variable can have the name of the field.
		_, declared := frame.variables[flowFrameKey(reference)]
		if _, set := frame.scalars[flowFrameKey(reference)]; declared || set {
			return flowRead{}, false
		}
	}
	resolved, ok := storage.ResolveFieldName(definition, e.Org.Namespace, name)
	if !ok || resolved == "" {
		return flowRead{}, false
	}
	value, known := e.flowQueriedFieldValue(record, definition, resolved)
	if !known {
		return flowRead{}, true
	}
	return flowReadOf(value), true
}

// flowReadSource reads what the readers of the engine leave out or take for empty: the
// default of a variable that nothing has set, a field of the running user, a formula, a
// checkbox, the owner and the times of the record, and a field of a parent over any
// number of lookups.
func (e *Engine) flowReadSource(reference string, record storage.Record, definition storage.ObjectDefinition, frame *flowFrame) flowRead {
	if frame != nil {
		if variable, declared := frame.variables[flowFrameKey(reference)]; declared {
			return e.flowReadUnsetVariable(variable, record, definition, frame)
		}
	}
	read := e.flowReadPath(reference, record, definition, frame)
	if frame != nil && frame.processInterview && read.state != flowUnread {
		return flowRead{} // A process reads its values as before.
	}
	return read
}

func (e *Engine) flowReadPath(reference string, record storage.Record, definition storage.ObjectDefinition, frame *flowFrame) flowRead {
	if user, path := flowUserPath(reference); user {
		return e.flowReadUser(reference, path)
	}
	root, rest, dotted := strings.Cut(reference, ".")
	if frame != nil {
		if how := frame.failed[flowFrameKey(root)]; dotted && how != "" {
			return flowFailedAction(reference, how)
		}
		if fields, ran := frame.returned[flowFrameKey(root)]; ran {
			if _, whole := frame.actionOutputs[flowFrameKey(root)]; whole && !dotted {
				return flowRead{} // The engine holds what the action returned as a whole.
			}
			return flowReadReturned(fields, rest, reference)
		}
	}
	if !dotted {
		if strings.HasPrefix(reference, "$") {
			return flowRead{}
		}
		if name, ok := storage.ResolveFieldName(definition, e.Org.Namespace, reference); ok && name != "" {
			if value, known := e.flowQueriedFieldValue(record, definition, name); known {
				return flowReadOf(value)
			}
			if isCalculatedOrSummaryField(definition.Fields[name]) {
				return flowUnreadOf("$Record." + name) // It has a value, and Glade cannot calculate it.
			}
		}
		return flowRead{}
	}
	if frame != nil {
		if _, _, apex := frame.apexPath(reference); apex {
			return flowRead{}
		}
	}
	value, found, unknown := e.flowPathValue(reference, record, definition, frame)
	switch {
	case unknown:
		if _, parent := relationshipLookupField(definition, e.Org.Namespace, root); parent {
			return flowUnreadOf("$Record." + reference)
		}
		return flowUnreadOf(reference)
	case found:
		return flowReadOf(value)
	}
	return flowRead{}
}

// flowReadUnsetVariable reads a variable for which the frame holds nothing. Its default
// stands until the first value, also a null. Without a default it is empty.
func (e *Engine) flowReadUnsetVariable(variable storage.FlowVariable, record storage.Record, definition storage.ObjectDefinition, frame *flowFrame) flowRead {
	key := flowFrameKey(variable.Name)
	_, set := frame.scalars[key]
	_, held := frame.records[key]
	_, listed := frame.collections[key]
	if set || held || listed || frame.assigned[key] || variable.IsCollection {
		return flowRead{}
	}
	switch strings.ToLower(strings.TrimSpace(variable.DataType)) {
	case "string", "number", "currency", "boolean", "date", "datetime":
	default:
		return flowRead{}
	}
	if variable.UnreadReference != "" {
		read := e.flowReadResource(variable.UnreadReference, record, definition, frame)
		read.note = "the default of " + variable.Name
		return read
	}
	// The loader stores a null for a text variable without a default. One without that
	// null has a default that Glade does not model.
	if variable.DefaultValue == nil && !variable.DefaultUnknown && !strings.EqualFold(strings.TrimSpace(variable.DataType), "String") {
		return flowRead{state: flowNull}
	}
	return flowRead{}
}

// flowVariableEmpty reports a simple variable that holds nothing and that nothing has
// assigned. One that was assigned a value which the frame does not hold is not empty,
// nor is a text variable without the null that the loader stores for one without a
// default.
func flowVariableEmpty(reference string, frame *flowFrame) bool {
	key := flowFrameKey(reference)
	variable, declared := frame.variables[key]
	value := frame.scalars[key]
	if !declared || variable.IsCollection || variable.UnreadReference != "" || frame.assigned[key] || value.Kind != "" && value.Kind != storage.ValueNull || value.String != "" {
		return false
	}
	switch strings.ToLower(strings.TrimSpace(variable.DataType)) {
	case "sobject", "apex":
		return false
	case "string":
		return variable.DefaultValue != nil && variable.DefaultValue.Kind == storage.ValueNull
	}
	return variable.DefaultValue == nil && !variable.DefaultUnknown || variable.DefaultValue != nil && variable.DefaultValue.Kind == storage.ValueNull
}

// flowVariableValue is the value that a simple variable holds in the interview.
func flowVariableValue(reference string, frame *flowFrame) (storage.Value, bool) {
	key := flowFrameKey(reference)
	variable, declared := frame.variables[key]
	value, set := frame.scalars[key]
	if !declared || !set || variable.IsCollection || value.Kind == "" || value.Kind == storage.ValueList {
		return storage.Value{}, false
	}
	return flowPlain(value), true
}

// flowAssignedRecordValue reads the source of an assignment that the interview does not
// hold: a field of the record that started the flow, another variable that nothing has
// set, or the date and time of the interview, into a variable or a collection of that
// type. Only a value of the type of the variable is taken: how Salesforce turns one type
// into another is not built for these, and a text variable has its own captured reader.
func (e *Engine) flowAssignedRecordValue(assignment storage.FlowAssignment, frame *flowFrame) (storage.Value, bool) {
	if e == nil || e.Org == nil || frame == nil || assignment.Formula != "" || strings.Contains(assignment.Target, ".") {
		return storage.Value{}, false
	}
	variable, declared := frame.variables[flowFrameKey(assignment.Target)]
	if !declared || strings.EqualFold(strings.TrimSpace(variable.DataType), "String") && !variable.IsCollection {
		return storage.Value{}, false
	}
	record, held := frame.records[flowFrameKey("$Record")]
	object, modeled := storage.ResolveObjectName(*e.Org, record.Object)
	if !held || !modeled {
		return storage.Value{}, false
	}
	definition := e.Org.Objects[object].Definition
	reference := strings.TrimSpace(assignment.SourceField)
	var read flowRead
	switch _, other := frame.variables[flowFrameKey(reference)]; {
	case other:
		read = e.flowReadReference("", reference, record, definition, frame, false)
	case strings.EqualFold(reference, "$Flow.CurrentDate") || strings.EqualFold(reference, "$Flow.CurrentDateTime"):
		read = e.flowReadResource(reference, record, definition, frame)
	default:
		if len(reference) > 8 && strings.EqualFold(reference[:8], "$Record.") {
			reference = reference[8:]
		}
		name, ok := storage.ResolveFieldName(definition, e.Org.Namespace, reference)
		if strings.Contains(reference, ".") || !ok || name == "" {
			return storage.Value{}, false
		}
		if value, known := e.flowQueriedFieldValue(record, definition, name); known {
			read = flowReadOf(value)
		}
	}
	switch read.state {
	case flowNull:
		return storage.NullValue(), true // Nothing there.
	case flowKnown:
		value := flowDayOrTime(read.value, variable.DataType)
		return value, flowCorePrimitiveItem(variable.DataType, value)
	}
	return storage.Value{}, false
}

// flowDayOrTime gives a Date variable the day of a time in GMT, and a DateTime variable
// the start of a day in GMT (NATIVE flow_variable_values/org.tsv at_toDay, day_toAt, 62.0).
func flowDayOrTime(value storage.Value, dataType string) storage.Value {
	switch {
	case value.Kind == storage.ValueDateTime && strings.EqualFold(strings.TrimSpace(dataType), "Date"):
		if at, err := time.Parse(time.RFC3339Nano, value.String); err == nil {
			return storage.DateValue(at.UTC().Format("2006-01-02"))
		}
	case value.Kind == storage.ValueDate && strings.EqualFold(strings.TrimSpace(dataType), "DateTime"):
		return storage.DateTimeValue(value.String + "T00:00:00Z")
	}
	return value
}

// flowValueFitsField reports a value of the kind that a field stores, so that it is
// written as it is.
func flowValueFitsField(value storage.Value, field storage.Field) bool {
	switch field.Type {
	case storage.FieldString, storage.FieldPicklist:
		return value.Kind == storage.ValueString || value.Kind == storage.ValueNull
	case storage.FieldInteger, storage.FieldDecimal:
		return value.Kind == storage.ValueInteger || value.Kind == storage.ValueDecimal || value.Kind == storage.ValueNull
	case storage.FieldDate:
		return value.Kind == storage.ValueDate || value.Kind == storage.ValueNull
	case storage.FieldDateTime:
		return value.Kind == storage.ValueDateTime || value.Kind == storage.ValueNull
	case storage.FieldBoolean:
		return value.Kind == storage.ValueBoolean || value.Kind == storage.ValueNull // The write refuses it.
	}
	return false
}

// flowReadResource reads a reference for which the loader has no source. The global
// variables of neverRead have no reader. What the interview or a record holds is read,
// and is null when that is known to be its value: the interview or the record has
// nothing there, or the action or the loop before it did not run, failed or returned
// null. It is unread when it exists and Glade does not keep it, such as a field that an
// action returned in a type of its own, or a formula that Glade cannot evaluate.
func (e *Engine) flowReadResource(reference string, record storage.Record, definition storage.ObjectDefinition, frame *flowFrame) flowRead {
	if neverRead(reference) {
		if value, known := e.flowGlobalValue(reference); known {
			return flowReadOf(value)
		}
		return flowUnreadOf(reference)
	}
	if frame == nil {
		// Without an interview only the user can be read.
		if user, path := flowUserPath(reference); user {
			return e.flowReadUser(reference, path)
		}
		return flowUnreadOf(reference)
	}
	root, path, dotted := strings.Cut(reference, ".")
	key := flowFrameKey(root)
	if how := frame.failed[key]; dotted && how != "" {
		return flowFailedAction(reference, how)
	}
	if fields, ran := frame.returned[key]; ran {
		return flowReadReturned(fields, path, reference)
	}
	if user, field := flowUserPath(reference); user {
		return e.flowReadUser(reference, field)
	}
	value, ok := e.flowFrameReferenceValue(reference, frame)
	if formula := map[string]string{"$flow.currentdate": "TODAY()", "$flow.currentdatetime": "NOW()"}[strings.ToLower(reference)]; formula != "" {
		if !ok {
			value, ok = e.flowContextFormulaValue(formula, frame)
		}
		if !ok {
			return flowUnreadOf(reference)
		}
		return flowReadOf(value)
	}
	if ok && value.Kind != "" && value.Kind != storage.ValueNull {
		return flowReadOf(value)
	}
	followed, found, unknown := e.flowPathValue(reference, record, definition, frame)
	if found {
		return flowReadOf(followed)
	}
	if _, declared := frame.variables[key]; unknown || frame.unkept[key] || declared && frame.assigned[key] {
		return flowUnreadOf(reference)
	}
	return flowRead{state: flowNull}
}

// flowFailedAction is a field of the output that an action would have stored by itself,
// and that threw or returned a list without a result for the interview. Salesforce fails
// the element that uses it, also behind a fault connector of the action; an output that
// the action assigns to a variable is empty instead. An action that did not run, or
// whose result has an empty field, gives an empty value.
//
// NATIVE save-ends/action-null, flow 62.0, Delete, Get and Update Records and written
// values.
func flowFailedAction(reference, how string) flowRead {
	return flowRead{state: flowUnread, resource: reference, note: how, fails: true}
}

// flowReadReturned reads a field that an Apex action returned. An action that returned
// no object has no fields.
func flowReadReturned(fields map[string]storage.Value, path, reference string) flowRead {
	value, ok := fields[strings.ToLower(strings.TrimSpace(path))]
	if !ok {
		return flowUnreadOf(reference)
	}
	return flowReadOf(value)
}

func (e *Engine) flowReadUser(reference, path string) flowRead {
	value, known := e.flowUserValue(path)
	if !known {
		return flowUnreadOf(reference)
	}
	return flowReadOf(value)
}

// flowFilterValue is the value that a filter compares with in the comparison of this
// release. It is the only way there from the reference of a filter to a value. ok is
// false for a reference without a reader and for a value that Glade cannot read: the
// comparison never takes an empty text instead.
func (e *Engine) flowFilterValue(item storage.WorkflowCriteriaItem, record storage.Record, definition storage.ObjectDefinition, frame *flowFrame) (storage.Value, bool) {
	if bound := item.Bound(); bound != nil {
		return *bound, bound.Kind != "" // Read for each record: the comparisons do not change it.
	}
	switch read := e.flowReadReference(item.UnreadReference, item.SourceField, record, definition, frame, false); read.state {
	case flowKnown:
		return read.value, true
	case flowNull:
		return storage.NullValue(), true
	}
	return storage.Value{}, false
}

// flowUse names the element that uses a value, for the error.
type flowUse struct {
	flow, kind, name string
	// object is the object of Get, Update and Delete Records, and empty for $Record.
	object string
}

// flowBindFilters reads the value of each filter of an element once, before the element
// finds a record (flowFilterPrepare). A value that Glade cannot read fails the element only
// for a record that its other filters leave open.
func (e *Engine) flowBindFilters(use flowUse, items []storage.WorkflowCriteriaItem, record storage.Record, definition storage.ObjectDefinition, frame *flowFrame) ([]storage.WorkflowCriteriaItem, error) {
	e.flowUnanswered = flowUnanswered{}
	target, own := definition, use.object == ""
	if !own {
		name, _ := storage.ResolveObjectName(*e.Org, use.object)
		target = e.Org.Objects[name].Definition
	}
	var out []storage.WorkflowCriteriaItem
	for i := range items {
		if items[i].Guard().Route != 0 {
			continue
		}
		if out == nil {
			out = append([]storage.WorkflowCriteriaItem(nil), items...)
		}
		read := e.flowFilterPrepare(&out[i], use.flow, target, record, definition, frame, own)
		if frame.incomplete() != "" && (use.kind != "Get Records" || frame.guardGets) {
			if filter := e.emptyFlowFilter(items[i], read, record, definition, frame); filter != "" {
				return nil, use.refuseEmpty(filter, frame.incomplete())
			}
		}
		if read.state == flowUnread && read.fails {
			return nil, unreadError(use.kind, use.name, use.flow, "filters by", read.what())
		}
		if !own {
			if err := e.flowCollectionFault(&out[i], target, frame); err != nil {
				return nil, err
			}
		}
	}
	if out == nil {
		return items, nil
	}
	return out, nil
}

// flowBindWrites reads the values that an element writes or passes to a subflow, before
// it writes the first, and fails for one that Glade cannot read. holds reports a field of
// $Record that has a value: an empty one stays empty, and nothing is lost.
//
// A value that only this file reads is handed to the writers of the engine under a name
// of its own in the interview.
func (e *Engine) flowBindWrites(use flowUse, updates []storage.WorkflowFieldUpdate, record storage.Record, definition storage.ObjectDefinition, frame *flowFrame, holds func(field string) bool) ([]storage.WorkflowFieldUpdate, error) {
	var out []storage.WorkflowFieldUpdate
	for i, update := range updates {
		marked := ""
		if update.LiteralValue == "" && update.Formula == "" && update.SourceField == "" && update.ActionOutput == "" {
			marked = update.UnreadReference
		}
		if update.ActionOutput != "" {
			continue // The writer takes the output of the action itself.
		}
		if marked == "" && strings.TrimSpace(update.SourceField) == "" {
			// A formula is read by the formula reader. Where that has no answer, such as
			// for a date that is empty, the input is an empty text, as up to 0.5.5.
			continue
		}
		read := e.flowReadReference(marked, update.SourceField, record, definition, frame, false)
		switch {
		case read.state == flowUnread:
			if frame == nil && !neverRead(marked) || holds != nil && !holds(update.Field) && !read.fails {
				name := use.name
				if name == "" {
					name = update.Name
				}
				frame.passOver(name + " input " + update.Field)
				continue
			}
			kind, name := use.kind, use.name
			if holds != nil {
				kind, name = "element", update.Name
			}
			return nil, unreadError(kind, name, use.flow, "fills "+update.Field+" with", read.what())
		case read.state == flowUnsaid || read.base || frame == nil || frame.scalars == nil:
			continue // The writers of the engine read it, or there is no interview to hold it.
		}
		if out == nil {
			out = append([]storage.WorkflowFieldUpdate(nil), updates...)
		}
		out[i].UnreadReference = ""
		if marked != "" && read.state == flowNull && !(holds != nil && e.flowNumberField(definition, update.Field)) {
			continue // An empty value is written as before. A number would become 0.
		}
		name := "$read." + marked + update.SourceField
		value := storage.NullValue()
		if read.state == flowKnown {
			value = read.value
		}
		frame.scalars[flowFrameKey(name)] = value
		out[i].SourceField = name
	}
	if out == nil {
		return updates, nil
	}
	return out, nil
}

// flowBindStep reads the values of an element before it finds or changes anything, also
// before its query is counted. The values that Update Records on $Record writes are read
// by flowBindRecordWrites, once its filter holds.
func (e *Engine) flowBindStep(flow string, step storage.FlowStep, record storage.Record, definition storage.ObjectDefinition, frame *flowFrame) (storage.FlowStep, error) {
	var err error
	switch step.Kind {
	case "recordLookup":
		use := flowUse{flow: flow, kind: "Get Records", name: step.RecordLookup.Name, object: step.RecordLookup.ObjectName}
		step.RecordLookup.Criteria, err = e.flowBindFilters(use, step.RecordLookup.Criteria, record, definition, frame)
	case "recordDelete":
		use := flowUse{flow: flow, kind: "Delete Records", name: step.RecordDelete.Name, object: step.RecordDelete.ObjectName}
		step.RecordDelete.Criteria, err = e.flowBindFilters(use, step.RecordDelete.Criteria, record, definition, frame)
	case "recordUpdate":
		use := flowUse{flow: flow, kind: "Update Records", name: step.RecordUpdate.Name, object: step.RecordUpdate.ObjectName}
		if frame != nil && frame.beforeDelete && updatesDeletedRecord(step.RecordUpdate) {
			use.object = "" // The filter is one on $Record.
		}
		if step.RecordUpdate.Criteria, err = e.flowBindFilters(use, step.RecordUpdate.Criteria, record, definition, frame); err == nil {
			step.RecordUpdate.InputAssignments, err = e.flowBindWrites(use, step.RecordUpdate.InputAssignments, record, definition, frame, nil)
		}
	case "recordCreate":
		// A value that Glade cannot read leaves the new field empty, without an error.
		use := flowUse{flow: flow, kind: "Create Records", name: step.RecordCreate.Name}
		step.RecordCreate.InputAssignments, err = e.flowBindWrites(use, step.RecordCreate.InputAssignments, record, definition, frame, func(string) bool { return false })
	case "fieldUpdate":
		use := flowUse{flow: flow, kind: "Update Records", name: step.RecordUpdate.Name}
		step.RecordUpdate.Criteria, err = e.flowBindFilters(use, step.RecordUpdate.Criteria, record, definition, frame)
	case "subflow":
		use := flowUse{flow: flow, kind: "Subflow", name: step.Subflow.Name}
		step.Subflow.InputAssignments, err = e.flowBindWrites(use, step.Subflow.InputAssignments, record, definition, frame, nil)
	}
	return step, err
}

// flowBindRecordWrites reads all values of an update of $Record, or of an assignment to
// it, before the first is set.
func (e *Engine) flowBindRecordWrites(flow string, updates []storage.WorkflowFieldUpdate, record storage.Record, definition storage.ObjectDefinition, frame *flowFrame) ([]storage.WorkflowFieldUpdate, error) {
	return e.flowBindWrites(flowUse{flow: flow}, updates, record, definition, frame, func(name string) bool {
		field, ok := storage.ResolveFieldName(definition, e.Org.Namespace, name)
		if !ok {
			return false
		}
		stored, _ := declaredSourceFieldValue(record, definition, field)
		return stored.Kind != "" && stored.Kind != storage.ValueNull
	})
}

// flowRefuseCopy fails an assignment that copies a variable whose value Glade cannot
// read, where the copy cannot carry the mark on: into a field of a record, or from a
// variable for which the interview holds nothing.
func (e *Engine) flowRefuseCopy(flow string, assignment storage.FlowAssignment, record storage.Record, definition storage.ObjectDefinition, frame *flowFrame) error {
	source := strings.TrimSpace(assignment.SourceField)
	key := flowFrameKey(source)
	if _, variable := frame.variables[key]; !variable || assignment.Formula != "" {
		return nil
	}
	if _, set := frame.scalars[key]; set && !strings.Contains(assignment.Target, ".") {
		return nil
	}
	if read := e.flowReadReference("", source, record, definition, frame, false); read.state == flowUnread {
		return unreadError("Assignment", assignment.Name, flow, "copies", read.what())
	}
	return nil
}

// flowCarry lets a variable keep what an assignment gave it when the frame holds only a
// null for it: a value that the other readers take for empty, or one that Glade cannot
// read. A copy of a variable takes the mark along by itself.
func (e *Engine) flowCarry(assignment storage.FlowAssignment, record storage.Record, definition storage.ObjectDefinition, frame *flowFrame) {
	target, source := strings.TrimSpace(assignment.Target), strings.TrimSpace(assignment.SourceField)
	switch strings.ToLower(strings.TrimSpace(assignment.Operator)) {
	case "assign", "equalto":
	default:
		return
	}
	key := flowFrameKey(target)
	variable, declared := frame.variables[key]
	held, set := frame.scalars[key]
	if !declared || variable.IsCollection || !set || held.Kind != storage.ValueNull || held.String != "" || source == "" || assignment.Formula != "" || strings.EqualFold(source, target) {
		return
	}
	switch read := e.flowReadReference("", source, record, definition, frame, false); {
	case read.state == flowUnread:
		frame.passOver(assignment.Name)
		frame.scalars[key] = flowStandIn(read.resource, read.note)
	case read.state == flowKnown && !read.base:
		frame.scalars[key] = flowKept(read.value)
	}
}

func unreadError(kind, name, flow, use, resource string) error {
	return dmlErrorf("CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY", nil, "dml: the %s element %s of flow %s %s %s, which Glade cannot read", kind, name, flow, use, resource)
}

// flowPathValue follows a path from $Record, from the record of a Get Records or from a
// record variable over lookups to a stored field or a formula. unknown reports a value that
// exists and that Glade does not have: a user or a group that is not in the org, a field
// that it does not know, or a formula that it cannot evaluate.
func (e *Engine) flowPathValue(reference string, record storage.Record, definition storage.ObjectDefinition, frame *flowFrame) (value storage.Value, ok, unknown bool) {
	path := strings.Split(strings.TrimSpace(reference), ".")
	if len(path) < 2 {
		return storage.Value{}, false, false
	}
	if strings.EqualFold(path[0], "$Record") {
		path = path[1:] // The record as the flow has it now.
	} else if frame != nil {
		key := flowFrameKey(path[0])
		if output, found := frame.lookupOutputs[key]; found {
			if output.record.ID == "" && len(output.record.Fields) == 0 {
				return storage.NullValue(), true, false // Get Records found nothing.
			}
			record, definition, path = output.record, output.definition, path[1:]
		} else if held, found := frame.records[key]; found {
			object, known := storage.ResolveObjectName(*e.Org, held.Object)
			if !known {
				if value, system := flowSystemValue(held, path[1:]); system {
					return value, true, false
				}
				return storage.NullValue(), true, false
			}
			record, definition, path = held, e.Org.Objects[object].Definition, path[1:]
		}
	}
	return e.flowFollowPath(path, record, definition)
}

// flowUserPath reports a field of the running user other than $User.Id, which has a
// reader of its own.
func flowUserPath(reference string) (user bool, path string) {
	root, path, dotted := strings.Cut(strings.TrimSpace(reference), ".")
	return dotted && strings.EqualFold(root, "$User") && !strings.EqualFold(path, "Id"), path
}

// flowUserRolePath is the path from the running user to a field of their role. A user
// without a role has an empty value for each.
func flowUserRolePath(reference string) (string, bool) {
	root, path, dotted := strings.Cut(strings.TrimSpace(reference), ".")
	return "UserRole." + path, dotted && strings.EqualFold(root, "$UserRole")
}

// flowUserValue reads a field of the running user. known is false when the org has no
// record for that user or no such field.
func (e *Engine) flowUserValue(path string) (value storage.Value, known bool) {
	name, _ := storage.ResolveObjectName(*e.Org, "User")
	users := e.Org.Objects[name]
	_, user, found := storage.LookupRecordByID(users.Records, e.systemUserID())
	if !found {
		return storage.Value{}, false
	}
	value, known, _ = e.flowFollowPath(strings.Split(path, "."), user, users.Definition)
	return value, known
}

// flowSystemValue is the user or the time that a stored record has among its system
// values, also when its object does not declare the field.
func flowSystemValue(record storage.Record, path []string) (storage.Value, bool) {
	if len(path) != 1 {
		return storage.Value{}, false
	}
	for _, name := range []string{"CreatedById", "CreatedDate", "LastModifiedById", "LastModifiedDate", "SystemModstamp"} {
		if strings.EqualFold(path[0], name) && !record.HasExplicitNull(name) {
			return existingSystemFieldValue(record, name)
		}
	}
	return storage.Value{}, false
}

func (e *Engine) flowFollowPath(path []string, record storage.Record, definition storage.ObjectDefinition) (value storage.Value, ok, unknown bool) {
	for len(path) > 1 {
		lookup, found := relationshipLookupField(definition, e.Org.Namespace, path[0])
		if !found {
			return storage.Value{}, false, false
		}
		held, _ := flowStoredFieldValue(record, definition, lookup.APIName)
		id := idFromStorageValue(held)
		if id == "" {
			return storage.NullValue(), true, false
		}
		user, next := false, false
		for _, name := range lookup.ReferenceTo {
			user = user || strings.EqualFold(name, "User") || strings.EqualFold(name, "Group")
			if _, parent, stored := storage.LookupRecordByID(e.Org.Objects[name].Records, id); stored {
				record, definition, next = parent, e.Org.Objects[name].Definition, true
				break
			}
		}
		if !next {
			return storage.Value{}, false, user
		}
		path = path[1:]
	}
	user := strings.EqualFold(definition.APIName, "User")
	field, known := storage.ResolveFieldName(definition, e.Org.Namespace, path[0])
	if !known {
		if value, system := flowSystemValue(record, path); system {
			return value, true, false
		}
		return storage.Value{}, false, user
	}
	value, _ = flowStoredFieldValue(record, definition, field)
	if stored := definition.Fields[field]; (value.Kind == "" || value.Kind == storage.ValueNull) && (isCalculatedOrSummaryField(stored) || strings.TrimSpace(stored.Formula) != "") {
		if value, ok = e.flowQueriedFieldValue(record, definition, field); !ok {
			return storage.Value{}, false, true
		}
	}
	if user && field == "Name" && (value.Kind == "" || value.Kind == storage.ValueNull) {
		first, _ := declaredSourceFieldValue(record, definition, "FirstName")
		last, _ := declaredSourceFieldValue(record, definition, "LastName")
		value = storage.StringValue(strings.TrimSpace(workflowValueString(first) + " " + workflowValueString(last)))
	}
	if value.Kind == "" || value.Kind == storage.ValueString && value.String == "" {
		value = storage.NullValue()
	}
	return value, true, false
}

// flowNumberField reports a field of a record that stores a number.
func (e *Engine) flowNumberField(definition storage.ObjectDefinition, name string) bool {
	resolved, ok := storage.ResolveFieldName(definition, e.Org.Namespace, name)
	kind := definition.Fields[resolved].Type
	return ok && (kind == storage.FieldInteger || kind == storage.FieldDecimal)
}
