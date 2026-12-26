package vm

import (
	"maps"
	"strings"
	"testing"
)

// Compare both the byte count and the visitor state. A token reachable from
// a second root must be charged exactly once in either traversal order.
func TestSharedDescribeHeapMatchesFullWalk(t *testing.T) {
	token := sObjectTypeToken("Account")
	describe := Map()
	for i := range 64 {
		name := strings.Repeat("a", i+1)
		describe.Coll.GetMap()["string:"+name] = sObjectTypeToken(name)
	}
	describe.Coll.GetMap()["string:account"] = token
	describe.Coll.GetMap()["string:Account"] = token
	share := &describeShareCache{}
	share.registerSharedMap(describe.Coll.GetMap())
	compare := func(t *testing.T, share *describeShareCache, roots ...Value) {
		t.Helper()
		for _, sample := range []bool{false, true} {
			plain, shared := newHeapVisitSet(), newHeapVisitSet()
			plain.sampleStrings, shared.sampleStrings = sample, sample
			shared.describeShares = []*describeShareCache{share}
			for _, root := range roots {
				got, want := approxValueSizeSeen(root, shared), approxValueSizeSeen(root, plain)
				if got != want || !maps.Equal(plain.refs, shared.refs) || !maps.Equal(plain.pointers, shared.pointers) || !maps.Equal(plain.strings, shared.strings) || plain.long != shared.long {
					t.Fatalf("sample=%t: shared walk %d, full walk %d; visited identities or costs differ", sample, got, want)
				}
			}
		}
	}
	compare(t, share, token, describe, describe)
	compare(t, share, describe, token)
	if price := share.sharedMaps[heapMapAddr(describe.Coll.GetMap())]; price == nil || len(price.tokens) != 65 {
		t.Fatal("expected frozen token map to be indexed")
	}
	for _, tc := range []struct {
		name          string
		static, local Value
	}{
		{"static map and local token", describe, token},
		{"static token and local map", token, describe},
	} {
		t.Run(tc.name, func(t *testing.T) {
			machine := New(nil)
			machine.SetLimitMode(LimitModeStrict)
			machine.noteDescribeTokenShare(share)
			machine.Classes["Registry"] = Class{Name: "Registry", StaticFields: map[string]Field{
				"held": {Name: "held", Static: true, Value: tc.static},
			}}
			machine.heapCheck.staticActive = true
			machine.heapSizeAndArm()
			machine.Globals["local"] = tc.local
			if got, want := machine.heapSizeAndArm(), machine.currentHeapSizeFullWalk(); got != want {
				t.Fatalf("heap with a shared describe token = %d, want full walk %d", got, want)
			}
		})
	}
	detached := describe
	detached.SetMap(maps.Clone(describe.Coll.GetMap()))
	detached.Coll.GetMap()["string:account"] = String("updated")
	compare(t, share, detached, token)
	for _, update := range []func(*Value){
		func(v *Value) {
			v.Fields = map[string]Value{"object": String(strings.Repeat("x", heapSharedStringMin))}
		},
		func(v *Value) { v.Fields = map[string]Value{"object": String("Account"), "extra": token} },
		func(v *Value) { v.Ref = 0 },
		func(v *Value) { v.Fields = map[string]Value{"object": String("different charge")} },
	} {
		mixed := describe
		mixed.SetMap(maps.Clone(describe.Coll.GetMap()))
		other := token
		update(&other)
		// Give each entry its own key for the ambiguous-identity case.
		mixed.Coll.GetMap()["string:extra"] = other
		otherShare := &describeShareCache{}
		otherShare.registerSharedMap(mixed.Coll.GetMap())
		// Previsit the token so even deliberately conflicting aliases have
		// the same charge regardless of Go map iteration order.
		compare(t, otherShare, token, mixed)
		if price := otherShare.sharedMaps[heapMapAddr(mixed.Coll.GetMap())]; price == nil || price.tokens != nil {
			t.Fatal("unsupported backing did not use the full walk")
		}
	}
}

func TestStrictHeapSharedDescribeAliases(t *testing.T) {
	base, template := describeSharePrimedBase(t)
	for _, staticMap := range []bool{true, false} {
		name := "static token"
		if staticMap {
			name = "static map"
		}
		t.Run(name, func(t *testing.T) {
			m := describeShareClone(base, template)
			m.SetLimitMode(LimitModeStrict)
			describe := globalDescribeMapBacking(t, m)
			token, ok := describe.Coll.GetMap()[mapKey(String("account"))]
			if !ok {
				t.Fatal("Account missing from global describe")
			}
			field := Field{Name: "cached", Type: "Object", Static: true}
			if err := m.RegisterClass(Class{Name: "Holder", StaticFields: map[string]Field{"cached": field}}); err != nil {
				t.Fatal(err)
			}
			static, local := token, describe
			if staticMap {
				static, local = describe, token
			}
			m.writeStaticFieldValue("Holder", "cached", m.Classes["Holder"], field, static)
			m.heapCheck.staticActive = true
			if got, want := m.heapSizeAndArm(), m.currentHeapSizeFullWalk(); got != want {
				t.Fatalf("static root: got %d bytes, want %d", got, want)
			}
			m.Globals["alias"] = local
			if got, want := m.heapSizeAndArm(), m.currentHeapSizeFullWalk(); got != want {
				t.Fatalf("shared token: got %d bytes, want %d", got, want)
			}
		})
	}
}
