package vm

import (
	"maps"
	"sort"
	"strconv"
	"strings"
	"time"
)

// classObjectDisplay prints values the way String.valueOf, concatenation,
// String.format and System.debug print an Apex class object and whatever it
// holds (class-object-display rows). One seen set covers the whole text: a
// class object or collection met a second time reads "(already output)".
type classObjectDisplay struct {
	vm     *VM
	result *Result
	seen   map[jsonSerializationIdentity]bool
}

func (vm *VM) newClassObjectDisplay(result *Result) *classObjectDisplay {
	if result == nil {
		result = &Result{}
	}
	return &classObjectDisplay{vm: vm, result: result, seen: make(map[jsonSerializationIdentity]bool)}
}

// repeated reports whether the value was printed before, and records it.
func (d *classObjectDisplay) repeated(value Value) bool {
	identity, ok := jsonSerializationIdentity{kind: value.Kind, token: value.Ref}, value.Ref != 0
	if !ok && len(value.Coll.GetList())+len(value.Coll.GetSet())+len(value.Coll.GetMap())+len(value.Fields) != 0 {
		identity, ok = jsonSerializationToken(value)
	}
	if !ok {
		return false
	}
	if d.seen[identity] {
		return true
	}
	d.seen[identity] = true
	return false
}

func (d *classObjectDisplay) text(value Value) (string, error) {
	switch value.Kind {
	case ValueList, ValueSet, ValueMap:
		if d.repeated(value) {
			return "(already output)", nil
		}
		return d.collection(value)
	case ValueObject:
		if blob, ok := displayedBlob(value); ok {
			return blob, nil
		}
		if !d.vm.displaysDeclaredFields(value) {
			break
		}
		if d.repeated(value) {
			return "(already output)", nil
		}
		if _, overridden, ambiguous := d.vm.resolveInstanceMethodForArgs(value.Type, "toString", nil); overridden || ambiguous {
			break
		}
		return d.object(value)
	}
	return d.vm.displayString(value, d.result)
}

func displayedBlob(value Value) (string, bool) {
	if value.Kind != ValueObject || value.projectClass || !strings.EqualFold(value.Type, "Blob") {
		return "", false
	}
	return "Blob[" + strconv.Itoa(len(blobText(value))) + "]", true
}

func (d *classObjectDisplay) join(values []Value) (string, error) {
	parts := make([]string, 0, min(len(values), collectionDisplayLimit)+1)
	for i, item := range values {
		if i == collectionDisplayLimit {
			parts = append(parts, "...")
			break
		}
		text, err := d.text(item)
		if err != nil {
			return "", err
		}
		parts = append(parts, text)
	}
	return strings.Join(parts, ", "), nil
}

func (d *classObjectDisplay) collection(value Value) (string, error) {
	switch value.Kind {
	case ValueList:
		text, err := d.join(value.Coll.GetList())
		return "(" + text + ")", err
	case ValueSet:
		items, _ := setTextOrder(value.currentMapKeySet())
		text, err := d.join(items)
		return "{" + text + "}", err
	}
	if value.mapKeySetSource != nil {
		value = value.currentFieldMapHolder()
	}
	keys, truncated := mapTextKeys(value)
	parts := make([]string, 0, len(keys)+1)
	for _, key := range keys {
		name, err := d.text(mapStoredKey(value, key))
		if err != nil {
			return "", err
		}
		item, err := d.text(value.Coll.GetMap()[key])
		if err != nil {
			return "", err
		}
		parts = append(parts, name+"="+item)
	}
	if truncated {
		parts = append(parts, "...")
	}
	return "{" + strings.Join(parts, ", ") + "}", nil
}

// displaysDeclaredFields reports whether the value is an object of a source
// class that prints its declared fields.
func (vm *VM) displaysDeclaredFields(value Value) bool {
	if value.Kind != ValueObject || !value.projectClass || isExceptionType(value.Type) || vm.isSubclass(value.Type, "Exception") {
		return false
	}
	if _, stub := stubProxyTypeName(value); stub {
		return false
	}
	class, ok := vm.lookupClass(value.Type)
	if !ok || class.Dependency || len(class.EnumValues) != 0 {
		return false
	}
	for name := range value.Fields {
		if isInheritedInstanceFieldStorage(name) || isLexicalInstanceFieldStorage(name) {
			value.Fields = maps.Clone(value.Fields)
			maps.DeleteFunc(value.Fields, func(name string, _ Value) bool {
				return isInheritedInstanceFieldStorage(name) || isLexicalInstanceFieldStorage(name)
			})
			break
		}
	}
	return vm.hasDeclaredOrdinaryClassFields(value) && !vm.typeMatches(value.Type, "StubProvider", nil)
}

// object prints the fields of every class in the chain, static ones included,
// the root class first and each class's own fields in byte order. An inherited
// field carries the short name of the class that declares it.
func (d *classObjectDisplay) object(value Value) (string, error) {
	d.repeated(value)
	var chain []Class
	visited := make(map[string]bool)
	for name := value.Type; name != "" && !visited[strings.ToLower(name)]; {
		visited[strings.ToLower(name)] = true
		class, ok := d.vm.lookupClass(name)
		if !ok {
			break
		}
		chain = append(chain, class)
		name = d.vm.resolvedSuperClassName(class)
	}
	var parts []string
	for i := len(chain) - 1; i >= 0; i-- {
		class := chain[i]
		fields := make([]Field, 0, len(class.Fields)+len(class.StaticFields))
		for _, declared := range []map[string]Field{class.Fields, class.StaticFields} {
			for name, field := range declared {
				if field.Name == "" {
					field.Name = name
				}
				fields = append(fields, field)
			}
		}
		sort.Slice(fields, func(i, j int) bool { return fields[i].Name < fields[j].Name })
		for _, field := range fields {
			stored, ok := d.fieldValue(value, runtimeClassName(class), field)
			text := "null"
			if ok {
				var err error
				if text, err = d.text(stored); err != nil {
					return "", err
				}
			}
			label := field.Name
			if i > 0 {
				label = shortTypeName(class.Name) + "." + label
			}
			parts = append(parts, label+"="+text)
		}
	}
	return shortTypeName(value.Type) + ":[" + strings.Join(parts, ", ") + "]", nil
}

func (d *classObjectDisplay) fieldValue(value Value, owner string, field Field) (Value, bool) {
	if field.Static {
		current, _, ok := d.vm.lookupStaticField(owner, field.Name)
		return current.Value, ok
	}
	if name := d.vm.lexicalInstanceFieldStorageName(value, owner, field, field.Name); isLexicalInstanceFieldStorage(name) {
		if own, kept := value.Fields[name]; kept {
			return own, true
		}
	}
	_, stored, ok := d.vm.instanceFieldValue(value, owner, field)
	return stored, ok
}

// displayedSObject drops the related records of an SObject, however they got
// there: a query, a constructor, an assignment or JSON. Only fields are printed.
func (vm *VM) displayedSObject(value Value) Value {
	if value.projectClass || !vm.isSObjectLikeType(value.Type) {
		return value
	}
	related := func(name string, field Value) bool {
		return field.Kind == ValueList && !isInternalSObjectField(name) || field.Kind == ValueObject && !field.projectClass && vm.isSObjectLikeType(field.Type)
	}
	for name, field := range value.Fields {
		if related(name, field) {
			value.Fields = maps.Clone(value.Fields)
			maps.DeleteFunc(value.Fields, related)
			break
		}
	}
	return value
}

// joinedJavaText is how String.join prints a value that is neither text nor a
// number: the platform's own Java text, not the Apex one. A class object or
// enum value reads as its class name, whatever its toString method returns.
func (vm *VM) joinedJavaText(value Value, result *Result) (string, bool, error) {
	if value.Kind == ValueMap {
		text, err := vm.displayString(value, result)
		return text, true, err
	}
	if value.Kind != ValueObject {
		return "", false, nil
	}
	if _, stub := stubProxyTypeName(value); stub {
		return "", false, nil
	}
	switch {
	case value.Type == "Type":
		return "System/Type", true, nil
	case strings.EqualFold(value.Type, "Date"):
		text, err := platformScalarText(value, "Date")
		if err != nil {
			return "", false, nil
		}
		day, err := time.Parse(time.DateOnly, text)
		return day.Format("Mon Jan 02 15:04:05 GMT 2006"), err == nil, nil
	case vm.isSObjectLikeType(value.Type) && !value.projectClass:
		text, err := vm.displayString(value, result)
		if open := strings.Index(text, ":{"); open >= 0 {
			text = text[open+1:]
		}
		return text, true, err
	}
	class, ok := vm.lookupClass(value.Type)
	if !ok || class.Dependency || class.PlatformType || !value.projectClass && len(class.EnumValues) == 0 {
		return "", false, nil
	}
	if vm.isSubclass(value.Type, "Exception") {
		message := "Script-thrown exception"
		if raw, ok := value.Fields["message"]; ok && raw.Kind == ValueString {
			message = raw.Text
		}
		return "common.apex.runtime.impl.ExecutionException: " + message, true, nil
	}
	return strings.ReplaceAll(triggerDisplayName(class.Name), ".", "$"), true, nil
}
