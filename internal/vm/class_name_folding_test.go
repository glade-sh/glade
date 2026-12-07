package vm

import (
	"strings"
	"testing"
)

func classNameFoldingFixture(tb testing.TB) *VM {
	tb.Helper()
	machine := New(nil)
	for _, class := range []Class{
		{Name: "Worker"},
		{Name: "Worker", Namespace: "Acme", Dependency: true},
		{Name: "Worker", Namespace: "Other", Dependency: true},
		{Name: "Outer.Inner", Namespace: "Acme", Dependency: true},
		{Name: "Café"},
	} {
		if err := machine.RegisterClass(class); err != nil {
			tb.Fatal(err)
		}
	}
	return machine
}

func BenchmarkClassNameFolding(b *testing.B) {
	for _, tc := range []struct {
		name, typeName string
	}{
		{"WarmQualified", "Acme.Worker"},
		{"WarmWhitespace", "\u00a0aCme.wORKer\u2003"},
		{"WarmMiss", "Unlisted"},
	} {
		b.Run(tc.name, func(b *testing.B) {
			machine := classNameFoldingFixture(b)
			machine.FreezeClassLookup()
			machine = machine.CloneRuntimeFrozenShared(nil)
			machine.lookupClass(tc.typeName)
			b.ReportAllocs()
			for b.Loop() {
				machine.lookupClass(tc.typeName)
			}
		})
	}
	b.Run("NamespaceWarmMixed", func(b *testing.B) {
		machine := classNameFoldingFixture(b)
		machine.FreezeClassLookup()
		machine.lookupClassInNamespace("ACME", "Acme.Worker")
		b.ReportAllocs()
		for b.Loop() {
			machine.lookupClassInNamespace("ACME", "Acme.Worker")
		}
	})
}

func TestTopLevelClassNameFoldingWarmLookupAllocations(t *testing.T) {
	longName := strings.Repeat("LongName", foldClassKeyBuf/8+1)
	for _, state := range []string{"mutable", "frozen clone"} {
		t.Run(state, func(t *testing.T) {
			machine := classNameFoldingFixture(t)
			if err := machine.RegisterClass(Class{Name: longName}); err != nil {
				t.Fatal(err)
			}
			if state == "frozen clone" {
				machine.FreezeClassLookup()
				machine = machine.CloneRuntimeFrozenShared(nil)
			}
			for _, tc := range []struct {
				name, namespace, input, want string
				warmAllocFree                bool
			}{
				{"mixed case", "Acme", "WoRKeR", "Acme.Worker", true},
				{"surrounding space", "\u2003AcMe\t", " wOrKeR\u00a0", "Acme.Worker", true},
				{"Unicode fold", "Acme", "WorKer", "Acme.Worker", true},
				{"other namespace", "OTHER", "Worker", "Other.Worker", true},
				{"ambiguous", "", "Worker", "", true},
				{"qualified name", "Acme", "Acme.Worker", "", true},
				{"empty name", "Acme", "\t", "", true},
				{"cached miss", "Acme", " Unlisted ", "", true},
				{"Unicode exact", "", "Café", "Café", true},
				{"Unicode mixed case", "", "CAFÉ", "Café", true},
				{"long name fallback", "", strings.ToLower(longName), longName, false},
			} {
				t.Run(tc.name, func(t *testing.T) {
					machine.currentNamespace = tc.namespace
					check := func() {
						t.Helper()
						got, ok := machine.resolveTopLevelClassName(tc.input)
						if got != tc.want || ok != (tc.want != "") {
							t.Fatalf("lookup %q in %q = %q, %t, want %q", tc.input, tc.namespace, got, ok, tc.want)
						}
					}
					check()
					entries := len(machine.topLevelTypeCache)
					check()
					if tc.warmAllocFree {
						allocs := testing.AllocsPerRun(100, func() {
							machine.resolveTopLevelClassName(tc.input)
						})
						if allocs != 0 {
							t.Errorf("warm lookup for %q allocated %g times per call, want 0", tc.input, allocs)
						}
					}
					if got := len(machine.topLevelTypeCache); got != entries {
						t.Errorf("repeated lookup left %d cache entries, want %d", got, entries)
					}
				})
			}
		})
	}
}

func BenchmarkTopLevelClassNameFolding(b *testing.B) {
	for _, tc := range []struct {
		name, namespace, typeName string
	}{
		{"WarmQualifiedContext", "Acme", "WoRKeR"},
		{"WarmLowercase", "acme", "worker"},
		{"WarmDefaultContext", "", "Café"},
		{"WarmMiss", "", "Unlisted"},
	} {
		b.Run(tc.name, func(b *testing.B) {
			machine := classNameFoldingFixture(b)
			machine.FreezeClassLookup()
			machine.currentNamespace = tc.namespace
			machine.resolveTopLevelClassName(tc.typeName)
			b.ReportAllocs()
			for b.Loop() {
				machine.resolveTopLevelClassName(tc.typeName)
			}
		})
	}
}
