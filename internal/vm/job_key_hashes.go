package vm

import (
	"errors"
	"slices"
	"strings"
)

// rehashJobKeys calls the hashCode of the keys that a job holds, as Salesforce
// does when it builds the Maps and Sets of the job again for each transaction:
// twice for each key of a collection, before the first line of the job, and
// equals not at all. Each entry keeps its place. No row has a key that changed
// after it was added, a hashCode that throws there, a scheduled job, a
// finalizer or a job of a test.
//
// NATIVE apextest/testdata/conformance/job_map_keys/org.tsv saved 50.0, 62.0, 67.0, 68.0
func (vm *VM) rehashJobKeys(receiver Value) error {
	walk := jobKeyWalk{vm: vm, plain: map[string]bool{}, hashes: map[string]bool{}, seen: map[uint64]bool{}}
	return walk.visit(receiver)
}

type jobKeyWalk struct {
	vm *VM
	// plain holds the collection types whose content has no such key.
	plain map[string]bool
	// hashes holds the classes with a hashCode method of their own.
	hashes map[string]bool
	seen   map[uint64]bool
}

func (w *jobKeyWalk) visit(v Value) error {
	switch v.Kind {
	case ValueObject:
		if sObjectValueType(v.Type) && !w.vm.userClassShadowsSObjectType(v.Type) || !w.holdsReference(v) || w.visited(v) {
			return nil
		}
		// A job does not store a transient field.
		fields := w.vm.jobFields(v).Fields
		names := make([]string, 0, len(fields))
		for name, field := range fields {
			if referenceKind(field.Kind) {
				names = append(names, name)
			}
		}
		slices.Sort(names)
		for _, name := range names {
			if err := w.visit(fields[name]); err != nil {
				return err
			}
		}
		return nil
	case ValueList:
		if w.holdsNoKeys(v.Type) || w.visited(v) {
			return nil
		}
		return w.visitAll(v.Coll.GetList())
	case ValueSet:
		if w.holdsNoKeys(v.Type) || w.visited(v) {
			return nil
		}
		members := slices.Clone(v.Coll.GetSet())
		if err := w.visitAll(members); err != nil {
			return err
		}
		return w.hash(members)
	case ValueMap:
		if w.holdsNoKeys(v.Type) || w.visited(v) {
			return nil
		}
		order := orderedValueMapKeys(v)
		keys := make([]Value, 0, len(order))
		for _, raw := range order {
			key := mapStoredKey(v, raw)
			keys = append(keys, key)
			if err := w.visit(key); err != nil {
				return err
			}
			if err := w.visit(v.Coll.GetMap()[raw]); err != nil {
				return err
			}
		}
		return w.hash(keys)
	}
	return nil
}

func referenceKind(kind ValueKind) bool {
	return kind == ValueObject || kind == ValueList || kind == ValueSet || kind == ValueMap
}

func (w *jobKeyWalk) holdsReference(v Value) bool {
	for _, field := range v.Fields {
		if referenceKind(field.Kind) {
			return true
		}
	}
	return false
}

func (w *jobKeyWalk) visited(v Value) bool {
	if v.Ref == 0 {
		return false
	}
	if w.seen[v.Ref] {
		return true
	}
	w.seen[v.Ref] = true
	return false
}

func (w *jobKeyWalk) visitAll(values []Value) error {
	for _, value := range slices.Clone(values) {
		if err := w.visit(value); err != nil {
			return err
		}
	}
	return nil
}

// holdsNoKeys reports a collection type of primitive values and records only,
// such as Map<Id, List<Account>>. Its content is not read.
func (w *jobKeyWalk) holdsNoKeys(typeName string) bool {
	plain, known := w.plain[typeName]
	if known || typeName == "" {
		return plain
	}
	plain = true
	for _, name := range strings.FieldsFunc(typeName, func(r rune) bool { return strings.ContainsRune("<>,[] ", r) }) {
		switch strings.ToLower(name) {
		case "list", "set", "map", "string", "id", "integer", "long", "double", "decimal", "boolean", "date", "datetime", "time", "blob":
		default:
			plain = plain && sObjectValueType(name) && !w.vm.userClassShadowsSObjectType(name)
		}
	}
	w.plain[typeName] = plain
	return plain
}

// hash calls the hashCode of the keys in two passes.
func (w *jobKeyWalk) hash(keys []Value) error {
	keys = slices.DeleteFunc(keys, func(key Value) bool { return !w.hasOwnHash(key) })
	for range 2 {
		for _, key := range keys {
			_, _, err := w.vm.apexObjectHashMapKeyChecked(key)
			var failed *RuntimeError
			if errors.As(err, &failed) && strings.EqualFold(failed.Type, "System.LimitException") {
				return err
			}
		}
	}
	return nil
}

func (w *jobKeyWalk) hasOwnHash(key Value) bool {
	if key.Kind != ValueObject {
		return false
	}
	own, known := w.hashes[key.Type]
	if !known {
		method, found, ambiguous := w.vm.resolveInstanceMethodForArgs(key.Type, "hashCode", nil)
		class, _ := w.vm.lookupClass(method.ClassName)
		own = found && !ambiguous && !class.PlatformType && !strings.EqualFold(method.ClassName, "Object")
		w.hashes[key.Type] = own
	}
	return own
}
