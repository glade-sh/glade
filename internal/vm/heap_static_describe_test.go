package vm

import (
	"fmt"
	"maps"
	"strings"
	"testing"
)

func inventoryHeapRoots(n int) (Value, Value, *describeShareCache) {
	root := Map()
	token := plainTestInventoryTypeToken("Account")
	root.Coll.GetMap()["string:a"] = token
	root.Coll.GetMap()["string:b"] = token
	for i := range n {
		name := fmt.Sprintf("Inventory%d", i)
		root.Coll.GetMap()[mapKey(String(name))] = measuredInventoryTypeToken(name)
	}
	share := &describeShareCache{}
	share.registerSharedMap(root.Coll.GetMap())
	return root, token, share
}

func inventoryHeapCapture(share *describeShareCache) *heapVisitSet {
	seen := newHeapVisitSet()
	seen.staticWalk = &heapStaticWalk{views: make(map[uint64]heapStaticView)}
	seen.captureStatic = true
	if share != nil {
		seen.describeShares = []*describeShareCache{share}
	}
	return seen
}

func TestStaticDescribeInventoryHeap(t *testing.T) {
	root, token, share := inventoryHeapRoots(64)
	detached := root
	detached.SetMap(maps.Clone(root.Coll.GetMap()))
	detached.Coll.GetMap()["string:a"] = String("new")
	detached.Ref = newValueRef()
	changed := token
	changed.Fields = maps.Clone(token.Fields)
	changed.Fields["object"] = String("changed")
	other := token
	other.Ref = newValueRef()
	next, _, otherShare := inventoryHeapRoots(32)
	for _, roots := range [][]Value{{root, token, other, next}, {root, changed}, {token, root}, {root, detached}, {root, root}} {
		slow, fast := inventoryHeapCapture(nil), inventoryHeapCapture(share)
		fast.describeShares = append(fast.describeShares, otherShare)
		for _, value := range roots {
			want, got := approxValueSizeSeen(value, slow), approxValueSizeSeen(value, fast)
			if want != got || !maps.Equal(slow.refs, fast.refs) || slow.conflict != fast.conflict || fast.long != slow.long {
				t.Fatalf("full %d, indexed %d, static state mismatch", want, got)
			}
			for _, candidate := range []Value{token, other, changed, root, next, detached} {
				if !fast.conflict {
					s, c := fast.staticWalk.view(candidate, false)
					ws, wc := slow.staticWalk.view(candidate, false)
					if s != ws || c != wc {
						t.Fatal("different static alias view")
					}
				}
			}
		}
	}
	price := share.sharedMaps[heapMapAddr(root.Coll.GetMap())]
	if price == nil || len(price.tokens) != 65 {
		t.Fatal("static inventory tokens were not indexed")
	}
}

func TestStaticDescribeInventoryFallback(t *testing.T) {
	for _, mode := range []string{"long", "nested", "identity", "local", "sample", "native", "detached", "entry", "collision"} {
		t.Run(mode, func(t *testing.T) {
			root, token, _ := inventoryHeapRoots(40)
			slow, fast := inventoryHeapCapture(nil), inventoryHeapCapture(nil)
			switch mode {
			case "long":
				token.Fields["extra"] = String(strings.Repeat("x", heapSharedStringMin))
			case "nested":
				token.Fields["extra"] = List(token)
			case "identity":
				other := token
				other.Fields = maps.Clone(token.Fields)
				root.Coll.GetMap()["string:a"] = other
			case "local":
				slow.visitRef(token.Ref, heapObjectBit)
				fast.visitRef(token.Ref, heapObjectBit)
			case "sample":
				slow.sampleStrings = true
				fast.sampleStrings = true
			case "native":
				slow.nativeSample = true
				fast.nativeSample = true
			case "entry":
				slow.entryRecords = true
				fast.entryRecords = true
			case "collision":
				root.Ref = token.Ref
			}
			share := &describeShareCache{}
			share.registerSharedMap(root.Coll.GetMap())
			fast.describeShares = []*describeShareCache{share}
			if mode == "detached" {
				root.SetMap(maps.Clone(root.Coll.GetMap()))
				delete(root.Coll.GetMap(), "string:a")
			}
			got, want := approxValueSizeSeen(root, fast), approxValueSizeSeen(root, slow)
			if want != got || !maps.Equal(slow.refs, fast.refs) || !maps.Equal(slow.strings, fast.strings) || fast.long != slow.long || fast.conflict != slow.conflict {
				t.Fatalf("full %d, indexed %d, visitor mismatch", want, got)
			}
			if mode == "entry" || mode == "local" || mode == "collision" {
				return
			}
			if p := share.sharedMaps[heapMapAddr(root.Coll.GetMap())]; p != nil && p.tokens != nil {
				t.Fatal("expected a recursive walk")
			}
		})
	}
}

func BenchmarkStaticDescribeInventory(b *testing.B) {
	root, _, share := inventoryHeapRoots(1500)
	for _, mode := range []string{"recursive", "registered"} {
		b.Run(mode, func(b *testing.B) {
			var source *describeShareCache
			if mode == "registered" {
				source = share
			}
			want := approxValueSizeSeen(root, inventoryHeapCapture(nil))
			b.ReportAllocs()
			for b.Loop() {
				if got := approxValueSizeSeen(root, inventoryHeapCapture(source)); got != want {
					b.Fatal(got, want)
				}
			}
		})
	}
}
