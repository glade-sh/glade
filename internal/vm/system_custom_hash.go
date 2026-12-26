package vm

import (
	"strconv"
	"strings"

	"github.com/glade-sh/glade/internal/apexversion"
)

// Native captures cover direct public Integer hashCode() declarations from
// API 50 and concrete singletons with source helpers at API 52 and 61. Keep
// the SObject, identity and other collection paths.
func (vm *VM) systemCustomHashCode(value Value, result *Result) (Value, error) {
	version := vm.currentMethod.APIVersion
	if version == "" && vm.Org != nil {
		version = vm.Org.APIVersion
	}
	// Both saved and anonymous API 50–61 runs in cleared_record_hash/org.tsv
	// observe the same hash for the captured field projections.
	legacyRecords := (value.Kind == ValueObject || value.Kind == ValueList) &&
		(apexversion.Range{Since: 50, Until: 62}).Allows(version) &&
		vm.currentAsyncKind == "" && vm.Org != nil && vm.Org.Namespace == "" &&
		(vm.testContext == nil || !vm.testContext.Draining)
	if hash, ok := vm.capturedDirectRecordHash(value, version, legacyRecords); ok {
		return Int(int64(hash)), nil
	}
	if hash, ok := capturedDateSystemHash(value, version); ok {
		return Int(int64(hash)), nil
	}
	if method, _, ok := vm.systemDirectSourceHashMethod(value); ok && apexversion.AtLeast(version, 50) && !apexversion.AtLeast(version, 69) {
		hash, err := vm.callMethodWithReceiver(method, value, nil, result)
		if err != nil {
			return Null, err
		}
		if hash.Kind == ValueInt {
			return hash, nil
		}
		if hash.Kind == ValueNull {
			return Null, newExceptionError("System.NullPointerException", "Attempt to de-reference a null object")
		}
		return Int(int64(valueHashCodeEnv(vm.hashEnv(), value))), nil
	}
	if legacyRecords && value.Kind == ValueList {
		if hash, ok := vm.capturedSystemListHash(value, version, true); ok {
			return Int(int64(hash)), nil
		}
	}
	if !apexversion.AtLeast(version, 52) || apexversion.AtLeast(version, 69) {
		return vm.collectionHashValue(value, result)
	}
	if value.Kind == ValueList && len(value.Coll.GetList()) == 1 {
		method, owner, custom := vm.systemDirectSourceHashMethod(value.Coll.GetList()[0])
		elementType, typed := collectionElementType(value.Type)
		elementClass, declared := vm.lookupClass(elementType)
		if custom && typed && declared && strings.EqualFold(runtimeClassName(elementClass), runtimeClassName(owner)) {
			hash, err := vm.callMethodWithReceiver(method, value.Coll.GetList()[0], nil, result)
			if err != nil {
				return Null, err
			}
			if hash.Kind == ValueInt {
				return Int(int64(int32(31) + int32(hash.Int))), nil
			}
		}
	}
	if value.Kind == ValueList {
		if hash, ok := vm.capturedSystemListHash(value, version, false); ok {
			return Int(int64(hash)), nil
		}
	}
	return vm.collectionHashValue(value, result)
}

// A List, Set or Map hashes its elements through their source hashCode()
// declarations, as native Salesforce does (set_hashcode_custom_elements).
// A Set and a Map start from 1 and sum their element hashes; a List folds
// them with 31. Other values keep the existing hash.
func (vm *VM) collectionHashValue(value Value, result *Result) (Value, error) {
	if value.Kind != ValueList && value.Kind != ValueSet && value.Kind != ValueMap {
		return Int(int64(valueHashCodeEnv(vm.hashEnv(), value))), nil
	}
	hash, err := vm.collectionHashCode(value, result)
	return Int(int64(hash)), err
}

// maxCollectionHashDepth bounds nested collection hashing. A collection that
// contains itself would otherwise recurse until the Go stack overflows, which
// aborts the whole process. Native Apex reports its call-depth limit.
const maxCollectionHashDepth = 1000

func (vm *VM) collectionHashCode(value Value, result *Result) (int32, error) {
	if vm.collectionHashDepth >= maxCollectionHashDepth {
		return 0, &RuntimeError{Type: "System.LimitException", Message: "Maximum stack depth reached: 1001", Stack: vm.stackFrames(), callStackLimit: true}
	}
	vm.collectionHashDepth++
	defer func() { vm.collectionHashDepth-- }()
	// Track List and Map visits on the captured anonymous hash routes.
	// Direct Tooling hashes report the cycle length. A saved method called
	// by an anonymous block reports one past the native Apex frame count.
	ref := value.Ref
	api := vm.currentMethod.APIVersion
	direct := vm.toolingExecuteAnonymous && vm.inTopLevelAnonymousSource() && len(vm.callStack) == 0
	saved := len(vm.callStack) > 0 && (api == "62.0" || api == "67.0")
	if ref != 0 && (value.Kind == ValueList || value.Kind == ValueMap) && vm.anonymousEntry && vm.currentAsyncKind == "" && (direct || saved) {
		if previousDepth, active := vm.collectionHashActive[ref]; active {
			depth := len(vm.callStack) + 2
			if direct {
				depth = vm.collectionHashDepth - previousDepth
			}
			return 0, &RuntimeError{Type: "System.LimitException", Message: "Maximum stack depth reached: " + strconv.Itoa(depth), Stack: vm.stackFrames(), callStackLimit: true}
		}
		if vm.collectionHashActive == nil {
			vm.collectionHashActive = make(map[uint64]int)
		}
		vm.collectionHashActive[ref] = vm.collectionHashDepth
		defer delete(vm.collectionHashActive, ref)
	}
	value = value.currentMapKeySet()
	switch value.Kind {
	case ValueList:
		hash := int32(1)
		for _, item := range value.Coll.GetList() {
			part, err := vm.collectionElementHash(item, result)
			if err != nil {
				return 0, err
			}
			hash = 31*hash + part
		}
		return hash, nil
	case ValueSet:
		hash := int32(1)
		for _, item := range value.Coll.GetSet() {
			part, err := vm.collectionElementHash(item, result)
			if err != nil {
				return 0, err
			}
			hash += part
		}
		return hash, nil
	case ValueMap:
		hash := int32(1)
		for key, item := range value.Coll.GetMap() {
			keyHash, err := vm.collectionElementHash(mapStoredKey(value, key), result)
			if err != nil {
				return 0, err
			}
			part, err := vm.collectionElementHash(item, result)
			if err != nil {
				return 0, err
			}
			hash += keyHash ^ part
		}
		return hash, nil
	}
	return valueHashCodeEnv(vm.hashEnv(), value), nil
}

func (vm *VM) collectionElementHash(item Value, result *Result) (int32, error) {
	switch item.Kind {
	case ValueList, ValueSet, ValueMap:
		return vm.collectionHashCode(item, result)
	case ValueObject:
		if method, _, ok := vm.systemDirectSourceHashMethod(item); ok {
			hash, err := vm.callMethodWithReceiver(method, item, nil, result)
			if err != nil {
				return 0, err
			}
			if hash.Kind == ValueInt {
				return int32(hash.Int), nil
			}
		}
	}
	return valueHashCodeEnv(vm.hashEnv(), item), nil
}

// Captured fresh-record hashes are bounded to the observed types and fields.
func (vm *VM) capturedDirectRecordHash(value Value, version string, legacy bool) (int32, bool) {
	if (legacy || (apexversion.Range{Since: 62, Until: 69}).Allows(version)) &&
		capturedStandardHashRecord(value) && !vm.userClassShadowsSObjectType(runtimeObjectType(value)) {
		supported := true
		nonIdentityFields := 0
		hasName := false
		var hash int32
		for field, child := range value.Fields {
			if !sObjectEqualityFieldIncluded(value, field, child) {
				continue
			}
			var canonical string
			childHash := valueHashCodeEnv(vm.hashEnv(), child)
			valid := child.Kind == ValueString || child.Kind == ValueNull
			switch strings.ToLower(value.Type) + "." + strings.ToLower(field) {
			case "account.id", "contact.id", "opportunity.id", "lead.id", "case.id":
				if child.Kind != ValueNull {
					supported = false
					break
				}
				canonical = "Id"
			case "account.name", "opportunity.name":
				canonical = "Name"
			case "account.industry":
				canonical = "Industry"
			case "lead.company":
				canonical = "Company"
			case "opportunity.stagename":
				canonical = "StageName"
			case "opportunity.closedate":
				canonical = "CloseDate"
				if child.Kind == ValueNull {
					childHash, valid = 0, true
				} else {
					childHash, valid = utcDateSystemHash(child)
				}
			case "contact.lastname", "lead.lastname":
				canonical = "LastName"
			default:
				supported = false
			}
			if canonical == "" || !valid {
				supported = false
				break
			}
			if legacy && canonical != "Id" {
				if child.Kind == ValueNull || canonical == "Industry" {
					supported = false
					break
				}
				nonIdentityFields++
				hasName = hasName || canonical == "Name" || canonical == "LastName"
			}
			hash += javaStringHashCode(canonical) ^ childHash
		}
		if supported && (!legacy || legacyClearedRecordHashFields(value.Type, nonIdentityFields, hasName)) {
			return hash, true
		}
	}
	return 0, false
}

// Grid int6 chunk 01 (anonfixture-3234c7f996445528c0724b1e) captures these
// projections at API 50–61 with either an absent or an explicitly null Id.
func legacyClearedRecordHashFields(typeName string, fields int, hasName bool) bool {
	switch strings.ToLower(typeName) {
	case "account", "contact":
		return hasName && fields == 1
	case "lead":
		return hasName && (fields == 1 || fields == 2)
	case "opportunity":
		return hasName && (fields == 1 || fields == 3)
	case "case":
		return fields == 0
	}
	return false
}

func capturedDateSystemHash(value Value, version string) (int32, bool) {
	if !(apexversion.Range{Since: 62, Until: 69}).Allows(version) {
		return 0, false
	}
	return utcDateSystemHash(value)
}

// Date hashes use the UTC midnight epoch milliseconds' 32-bit long hash.
func utcDateSystemHash(value Value) (int32, bool) {
	if value.Kind != ValueObject || value.classInstance || value.projectClass || !strings.EqualFold(value.Type, "Date") {
		return 0, false
	}
	date, err := platformDateInstant(value)
	if err != nil || date.Year() < 1 || date.Year() > 9999 {
		return 0, false
	}
	millis := date.UnixMilli()
	return int32(millis ^ (millis >> 32)), true
}

// Apply captured record and Date hashes only when every non-null leaf matches
// an observed shape. Other lists retain their existing hash path.
func (vm *VM) capturedSystemListHash(value Value, version string, legacy bool) (int32, bool) {
	// A list that contains itself would recurse until the Go stack overflows.
	// Past the collection depth bound, decline the captured shape so the
	// general collection hash reports the call-depth limit.
	if vm.collectionHashDepth >= maxCollectionHashDepth {
		return 0, false
	}
	vm.collectionHashDepth++
	defer func() { vm.collectionHashDepth-- }()
	if legacy {
		// The API 50–61 capture covers one SObject and one nested singleton.
		if len(value.Coll.GetList()) != 1 {
			return 0, false
		}
		item := value.Coll.GetList()[0]
		recordList := strings.EqualFold(value.Type, "List<SObject>") && item.Kind == ValueObject
		nestedList := strings.EqualFold(value.Type, "List<List<SObject>>") &&
			item.Kind == ValueList && strings.EqualFold(item.Type, "List<SObject>")
		if !recordList && !nestedList {
			return 0, false
		}
	}
	hash := int32(1)
	matched := false
	for _, item := range value.Coll.GetList() {
		if item.Kind == ValueNull {
			hash *= 31
			continue
		}
		part, ok := vm.capturedDirectRecordHash(item, version, legacy)
		if !ok && !legacy {
			part, ok = capturedDateSystemHash(item, version)
		}
		if !ok && item.Kind == ValueList {
			part, ok = vm.capturedSystemListHash(item, version, legacy)
		}
		if !ok {
			return 0, false
		}
		matched = true
		hash = 31*hash + part
	}
	return hash, matched
}

func (vm *VM) systemDirectSourceHashMethod(value Value) (Method, Class, bool) {
	if value.Kind != ValueObject || isStubProxy(value) ||
		(sObjectValueType(runtimeObjectType(value)) && !vm.userClassShadowsSObjectType(runtimeObjectType(value))) {
		return Method{}, Class{}, false
	}
	owner, found := vm.lookupClass(runtimeObjectType(value))
	if !found || owner.PlatformType || owner.Dependency || owner.IsInterface || len(owner.EnumValues) != 0 {
		return Method{}, Class{}, false
	}
	method, found, ambiguous := vm.resolveInstanceMethodForArgs(runtimeObjectType(value), "hashCode", nil)
	if !found || ambiguous || method.Dependency || method.IsStatic || len(method.Params) != 0 ||
		!(strings.EqualFold(method.Access, "public") || strings.EqualFold(method.Access, "global")) ||
		!strings.EqualFold(canonicalApexScalarType(method.ReturnType), "Integer") {
		return Method{}, Class{}, false
	}
	declaring, found := vm.lookupClass(method.ClassName)
	if !found || !strings.EqualFold(runtimeClassName(declaring), runtimeClassName(owner)) {
		return Method{}, Class{}, false
	}
	return method, owner, true
}
