package overload

import "strings"

// Position is where one collection is given for another.
type Position uint8

const (
	// Argument is a parameter of a method or a constructor.
	Argument Position = iota
	// Assignment is an assignment, an initializer, a return value, a loop
	// variable or a branch of a conditional expression.
	Assignment
	// CompileCast is a cast of an expression whose declared type is from.
	CompileCast
	// RuntimeCast is a cast of a value that was made as from: one declared as
	// Object, or one whose CompileCast was accepted.
	RuntimeCast
	// Key checks a Map key for instanceof.
	Key
)

// RefusedCollection reports a List, Set, Map or Iterable that Salesforce does
// not take for another one at a position. Every other pair is not refused.
//
//   - The elements of a Set and the keys of a Map need the same type at every
//     position: Id is not String there, Integer not Long, a class not its base.
//   - The elements of a List and the values of a Map may convert or be wider.
//     A narrower one (Object to String, a base class to its subclass) only
//     passes the compiler in a cast, which then fails at run time.
//   - A List of SObject is a List of any record type at every position. The
//     values of a Map are not, and an Iterable is only in a cast.
//
// types has to say yes where it does not know a type, because then nothing is
// proved.
//
// NATIVE internal/apextest/testdata/conformance/collection_conversions/org.tsv anonymous 50.0, 62.0, 67.0, 68.0
// NATIVE internal/apextest/testdata/conformance/collection_after_a_cast/org.tsv istest 50.0, 62.0, 67.0, 68.0
func RefusedCollection(from, to string, position Position, types Types) bool {
	if strings.EqualFold(from, to) {
		return false
	}
	fromBase, fromArgs := generic(from)
	toBase, toArgs := generic(to)
	if position == Key {
		return refusedKey(from, to, RuntimeCast, types)
	}
	if len(fromArgs) != len(toArgs) {
		return false
	}
	switch {
	case toBase == "iterable" && (fromBase == "set" || fromBase == "list") && len(fromArgs) == 1:
		return !viewable(fromArgs[0], toArgs[0], position == RuntimeCast, position, types)
	case fromBase != toBase:
		return false
	case fromBase == "set" && len(fromArgs) == 1:
		return refusedKey(fromArgs[0], toArgs[0], position, types)
	case fromBase == "map" && len(fromArgs) == 2:
		return refusedKey(fromArgs[0], toArgs[0], position, types) || !viewable(fromArgs[1], toArgs[1], false, position, types)
	case fromBase == "list" && len(fromArgs) == 1:
		// Numeric lists widen like numbers, with Decimal and Double peers.
		// NATIVE collection_views/org.tsv:2-385 istest 50,62,67,68
		if position == RuntimeCast {
			from, to := fromArgs[0], toArgs[0]
			// An untyped array cannot become a list of JSON scalars,
			// even when empty. Leave other scalar conversions to the VM.
			// NATIVE collection_views_more/org.tsv:2-953 istest 50,62,67,68
			if isObject(from) && Primitive(to) {
				return strings.EqualFold(to, "String") || strings.EqualFold(to, "Boolean") || Numeric(to)
			}
			if conversion, numeric := widenNumber(to, from); numeric {
				return conversion == NoFit && !strings.EqualFold(to, "Double")
			}
		}
		return !viewable(fromArgs[0], toArgs[0], true, position, types)
	}
	return false
}

// ScalarCastConflict distinguishes a captured refusal from a pair that
// still needs the ordinary cast check. Assignment alone is not a cast.
// NATIVE collection_after_a_cast/org.tsv:42-45,150-153 istest 50,62,67,68
// NATIVE collection_conversions/org.tsv:510-549,630-677,714-717 anonymous 50,62,67,68
func ScalarCastConflict(from, to string, key bool) bool {
	if isObject(from) || key && isObject(to) {
		return !strings.EqualFold(from, to)
	}
	if strings.EqualFold(from, "String") && strings.EqualFold(to, "Integer") {
		return true
	}
	return key && (strings.EqualFold(from, "Integer") && strings.EqualFold(to, "Long") ||
		strings.EqualFold(from, "Id") && strings.EqualFold(to, "String") ||
		strings.EqualFold(from, "String") && strings.EqualFold(to, "Id"))
}

func refusedKey(from, to string, position Position, types Types) bool {
	if position == RuntimeCast {
		if Primitive(from) && Primitive(to) {
			return ScalarCastConflict(from, to, true)
		}
		if isObject(to) && !isObject(from) {
			return true
		}
	}
	// A collection used as a key has no captured recursive key check.
	return !types.Same(from, to)
}

// viewable reports a List element, a Map value or an Iterable element that can
// be seen as another type.
func viewable(from, to string, list bool, position Position, types Types) bool {
	if isObject(to) || strings.EqualFold(from, to) {
		return true
	}
	fromBase, fromArgs := generic(from)
	toBase, toArgs := generic(to)
	if len(fromArgs) != 0 && len(toArgs) != 0 && (fromBase == toBase || toBase == "iterable") {
		return !RefusedCollection(from, to, position, types)
	}
	if types.Same(from, to) {
		return true
	}
	if position == RuntimeCast && Primitive(from) && Primitive(to) {
		return !ScalarCastConflict(from, to, false)
	}
	if isRecordBase(from) && !isRecordBase(to) && !isObject(to) {
		return list || position == CompileCast
	}
	if position == CompileCast && (isObject(from) || types.Assignable(to, from)) {
		return true
	}
	return !isObject(from) && types.Assignable(from, to)
}

// Numeric reports a scalar in the widening order.
func Numeric(name string) bool {
	return numberRanks[strings.ToLower(name)] != 0
}

// Primitive reports a built-in type that no other type can be a spelling of.
func Primitive(typeName string) bool {
	switch strings.ToLower(strings.TrimSpace(typeName)) {
	case "id", "string", "integer", "long", "decimal", "double", "boolean", "date", "datetime", "time", "blob", "object":
		return true
	}
	return false
}

func isRecordBase(typeName string) bool {
	return strings.EqualFold(typeName, "SObject") || strings.EqualFold(typeName, "Schema.SObject")
}

// generic splits Map<Id, List<String>> into "map" and its two arguments.
func generic(typeName string) (string, []string) {
	typeName = strings.TrimSpace(typeName)
	if element, array := strings.CutSuffix(typeName, "[]"); array {
		return "list", []string{element}
	}
	base, rest, ok := strings.Cut(typeName, "<")
	if !ok || !strings.HasSuffix(rest, ">") {
		return strings.ToLower(typeName), nil
	}
	rest = strings.TrimSuffix(rest, ">")
	var args []string
	start, open := 0, 0
	for i := 0; i < len(rest); i++ {
		switch rest[i] {
		case '<':
			open++
		case '>':
			open--
		case ',':
			if open == 0 {
				args = append(args, strings.TrimSpace(rest[start:i]))
				start = i + 1
			}
		}
	}
	args = append(args, strings.TrimSpace(rest[start:]))
	base = strings.ToLower(strings.TrimSpace(base))
	return strings.TrimPrefix(base, "system."), args
}
