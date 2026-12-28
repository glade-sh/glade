package vm

import "testing"

// Ref is allocated across transactions. Crossing a power of ten must
// not change either a retained object's cost or the size of its slot.
func TestHeapObjectKeyReferenceWidth(t *testing.T) {
	for _, ref := range []uint64{9, 10, 99999999, 100000000} {
		key := Object("Entry")
		key.classInstance = true
		key.Ref = ref
		key.Fields["code"] = Int(3)
		m := Map()
		encoded := New(nil).mapKey(key)
		m.Coll.GetMap()[encoded] = Int(5)
		m.Coll.GetMapKeys()[encoded] = key
		seen := newHeapVisitSet()
		held := approxValueSizeSeen(key, seen)
		if got := approxValueSizeSeen(m, seen); got != 4+16 {
			t.Errorf("ref %d shared: map costs %d, want 20", ref, got)
		}
		if got := approxValueSize(m); got != 4+16+held {
			t.Errorf("ref %d sole owner: map costs %d, want %d", ref, got, 20+held)
		}
	}
}

func TestHeapObjectKeyMutation(t *testing.T) {
	defer SetHeapFullWalkVerification(true, false)()
	for _, bound := range []bool{false, true} {
		func() {
			defer SetBoundTier(bound)()
			out := runStrictHeapCase(t, `
Account a = new Account(Name = 'first');
Account b = new Account(Name = 'second');
Map<Account,Integer> left = new Map<Account,Integer>();
Map<Account,Integer> right = new Map<Account,Integer>();
Integer n = Limits.getHeapSize();
left.put(a, 1);
left.put(b, 2);
n = Limits.getHeapSize();
right.putAll(left);
a = null;
left.clear();
n = Limits.getHeapSize();
right.put(new Account(Name = 'first'), 3);
right.remove(b);
n = Limits.getHeapSize();
right.keySet().remove(new Account(Name = 'first'));
System.assertEquals(0, right.size());
`, 0, nil, false)
			if out.err != "" || out.heap != out.fullWalk {
				t.Errorf("bound %t: %s, incremental %d, walked %d", bound, out.err, out.heap, out.fullWalk)
			}
		}()
	}
}

// The lookup string is shared. The slot holds either an Id handle or text.
// NATIVE collection_member_identity/org.tsv:30-45 and map_key_heap/org.tsv:4,11,19,26,34,41,49,56,64,71,79,86,94,101,109,116
func TestHeapObjectMapIdAndTextShareASlot(t *testing.T) {
	defer SetHeapFullWalkVerification(true, false)()
	for _, bound := range []bool{false, true} {
		func() {
			defer SetBoundTier(bound)()
			out := runStrictHeapCase(t, `
Id key = '001' + '0'.repeat(11) + '1';
String text = String.valueOf(key);
Map<Object,Integer> first = new Map<Object,Integer>{key=>1};
Map<Object,Integer> second = new Map<Object,Integer>();
Integer n = Limits.getHeapSize();
System.assertEquals(1, first.put(text, 2));
n = Limits.getHeapSize();
System.assertEquals(2, first.put(key, 3));
second.putAll(first);
n = Limits.getHeapSize();
System.assertEquals(3, first.remove(text));
System.assert(second.keySet().remove(text));
System.assertEquals(0, second.size());
first.put(key, 4);
n = Limits.getHeapSize();
first.clear();
`, 0, nil, false)
			if out.err != "" || out.heap != out.fullWalk {
				t.Errorf("bound %t: %s, incremental %d, walked %d", bound, out.err, out.heap, out.fullWalk)
			}
		}()
	}
}
