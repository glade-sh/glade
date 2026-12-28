package vm

import (
	"math"
	"strings"

	"github.com/glade-sh/glade/internal/ir"
)

func (vm *VM) lookupField(typeName, fieldName string) (Field, string, bool) {
	return vm.lookupFieldForReceiver(typeName, fieldName, false)
}
func (vm *VM) lookupFieldForReceiver(typeName, fieldName string, preferDependency bool) (Field, string, bool) {
	field, owner, ok := vm.instanceFieldDeclaration(typeName, fieldName, preferDependency)
	if ok && vm.coverage != nil {
		vm.coverProperty(field, owner)
	}
	return field, owner, ok
}

// Type inference can inspect a property without reading it.
func (vm *VM) instanceFieldDeclaration(typeName, fieldName string, preferDependency bool) (Field, string, bool) {
	question := fieldHolderQuestion{typeName, fieldName, false, preferDependency}
	start, ctx := vm.fieldHolder(question, typeName)
	for typeName = start; typeName != ""; {
		class, ok := vm.lookupClass(typeName)
		if !ok {
			break
		}
		if field, ok := vm.lookupClassField(&class, fieldName, preferDependency); ok {
			vm.rememberFieldHolder(ctx, question, typeName)
			field.StorageName = ownFieldSlot(class.runtimeName(), field.StorageName)
			return field, class.runtimeName(), true
		}
		typeName = vm.resolvedSuperClassName(class)
	}
	vm.rememberFieldHolder(ctx, question, "")
	return Field{}, "", false
}

// A cast or a declaration selects a field on that class. Storage still
// belongs to the original instance, including the fields it hides.
// NATIVE internal/apextest/testdata/conformance/argument_and_receiver_views/org.tsv:2-5
func (vm *VM) lookupPathField(receiver Value, fieldName string) (Field, string, bool) {
	runtime := runtimeObjectType(receiver)
	if receiver.classInstance && receiver.Static != "" && !strings.EqualFold(receiver.Static, runtime) {
		view := vm.resolveTypeNameInClass(vm.currentClass, receiver.Static)
		if vm.isSubclass(runtime, view) {
			if field, owner, ok := vm.instanceFieldDeclaration(view, fieldName, vm.currentMethod.Dependency); ok && plainInstanceField(field) {
				return field, owner, true
			}
		}
	}
	return vm.lookupReceiverField(runtime, fieldName)
}

// Inside a method, this has the view of the executing class. Keep the
// caller's alias and the runtime identity intact.
// NATIVE field_and_method_owners/org.tsv:2-9 throughParent, outside and fields
func (vm *VM) thisReceiver(value Value) Value {
	class := vm.methodTypeResolutionClass(&vm.currentMethod)
	if class == "" {
		class = vm.currentClass
	}
	if class != "" {
		value.Static = class
	}
	return value
}

// An alias can carry the last view written through a different variable.
func fieldReceiver(value Value, declared string) Value {
	if value.classInstance && declared != "" {
		value.Static = declared
	}
	return value
}

// An assignment used as a value has the type of its left side, which selects
// the field a read of it gives.
// NATIVE internal/apextest/testdata/conformance/hidden_field_receivers/org.tsv members, targets and overloads
func (vm *VM) assignedView(expr *ir.Expr, value Value) Value {
	if !value.classInstance {
		return value
	}
	return fieldReceiver(value, vm.declaredType(expr, runningLocals{vm}))
}

func (vm *VM) lookupReceiverField(typeName, fieldName string) (Field, string, bool) {
	if vm.currentClass != "" && (strings.EqualFold(typeName, vm.currentClass) || vm.isSubclass(typeName, vm.currentClass)) {
		if class, ok := vm.classEntry(vm.currentClass); ok {
			if field, ok := vm.lookupClassField(&class, fieldName, vm.currentMethod.Dependency); ok {
				if vm.coverage != nil {
					vm.coverProperty(field, class.runtimeName())
				}
				field.StorageName = ownFieldSlot(class.runtimeName(), field.StorageName)
				return field, class.runtimeName(), true
			}
		}
	}
	return vm.lookupFieldForReceiver(typeName, fieldName, vm.currentMethod.Dependency)
}
func (vm *VM) lookupStaticField(typeName, fieldName string) (Field, string, bool) {
	return vm.lookupStaticFieldForReceiver(typeName, fieldName, false)
}
func (vm *VM) lookupStaticFieldForReceiver(typeName, fieldName string, preferDependency bool) (Field, string, bool) {
	field, owner, ok := vm.staticFieldDeclaration(typeName, fieldName, preferDependency)
	if !ok {
		return Field{}, "", false
	}
	if vm.sharedStaticClasses && staticFieldValueMayMutate(field) {
		class, ok := vm.ensureMutableClass(owner)
		if !ok {
			return Field{}, "", false
		}
		field, ok = vm.lookupClassStaticField(&class, fieldName, preferDependency)
		if !ok {
			return Field{}, "", false
		}
	}
	if field.Value.Kind == "" {
		field.Value = defaultValue(field.Type, field.InitialValue)
	}
	if vm.coverage != nil {
		vm.coverProperty(field, owner)
	}
	return field, owner, true
}

func (vm *VM) staticFieldDeclaration(typeName, fieldName string, preferDependency bool) (Field, string, bool) {
	question := fieldHolderQuestion{typeName, fieldName, true, preferDependency}
	start, ctx := vm.fieldHolder(question, typeName)
	if start == "" {
		return Field{}, "", false
	}
	single := [1]string{start}
	searches := single[:]
	if preferDependency && start == typeName {
		searches = vm.staticTypeNameCandidates(typeName)
	}
	for _, search := range searches {
		for search := search; search != ""; {
			for current := search; current != ""; {
				class, ok := vm.lookupClass(current)
				if !ok {
					break
				}
				if field, ok := vm.lookupClassStaticField(&class, fieldName, preferDependency); ok {
					vm.rememberFieldHolder(ctx, question, current)
					return field, class.runtimeName(), true
				}
				current = vm.resolvedSuperClassName(class)
			}
			dot := strings.LastIndex(search, ".")
			if dot < 0 {
				break
			}
			search = search[:dot]
		}
	}
	vm.rememberFieldHolder(ctx, question, "")
	return Field{}, "", false
}

// lookupFieldInMapWithOptions walks the fields. Callers with a class at hand ask
// lookupClassField or lookupClassStaticField, which walk only when they must.
func (vm *VM) lookupFieldInMapWithOptions(fields map[string]Field, fieldName string, preferDependency bool) (Field, bool) {
	requested := strings.TrimSpace(fieldName)
	var best Field
	bestScore := -1
	found := false
	for candidate, field := range fields {
		if !strings.EqualFold(candidate, requested) && !strings.EqualFold(strings.TrimSpace(field.Name), requested) {
			continue
		}
		if field.Name == "" {
			field.Name = candidate
		}
		field.StorageName = candidate
		score := vm.fieldProvenanceScore(field)
		if !preferDependency && !field.Dependency && vm.currentMethod.SourceUnit != "" && field.SourceUnit == vm.currentMethod.SourceUnit {
			score += 128
		}
		// The canonical slot and retained source slot may describe the same
		// field. Keep their read/write choice deterministic within one unit.
		if strings.EqualFold(candidate, requested) {
			score++
		}
		if candidate == requested || field.Name == requested {
			score += 16
		}
		if dependencyPreferenceRank(fieldOrigin(field), preferDependency) == 0 {
			score += 32
		}
		if !found || score > bestScore {
			best = field
			bestScore = score
			found = true
		}
	}
	return best, found
}
func (vm *VM) fieldProvenanceScore(field Field) int {
	score := 0
	if fieldOrigin(field) == symbolOriginDependency {
		score += 8
	}
	if field.Type != "" {
		score += 2
	}
	return score
}
func staticFieldStorageName(requested string, field Field) string {
	if strings.TrimSpace(field.StorageName) != "" {
		return field.StorageName
	}
	if strings.TrimSpace(field.Name) != "" {
		return field.Name
	}
	return requested
}
func (vm *VM) staticFieldWritebackKey(owner, requested string, field Field) string {
	class, ok := vm.classEntry(owner)
	if ok {
		if storageName := strings.TrimSpace(field.StorageName); storageName != "" {
			if _, exists := class.StaticFields[storageName]; exists {
				return storageName
			}
		}
		normalized := strings.TrimSpace(requested)
		for key := range class.StaticFields {
			if strings.EqualFold(strings.TrimSpace(key), normalized) {
				return key
			}
		}
	}
	return staticFieldStorageName(requested, field)
}
func builtinStaticField(typeName, fieldName string) (Value, bool) {
	if value, ok := builtinEnumStaticValue(typeName, fieldName); ok {
		return value, true
	}
	if rest, ok := stripLeadingSystemNamespace(typeName); ok {
		typeName = rest
	}
	switch {
	case strings.EqualFold(typeName, "Math"):
		switch {
		case strings.EqualFold(fieldName, "E"):
			return decimalAsDouble(Decimal(math.E)), true
		case strings.EqualFold(fieldName, "PI"):
			return decimalAsDouble(Decimal(math.Pi)), true
		}
	case strings.EqualFold(typeName, "Cache.Org") && strings.EqualFold(fieldName, "MAX_TTL_SECS"):
		return Int(172800), true
	case strings.EqualFold(typeName, "Cache.Session") && strings.EqualFold(fieldName, "MAX_TTL_SECS"):
		return Int(28800), true
	}
	switch typeName {
	case "Math":
		switch fieldName {
		case "E":
			return decimalAsDouble(Decimal(math.E)), true
		case "PI":
			return decimalAsDouble(Decimal(math.Pi)), true
		}
	case "Integer":
		switch fieldName {
		case "MAX_VALUE":
			return Int(math.MaxInt32), true
		case "MIN_VALUE":
			return Int(math.MinInt32), true
		}
	case "Long":
		switch fieldName {
		case "MAX_VALUE":
			return longIntValue(math.MaxInt64), true
		case "MIN_VALUE":
			return longIntValue(math.MinInt64), true
		}
	case "Dom.XmlNodeType", "dom.XmlNodeType":
		return domXmlNodeTypeValue(fieldName)
	case "Canvas.Test":
		switch fieldName {
		case "KEY_CANVAS_URL":
			return String("canvasUrl"), true
		case "KEY_DEVELOPER_NAME":
			return String("developerName"), true
		case "KEY_DISPLAY_LOCATION":
			return String("displayLocation"), true
		case "KEY_LOCATION_URL":
			return String("locationUrl"), true
		case "KEY_NAME":
			return String("name"), true
		case "KEY_NAMESPACE":
			return String("namespace"), true
		case "KEY_SUB_LOCATION":
			return String("sublocation"), true
		case "KEY_VERSION":
			return String("version"), true
		}
	}
	return Null, false
}
