package vm

import "testing"

func TestRangeRegisteredMethodsIncludesOverlay(t *testing.T) {
	base := New(nil)
	if err := base.RegisterMethod(Method{Name: "OverlayOwner.first"}); err != nil {
		t.Fatal(err)
	}
	clone := base.CloneRuntime(nil)
	if err := clone.RegisterMethod(Method{Name: "OverlayOwner.first", ReturnType: "String"}); err != nil {
		t.Fatal(err)
	}
	if err := clone.RegisterMethod(Method{Name: "OverlayOwner.second", ReturnType: "Integer"}); err != nil {
		t.Fatal(err)
	}
	got := map[string]Method{}
	clone.RangeRegisteredMethods(func(m Method) { got[m.Name] = m })
	if got["OverlayOwner.first"].ReturnType != "String" || got["OverlayOwner.second"].ReturnType != "Integer" {
		t.Fatalf("effective methods: %#v", got)
	}
	base.RangeRegisteredMethods(func(m Method) {
		if m.Name == "OverlayOwner.second" {
			t.Error("overlay leaked to base")
		}
	})
}

func TestMethodOverlayLayersPreserveEffectiveTables(t *testing.T) {
	base := New(nil)
	want := New(nil)
	current := base.CloneRuntime(nil)
	const inherited = "Trail.inherited"
	for _, machine := range []*VM{current, want} {
		if err := machine.RegisterMethod(Method{Name: inherited}); err != nil {
			t.Fatal(err)
		}
	}

	names := []string{inherited, "Trail.pick", "trail.PICK"}
	// Take enough clone-and-register steps to exercise overlay compaction.
	const cloneSteps = 5
	for i := range cloneSteps {
		overlay := current.methodOverlay
		current = current.CloneRuntime(nil)
		if overlay == nil || current.methodOverlay != overlay {
			t.Fatalf("clone at step %d did not reuse the source method overlay", i+1)
		}
		method := Method{Name: names[1+i%2], Line: i + 1}
		for _, machine := range []*VM{current, want} {
			if err := machine.RegisterMethod(method); err != nil {
				t.Fatal(err)
			}
		}
		assertSameOverloadOrder(t, current, want, names...)

		seen := make(map[string]bool)
		current.RangeRegisteredMethods(func(method Method) {
			if seen[method.Name] {
				t.Fatalf("method %s visited twice", method.Name)
			}
			seen[method.Name] = true
			if expected, ok := want.registeredMethod(method.Name); !ok || method.Line != expected.Line {
				t.Fatalf("iteration visited unexpected method %s at line %d", method.Name, method.Line)
			}
		})
		if len(seen) != len(want.Methods) {
			t.Fatalf("iteration visited %d methods, want %d", len(seen), len(want.Methods))
		}
	}

	current.ensureRuntimeArtifactsOwned()
	assertSameOverloadOrder(t, current, want, names...)
}
