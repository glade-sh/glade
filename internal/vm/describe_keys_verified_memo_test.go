package vm

import (
	"reflect"
	"testing"
)

// Repeated getGlobalDescribe calls on a shared backing map reuse the verified
// key metadata. The reused keys must equal a fresh derivation, a written key
// must not reach the next call, and a metadata reset must drop the memo.
func TestGlobalDescribeKeysVerifiedMemo(t *testing.T) {
	base, template := describeSharePrimedBaseFor(t, false)
	machine := describeShareClone(base, template)
	first := machine.globalDescribeMapValue()
	if !first.mapBackingShared {
		t.Fatal("route does not extend the global map; memo not applicable")
	}
	second := machine.globalDescribeMapValue()
	if !sameMapBacking(first.Coll.GetMap(), second.Coll.GetMap()) || !sameMapBacking(first.Coll.GetMapKeys(), second.Coll.GetMapKeys()) {
		t.Fatal("repeated call rebuilt shared key metadata")
	}
	fresh := Value{Coll: NewColl(Coll{Map: second.Coll.GetMap()})}
	fillDescribeMapStoredKeys(&fresh)
	if !reflect.DeepEqual(second.Coll.GetMapKeys(), fresh.Coll.GetMapKeys()) || !reflect.DeepEqual(second.Coll.GetMapOrder(), fresh.Coll.GetMapOrder()) {
		t.Fatal("memoized keys differ from a fresh derivation")
	}
	size := len(second.Coll.GetMap())
	// The global view refuses put (review_round11 gw_put); the raw app/module
	// cache it extends stays writable.
	if _, _, err := machine.callValueMember("", machine.schemaGlobalDescribe(), "put", []Value{String("private"), sObjectTypeToken("Account")}, &Result{}); err != nil {
		t.Fatal(err)
	}
	// The write persists in the VM's raw map (compatibility baseline); the
	// next call must see it in its keys, never the memoized older key set.
	next := machine.globalDescribeMapValue()
	if len(next.Coll.GetMap()) != len(next.Coll.GetMapKeys()) || len(next.Coll.GetMapOrder()) != len(next.Coll.GetMap()) {
		t.Fatalf("stale keys after write: map=%d keys=%d order=%d", len(next.Coll.GetMap()), len(next.Coll.GetMapKeys()), len(next.Coll.GetMapOrder()))
	}
	if _, ok := next.Coll.GetMapKeys()[mapKey(String("private"))]; !ok {
		t.Fatal("memoized keys hid a written entry")
	}
	if len(second.Coll.GetMapKeys()) != size {
		t.Fatal("new key set changed a retained holder")
	}
	machine.clearMetadataCaches()
	if machine.globalDescribeKeysVerified.keys != nil {
		t.Fatal("metadata reset kept the verified key memo")
	}
}
