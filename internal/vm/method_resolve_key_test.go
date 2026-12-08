package vm

import (
	"strings"
	"testing"
)

func TestMethodResolveCacheKeyPreservesDispatchContext(t *testing.T) {
	machine := New(nil)
	machine.currentMethod = Method{ClassName: "Caller", SourceUnit: "source", File: "Caller.cls"}
	entry := &testExecutionEntry{className: "Caller", file: "Caller.cls", depth: 1}
	arg := Value{Kind: ValueObject, Type: "Base", Static: "View", Runtime: "Child"}
	for _, tc := range []struct {
		name, prefix string
		kind         byte
		types        []string
		args         []Value
		entry        *testExecutionEntry
		dependency   bool
	}{
		{name: "no candidates", prefix: "s:project|source|", kind: 's'},
		{name: "instance", prefix: "i:project|source|", kind: 'i', types: []string{"OwNer"}, args: []Value{Null, arg}},
		{name: "test entry", prefix: "s:project|source|test-entry|Caller|Caller.cls|", kind: 's', types: []string{"Öwner", "Target"}, args: []Value{Int(1)}, entry: entry},
		{name: "test helper and overflow", prefix: "i:project|source|test-source|Caller|Caller.cls|", kind: 'i', types: []string{strings.Repeat("Type", 50)}, args: []Value{arg}, entry: &testExecutionEntry{className: "Caller", file: "Caller.cls", depth: 2}},
		{name: "dependency", prefix: "s:dependency|", kind: 's', dependency: true, types: []string{"Pkg.Class", "Class"}, args: []Value{arg}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			machine.testExecutionEntry = tc.entry
			machine.currentMethod.Dependency = tc.dependency
			const member = "MeThod"
			want := tc.prefix + strings.ToLower(strings.Join(tc.types, "|")) + "|" + strings.ToLower(member)
			for _, arg := range tc.args {
				want += "|" + valueShape(arg)
			}
			const prefix = "prefix/"
			var storage [128]byte
			dst := append(storage[:0], prefix...)
			got := machine.appendMethodResolveCacheKey(dst, tc.kind, tc.types, member, tc.args)
			if string(got) != prefix+want {
				t.Fatalf("method resolution key = %q, want %q", got, prefix+want)
			}
			if fits, reused := len(got) <= cap(dst), &got[0] == &storage[0]; reused != fits {
				t.Fatalf("method resolution key reused caller storage = %t, want %t", reused, fits)
			}
		})
	}

	t.Run("lowercase key fits without allocating", func(t *testing.T) {
		machine := New(nil)
		types := []string{"owner"}
		args := []Value{Null, arg}
		const want = "i:project||owner|method|null|object:Base:static=View:runtime=Child"
		if allocs := testing.AllocsPerRun(100, func() {
			var storage [128]byte
			key := machine.appendMethodResolveCacheKey(storage[:0], 'i', types, "method", args)
			if string(key) != want {
				t.Fatalf("method resolution key = %q, want %q", string(key), want)
			}
		}); allocs != 0 {
			t.Fatalf("method resolution key allocated %.0f objects with sufficient caller storage, want 0", allocs)
		}
	})
}
