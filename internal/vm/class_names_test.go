package vm

import (
	"fmt"
	"testing"
)

// Every way a class can hold a field: by its name, under another key, twice
// under names that differ in case, with a name outside ASCII, and with keys
// that were added after registration.
func TestClassFieldNamesMatchTheWalk(t *testing.T) {
	stored := func(names ...string) map[string]Field {
		fields := make(map[string]Field)
		for i, name := range names {
			fields[name] = Field{Name: name, Type: "Integer", Static: true, Value: Int(int64(i))}
		}
		return fields
	}
	other := stored("Total", "count")
	other["count@unit"] = Field{Name: "Limit", Type: "Integer", Static: true, SourceUnit: "unit"}
	blank := stored("Total")
	blank["Unnamed"] = Field{Type: "Integer", Static: true}
	twice := stored("Total")
	twice["TOTAL"] = Field{Name: "TOTAL", Type: "Integer", Dependency: true}
	machine := New(nil)
	for name, class := range map[string]Class{
		"plain":       {Name: "Plain", StaticFields: stored("Total", "count", "MAX")},
		"other key":   {Name: "OtherKey", StaticFields: other},
		"no name":     {Name: "NoName", StaticFields: blank},
		"two entries": {Name: "Twice", StaticFields: twice},
		"not ASCII":   {Name: "Greek", StaticFields: stored("\u212Aey", "Total")},
		"empty":       {Name: "Empty"},
	} {
		prepareRegisteredClass(&class)
		for _, change := range []string{"", "added"} {
			if change != "" {
				class.StaticFields["late"] = Field{Name: "late", Type: "String"}
			}
			for _, asked := range []string{"Total", "total", " total ", "TOTAL", "count", "Count", "limit", "count@unit", "unnamed", "max", "key", "\u212Aey", "late", "missing", ""} {
				for _, dependency := range []bool{false, true} {
					got, gotOK := machine.lookupClassStaticField(&class, asked, dependency)
					want, wantOK := machine.lookupFieldInMapWithOptions(class.StaticFields, asked, dependency)
					if gotOK != wantOK || got.Name != want.Name || got.StorageName != want.StorageName || got.Value.Int != want.Value.Int {
						t.Errorf("%s%s: %q is %q at %q %v, walk says %q at %q %v", name, change, asked, got.Name, got.StorageName, gotOK, want.Name, want.StorageName, wantOK)
					}
				}
			}
		}
	}
}

// The walk copied each field of the class for one answer.
func TestFieldLookupDoesNotGrowWithTheClass(t *testing.T) {
	defer SetTypeContextVerification(false)()
	class := Class{Name: "Wide", StaticFields: make(map[string]Field), Fields: make(map[string]Field)}
	for i := range 200 {
		name := fmt.Sprintf("field%d", i)
		class.StaticFields[name] = Field{Name: name, Type: "Integer", Static: true}
		class.Fields[name] = Field{Name: name, Type: "Integer"}
	}
	prepareRegisteredClass(&class)
	// An entry the index does not know, in place of one it knows: the walk
	// would find it.
	class.StaticFields["unknown"] = class.StaticFields["field0"]
	delete(class.StaticFields, "field0")
	machine := New(nil)
	if _, ok := machine.lookupClassStaticField(&class, "UNKNOWN", false); ok {
		t.Fatal("a name was searched by walking the class")
	}
	if n := testing.AllocsPerRun(100, func() {
		machine.lookupClassStaticField(&class, "FIELD7", false)
		machine.lookupClassField(&class, "Missing", false)
	}); n != 0 {
		t.Fatalf("%v allocations", n)
	}
}
