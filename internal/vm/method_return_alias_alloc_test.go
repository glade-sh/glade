//go:build !race

package vm

import "testing"

func TestMethodReturnAliasBookkeepingAvoidsEagerSliceAllocation(t *testing.T) {
	// The budgets are for the product, not for the check that the package tests run.
	defer SetSharedCollectionVerification(false)()
	noTargetProgram, err := CompileAnonymous(`Integer localValue = 1;`)
	if err != nil {
		t.Fatal(err)
	}
	noTargetMethod := Method{Name: "NoTarget.run", ReturnType: "void", Program: noTargetProgram}
	noTargetAllocs := testing.AllocsPerRun(100, func() {
		machine := New(nil)
		if _, err := machine.callMethodWithReceiver(noTargetMethod, Null, nil, &Result{}); err != nil {
			panic(err)
		}
	})
	if noTargetAllocs > 77 {
		t.Fatalf("no-target method allocated %.0f objects, want at most 77 without an alias target slice", noTargetAllocs)
	}

	oneTargetProgram, err := CompileAnonymous(`value.put('result', 'same-reference');`)
	if err != nil {
		t.Fatal(err)
	}
	oneTargetMethod := Method{
		Name:       "OneTarget.run",
		ReturnType: "void",
		Params:     []Param{{Name: "value", Type: "Map<String,String>"}},
		Program:    oneTargetProgram,
	}
	resultKey := mapKey(String("result"))
	oneTargetAllocs := testing.AllocsPerRun(100, func() {
		machine := New(nil)
		value := Map()
		value.Type = "Map<String,String>"
		machine.Globals["alias"] = value
		if _, err := machine.callMethodWithReceiver(oneTargetMethod, Null, []Value{value}, &Result{}); err != nil {
			panic(err)
		}
		alias := machine.Globals["alias"]
		if alias.Ref != value.Ref || alias.Kind != ValueMap || alias.Type != value.Type {
			t.Fatal("method return lost the caller's map alias identity or type")
		}
		if item := alias.Coll.GetMap()[resultKey]; item.Kind != ValueString || item.Text != "same-reference" {
			t.Fatal("method return lost the caller's map mutation")
		}
		if len(alias.Coll.GetMapOrder()) != 1 || alias.Coll.GetMapOrder()[0] != resultKey {
			t.Fatal("method return did not refresh the caller's map insertion order")
		}
	})
	// Each measured call creates a fresh VM; its first collection mutation
	// allocates the reference map used by nested-alias refresh checks.
	if oneTargetAllocs > 116 {
		t.Fatalf("one-target method allocated %.0f objects, want at most 116 without an alias target slice", oneTargetAllocs)
	}
}
