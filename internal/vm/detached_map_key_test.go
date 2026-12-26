package vm

import (
	"reflect"
	"testing"
)

func TestDetachedCloneIdentityMapAndSetKeys(t *testing.T) {
	for _, zeroRef := range []bool{false, true} {
		name := "withRef"
		if zeroRef {
			name = "withoutRef"
		}
		t.Run(name, func(t *testing.T) {
			machine, _ := runDynamicObjectAliasProgram(t, `
SCWrap first = new SCWrap(); first.Name = 'first';
SCWrap second = new SCWrap(); second.Name = 'second';
Map<SCWrap,String> sourceMap = new Map<SCWrap,String>{first => 'one', second => 'two'};
Set<SCWrap> sourceSet = new Set<SCWrap>{first, second};
`, Class{Name: "SCWrap", Fields: map[string]Field{"Name": {Name: "Name", Type: "String"}}})
			originalMap, originalSet := machine.Globals["sourceMap"], machine.Globals["sourceSet"]
			if zeroRef {
				originalMap.Ref, originalSet.Ref = 0, 0
			}
			graph := cloneValueDetachedPreserveRefs(List(originalMap, originalSet))
			copiedMap, copiedSet := graph.Coll.GetList()[0], graph.Coll.GetList()[1]
			for i, encoded := range copiedMap.Coll.GetMapOrder() {
				key := copiedMap.Coll.GetMapKeys()[encoded]
				if encoded != machine.mapKey(key) || key.Ref == originalSet.Coll.GetSet()[i].Ref {
					t.Fatalf("key %d has stale encoding or identity: %q Ref=%d", i, encoded, key.Ref)
				}
				if key.Ref != copiedSet.Coll.GetSet()[i].Ref || copiedSet.setInsertionHashAt(i) != originalSet.setInsertionHashAt(i) {
					t.Fatal("clone lost shared keys or set insertion history")
				}
			}
			machine.Globals["copiedMap"], machine.Globals["copiedSet"] = copiedMap, copiedSet
			executeAliasEscapeProgram(t, machine, `
List<SCWrap> keys = new List<SCWrap>(copiedMap.keySet());
System.assertEquals('first', keys[0].Name);
System.assertEquals('second', keys[1].Name);
Map<SCWrap,String> freshMap = new Map<SCWrap,String>{keys[0] => 'one', keys[1] => 'two'};
Set<SCWrap> freshSet = new Set<SCWrap>{keys[0], keys[1]};
for (SCWrap key : keys) {
    System.assertEquals(true, copiedMap.containsKey(key));
    System.assertEquals(freshMap.containsKey(key), copiedMap.containsKey(key));
    System.assertEquals(freshMap.put(key, 'replacement'), copiedMap.put(key, 'replacement'));
    System.assertEquals(freshMap.size(), copiedMap.size());
    System.assertEquals(true, copiedSet.contains(key));
    System.assertEquals(freshSet.contains(key), copiedSet.contains(key));
    System.assertEquals(false, copiedSet.add(key));
    System.assertEquals(false, freshSet.add(key));
    System.assertEquals(freshSet.size(), copiedSet.size());
    System.assertEquals(freshMap.remove(key), copiedMap.remove(key));
    System.assertEquals(false, copiedMap.containsKey(key));
    System.assertEquals(freshMap.size(), copiedMap.size());
    System.assertEquals(true, copiedSet.remove(key));
    System.assertEquals(true, freshSet.remove(key));
    System.assertEquals(false, copiedSet.contains(key));
    System.assertEquals(freshSet.size(), copiedSet.size());
}
System.assertEquals(0, copiedMap.size());
System.assertEquals(0, copiedSet.size());
for (SCWrap key : keys) {
    System.assertEquals(freshMap.put(key, 'again'), copiedMap.put(key, 'again'));
    System.assertEquals(true, copiedSet.add(key));
    System.assertEquals(true, freshSet.add(key));
    System.assertEquals(freshMap.size(), copiedMap.size());
    System.assertEquals(freshSet.size(), copiedSet.size());
}
System.assertEquals(2, copiedMap.size());
System.assertEquals(2, copiedSet.size());
System.assertEquals(2, sourceMap.size());
System.assertEquals(2, sourceSet.size());
`)
		})
	}
}

func TestDetachedCloneRetainsHashHistoryAndCycles(t *testing.T) {
	key := Object("MutableKey")
	key.Fields["x"] = Int(2) // The retained custom hash was 1 at insertion.
	source := Map()
	for _, encoded := range []string{"object:MutableKey:hash:1", "object:MutableKey:hash:1\x00collision:1", unhashedMapEntryPrefix + "0"} {
		source.Coll.GetMap()[encoded], source.Coll.GetMapKeys()[encoded] = String(encoded), key
		source.SetMapOrder(append(source.Coll.GetMapOrder(), encoded))
	}
	// A changed SObject key must retain its insertion encoding too.
	record := Object("Account")
	record.Fields["Name"] = String("before")
	encoded := mapKey(record)
	record.Fields["Name"] = String("after")
	source.Coll.GetMap()[encoded], source.Coll.GetMapKeys()[encoded] = String("record"), record
	source.SetMapOrder(append(source.Coll.GetMapOrder(), encoded))
	source.Coll.GetMapKeys()["__glade_case_insensitive_string_keys"] = Bool(true)
	set := appendSetEntry(Set(), key, setInsertionHash{key: "1", tracked: true})
	source.Coll.GetMap()[mapKey(String("set"))] = set
	identity := Object("SCWrap")
	identityKey := mapKey(identity)
	source.Coll.GetMap()[identityKey], source.Coll.GetMapKeys()[identityKey] = identity, identity
	source.SetMapOrder(append(source.Coll.GetMapOrder(), identityKey))
	source.Coll.GetMap()[mapKey(String("self"))] = source
	copy := cloneValueDetachedPreserveRefs(source)
	wantOrder := append([]string(nil), source.Coll.GetMapOrder()...)
	clonedIdentity := copy.Coll.GetMapKeys()[copy.Coll.GetMapOrder()[len(copy.Coll.GetMapOrder())-1]]
	wantOrder[len(wantOrder)-1] = mapKey(clonedIdentity)
	if !reflect.DeepEqual(copy.Coll.GetMapOrder(), wantOrder) || !reflect.DeepEqual(copy.Coll.GetMap()[mapKey(String("self"))].Coll.GetMapOrder(), wantOrder) {
		t.Fatal("clone lost insertion order/history through a cycle")
	}
	if !copy.Coll.GetMapKeys()["__glade_case_insensitive_string_keys"].Bool {
		t.Fatal("clone lost map metadata")
	}
	if copy.Coll.GetMap()[mapKey(clonedIdentity)].Ref != clonedIdentity.Ref || clonedIdentity.Ref == identity.Ref {
		t.Fatal("clone lost shared key/value identity")
	}
	clonedSet := copy.Coll.GetMap()[mapKey(String("set"))]
	if !sameSetInsertionHistory(set, clonedSet) || clonedSet.Coll.GetSet()[0].Ref == key.Ref {
		t.Fatal("clone changed custom set insertion history or retained source refs")
	}
	clonedSet.Coll.getHashes()[0].key = "changed"
	if set.setInsertionHashAt(0).key != "1" {
		t.Fatal("clone shares set hash storage")
	}
}
