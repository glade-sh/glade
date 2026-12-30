package vm

import (
	"errors"
	"fmt"
	"strings"

	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/dml"
	"github.com/glade-sh/glade/internal/storage"
)

// A class can share both its name and a field name with a schema record.
// NATIVE ../apextest/testdata/field_error_dispatch/org.tsv:2-21
func (vm *VM) isFieldErrorRecord(value Value) bool {
	return value.Kind == ValueObject && !value.classInstance && vm.isSObjectType(value.Type)
}

func (vm *VM) callSObjectFieldAddError(path []string, args []Value) (Value, bool, error) {
	if len(path) == 3 && strings.EqualFold(path[0], "this") {
		path = []string{"this." + path[1], path[2]} // this.record.Field.addError(...)
	}
	if len(path) != 2 {
		return Null, false, nil
	}
	root, ok := vm.Globals[path[0]]
	if !ok {
		accessorRuns := vm.accessorRuns
		lookedUp, err := vm.lookup(path[0])
		if vm.failedInApex(err, accessorRuns) {
			return Null, true, err
		}
		if err == nil {
			root = lookedUp
			ok = true
		}
		if ok && root.Kind == ValueNull && vm.accessorRuns != accessorRuns {
			return Null, true, newNullDereferenceError("while accessing " + path[1])
		}
	}
	if !ok {
		return Null, false, nil
	}
	value, handled, err := vm.callSObjectFieldValueAddError(&root, path[1], args)
	if !handled || err != nil {
		return value, handled, err
	}
	if err := vm.storeReceiver(path[0], root); err != nil {
		return Null, true, err
	}
	return value, true, nil
}

// addErrorTarget is the record of a call of addError, and the field of it that
// the call names, if any.
type addErrorTarget struct {
	record Value
	field  string
	name   string // of the record, to write it back
	getter bool   // the record itself came from a getter
	holder *Value // the object read before the last name
	slot   string // last name on the holder, for its setter
}

func (vm *VM) recordOnHolder(holder Value, slot string) (*addErrorTarget, error) {
	before := vm.accessorRuns
	record, err := vm.lookupPath(holder, []string{slot})
	if err != nil {
		return nil, err
	}
	target := &addErrorTarget{record: record, getter: vm.accessorRuns != before}
	// A project method named addError is an ordinary call. Only a record
	// needs to be written back through the property after dispatch.
	if record.Kind == ValueObject && !record.classInstance && vm.isSObjectLikeType(record.Type) {
		target.holder, target.slot = &holder, slot
	}
	return target, nil
}

// A setter on the record property still runs. If reaching that property ran
// a getter, writing through the whole path would call that getter again.
func (vm *VM) addErrorOwner(path string) (*addErrorTarget, error) {
	before := vm.accessorRuns
	if holder, field, dotted := cutLastDot(path); dotted && vm.readsGetter(holder) {
		parent, err := vm.lookup(holder)
		if vm.accessorRuns != before || vm.failedInApex(err, before) {
			if err != nil {
				return nil, err
			}
			return vm.recordOnHolder(parent, field)
		}
	}
	record, err := vm.lookup(path)
	return &addErrorTarget{record: record, name: path, getter: vm.accessorRuns != before}, err
}

// addErrorTarget keeps the record behind a field error and receivers that
// would otherwise run a getter twice. A null record behind the field ends
// the call before the message, a null record itself after it.
//
// NATIVE AskErrorT AskFieldT AskFieldNullVariableT internal/apextest/testdata/conformance/getter_in_a_query/org.tsv istest 50.0, 62.0, 67.0, 68.0
func (vm *VM) addErrorTarget(callee string) (*addErrorTarget, error) {
	path, member, _ := cutLastDot(callee)
	if path == "" || !strings.EqualFold(member, "addError") {
		return nil, nil
	}
	if vm.isLocal(path) {
		return nil, nil
	}
	if static, started := vm.staticStart(path); static && !started && !vm.isLocal(strings.SplitN(path, ".", 2)[0]) {
		return nil, nil // Its class starts after the message, as for other calls.
	}
	accessorRuns := vm.accessorRuns
	if owner, field, ok := cutLastDot(path); ok {
		target, err := vm.addErrorOwner(owner)
		getter := vm.accessorRuns != accessorRuns
		_, local := vm.lookupGlobalName(owner)
		switch {
		case vm.failedInApex(err, accessorRuns):
			return nil, err
		case err != nil: // owner is a type
		case target.record.Kind == ValueNull && (getter || local):
			return nil, newNullDereferenceError("while accessing " + field)
		case vm.isFieldErrorRecord(target.record) && vm.sObjectFieldExists(target.record.Type, vm.resolveSObjectFieldName(target.record.Type, field)):
			target.field = field
			return target, nil
		case getter || target.record.Kind == ValueObject:
			// The last name holds the record. Keep it across the message
			// even when every step was a plain field read.
			return vm.recordOnHolder(target.record, field)
		}
	}
	record, err := vm.lookup(path)
	if vm.failedInApex(err, accessorRuns) {
		return nil, err
	}
	if err != nil || vm.accessorRuns == accessorRuns {
		return nil, nil
	}
	return &addErrorTarget{record: record, name: path, getter: true}, nil
}

func cutLastDot(name string) (before, after string, found bool) {
	dot := strings.LastIndexByte(name, '.')
	if dot < 0 {
		return "", name, false
	}
	return name[:dot], name[dot+1:], true
}

// callAddError adds the error to a record that addErrorTarget read.
func (vm *VM) callAddError(target *addErrorTarget, args []Value, result *Result) (Value, error) {
	if vm.heapAccount != nil || vm.limits.heapSampleCount != 0 && vm.heapWindow {
		defer vm.suspendHeapAccount()()
	}
	var value Value
	var handled bool
	var err error
	name := vm.nameAfter(target.name, target.record, target.getter)
	if target.field != "" {
		value, handled, err = vm.callSObjectFieldValueAddError(&target.record, target.field, args)
		// NATIVE AskFieldOfPartT.field internal/apextest/testdata/conformance/getter_in_a_query/org.tsv istest 50.0, 62.0, 67.0, 68.0
		if handled && err == nil && name != "" {
			err = vm.storeReceiver(name, target.record)
		}
	} else {
		value, handled, err = vm.callValueMember(name, target.record, "addError", args, result)
	}
	if handled && err == nil && target.holder != nil {
		// A plain slot may have been replaced by the message. Check it
		// directly on the retained holder, without calling a getter again.
		if !target.getter {
			if _, now, ok := objectFieldValue(*target.holder, target.slot); ok && (now.Kind != target.record.Kind || now.Ref != target.record.Ref) {
				return value, nil
			}
		}
		err = vm.assignPath(*target.holder, []string{target.slot}, target.record)
	}
	if err == nil && !handled {
		err = unsupportedCallError("addError")
	}
	return value, err
}

func (vm *VM) callSObjectFieldValueAddError(root *Value, field string, args []Value) (Value, bool, error) {
	if root == nil || !vm.isFieldErrorRecord(*root) {
		return Null, false, nil
	}
	field = vm.resolveSObjectFieldName(root.Type, field)
	if !vm.sObjectFieldExists(root.Type, field) {
		return Null, false, nil
	}
	message, err := vm.sObjectAddErrorMessage(args, "SObject field addError")
	if err != nil {
		return Null, true, err
	}
	vm.clearFlatObjectAliasIndexes()
	addSObjectError(root, message, []string{field}, true)
	// A field-level call reaches here without callValueMember, so nothing
	// else tells the heap bound that the record grew.
	vm.heapBoundReach([]Value{*root})
	vm.advanceAliasContainmentMutation()
	return Null, true, nil
}
func listAppendSObjects(receiver Value, field string, args []Value, context string) (Value, error) {
	if len(args) != 1 || (args[0].Kind != ValueObject && args[0].Kind != ValueList) {
		return Null, fmt.Errorf("%s expects SObject or List<SObject>", context)
	}
	values := []Value{args[0]}
	if args[0].Kind == ValueList {
		values = args[0].Coll.GetList()
	}
	if receiver.Fields == nil {
		receiver.Fields = make(map[string]Value)
		// Only this holder has the mark yet, so the store must not be skipped.
		receiver.searchNextTime()
	}
	list := receiver.Fields[field]
	if list.Kind != ValueList {
		list = List()
		list.Type = "List<SObject>"
	}
	for _, value := range values {
		if value.Kind != ValueObject || !listRelationshipSObjectValue(value) {
			return Null, fmt.Errorf("%s expects SObject or List<SObject>", context)
		}
		list.SetList(append(list.Coll.GetList(), value))
	}
	receiver.Fields[field] = list
	return receiver, nil
}
func listRelationshipSObjectValue(value Value) bool {
	return strings.EqualFold(value.Type, "SObject") ||
		isCommonSObjectTypeName(value.Type) ||
		strings.HasSuffix(value.Type, "__c") ||
		strings.HasSuffix(value.Type, "__e") ||
		strings.HasSuffix(value.Type, "__mdt") ||
		strings.HasSuffix(strings.ToLower(value.Type), "__share")
}

// nullOfAnException distinguishes the Exception overload from the String one.
func nullOfAnException(value Value) bool {
	typ := value.Static
	if typ == "" {
		typ = value.Type
	}
	return isExceptionType(typ)
}
func (vm *VM) sObjectAddErrorMessage(args []Value, name string) (string, error) {
	message, _, err := vm.sObjectAddErrorArgs(args, name)
	return message, err
}
func (vm *VM) sObjectAddErrorArgs(args []Value, name string) (string, []string, error) {
	if len(args) < 1 || len(args) > 3 {
		return "", nil, fmt.Errorf("%s expects message, optional field, and optional escapeHtml", name)
	}
	messageArg := args[0]
	fields := []string(nil)
	escapeIndex := 1
	if len(args) >= 2 && args[1].Kind != ValueBool {
		fieldName, ok := sObjectAddErrorFieldName(args[0])
		if !ok {
			return "", nil, fmt.Errorf("%s field expects String or Schema.SObjectField", name)
		}
		fields = []string{fieldName}
		messageArg = args[1]
		escapeIndex = 2
	}
	if len(args) > escapeIndex && args[escapeIndex].Kind != ValueBool {
		return "", nil, fmt.Errorf("%s escapeHtml expects Boolean", name)
	}
	if vm.newRefusals() && len(args) == 1 && messageArg.Kind == ValueNull && !nullOfAnException(messageArg) {
		// NATIVE AskErrorT.message AskErrorT.messageField internal/apextest/testdata/conformance/getter_in_a_query/org.tsv istest 50.0, 62.0, 67.0, 68.0
		return "", nil, newExceptionError("NullPointerException", "Argument cannot be null.")
	}
	message := messageArg.String()
	if messageArg.Kind == ValueObject {
		if value, ok := messageArg.Fields["message"]; ok {
			message = value.String()
		}
	}
	return message, fields, nil
}
func sObjectAddErrorFieldName(value Value) (string, bool) {
	switch value.Kind {
	case ValueString:
		return value.Text, true
	case ValueObject:
		if isSObjectFieldTokenType(value.Type) {
			if field, ok := value.Fields["field"]; ok && field.Kind == ValueString {
				return field.Text, true
			}
			if name, ok := value.Fields["Name"]; ok && name.Kind == ValueString {
				return name.Text, true
			}
			if name, ok := value.Fields["name"]; ok && name.Kind == ValueString {
				return name.Text, true
			}
		}
	}
	return "", false
}
func (vm *VM) sObjectFieldExists(typeName, field string) bool {
	if vm.Org == nil {
		return true
	}
	objectName, ok := vm.resolveObjectName(typeName)
	if !ok {
		return true
	}
	if field == "Id" {
		return true
	}
	if _, ok = storage.ResolveFieldName(vm.Org.Objects[objectName].Definition, vm.Org.Namespace, field); ok {
		return true
	}
	return isCustomObjectLikeName(objectName) && isCustomFieldOrRelationshipType(field)
}
func (vm *VM) userClassShadowsSObjectType(typeName string) bool {
	class, ok := vm.lookupClass(typeName)
	if !ok || class.SuperClass == "" {
		return false
	}
	return !strings.EqualFold(class.SuperClass, "SObject")
}
func (vm *VM) sObjectFieldMapKeyIsChildRelationship(objectName, fieldName string) bool {
	if vm == nil || vm.Org == nil || strings.TrimSpace(objectName) == "" || strings.TrimSpace(fieldName) == "" {
		return false
	}
	for _, alias := range vm.sObjectFieldMapLookupAliases(fieldName) {
		if vm.childRelationshipLookup(objectName, alias).ChildType != "" {
			return true
		}
	}
	return false
}
func (vm *VM) sObjectFieldMapDirectValueMatchesKey(receiver Value, encodedKey, fieldName string) bool {
	value, ok := receiver.Coll.GetMap()[encodedKey]
	if !ok {
		return false
	}
	canonical, ok := sObjectFieldMapCanonicalFieldName(value)
	if !ok {
		return false
	}
	namespace := ""
	if vm != nil && vm.Org != nil {
		namespace = vm.Org.Namespace
	}
	for _, alias := range vm.sObjectFieldMapLookupAliases(fieldName) {
		if schemaSObjectFieldMapKeyMatches(namespace, canonical, alias) {
			return true
		}
	}
	return false
}
func (vm *VM) canSynthesizeSObjectFieldMapField(objectName string) bool {
	if vm == nil || vm.Org == nil {
		return true
	}
	canonical, ok := vm.resolveObjectName(objectName)
	if !ok {
		canonical = objectName
	}
	state, ok := vm.Org.Objects[canonical]
	if !ok {
		return true
	}
	return len(state.Definition.Fields) == 0 || isCustomObjectLikeName(state.Definition.APIName)
}
func sObjectFieldMapObjectName(value Value) (string, bool) {
	const prefix = "sobjectfieldmap:"
	if !strings.HasPrefix(value.Runtime, prefix) {
		return "", false
	}
	objectName := strings.TrimSpace(strings.TrimPrefix(value.Runtime, prefix))
	return objectName, objectName != ""
}
func isSObjectFieldMapValue(value Value) bool {
	if value.Kind != ValueMap {
		return false
	}
	if _, ok := sObjectFieldMapObjectName(value); ok {
		return true
	}
	return strings.EqualFold(value.Type, "Schema.SObjectFieldMap")
}
func (vm *VM) sObjectFieldMapCanonicalKeySet(value Value) (Value, bool) {
	if !isSObjectFieldMapValue(value) {
		return Null, false
	}
	out := Set()
	out.Type = "Set<String>"
	out.describeKeySetText = true
	out.describeKeySetReadOnly = true
	seen := map[string]bool{}
	for _, rawKey := range orderedValueMapKeys(value) {
		fieldName, ok := sObjectFieldMapCanonicalFieldName(value.Coll.GetMap()[rawKey])
		if !ok {
			continue
		}
		key := strings.ToLower(fieldName)
		if seen[key] {
			continue
		}
		seen[key] = true
		if vm != nil {
			objectName, _ := sObjectFieldMapObjectName(value)
			fieldName = vm.describeFieldNameOn(objectName, fieldName)
		}
		out.SetSet(append(out.Coll.GetSet(), String(strings.ToLower(fieldName))))
	}
	// Writes through the key set reach the field map it came from
	// (review_round9 ks_remove_effect, ks_clear_effect).
	if vm != nil {
		vm.bindMapKeySet(value, &out)
	}
	return out, true
}
func sObjectFieldMapCanonicalValues(value Value) (Value, bool) {
	if !isSObjectFieldMapValue(value) {
		return Null, false
	}
	out := List()
	out.Type = "List<Schema.SObjectField>"
	seen := map[string]bool{}
	for _, rawKey := range orderedValueMapKeys(value) {
		item := value.Coll.GetMap()[rawKey]
		fieldName, ok := sObjectFieldMapCanonicalFieldName(item)
		if !ok {
			continue
		}
		key := strings.ToLower(fieldName)
		if seen[key] {
			continue
		}
		seen[key] = true
		out.SetList(append(out.Coll.GetList(), item))
	}
	return out, true
}
func sObjectFieldMapCanonicalSize(value Value) (int, bool) {
	if !isSObjectFieldMapValue(value) {
		return 0, false
	}
	seen := map[string]bool{}
	for _, item := range value.Coll.GetMap() {
		fieldName, ok := sObjectFieldMapCanonicalFieldName(item)
		if !ok {
			continue
		}
		seen[strings.ToLower(fieldName)] = true
	}
	return len(seen), true
}

const fieldSetMapRuntime = "fieldsetmap"

func isFieldSetMapValue(value Value) bool {
	return value.Kind == ValueMap && strings.EqualFold(value.Runtime, fieldSetMapRuntime)
}

func fieldSetMapCanonicalKeySet(value Value) (Value, bool) {
	if !isFieldSetMapValue(value) {
		return Null, false
	}
	out := Set()
	out.Type = "Set<String>"
	seen := map[string]bool{}
	for _, rawKey := range orderedValueMapKeys(value) {
		item := value.Coll.GetMap()[rawKey]
		name, ok := fieldSetMapQualifiedName(item)
		if !ok {
			continue
		}
		name = strings.ToLower(name)
		if seen[name] {
			continue
		}
		seen[name] = true
		out.SetSet(append(out.Coll.GetSet(), String(name)))
	}
	return out, true
}

func fieldSetMapCanonicalValues(value Value) (Value, bool) {
	if !isFieldSetMapValue(value) {
		return Null, false
	}
	out := List()
	out.Type = "List<Schema.FieldSet>"
	seen := map[string]bool{}
	for _, rawKey := range orderedValueMapKeys(value) {
		item := value.Coll.GetMap()[rawKey]
		name, ok := fieldSetMapQualifiedName(item)
		if !ok || seen[strings.ToLower(name)] {
			continue
		}
		seen[strings.ToLower(name)] = true
		out.SetList(append(out.Coll.GetList(), item))
	}
	return out, true
}

func fieldSetMapCanonicalSize(value Value) (int, bool) {
	if !isFieldSetMapValue(value) {
		return 0, false
	}
	seen := map[string]bool{}
	for _, item := range value.Coll.GetMap() {
		name, ok := fieldSetMapQualifiedName(item)
		if ok {
			seen[strings.ToLower(name)] = true
		}
	}
	return len(seen), true
}

func fieldSetMapCanonicalName(value Value) (string, bool) {
	if value.Kind != ValueObject || !strings.EqualFold(value.Type, "Schema.FieldSet") {
		return "", false
	}
	name, ok := value.Fields["name"]
	if !ok || name.Kind != ValueString || strings.TrimSpace(name.Text) == "" {
		return "", false
	}
	return name.Text, true
}

func fieldSetMapQualifiedName(value Value) (string, bool) {
	name, ok := fieldSetMapCanonicalName(value)
	if !ok {
		return "", false
	}
	if namespace, ok := value.Fields["namespace"]; ok && namespace.Kind == ValueString && strings.TrimSpace(namespace.Text) != "" {
		name = namespace.Text + "__" + name
	}
	return name, true
}

func sObjectFieldMapCanonicalFieldName(value Value) (string, bool) {
	if value.Kind != ValueObject || !strings.EqualFold(value.Type, "Schema.SObjectField") {
		return "", false
	}
	field, ok := value.Fields["field"]
	if !ok || field.Kind != ValueString || strings.TrimSpace(field.Text) == "" {
		return "", false
	}
	return field.Text, true
}
func schemaSObjectFieldMapKeyMatches(namespace, canonical, candidate string) bool {
	if schemaDescribeMapKeyMatches(namespace, canonical, candidate) {
		return true
	}
	if dot := strings.LastIndex(candidate, "."); dot >= 0 && dot+1 < len(candidate) {
		return schemaDescribeMapKeyMatches(namespace, canonical, candidate[dot+1:])
	}
	return false
}
func (vm *VM) isSObjectType(typeName string) bool {
	if vm.Org == nil {
		return false
	}
	_, ok := vm.resolveObjectName(typeName)
	return ok
}
func (vm *VM) isSObjectLikeTypeUncached(typeName string) bool {
	if strings.EqualFold(typeName, "sObject") {
		return true
	}
	if strings.EqualFold(typeName, "AggregateResult") {
		return true
	}
	if isCommonSObjectTypeName(typeName) || isCustomObjectLikeName(typeName) || vm.hasCapturedAnalyticsTaskStatusEvent(typeName) {
		return true
	}
	if _, ok := vm.namedApexReferenceObjectName(typeName); ok {
		if class, owned := vm.lookupClass(typeName); !owned || class.PlatformType {
			return true
		}
	}
	// Change-event sObjects are standard Salesforce types, but they are not
	// present in the ordinary object describe catalog. They still expose the
	// SObject member surface (including get('ChangeEventHeader')).
	if hasLowerSuffix(strings.TrimSpace(typeName), "changeevent") {
		return true
	}
	if vm.isSObjectType(typeName) {
		return true
	}
	return vm.outboundTemplateStockRowType(typeName)
}
func sObjectMemberCallShapeSupported(method string, args []Value) bool {
	method = sObjectCallShapeNames.canonical(method)
	switch method {
	case "addError":
		return len(args) >= 1 && len(args) <= 3
	case "hasErrors", "getErrors", "clear", "getPopulatedFieldsAsMap", "getSObjectType", "getAll", "getOrgDefaults", "getValues", "recalculateFormulas":
		return len(args) == 0
	case "get", "isSet", "getSObject", "getSObjects", "getQuickActionName", "getInstance":
		return len(args) == 1
	case "put", "putSObject":
		return len(args) == 2
	default:
		return false
	}
}
func withConcreteSObjectListRuntime(records Value) Value {
	if records.Kind != ValueList {
		return records
	}
	objectName := ""
	if elementType, ok := collectionElementType(records.Type); ok && !strings.EqualFold(elementType, "SObject") {
		objectName = elementType
	}
	if objectName == "" {
		for _, item := range records.Coll.GetList() {
			if item.Kind != ValueObject {
				continue
			}
			for _, typeName := range []string{item.Type, item.Runtime, item.Static} {
				if typeName != "" && !strings.EqualFold(typeName, "Object") && !strings.EqualFold(typeName, "SObject") {
					objectName = typeName
					break
				}
			}
			if objectName != "" {
				break
			}
		}
	}
	if objectName == "" {
		return records
	}
	records.Runtime = "List<" + objectName + ">"
	if records.Static == "" {
		records.Static = records.Type
	}
	return records
}
func (vm *VM) canonicalSObjectValueType(record Value) string {
	objectName := record.Type
	if vm.Org != nil {
		if canonical, ok := vm.resolveObjectName(objectName); ok {
			return canonical
		}
	}
	return objectName
}
func sObjectTypeTokenObjectName(value Value) (string, bool) {
	_, objectName, ok := objectFieldValue(value, "object")
	return objectName.Text, ok && objectName.Kind == ValueString
}
func (vm *VM) callSObjectMember(receiver Value, method string, args []Value) (out Value, handled bool, err error) {
	method = sObjectMemberNames.canonical(method)
	if method == "get" {
		// Both field-selector overloads return Object, including absent fields.
		// Keep the payload's runtime type while preserving overload selection
		// for callers such as Date.valueOf and Datetime.valueOf.
		defer func() {
			if handled && err == nil {
				out.Static = "Object"
			}
		}()
	}
	switch method {
	case "addError":
		if reason, ok := sobjectReadOnlyReason(receiver); ok && !isTriggerSObject(receiver) {
			return Null, true, fmt.Errorf("cannot modify read-only %s", reason)
		}
		// The capture covers the single-argument record overload.
		// NATIVE EvalNull.nullException EvalNull.nullString internal/apextest/testdata/conformance/receiver_and_argument_order/org.tsv:130-145 istest 50.0, 62.0, 67.0, 68.0
		if len(args) == 1 && args[0].Kind == ValueNull && nullOfAnException(args[0]) && vm.newRefusals() {
			return Null, true, newNullDereferenceError("addError")
		}
		errorArgs := args
		// A null field selector associates the error with the SObject.
		if (len(args) == 2 || (len(args) == 3 && args[2].Kind == ValueBool)) && args[0].Kind == ValueNull && args[1].Kind == ValueString {
			errorArgs = args[1:]
		}
		message, fields, err := vm.sObjectAddErrorArgs(errorArgs, "SObject.addError")
		if err != nil {
			return Null, true, err
		}
		replaceExisting := len(args) == 0 || args[0].Kind != ValueObject || !isSObjectFieldTokenType(args[0].Type)
		vm.clearFlatObjectAliasIndexes()
		// Read-only trigger records still accept error metadata.
		addSObjectError(&receiver, message, fields, replaceExisting)
		vm.advanceAliasContainmentMutation()
		return Null, true, nil
	case "hasErrors":
		if len(args) != 0 {
			return Null, true, fmt.Errorf("SObject.hasErrors expects 0 arguments")
		}
		return Bool(len(sobjectErrors(receiver)) > 0), true, nil
	case "getErrors":
		if len(args) != 0 {
			return Null, true, fmt.Errorf("SObject.getErrors expects 0 arguments")
		}
		return typedList("List<Database.Error>", sobjectErrors(receiver)...), true, nil
	case "get":
		if len(args) != 1 {
			return Null, true, fmt.Errorf("SObject.get expects field name String or Schema.SObjectField")
		}
		if args[0].Kind == ValueNull && !isSObjectFieldTokenType(args[0].Type) {
			return Null, true, newExceptionError("NullPointerException", "Argument cannot be null.")
		}
		fieldArg, err := vm.sObjectFieldArg(receiver.Type, args[0])
		if err != nil {
			if errors.Is(err, errSObjectFieldTokenWrongObject) {
				return Null, true, newExceptionError("SObjectException", err.Error())
			}
			if errors.Is(err, errSObjectFieldTokenNull) {
				return Null, true, newExceptionError("NullPointerException", "Argument cannot be null.")
			}
			return Null, true, fmt.Errorf("SObject.get expects field name String or Schema.SObjectField")
		}
		field := vm.earlierFieldName(receiver.Type, vm.resolveSObjectFieldName(receiver.Type, fieldArg))
		if !receiver.classInstance && storage.IsNamespacedCustomFieldName(field) && vm.newRefusals() {
			if err := vm.unknownSObjectFieldError(receiver, field); err != nil {
				return Null, true, err
			}
		}
		// NATIVE request_dynamic_get saved_request_insert_shapes/org.tsv:22-25:
		// only the captured read returns the assigned input.
		if hasSavedReferenceInput(receiver, field) && !vm.queriedSObjectFieldsIncludes(receiver, field) &&
			!savedReferenceReadCaptured(receiver, args[0]) {
			return Null, true, newExceptionError("SObjectException", "Invalid field "+fieldArg+" for "+receiver.Type)
		}

		// Native named tests reject this dynamic Product2 field read at
		// APIs 50 and 51; the same newSObject values expose it from API 52.
		if args[0].Kind == ValueString && strings.EqualFold(receiver.Type, "Product2") &&
			strings.EqualFold(field, "TransferRecordMode") && (apexversion.Range{Since: 50, Until: 52}).Allows(vm.currentMethod.APIVersion) &&
			vm.testContext != nil && !vm.testContext.Draining && vm.currentMethod.ClassName != "" && !vm.currentTrigger &&
			vm.currentAsyncKind == "" && stringField(receiver, "Id") == "" && len(explicitSObjectFieldNamesInInsertionOrder(receiver)) == 0 {
			return Null, true, newExceptionError("System.SObjectException", "Invalid field "+field+" for Product2")
		}
		if vm.permissionViewAllFieldsHidden(receiver.Type, field, args[0]) || args[0].Kind == ValueString &&
			(vm.anonymousTextHidden(receiver.Type, field) || vm.anonymousInsertDefaultHidden(receiver.Type, field)) {
			return Null, true, newExceptionError("SObjectException", "Invalid field "+field+" for "+receiver.Type)
		}
		if vm.featureFieldHiddenForAccess(&receiver, field) {
			if args[0].Kind == ValueString {
				return Null, true, newExceptionError("SObjectException", "Invalid field "+field+" for "+receiver.Type)
			}
			return Null, true, newExceptionError("SObjectException", "Field "+receiver.Type+"."+field+" is inaccessible in this context")
		}
		diagnosticField := field
		if !isCustomObjectLikeName(receiver.Type) && vm.Org != nil && vm.Org.Namespace != "" && strings.EqualFold(vm.currentCallerNamespace(), vm.Org.Namespace) && strings.HasSuffix(strings.ToLower(fieldArg), "__c") {
			if prefix, qualified := namespaceTokenPrefix(fieldArg); qualified && strings.EqualFold(prefix, vm.Org.Namespace) {
				diagnosticField = fieldArg
			}
		}
		if strings.HasPrefix(strings.ToLower(fieldArg), "__glade_") || strings.HasPrefix(strings.ToLower(field), "__glade_") {
			if err := vm.unknownSObjectFieldError(receiver, diagnosticField); err != nil {
				return Null, true, err
			}
			return Null, true, newExceptionError("SObjectException", "Invalid field "+field+" for "+receiver.Type)
		}
		if vm.hasPlatformEventMetadata(receiver.Type) && strings.EqualFold(field, "Id") {
			if _, published := receiver.Fields[sobjectPublishedEventIDField]; published {
				return Null, true, newExceptionError("SObjectException", "Invalid field Id for "+receiver.Type)
			}
		}
		if strings.EqualFold(runtimeObjectType(receiver), "AggregateResult") {
			if _, value, present := objectFieldValue(receiver, fieldArg); present {
				return value, true, nil
			}
			if strings.EqualFold(fieldArg, "Id") {
				return Null, true, nil
			}
			return Null, true, newExceptionError("SObjectException", "Invalid field "+fieldArg+" for AggregateResult")
		}
		if _, _, present := objectFieldValue(receiver, field); !present && !vm.queriedSObjectFieldsIncludes(receiver, field) {
			if _, relationship := vm.parentRelationshipObjectType(receiver.Type, field); !relationship {
				if err := vm.unknownSObjectFieldError(receiver, diagnosticField, vm.scaleZeroNumberGetRequiresDeclaredField(receiver, args[0])); err != nil {
					return Null, true, err
				}
			}
		}
		if err := vm.unqueriedSObjectFieldError(receiver, field, true); err != nil {
			return Null, true, err
		}
		if alias := receiver.Fields[sobjectChildLookupAliasField].Text; args[0].Kind == ValueString &&
			alias != "" && strings.EqualFold(fieldArg, alias) && !isExplicitSObjectField(receiver, field) {
			if value, present := receiver.Fields[alias]; present {
				return value, true, nil
			}
		}
		if vm.legacyModifiedQueryCanReadNull(receiver, field) {
			return Null, true, nil
		}
		actualField, value, ok := vm.sObjectTwinAwareFieldValue(receiver, field)
		if !ok && vm.Org != nil {
			if stripped := storage.StripNamespaceToken(vm.Org.Namespace, field); !strings.EqualFold(stripped, field) {
				actualField, value, ok = objectFieldValue(receiver, stripped)
			}
		}
		if !ok {
			if definition, fieldDef, exists := vm.sObjectFieldDefinition(receiver.Type, field); exists &&
				fieldDef.Type == storage.FieldBoolean && (storage.IsCustomMetadataDefinition(definition) || !storage.IsCustomSettingDefinition(definition) && hasSuffixFold(definition.APIName, "__c")) {
				_, queried := receiver.Fields[sobjectQueriedFieldsField]
				// Inserting an omitted default-true custom checkbox does not
				// materialize it on the caller, even though SOQL returns true.
				// linked_checkbox_default_true/org.tsv:10,15,33,39.
				if sObjectIDFromFields(receiver.Fields) == "" || (!queried || dmlAccessibleSObject(receiver)) && !isExplicitSObjectField(receiver, field) &&
					!isParentProjectionSObject(receiver) && !isTriggerSObject(receiver) && !storage.IsCustomMetadataDefinition(definition) &&
					observedCustomCheckboxField(fieldDef) && strings.EqualFold(strings.TrimSpace(fieldDef.DefaultValue), "true") {
					return typedNull("Boolean"), true, nil
				}
			}
			if vm.unpopulatedStandardCheckboxGetIsNull(receiver, field) {
				return typedNull("Boolean"), true, nil
			}
			if value, ok := vm.missingSObjectFieldValue(receiver, field); ok {
				return value, true, nil
			}
			if err := vm.unknownSObjectFieldError(receiver, diagnosticField); err != nil {
				return Null, true, err
			}
			return Null, true, nil
		}
		materializeInsertDefaults(receiver, actualField)
		if vm.freshDefaultedCheckboxGetIsNull(receiver, actualField, value) {
			return typedNull("Boolean"), true, nil
		}
		if input, ok := vm.scaleZeroNumberTokenInput(receiver, actualField, args[0]); ok {
			return input, true, nil
		}
		value = coerceRawRecordTypeDefaultTokenRuntimeValue(actualField, value)
		if _, fieldDef, exists := vm.sObjectFieldDefinition(receiver.Type, actualField); exists {
			value = vm.savedPlaces(receiver, value, coerceReadSObjectFieldRuntimeValue(receiver, value, fieldDef), fieldDef)
		}
		if value.Kind == ValueNull {
			if addressValue, hasAddress := vm.sObjectCompoundAddressValue(receiver, field); hasAddress {
				return addressValue, true, nil
			}
		}
		if definition, fieldDef, exists := vm.sObjectFieldDefinition(receiver.Type, field); exists {
			if strings.TrimSpace(fieldDef.Formula) != "" && calculatedDateFormulaBlankValue(fieldDef, value) {
				return Null, true, nil
			}
			// A trigger record carries its materialized formula values; a
			// present value is read as it stands (blank_text_formula).
			if fieldDef.Type == storage.FieldCalculated &&
				!(ok && isTriggerSObject(receiver)) &&
				// So does the percent that a flow or a query gave (flow_in_not_in Ni4T).
				!(ok && value.Kind == ValueDecimal && strings.EqualFold(fieldDef.DisplayType, "PERCENT")) &&
				!isExplicitSObjectField(receiver, field) &&
				!vm.queriedSObjectFieldsIncludes(receiver, field) &&
				shouldEvaluateSObjectFormulaField(receiver, fieldDef) {
				if record, ok := vm.formulaRecordFromSObject(receiver); ok {
					if evaluated, _, ok := dml.EvaluateRecordFormulaValueInOrgWithOptions(fieldDef.Formula, fieldDef, vm.Org, definition, record, vm.sObjectFormulaEvaluationOptions(receiver)); ok {
						formulaValue := vmValueFromStorage(evaluated)
						if calculatedDateFormulaBlankValue(fieldDef, formulaValue) {
							return Null, true, nil
						}
						return formulaValue, true, nil
					}
				}
			}
		}
		if value.Kind == ValueNull {
			if isExplicitSObjectField(receiver, field) {
				return value, true, nil
			}
			if definition, fieldDef, exists := vm.sObjectFieldDefinition(receiver.Type, field); exists && fieldDef.Type == storage.FieldReference {
				if value, ok := vm.lookupIDFromLoadedParentRelationship(receiver, definition, field); ok {
					return value, true, nil
				}
			}
		}
		return value, true, nil
	case "put":
		if len(args) != 2 {
			return Null, true, fmt.Errorf("SObject.put expects field name String or Schema.SObjectField and value")
		}
		fieldArg, err := vm.sObjectFieldArg(receiver.Type, args[0])
		if err != nil {
			if errors.Is(err, errSObjectFieldTokenWrongObject) {
				return Null, true, newExceptionError("SObjectException", err.Error())
			}
			if errors.Is(err, errSObjectFieldTokenNull) {
				return Null, true, newExceptionError("System.NullPointerException", "Argument cannot be null.")
			}
			return Null, true, fmt.Errorf("SObject.put expects field name String or Schema.SObjectField and value")
		}
		field := vm.earlierFieldName(receiver.Type, vm.resolveSObjectFieldName(receiver.Type, fieldArg))
		if !receiver.classInstance && storage.IsNamespacedCustomFieldName(field) && vm.newRefusals() {
			if err := vm.unknownSObjectFieldError(receiver, field); err != nil {
				return Null, true, err
			}
		}
		input, supplemental := vm.savedReferenceInput(receiver.Type, field)
		supplemental = supplemental && !receiver.classInstance && args[0].Kind == ValueString &&
			sObjectIDFromFields(receiver.Fields) == "" && vm.savedReferenceValue(input, args[1])
		if supplemental {
			field = input.APIName
		}

		// Insert-only inputs are valid in typed Apex but aren't dynamic columns.
		// Before API 54 the WorkPlan and WorkStep lookup also cannot be set through the string
		// overload; omitted lookups still reach insert validation.
		if (!receiver.classInstance && storage.StandardObjectInsertInputFieldAllowed(receiver.Type, field)) ||
			(args[0].Kind == ValueString && (strings.EqualFold(receiver.Type, "WorkPlan") || strings.EqualFold(receiver.Type, "WorkStep")) &&
				strings.EqualFold(field, "ParentRecordId") &&
				(apexversion.Range{Since: 50, Until: 54}).Allows(vm.currentSourceExecutionPolicy().APIVersion)) {
			return Null, true, newExceptionError("SObjectException", "Invalid field "+field+" for "+receiver.Type)
		}
		if !receiver.classInstance && args[0].Kind == ValueString && vm.Org != nil && strings.EqualFold(receiver.Type, "WebStore") {
			major, _ := apexversion.Major(vm.currentSourceExecutionPolicy().APIVersion)
			if storage.StandardWebStoreOptionUnavailable(receiver.Type, field, major, vm.Org.ResolvedFeaturesReadOnly(), true) {
				definition, _, _ := vm.sObjectFieldDefinition(receiver.Type, field)
				if !storage.StandardFieldPolicyPreservesConfiguredField(definition, field) {
					return Null, true, newExceptionError("SObjectException", "Invalid field "+field+" for "+receiver.Type)
				}
			}
		}
		// The Manage Users and group membership captures reject this string selector at APIs 56–60.
		freezeUsersUnavailable := args[0].Kind == ValueString && !receiver.classInstance &&
			strings.EqualFold(receiver.Type, "PermissionSet") && strings.EqualFold(field, "PermissionsFreezeUsers") &&
			(apexversion.Range{Since: 56, Until: 61}).Allows(vm.currentSourceExecutionPolicy().APIVersion)
		if freezeUsersUnavailable || vm.permissionViewAllFieldsHidden(receiver.Type, field, args[0]) || vm.anonymousPolicyHiddenField(receiver.Type, field) ||
			args[0].Kind == ValueString && vm.anonymousTextHidden(receiver.Type, field) {
			return Null, true, newExceptionError("SObjectException", "Invalid field "+field+" for "+receiver.Type)
		}
		if vm.featureFieldHiddenForAccess(&receiver, field) {
			if args[0].Kind == ValueString {
				return Null, true, newExceptionError("SObjectException", "Invalid field "+field+" for "+receiver.Type)
			}
			return Null, true, newExceptionError("SObjectException", "Field "+receiver.Type+"."+field+" is inaccessible in this context")
		}
		if strings.HasPrefix(strings.ToLower(fieldArg), "__glade_") || strings.HasPrefix(strings.ToLower(field), "__glade_") {
			if err := vm.unknownSObjectFieldError(receiver, field); err != nil {
				return Null, true, err
			}
			return Null, true, newExceptionError("SObjectException", "Invalid field "+field+" for "+receiver.Type)
		}
		if strings.EqualFold(runtimeObjectType(receiver), "AggregateResult") {
			return Null, true, newExceptionError("SObjectException", "Invalid field "+fieldArg+" for AggregateResult")
		}
		actualField, previous, ok := vm.sObjectTwinAwareFieldValue(receiver, field)
		columnOnly := false
		if !receiver.classInstance && previous.Kind != ValueList {
			definition, _, _ := vm.sObjectFieldDefinition(receiver.Type, field)
			columnOnly = declaredSObjectColumn(definition, field) && vm.childRelationshipLookup(receiver.Type, field).ChildType == ""
		}
		// Dynamic put accepts columns only. Parent and child relationships
		// follow the same invalid-field path regardless of the supplied value.
		// Resolved class instances shadowing SObject names use their own surface;
		// schema records keep this restriction even when a same-name class is loaded.
		if !receiver.classInstance && (vm.sObjectParentRelationshipField(receiver.Type, field) ||
			!columnOnly && vm.sObjectChildRelationshipField(receiver.Type, field)) {
			if err := vm.unknownSObjectFieldError(receiver, field); err != nil {
				return Null, true, err
			}
			return Null, true, newExceptionError("SObjectException", "Invalid field "+field+" for "+receiver.Type)
		}
		// P12b/P12c: a custom Address compound is not a dynamic put column.
		if !receiver.classInstance {
			if _, fieldDef, ok := vm.sObjectFieldDefinition(receiver.Type, field); ok && fieldDef.Type == storage.FieldAddress &&
				storage.CustomAddressComponentName(fieldDef.APIName, "Latitude") != "" {
				return Null, true, newExceptionError("SObjectException", "Invalid field "+field+" for "+receiver.Type)
			}
		}
		if err := vm.nonScalarSObjectFieldAssignmentError(receiver, field, args[1]); err != nil {
			return Null, true, err
		}
		// Native dynamic-put rows reject these fields in anonymous Apex at all
		// sampled APIs, and in saved Apex beginning at API 67.
		if !receiver.classInstance && storage.StandardFieldAssignmentRequiresNamedCode(receiver.Type, field) {
			major, known := apexversion.Major(vm.currentSourceExecutionPolicy().APIVersion)
			anonymous := vm.currentClass == "" && vm.currentMethod.ClassName == "" && !vm.currentTrigger
			if anonymous || known && major >= 67 {
				return Null, true, newExceptionError("SObjectException", "Field "+field+" is not editable")
			}
		}
		if !receiver.classInstance && storage.SavedDynamicPutReadOnly(receiver.Type, field) {
			major, known := apexversion.Major(vm.currentSourceExecutionPolicy().APIVersion)
			anonymous := vm.currentClass == "" && vm.currentMethod.ClassName == "" && !vm.currentTrigger
			if !anonymous && known && major >= 62 {
				return Null, true, newExceptionError("SObjectException", "Field "+field+" is not editable")
			}
		}
		if !receiver.classInstance && (vm.accountTierField(receiver.Type, field) || vm.loadedDefaultDynamicPutReadOnly(receiver, field)) {
			return Null, true, newExceptionError("SObjectException", "Field "+field+" is not editable")
		}
		if !receiver.classInstance && strings.EqualFold(receiver.Type, "AccountShare") &&
			storage.AccountShareContactFieldReadOnly(field, vm.objectSharingModel("Contact")) {
			return Null, true, newExceptionError("SObjectException", "Field ContactAccessLevel is not editable")
		}
		if !receiver.classInstance && !strings.EqualFold(field, "Id") && vm.outboundTemplateStockRowType(receiver.Type) {
			if _, _, known := vm.sObjectFieldDefinition(receiver.Type, field); known {
				return Null, true, newExceptionError("SObjectException", "Field "+field+" is not editable")
			}
		}
		// Both captured overloads reject writes to this calculated field.
		_, _, featureReadOnly := storage.StandardFeatureReadOnlyField(receiver.Type, field)
		newDocumentTitle := strings.EqualFold(receiver.Type, "ContentDocument") && strings.EqualFold(field, "Title") &&
			sObjectIDFromFields(receiver.Fields) == "" &&
			vm.currentUserProfileName(vm.fieldPermissionPrincipal()) == "Minimum Access - Salesforce"
		if !receiver.classInstance && (featureReadOnly || newDocumentTitle || storage.StandardFieldDynamicPutReadOnly(receiver.Type, field)) {
			return Null, true, newExceptionError("SObjectException", "Field "+field+" is not editable")
		}
		if reason, ok := sobjectReadOnlyReason(receiver); ok {
			if reason == "trigger record" {
				return Null, true, &RuntimeError{Type: "System.FinalException", Message: "Record is read-only"}
			}
			if _, definition, kind, custom := vm.customDataObject(receiver.Type); custom && kind == "custom metadata" && storage.IsCustomMetadataDefinition(definition) {
				return Null, true, fmt.Errorf("System.FinalException: Record is read-only")
			}
			return Null, true, fmt.Errorf("cannot modify read-only %s", reason)
		}
		previousReceiver := snapshotAlias(receiver)
		receiverBefore := receiver
		// Events have a closed, typed field surface.
		if !receiver.classInstance && (vm.hasPlatformEventMetadata(receiver.Type) || vm.replayDescribeStandardEvent(receiver.Type)) {
			if err := vm.unknownSObjectFieldError(receiver, field); err != nil {
				return Null, true, err
			}
			if strings.EqualFold(field, "EventUuid") || strings.EqualFold(field, "ReplayId") {
				return Null, true, newExceptionError("SObjectException", "Field "+field+" is not editable")
			}
			if _, definition, ok := vm.sObjectFieldDefinition(receiver.Type, field); ok && args[1].Kind != ValueNull {
				target := storageFieldTypeName(definition)
				// Id scalars also have an object-backed representation. Let the
				// normal field coercion apply Apex's implicit Id-to-String conversion.
				textAssignable := args[1].Kind == ValueString || args[1].Kind == ValueObject && strings.EqualFold(args[1].Type, "Id")
				if definition.Type == storage.FieldString && !textAssignable ||
					definition.Type == storage.FieldDecimal && args[1].Kind != ValueInt && args[1].Kind != ValueDecimal {
					return Null, true, sObjectIllegalAssignmentError(args[1], target)
				}
			}
		}
		// QuickActionName is a runtime-only SObject value, not a schema column.
		if !supplemental && !receiver.classInstance && !strings.EqualFold(field, "QuickActionName") {
			if err := vm.unknownSObjectFieldError(receiver, field); err != nil && !vm.savedInventoryNullInput(receiver, args[0], args[1], field) {
				return Null, true, err
			}
		}
		if !ok {
			actualField = field
			previous = Null
		}
		value := args[1]
		if supplemental {
			if err := sObjectPutFieldConversionError(receiver, value, input); err != nil {
				return Null, true, err
			}
			value = coerceSObjectFieldRuntimeValue(value, input)
		} else if vm.Org != nil {
			if _, definition, ok := vm.sObjectDefinitionForRead(receiver.Type); ok {
				if definition, canonical, ok := vm.resolveDynamicField(definition, vm.Org.Namespace, actualField); ok {
					actualField = canonical
					fieldDef := definition.Fields[canonical]
					// A record that already has an Id cannot take a new master through
					// a dynamic put when the relationship is not reparentable.
					// NATIVE master-detail dynamic put apex_release_gates/org.tsv anonymous 62.0 67.0
					masterDetailLocked := !receiver.classInstance && fieldDef.MasterDetail && !fieldDef.ReparentableMasterDetail &&
						sObjectIDFromFields(receiver.Fields) != ""
					if strings.TrimSpace(fieldDef.Formula) != "" || fieldDef.Type == storage.FieldSummary || systemFieldDynamicPutReadOnly(canonical) || masterDetailLocked || storage.IsGeneratedFeedObject(definition) ||
						!receiver.classInstance && storage.StandardFeatureEnabledFieldDynamicPutReadOnly(definition, canonical) {
						return Null, true, newExceptionError("System.SObjectException", "Field "+canonical+" is not editable")
					}
					if err := scaleZeroNumberDynamicPutError(definition, fieldDef, args[0], value); err != nil {
						return Null, true, err
					}
					// Date does not implicitly convert to Text in a name-based put.
					if args[0].Kind == ValueString && !receiver.classInstance && !value.classInstance &&
						fieldDef.Type == storage.FieldString && strings.EqualFold(fieldDef.DisplayType, "STRING") {
						if _, err := platformScalarText(value, "Date"); err == nil {
							return Null, true, sObjectIllegalAssignmentError(value, "String")
						}
					}
					if value.Kind == ValueString && (fieldDef.Type == storage.FieldInteger || fieldDef.Type == storage.FieldDate || fieldDef.Type == storage.FieldDateTime) {
						target := "Integer"
						if fieldDef.Type == storage.FieldDate {
							target = "Date"
						} else if fieldDef.Type == storage.FieldDateTime {
							target = "Datetime"
						}
						if fieldDef.Type == storage.FieldDateTime {
							target = "Datetime"
						}
						return Null, true, sObjectIllegalAssignmentError(value, target)
					}
					if err := sObjectPutFieldConversionError(receiver, value, fieldDef); err != nil {
						return Null, true, err
					}
					// A caller-owned metadata Number preserves its input rendering
					// (R258); persisted and cached rows are separate materializations.
					if storage.IsCustomMetadataDefinition(definition) && fieldDef.Type == storage.FieldDecimal && value.Kind == ValueInt {
						value, _ = decimalFromText(value.String())
					} else {
						value = coerceSObjectFieldRuntimeValue(value, fieldDef)
					}
				}
			}
		}
		vm.setExplicitSObjectFieldValue(&receiver, actualField, value)
		if supplemental {
			vm.markUnorderedSObjectField(&receiver, sobjectSavedReferenceFields, actualField)
		}
		vm.rememberScaleZeroNumberDynamicInput(&receiver, actualField, args[0], args[1])
		vm.markAssignedSObjectField(&receiver, actualField)
		vm.markLoadedDynamicPut(&receiver, actualField)
		if !vm.shouldElideRecordScopeWalk(receiverBefore, receiver) {
			vm.propagateAliasSnapshotToScope(vm.Globals, previousReceiver, receiver)
		}
		vm.propagateAliasSnapshotToStatics(previousReceiver, receiver)
		return previous, true, nil
	case "putSObject":
		if len(args) != 2 {
			return Null, true, fmt.Errorf("SObject.putSObject expects relationship name String or Schema.SObjectField and SObject value")
		}
		fieldTokenArg := args[0].Kind == ValueObject && isSObjectFieldTokenType(args[0].Type)
		fieldArg, err := vm.sObjectFieldArg(receiver.Type, args[0])
		if err != nil {
			return Null, true, fmt.Errorf("SObject.putSObject expects relationship name String or Schema.SObjectField and SObject value")
		}
		field := vm.resolveSObjectFieldName(receiver.Type, fieldArg)
		if strings.HasPrefix(strings.ToLower(fieldArg), "__glade_") || strings.HasPrefix(strings.ToLower(field), "__glade_") {
			return Null, true, newExceptionError("SObjectException", fmt.Sprintf("Invalid relationship %s for %s", fieldArg, receiver.Type))
		}
		if args[1].Kind != ValueNull && (args[1].Kind != ValueObject || !vm.isSObjectLikeType(args[1].Type)) {
			return Null, true, fmt.Errorf("SObject.putSObject expects SObject value")
		}
		if reason, ok := sobjectReadOnlyReason(receiver); ok {
			if reason == "trigger record" {
				return Null, true, &RuntimeError{Type: "System.FinalException", Message: "Record is read-only"}
			}
			return Null, true, fmt.Errorf("cannot modify read-only %s", reason)
		}
		previousReceiver := snapshotAlias(receiver)
		relationshipName := fieldArg
		if fieldTokenArg {
			if definition, fieldDef, exists := vm.sObjectFieldDefinition(receiver.Type, field); exists && fieldDef.Type == storage.FieldReference {
				relationshipName = vm.parentRelationshipNameForReferenceField(definition, fieldDef)
			} else if derived := lookupFieldRelationshipName(field); derived != "" {
				relationshipName = derived
			}
		}
		if vm.Org != nil {
			if objectName, definition, known := vm.sObjectDefinitionForRead(receiver.Type); known {
				relation, valid := vm.sObjectParentRelationshipMetadataForRead(objectName, relationshipName)
				if !valid || len(relation.ParentObjects) == 0 {
					return Null, true, newExceptionError("SObjectException", fmt.Sprintf("Invalid relationship %s for %s", relationshipName, receiver.Type))
				}
				// An insert-only lookup cannot take a replacement relationship
				// on an ID-bearing record.
				if lookup, found := definition.Fields[relation.Field]; found &&
					storage.FieldFlagValue(lookup.Createable, false) && !storage.FieldFlagValue(lookup.Updateable, true) &&
					sObjectIDFromFields(receiver.Fields) != "" {
					return Null, true, newExceptionError("SObjectException", "Relationship "+relationshipName+" is not editable")
				}
				// Owned relationship-write rows M01-M08 cover EntityDefinition
				// and custom-metadata targets, including null/wrong-target writes.
				if storage.IsCustomMetadataDefinition(definition) {
					for _, parent := range relation.ParentObjects {
						if canonical, ok := vm.resolveObjectName(parent); ok {
							parent = canonical
							if storage.IsCustomMetadataDefinition(vm.Org.Objects[parent].Definition) {
								return Null, true, newExceptionError("SObjectException", "Relationship "+relationshipName+" is not editable")
							}
						}
						if strings.EqualFold(parent, "EntityDefinition") {
							return Null, true, newExceptionError("SObjectException", "Relationship "+relationshipName+" is not editable")
						}
					}
				} else if args[1].Kind != ValueNull {
					actual := runtimeObjectType(args[1])
					if canonical, ok := vm.resolveObjectName(actual); ok {
						actual = canonical
					}
					matches := false
					for _, parent := range relation.ParentObjects {
						if canonical, ok := vm.resolveObjectName(parent); ok {
							parent = canonical
						}
						if strings.EqualFold(parent, actual) {
							matches = true
							break
						}
					}
					if !matches {
						// Rows S01/S03/S05/S09 name the receiver, not the
						// relationship target, in the native exception.
						return Null, true, sObjectIllegalAssignmentError(args[1], receiver.Type)
					}
				}
			}
		}
		if relationshipName == "" {
			return Null, true, fmt.Errorf("SObject.putSObject relationship name is blank")
		}
		previous := Null
		if _, value, ok := objectFieldValue(receiver, relationshipName); ok {
			previous = value
		}
		vm.setExplicitSObjectFieldValue(&receiver, relationshipName, args[1])
		vm.markSObjectModifiedSinceQuery(&receiver)
		vm.markQueriedSObjectField(&receiver, relationshipName)
		vm.propagateAliasSnapshotToScope(vm.Globals, previousReceiver, receiver)
		vm.propagateAliasSnapshotToStatics(previousReceiver, receiver)
		return previous, true, nil
	case "isSet":
		if len(args) != 1 {
			return Null, true, fmt.Errorf("SObject.isSet expects field name String or Schema.SObjectField")
		}
		fieldArg, err := vm.sObjectFieldArg(receiver.Type, args[0])
		if err != nil {
			return Null, true, fmt.Errorf("SObject.isSet expects field name String or Schema.SObjectField")
		}
		field := vm.earlierFieldName(receiver.Type, vm.resolveSObjectFieldName(receiver.Type, fieldArg))
		if strings.HasPrefix(strings.ToLower(fieldArg), "__glade_") || strings.HasPrefix(strings.ToLower(field), "__glade_") {
			return Null, true, newExceptionError("SObjectException", "Invalid field: "+fieldArg)
		}
		if vm.Org != nil {
			if _, _, known := vm.sObjectDefinitionForRead(receiver.Type); known && !vm.hasSObjectField(receiver.Type, field) {
				return Null, true, newExceptionError("SObjectException", "Invalid field: "+fieldArg)
			}
			// A declared package's field is not the project's own of that name.
			if vm.Org.DeclaredPackagePrefix(field) != "" && vm.unknownSObjectFieldError(receiver, field) != nil {
				return Null, true, newExceptionError("SObjectException", "Invalid field: "+fieldArg)
			}
		}
		// A subquery can carry its join lookup for writeback without selecting it.
		if actual, _, ok := objectFieldValue(receiver, field); ok {
			if _, implicit := receiver.Fields[jsonSObjectQueryProjectionField].Fields[actual]; !implicit {
				return Bool(true), true, nil
			}
		}
		if vm.queriedSObjectFieldsIncludes(receiver, field) {
			return Bool(true), true, nil
		}
		return Bool(isSetSObjectField(receiver, field)), true, nil
	case "clear":
		if len(args) != 0 {
			return Null, true, fmt.Errorf("SObject.clear expects 0 arguments")
		}
		if reason, ok := sobjectReadOnlyReason(receiver); ok {
			return Null, true, fmt.Errorf("cannot modify read-only %s", reason)
		}
		vm.heapClear(receiver)
		_, deepCopy := receiver.Fields[sobjectLoadedDeepCopyChainField]
		shape := loadedClearShape(receiver)
		var clearMark Value
		if receiver.schemaLoadedConstructor && !deepCopy {
			clearMark = vm.letterheadClearMark(receiver)
		}
		for field := range receiver.Fields {
			delete(receiver.Fields, field)
		}
		delete(receiver.Fields, sobjectExplicitFieldsField)
		// A loaded record, original or shallow copy, is marked cleared. A
		// deep copy anywhere in its clone chain keeps it a loaded record.
		if receiver.schemaLoadedConstructor {
			if deepCopy {
				vm.setLoadedMarkField(&receiver, sobjectLoadedDeepCopyChainField, Bool(true))
			} else {
				vm.setLoadedMarkField(&receiver, sobjectClearedLoadedField, clearMark)
			}
			// The saved insert route distinguishes a cleared default-loaded
			// record from an untouched one, and a prior write from none.
			vm.setLoadedMarkField(&receiver, sobjectLoadedClearedField, String(shape))
		}
		vm.advanceAliasContainmentMutation()
		return Null, true, nil
	case "getPopulatedFieldsAsMap":
		if len(args) != 0 {
			return Null, true, fmt.Errorf("SObject.getPopulatedFieldsAsMap expects 0 arguments")
		}
		materializeInsertDefaults(receiver, "")
		out := Map()
		out.Type = "Map<String,Object>"
		out.Runtime = "sobject-populated-fields:" + receiver.Type
		added := make(map[string]struct{}, len(receiver.Fields))
		omitUnpopulated := func(field string, value Value) bool {
			// NATIVE write_through_missing_parent/org.tsv. Clearing a
			// parent populates its key on a queried row, but not a trigger row.
			if value.Kind == ValueNull && isExplicitSObjectField(receiver, field) {
				if _, parent := vm.parentRelationshipField(receiver.Type, field); parent {
					return isTriggerSObject(receiver)
				}
			}
			if _, queried := receiver.Fields[sobjectQueriedFieldsField]; queried && !isTriggerSObject(receiver) {
				if _, dmlView := receiver.Fields[sobjectDMLAccessibleField]; !dmlView && (value.Kind == ValueNull || value.Kind == ValueList && len(value.Coll.GetList()) == 0) {
					// An explicitly cleared nullable lookup remains populated on
					// the queried caller. A selected null without a write does not.
					if value.Kind == ValueNull && !isParentProjectionSObject(receiver) && isExplicitSObjectField(receiver, field) {
						_, definition, known := vm.sObjectFieldDefinition(receiver.Type, field)
						if known && definition.Type == storage.FieldReference && !definition.Required && storage.FieldFlagValue(definition.Nillable, true) {
							return false
						}
					}
					return true
				}
			}
			if value.Kind != ValueNull {
				return false
			}
			_, queried := receiver.Fields[sobjectQueriedFieldsField]
			if !queried && !isTriggerSObject(receiver) {
				return false
			}
			_, definition, ok := vm.sObjectFieldDefinition(receiver.Type, field)
			return ok && strings.EqualFold(definition.DisplayType, "CURRENCY")
		}
		addField := func(field string, value Value, includeSystem bool) {
			if value.Kind == ValueNull && receiver.soqlProjection != nil {
				if _, omit := receiver.soqlProjection.nullLabelAliases[strings.ToLower(field)]; omit {
					return
				}
			}
			if isInternalSObjectField(field) || (!includeSystem && isSObjectSystemField(field)) || omitUnpopulated(field, value) {
				return
			}
			encoded := mapKey(String(field))
			if _, exists := out.Coll.GetMap()[encoded]; exists {
				return
			}
			if value.Kind == ValueList && value.Fields[jsonQueriedChildRelationshipField].Bool {
				value = vm.childRowsRead(value)
			}
			out.Coll.GetMap()[encoded] = value
			out.Coll.GetMapKeys()[encoded] = String(field)
			out.AddMapOrder(encoded)
			added[strings.ToLower(field)] = struct{}{}
		}
		if projection := receiver.Fields[jsonSObjectQueryProjectionField]; projection.Bool {
			for field := range strings.SplitSeq(projection.Text, "\x00") {
				if value, ok := receiver.Fields[field]; ok {
					addField(field, value, true)
				}
			}
		}
		for _, key := range receiver.Fields[sobjectPopulatedFieldsOrderField].Coll.GetList() {
			if value, ok := receiver.Fields[key.Text]; ok {
				addField(key.Text, value, true)
			}
		}
		// Queried fields follow SELECT order; explicit writes and residual
		// populated fields are appended by the existing paths below.
		if selected, ok := receiver.Fields[sobjectQueriedFieldsField]; ok {
			for _, key := range selected.Coll.GetMapOrder() {
				if actual, value, ok := objectFieldValue(receiver, mapStoredKey(selected, key).String()); ok {
					addField(actual, value, true)
				}
			}
		}
		for _, explicit := range explicitSObjectFieldNames(receiver) {
			actual, value, ok := objectFieldValue(receiver, explicit)
			if !ok {
				continue
			}
			addField(actual, value, true)
		}
		// With the implicit Master selection and defaults disabled, the
		// constructor's RecordTypeId and unloaded checkboxes stay out of
		// the populated map. Queried fields and assignments appear above.
		recordTypeID, _ := idValueText(receiver.Fields["RecordTypeId"])
		implicitMaster := isDescribeOnlyMasterRecordTypeID(storage.ID(recordTypeID)) && !isExplicitSObjectField(receiver, "RecordTypeId")
		for field, value := range receiver.Fields {
			if _, ok := added[strings.ToLower(field)]; ok {
				continue
			}
			if isDefaultedSObjectField(receiver, field) {
				continue
			}
			if implicitMaster && (field == "RecordTypeId" || value.Kind == ValueNull && strings.EqualFold(value.Type, "Boolean")) {
				continue
			}
			addField(field, value, isLoadedSObjectDefault(receiver, field) || vm.triggerCreationTimestampPopulated(receiver, field, value))
		}
		if selected, ok := receiver.Fields[sobjectQueriedFieldsField]; ok && selected.Kind == ValueMap {
			out.Fields = map[string]Value{sobjectPopulatedFieldsAliasContainsField: Bool(true)}
			objectName := receiver.Type
			if rawObject, ok := selected.Coll.GetMap()[mapKey(String("object"))]; ok && rawObject.Kind == ValueString {
				objectName = rawObject.Text
			}
			for _, key := range selected.Coll.GetMapKeys() {
				if key.Kind != ValueString {
					continue
				}
				field := key.Text
				if strings.Contains(field, ".") {
					vm.addQueriedRelationshipFieldToPopulatedMap(&out, receiver, field)
					continue
				}
				if strings.EqualFold(field, "object") || isInternalSObjectField(field) {
					continue
				}
				if vm.Org != nil {
					if object, ok := vm.Org.Objects[objectName]; ok {
						if canonical, ok := storage.ResolveFieldName(object.Definition, vm.Org.Namespace, field); ok {
							field = canonical
						}
					}
				}
				value := Null
				if actual, existing, ok := objectFieldValue(receiver, field); ok {
					field = actual
					value = existing
				}
				// DML's accessibility marker also permits system-field getters;
				// it must not widen the caller's populated-field projection.
				if dmlAccessibleSObject(receiver) && isImplicitGeneratedSystemField(receiver, field) {
					continue
				}
				if omitUnpopulated(field, value) {
					continue
				}
				encoded := mapKey(String(field))
				if _, exists := out.Coll.GetMap()[encoded]; !exists {
					out.Coll.GetMap()[encoded] = value
					out.Coll.GetMapKeys()[encoded] = String(field)
					out.AddMapOrder(encoded)
				}
			}
		}
		if out.Fields == nil {
			out.Fields = map[string]Value{}
		}
		out.Fields["__collection_readonly"] = Bool(true)
		if vm.heapMaySample {
			markHeapQueryNames(receiver, out)
		}
		return out, true, nil
	case "getSObjectType":
		if len(args) != 0 {
			return Null, true, fmt.Errorf("SObject.getSObjectType expects 0 arguments")
		}
		// NATIVE parent_projection/org.tsv:2-5. The projected parent
		// is Name unless TYPEOF selected the concrete target.
		// Before 50.0 the record keeps its own type, as in 0.5.4.
		if receiver.Fields[jsonSObjectQueryProjectionField].Runtime == "Name" && vm.newRefusals() {
			return sObjectTypeToken("Name"), true, nil
		}
		typeName := runtimeObjectType(receiver)
		token, ok := vm.sObjectTypeTokenForName(typeName)
		if !ok && vm.outboundTemplateStockRowType(typeName) {
			token, ok = sObjectTypeToken("OutboundEngagementTmplView"), true
		}
		if !ok {
			return Null, false, nil
		}
		return token, true, nil
	case "getQuickActionName":
		if len(args) != 0 {
			return Null, true, fmt.Errorf("SObject.getQuickActionName expects 0 arguments")
		}
		for _, field := range []string{"QuickActionName", "quickActionName"} {
			if _, value, ok := objectFieldValue(receiver, field); ok {
				if value.Kind == ValueNull || value.Kind == ValueString {
					return value, true, nil
				}
				return Null, true, fmt.Errorf("SObject.getQuickActionName field %s is not a String", field)
			}
		}
		return Null, true, nil
	case "getAll", "getInstance", "getOrgDefaults", "getValues":
		return vm.callCustomDataStaticMember(receiver.Type, method, args)
	case "recalculateFormulas":
		if len(args) != 0 {
			return Null, true, fmt.Errorf("SObject.recalculateFormulas expects 0 arguments")
		}
		result := vm.recalculateFormulaSObject(receiver)
		if value, ok := result.Fields["sobject"]; ok && value.Kind == ValueObject {
			for field, fieldValue := range value.Fields {
				receiver.Fields[field] = fieldValue
			}
		}
		vm.advanceAliasContainmentMutation()
		return result, true, nil
	case "setOptions":
		if len(args) == 1 && args[0].Kind == ValueNull {
			// A null options argument is rejected before assignment.
			return Null, true, newExceptionError("System.NullPointerException", "Argument cannot be null")
		}
		if len(args) != 1 || !isDatabaseDMLOptionsValue(args[0]) {
			return Null, true, fmt.Errorf("SObject.setOptions expects Database.DMLOptions")
		}
		if receiver.Fields == nil {
			receiver.Fields = make(map[string]Value)
		}
		receiver.Fields[sobjectDMLOptionsField] = cloneValue(args[0])
		vm.advanceAliasContainmentMutation()
		return Null, true, nil
	case "getOptions":
		if len(args) != 0 {
			return Null, true, fmt.Errorf("SObject.getOptions expects 0 arguments")
		}
		if options, ok := receiver.Fields[sobjectDMLOptionsField]; ok {
			options = cloneValue(options)
			// Task setOptions retains the applied options internally, but the
			// proved false TriggerUserEmail setting reads back as null.
			if strings.EqualFold(vm.canonicalSObjectValueType(receiver), "Task") {
				for key, header := range options.Fields {
					if !strings.EqualFold(key, "EmailHeader") || header.Kind != ValueObject {
						continue
					}
					for flag, setting := range header.Fields {
						if strings.EqualFold(flag, "TriggerUserEmail") && setting.Kind == ValueBool && !setting.Bool {
							header.Fields[flag] = Null
						}
					}
				}
			}
			return options, true, nil
		}
		return Null, true, nil
	case "isClone":
		if len(args) != 0 {
			return Null, true, fmt.Errorf("SObject.isClone expects 0 arguments")
		}
		marker, ok := receiver.Fields[sobjectCloneMarkerField]
		return Bool(ok && marker.Kind == ValueBool && marker.Bool), true, nil
	case "getCloneSourceId":
		if len(args) != 0 {
			return Null, true, fmt.Errorf("SObject.getCloneSourceId expects 0 arguments")
		}
		if sourceID, ok := receiver.Fields[sobjectCloneSourceIDField]; ok {
			return cloneValue(sourceID), true, nil
		}
		return Null, true, nil
	case "clone":
		if len(args) > 4 {
			return Null, true, fmt.Errorf("SObject.clone expects 0 to 4 arguments")
		}
		for _, arg := range args {
			if arg.Kind != ValueBool {
				return Null, true, fmt.Errorf("SObject.clone preserve flags must be Boolean")
			}
		}
		if strings.EqualFold(runtimeObjectType(receiver), "AggregateResult") {
			// R200/N020: cloning preserves the SObject type, but no query columns.
			cloned := Object("AggregateResult")
			vm.rememberLocalOnlyObject(cloned)
			return cloned, true, nil
		}
		materializeInsertDefaults(receiver, "")
		deep := len(args) > 1 && args[1].Bool
		_, originalID, hasID := objectFieldValue(receiver, "Id")
		source := receiver
		source.sobjectClonedFromIdentifiedRecord = hasID && originalID.Kind != ValueNull
		cloned := cloneSObjectValue(source, deep)
		vm.markSObjectModifiedSinceQuery(&cloned)
		if cloned.Fields == nil {
			cloned.Fields = make(map[string]Value)
		}
		preserveID := len(args) > 0 && args[0].Bool
		_, queried := receiver.Fields[sobjectQueriedFieldsField]
		// A clone that keeps a queried record's identity also keeps its selected
		// field view. Rehydrating an omitted lookup would change equality/hash.
		if !preserveID || !queried || dmlAccessibleSObject(receiver) {
			vm.hydrateCloneRecordTypeID(receiver, &cloned)
		}
		sourceID := Null
		if cloned.sobjectClonedFromIdentifiedRecord && !preserveID {
			sourceID = cloneValue(originalID)
		}
		cloned.Fields[sobjectCloneMarkerField] = Bool(sourceID.Kind != ValueNull)
		cloned.Fields[sobjectCloneSourceIDField] = sourceID
		if !preserveID {
			deleteObjectField(cloned.Fields, "Id")
			// Event publication identity follows preserveId.
			delete(cloned.Fields, sobjectPublishedEventIDField)
		}
		// A clone inherits the deep-copy mark of its chain. A shallow clone
		// of a cleared record, or of its shallow copy, is a shallow cleared
		// copy. A deep clone is a cleared copy only of the cleared record.
		clearMark, receiverCleared := receiver.Fields[sobjectClearedLoadedField]
		receiverCopy := receiver.Fields[sobjectClearedCopyField].Text
		delete(cloned.Fields, sobjectClearedLoadedField)
		delete(cloned.Fields, sobjectClearedCopyField)
		if cloned.schemaLoadedConstructor {
			acrossAPIs := clearMark.Text == clearedAcrossAPIs || !vm.letterheadFramesShareAPI()
			switch {
			case deep:
				cloned.Fields[sobjectLoadedDeepCopyChainField] = Bool(true)
				switch {
				case !receiverCleared:
				case acrossAPIs:
					cloned.Fields[sobjectClearedCopyField] = String(clearedDeepCloneAcrossAPIs)
				default:
					cloned.Fields[sobjectClearedCopyField] = String(clearedDeepClone)
				}
			case receiverCopy == clearedShallowCloneAcrossAPIs,
				acrossAPIs && (receiverCleared || receiverCopy == clearedShallowClone):
				cloned.Fields[sobjectClearedCopyField] = String(clearedShallowCloneAcrossAPIs)
			case receiverCleared || receiverCopy == clearedShallowClone:
				cloned.Fields[sobjectClearedCopyField] = String(clearedShallowClone)
			}
		}
		vm.applySObjectCloneFieldOptions(&cloned, len(args) > 2 && args[2].Bool, len(args) > 3 && args[3].Bool)
		deleteObjectField(cloned.Fields, sobjectErrorsField)
		deleteObjectField(cloned.Fields, sobjectReadOnlyField)
		vm.registerSObjectAliasRecord(cloned)
		vm.rememberLocalOnlyObject(cloned)
		return cloned, true, nil
	case "getSObject":
		if len(args) != 1 {
			return Null, true, fmt.Errorf("SObject.getSObject expects relationship name String or Schema.SObjectField")
		}
		fieldTokenArg := args[0].Kind == ValueObject && isSObjectFieldTokenType(args[0].Type)
		fieldArg, err := vm.sObjectFieldArg(receiver.Type, args[0])
		if err != nil {
			return Null, true, fmt.Errorf("SObject.getSObject expects relationship name String or Schema.SObjectField")
		}
		field := vm.localRelationshipName(receiver, vm.resolveSObjectFieldName(receiver.Type, fieldArg))
		if strings.HasPrefix(strings.ToLower(fieldArg), "__glade_") || strings.HasPrefix(strings.ToLower(field), "__glade_") {
			return Null, true, newExceptionError("SObjectException", fmt.Sprintf("Invalid relationship %s for %s", fieldArg, receiver.Type))
		}
		if err := vm.unqueriedSObjectFieldError(receiver, field, true); err != nil {
			return Null, true, err
		}
		if !fieldTokenArg && vm.Org != nil {
			if _, _, known := vm.sObjectDefinitionForRead(receiver.Type); known {
				_, valid := vm.parentRelationshipObjectType(receiver.Type, field)
				if !valid {
					relation, found := vm.sObjectParentRelationshipMetadataForRead(receiver.Type, field)
					valid = found && len(relation.ParentObjects) > 0
				}
				if !valid && receiver.Fields[jsonSObjectQueryProjectionField].Runtime == "Name" && nameRelationship(field) {
					// NATIVE owner_name_fields/org.tsv OfpTestA.plain_TaskWho Profile.Name istest 62.0, 67.0, 68.0
					return Null, true, nil
				}
				if !valid {
					return Null, true, newExceptionError("SObjectException", fmt.Sprintf("Invalid relationship %s for %s", fieldArg, receiver.Type))
				}
			}
		}
		if vm.legacyModifiedQueryCanReadNull(receiver, field) {
			return Null, true, nil
		}
		_, value, ok := objectFieldValue(receiver, field)
		if !ok && !strings.EqualFold(field, fieldArg) {
			if actualField, explicitValue, found := objectFieldValue(receiver, fieldArg); found {
				field = actualField
				value = explicitValue
				ok = true
			}
		}
		if !ok || value.Kind == ValueNull {
			if fieldTokenArg {
				if relationshipName := lookupFieldRelationshipName(field); relationshipName != "" {
					if _, relationship, hasRelationship := objectFieldValue(receiver, relationshipName); hasRelationship && relationship.Kind == ValueObject {
						return relationship, true, nil
					}
				}
			}
			if relationship, hasRelationship := vm.parentRelationshipValue(receiver, field); hasRelationship {
				if relationship.Kind != ValueNull {
					return relationship, true, nil
				}
				return relationship, true, nil
			}
			return Null, true, nil
		}
		if fieldTokenArg {
			if definition, fieldDef, exists := vm.sObjectFieldDefinition(receiver.Type, field); exists && fieldDef.Type == storage.FieldReference {
				relationshipName := vm.parentRelationshipNameForReferenceField(definition, fieldDef)
				if relationshipName != "" {
					if relationship, ok := vm.parentRelationshipValue(receiver, relationshipName); ok {
						return relationship, true, nil
					}
				}
			}
		}
		if value.Kind != ValueObject || !vm.isSObjectLikeType(value.Type) {
			if fieldTokenArg {
				return Null, true, nil
			}
			return Null, true, fmt.Errorf("SObject.getSObject field %s is not an SObject", field)
		}
		return value, true, nil
	case "getSObjects":
		if len(args) != 1 {
			return Null, true, fmt.Errorf("SObject.getSObjects expects relationship name String or Schema.SObjectField")
		}
		fieldTokenArg := args[0].Kind == ValueObject && isSObjectFieldTokenType(args[0].Type)
		fieldArg, err := vm.sObjectFieldArg(receiver.Type, args[0])
		if fieldTokenArg {
			if relationshipName, ok := vm.sObjectChildRelationshipNameForFieldToken(receiver.Type, args[0]); ok {
				fieldArg, err = relationshipName, nil
			}
		}
		if err != nil {
			return Null, true, fmt.Errorf("SObject.getSObjects expects relationship name String or Schema.SObjectField")
		}
		field := vm.localRelationshipName(receiver, vm.resolveSObjectFieldName(receiver.Type, fieldArg))
		if strings.HasPrefix(strings.ToLower(fieldArg), "__glade_") || strings.HasPrefix(strings.ToLower(field), "__glade_") {
			return Null, true, newExceptionError("SObjectException", fmt.Sprintf("Invalid aggregate relationship %s for %s", fieldArg, receiver.Type))
		}
		if !fieldTokenArg && vm.Org != nil {
			// JSON can populate User.Histories before API 65 exposes it to getSObjects.
			if strings.EqualFold(receiver.Type, "User") && strings.EqualFold(field, "Histories") && apexversion.Before(vm.currentMethod.APIVersion, 65) {
				return Null, true, newExceptionError("SObjectException", fmt.Sprintf("Invalid aggregate relationship %s for %s", fieldArg, receiver.Type))
			}
			if objectName, _, known := vm.sObjectDefinitionForRead(receiver.Type); known && vm.childRelationshipLookup(objectName, field).ChildType == "" && !vm.loadedContentChildRelationship(receiver, field) {
				return Null, true, newExceptionError("SObjectException", fmt.Sprintf("Invalid aggregate relationship %s for %s", fieldArg, receiver.Type))
			}
		}
		if err := vm.unqueriedSObjectFieldError(receiver, field, true); err != nil {
			return Null, true, err
		}
		if _, value, ok := vm.loadedChildRelationshipValue(receiver, field); ok {
			if value.Kind == ValueNull {
				if fieldTokenArg {
					return Null, true, nil
				}
				return List(), true, nil
			}
			if value.Kind != ValueList {
				return Null, true, fmt.Errorf("SObject.getSObjects field %s is not a List", field)
			}
			if _, queried := receiver.Fields[sobjectQueriedFieldsField]; len(value.Coll.GetList()) == 0 && (fieldTokenArg || queried) {
				return Null, true, nil
			}
			return vm.childRowsRead(value), true, nil
		}
		_, value, ok := objectFieldValue(receiver, field)
		if !ok || value.Kind == ValueNull {
			// A save marks the fields of a record made in Apex as a query does.
			if _, queried := receiver.Fields[sobjectQueriedFieldsField]; fieldTokenArg || !queried || dmlAccessibleSObject(receiver) {
				return Null, true, nil
			}
			return List(), true, nil
		}
		if value.Kind != ValueList {
			return Null, true, fmt.Errorf("SObject.getSObjects field %s is not a List", field)
		}
		if fieldTokenArg && len(value.Coll.GetList()) == 0 {
			return Null, true, nil
		}
		return vm.childRowsRead(value), true, nil
	default:
		return Null, false, nil
	}
}

// sObjectParentRelationshipMetadataForRead keeps catalog-only record validation
// local to SObject methods. Installed schemas retain the existing relationship path.
func (vm *VM) sObjectParentRelationshipMetadataForRead(objectName, relationshipName string) (storage.Relationship, bool) {
	if _, installed := vm.resolveObjectName(objectName); installed {
		return vm.parentRelationshipMetadata(objectName, relationshipName)
	}
	_, definition, known := vm.sObjectDefinitionForRead(objectName)
	if !known {
		return storage.Relationship{}, false
	}
	if i := vm.firstParentRelation(&definition, relationshipName); i < len(definition.Relations) {
		return definition.Relations[i], true
	}
	return vm.syntheticParentRelationship(definition, relationshipName)
}

func sObjectPutFieldConversionError(receiver Value, value Value, field storage.Field) error {
	if receiver.classInstance || value.Kind == ValueNull {
		return nil
	}
	// Validate numeric text using the same conversion as typed field reads.
	if field.Type == storage.FieldDecimal && value.Kind == ValueString {
		value = coerceStoredSObjectFieldRuntimeValue(value, field)
	}
	target := storageFieldTypeName(field)
	if field.Type == storage.FieldReference {
		target = "Id"
	}
	if target == "" {
		return nil
	}
	// Preserve existing field conversions and reject only values they cannot encode.
	if _, err := storageValueFromVMForField(value, field); err == nil {
		return nil
	}
	return sObjectIllegalAssignmentError(value, target)
}

// systemFieldDynamicPutReadOnly covers platform-maintained fields whose dynamic
// setter rejects writes independently of the current user's field permissions.
func systemFieldDynamicPutReadOnly(field string) bool {
	switch strings.ToLower(field) {
	case "isdeleted", "createddate", "createdbyid", "lastmodifieddate", "lastmodifiedbyid", "systemmodstamp":
		return true
	default:
		return false
	}
}

// cloneSObjectValue follows the independently captured clone depth flag. A
// shallow clone is a new record whose relationship values retain their identity.
func cloneSObjectValue(receiver Value, deep bool) Value {
	if deep {
		return deepCloneRecord(receiver)
	}
	cloned := receiver
	cloned.Ref = newValueRef()
	cloned.Fields = make(map[string]Value, len(receiver.Fields))
	for field, value := range receiver.Fields {
		if isInternalSObjectField(field) {
			value = cloneValue(value)
		}
		cloned.Fields[field] = value
	}
	return cloned
}

// SystemModstamp remains populated even when preserveReadonlyTimestamps is false.
func (vm *VM) applySObjectCloneFieldOptions(cloned *Value, preserveReadonlyTimestamps, preserveAutonumber bool) {
	// A later assignment, including putSObject, clears the mark for that parent.
	for name, parent := range cloned.Fields {
		if parent.Kind == ValueObject && !isInternalSObjectField(name) && sObjectIDFromFields(parent.Fields) != "" && vm.sObjectParentRelationshipField(cloned.Type, name) {
			vm.markUnorderedSObjectField(cloned, sobjectClonedParentsField, name)
		}
	}
	if !preserveReadonlyTimestamps {
		for _, field := range []string{"CreatedById", "CreatedDate", "LastModifiedById", "LastModifiedDate"} {
			deleteObjectField(cloned.Fields, field)
		}
	}
	if !preserveAutonumber {
		_, definition, _ := vm.describeObjectDefinition(cloned.Type)
		for name, field := range definition.Fields {
			if field.AutoNumber {
				deleteObjectField(cloned.Fields, name)
			}
		}
	}
}
