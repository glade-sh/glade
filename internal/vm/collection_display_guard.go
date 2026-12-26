package vm

// Crash guard for the package-level collection text (mapString, valuesString),
// which has no VM at hand and would recurse without end on a List, Set or Map
// that holds itself. Apex display goes through classObjectDisplay, which prints
// "(already output)" as Salesforce does.
const recursiveCollectionDisplayMessage = "Glade: cannot display a List, Set or Map that contains itself (crash guard only)"

func recursiveCollectionDisplayError() error {
	return &RuntimeError{Type: "UnsupportedFeature", Message: recursiveCollectionDisplayMessage}
}

// collectionDisplayRecurses reports whether a collection reaches its own
// backing store through nested collection elements. Object fields are not
// followed: object text already stops on a repeated object Ref. Collections
// without a nested non-empty collection, the common case, return at once
// without allocating, and no display text changes for any other value.
func collectionDisplayRecurses(value Value) bool {
	if !hasNestedNonEmptyCollection(value) {
		return false
	}
	active := make(map[jsonSerializationIdentity]bool)
	var visit func(Value) bool
	visit = func(item Value) bool {
		if !isNonEmptyCollection(item) {
			return false
		}
		identity, ok := jsonSerializationToken(item)
		if !ok {
			return false
		}
		if active[identity] {
			return true
		}
		active[identity] = true
		defer delete(active, identity)
		for _, child := range collectionDisplayChildren(item) {
			if visit(child) {
				return true
			}
		}
		for _, child := range item.Coll.GetMap() {
			if visit(child) {
				return true
			}
		}
		return false
	}
	return visit(value)
}

func hasNestedNonEmptyCollection(value Value) bool {
	for _, child := range collectionDisplayChildren(value) {
		if isNonEmptyCollection(child) {
			return true
		}
	}
	for _, child := range value.Coll.GetMap() {
		if isNonEmptyCollection(child) {
			return true
		}
	}
	return false
}

// collectionDisplayChildren returns the List or Set elements of a collection.
// Map values are walked separately by the callers.
func collectionDisplayChildren(value Value) []Value {
	switch value.Kind {
	case ValueList:
		return value.Coll.GetList()
	case ValueSet:
		return value.Coll.GetSet()
	}
	return nil
}

func isNonEmptyCollection(value Value) bool {
	switch value.Kind {
	case ValueList:
		return len(value.Coll.GetList()) > 0
	case ValueSet:
		return len(value.Coll.GetSet()) > 0
	case ValueMap:
		return len(value.Coll.GetMap()) > 0
	}
	return false
}
