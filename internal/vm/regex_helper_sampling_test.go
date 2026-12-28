package vm

import "testing"

// A helper's growing list must stay in the account while a caller is
// suspended. Use list elements that a fresh walk would have to queue.
func TestRegexHelperIncrementalSamples(t *testing.T) {
	for _, origin := range []string{"saved", "anonymous"} {
		for _, kind := range []string{"pattern", "matcher"} {
			t.Run(origin+"/"+kind, func(t *testing.T) {
				m := New(nil)
				m.SetLimitMode(LimitModeStrict)
				m.heapWindow = true
				m.currentMethod = Method{ClassName: "Reader", IsStatic: true, APIVersion: "68.0"}
				m.callStack = []callFrame{{APIVersion: "68.0"}, {APIVersion: "68.0"}}
				if origin == "saved" {
					m.testExecutionEntry = &testExecutionEntry{depth: 1, heapClass: "Reader", className: "Reader"}
				} else {
					m.anonymousEntry = true
					m.anonymousHeap.source = "Reader.sample();"
				}
				text := String("caller and helper share this input")
				caller := map[string]Value{"aliases": List(text, text)}
				m.scopeStack = []map[string]Value{caller}
				m.loadHeapLibraryCall("Pattern.compile")
				p, err := patternCompile([]Value{text})
				if err != nil {
					t.Fatal(err)
				}
				m.Globals["held"] = p
				if kind == "matcher" {
					m.loadHeapLibrary("matcher")
					match, _, _, ok, err := callPatternMember(p, "matcher", []Value{text})
					if !ok || err != nil {
						t.Fatalf("matcher: %v", err)
					}
					matcherSaveMatch(match, []int{0, len(text.Text)})
					m.Globals["held"] = List(match, match)
				}
				m.Globals["values"] = List()
				m.limits.heapSampleCount = 1
				if m.heapSampleCaller() == nil {
					t.Fatal("missing suspended caller")
				}
				for i := range 128 {
					switch i {
					case 32:
						m.Globals["input"] = text
					case 64:
						delete(caller, "aliases")
					case 96:
						delete(m.Globals, "input")
					}
					item := List(Int(int64(i)))
					if _, ok, err := m.callListValueMember("values", m.Globals["values"], "add", []Value{item}, &Result{}); !ok || err != nil {
						t.Fatalf("list add: %v", err)
					}
					want, _ := m.sampleHeapSizeFromRoots(caller, false)
					m.heapSeen = nil // Discard the reference walk's queue.
					if got := m.readHeapSize(caller); got != want {
						t.Fatalf("step %d: sample %d, walk %d", i, got, want)
					}
					if i >= 32 && (m.heapSeen == nil || cap(m.heapSeen.queue) >= i) {
						t.Fatalf("sample requeued the growing list at step %d", i)
					}
				}
				if m.heapAccountReads < 100 {
					t.Fatalf("only %d incremental reads", m.heapAccountReads)
				}
			})
		}
	}
}
