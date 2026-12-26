package vm

import (
	"fmt"
	"strings"
	"testing"
)

// The HeapLimitProbe growth loop, with its statics as locals (a root costs
// only its value either way). Native API 50-68 reports these deltas between
// the first Limits.getHeapSize() and the first reading at 10 MB; the base
// under both readings depends on the org and cancels out.
func TestStrictHeapGrowthMatchesNative(t *testing.T) {
	const source = `String kind = '%s';
Integer target = 50000000;
List<String> heldStrings;
Map<String, String> heldValues;
List<Blob> heldBlobs;
Integer startHeap;
Integer lastHeap;
Integer heap10;
Integer count;
Boolean complete;
startHeap = Limits.getHeapSize();
lastHeap = startHeap;
count = 0;
complete = false;
String chunk = 'x'.repeat(100000);
heldStrings = new List<String>();
heldValues = new Map<String, String>();
heldBlobs = new List<Blob>();
Integer used = Limits.getHeapSize();
Integer payloadBytes = 0;
while (heap10 == null) {
    String item = chunk + count;
    if (kind == 'list') {
        heldStrings.add(item);
    } else if (kind == 'map') {
        heldValues.put(String.valueOf(count), item);
    } else if (kind == 'blob') {
        heldBlobs.add(Blob.valueOf(item));
    }
    count++;
    payloadBytes = count * 100000;
    used = Limits.getHeapSize();
    lastHeap = used;
    if (heap10 == null && (used >= 10000000 || kind == 'blob' && payloadBytes >= 10000000)) heap10 = used;
}
Integer delta = heap10 - startHeap;`
	for _, tc := range []struct {
		kind         string
		delta, count int
	}{
		{"list", 10000645, 99},
		{"map", 10001229, 99},
		{"blob", 200863, 100},
	} {
		for _, plansOff := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/plansOff=%t", tc.kind, plansOff), func(t *testing.T) {
				out := runStrictHeapCase(t, fmt.Sprintf(source, tc.kind), 60_000_000, nil, plansOff)
				if out.err != "" {
					t.Fatal(out.err)
				}
				for name, want := range map[string]int{"delta": tc.delta, "count": tc.count} {
					if got := out.scalars[name]; !strings.HasPrefix(got, fmt.Sprintf("integer:%d:", want)) {
						t.Errorf("%s = %s, native %d", name, got, want)
					}
				}
			})
		}
	}
}

// Sizes from the native calibration run of 2026-11-27 (API 50-68).
func TestHeapModelValueSizes(t *testing.T) {
	shared := String(strings.Repeat("x", heapSharedStringMin))
	instance := Object("Holder")
	instance.classInstance = true
	instance.Fields["a"] = Int(1)
	instance.Fields["b"] = Null
	record := Object("Account")
	record.Fields["Name"] = String("abc")
	keyed := Map()
	keyed.Coll.GetMap()[mapKey(Int(5))] = Int(1)
	keyed.Coll.GetMap()[mapKey(String("ab"))] = String("xyz")
	for name, tc := range map[string]struct {
		value Value
		want  int
	}{
		"null":          {Null, 0},
		"integer":       {Int(1), 8},
		"long":          {longIntValue(1), 12},
		"double":        {decimalAsDouble(Decimal(Int(1).Decimal)), 12},
		"boolean":       {Bool(true), 5},
		"string":        {String("abcde"), 5},
		"empty list":    {List(), 4},
		"empty set":     {Set(), 4},
		"empty map":     {Map(), 4},
		"list":          {List(Int(1), String("ab")), 4 + (4 + 8) + (4 + 2)},
		"map":           {keyed, 4 + (8 + 8 + 8) + (8 + 2 + 3)},
		"instance":      {instance, 4 + (4 + 8) + 4},
		"record":        {record, 4 + (4 + 4 + 3)},
		"shared string": {List(shared, shared), 4 + 4 + 4 + heapSharedStringMin},
	} {
		if got := approxValueSize(tc.value); got != tc.want {
			t.Errorf("%s: %d, native %d", name, got, tc.want)
		}
	}
	for api, want := range map[string]int{"50.0": 0, "66.0": 0, "67.0": 5, "68.0": 5, "": 0} {
		if got := heapFrameCost(api); got != want {
			t.Errorf("frame at %q: %d, native %d", api, got, want)
		}
	}
}
