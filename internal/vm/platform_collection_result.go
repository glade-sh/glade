package vm

import "strings"

// A platform implementation can return an empty or untyped collection.
// Only its own signature supplies the missing type, never the caller or
// the first entry. Keep explicit types from queries and other producers.
func rawCollectionResult(v Value) bool {
	return (v.Kind == ValueList || v.Kind == ValueMap || v.Kind == ValueSet) && v.Type == "" && madeCollectionType(v) == ""
}

func (vm *VM) staticCollectionResult(callee string, args []Value, v Value) Value {
	if rawCollectionResult(v) {
		if at := strings.LastIndexByte(callee, '.'); at > 0 {
			return vm.platformCollectionResult(callee[:at], callee[at+1:], args, true, v)
		}
	}
	return v
}

func collectionResultKind(typ string) ValueKind {
	switch collectionBase(typ) {
	case "List":
		return ValueList
	case "Set":
		return ValueSet
	}
	if isMapType(typ) {
		return ValueMap
	}
	return ""
}

func (vm *VM) platformCollectionResult(owner, method string, args []Value, static bool, v Value) Value {
	if bare, ok := stripLeadingSystemNamespace(owner); ok {
		owner = bare
	}
	names := []string{owner, "System." + owner}
	if !static && vm.isSObjectLikeType(owner) {
		names = append(names, "SObject", "System.SObject")
	}
	for _, name := range names {
		methods := lookupGeneratedPlatformMethods(strings.ToLower(name))[strings.ToLower(method)]
		typ := ""
		for _, m := range methods {
			if m.IsStatic != static || len(m.Params) != len(args) || collectionResultKind(m.ReturnType) != v.Kind {
				continue
			}
			if typ != "" && !strings.EqualFold(typ, m.ReturnType) {
				chosen, ok := vm.generatedPlatformMethodForArgs(name, method, args, static)
				if !ok || collectionResultKind(chosen.ReturnType) != v.Kind {
					return v
				}
				typ = chosen.ReturnType
				break
			}
			typ = m.ReturnType
		}
		if typ != "" {
			v.Type = typ
			break
		}
	}
	return v
}
