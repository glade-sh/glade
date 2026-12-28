package vm

import (
	"reflect"
	"strings"
	"testing"
)

func savedHeapReaderVM() *VM {
	m := New(nil)
	m.SetTraceEnabled(false)
	m.SetLimitMode(LimitModeStrict)
	m.heapMaySample = true
	m.currentClass = "Meter"
	m.currentMethod = Method{ClassName: "Meter", APIVersion: "68.0"}
	m.testExecutionEntry = &testExecutionEntry{className: "Meter", heapClass: "Meter", heapBase: 174}
	return m
}

func TestHeapReadPreservesAllocationCheck(t *testing.T) {
	defer SetHeapFullWalkVerification(false, false)()
	defer SetHeapBoundForTest("fast", false, 0)()
	for _, pending := range []bool{false, true} {
		m := savedHeapReaderVM()
		parser, err := newJSONParser(`"` + strings.Repeat("x", 1024) + `"`)
		if err != nil {
			t.Fatal(err)
		}
		m.Globals["p"] = parser
		m.observeHeapResult(parser)
		checked := m.currentHeapSize()
		m.limits.HeapSize = checked
		m.hb.pending, m.hb.estimate = pending, checked+10
		m.hb.scope, m.hb.overhead, m.hb.entryRecords = m.Globals, m.heapOverhead(), true
		read, ok := m.limitValue("getHeapSize")
		if !ok || read.Int != 174+103+16 || int(read.Int) >= checked {
			t.Fatalf("parser reading %v, checked %d", read, checked)
		}
		if m.limits.HeapSize != checked || m.hb.pending != pending || m.hb.estimate != checked+10 {
			t.Fatalf("read replaced statement figure (pending=%t)", pending)
		}
		edge := m.heapEnforcementThreshold()
		err = m.checkHeapStringAllocation(edge - checked + 1)
		if fault, ok := err.(*RuntimeError); !ok || fault.Type != "System.LimitException" || m.limits.HeapSize != edge+1 {
			t.Errorf("pending=%t heap=%d err=%v", pending, m.limits.HeapSize, err)
		}
	}
}

// NATIVE g2p_heap_class_boundary/org.tsv:329-341. Use the last four bytes
// before the class-load checkpoint without building a 50 MiB collection.
func TestHeapClassLoadIgnoresRetainedLocals(t *testing.T) {
	m := savedHeapReaderVM()
	m.testExecutionEntry.depth = 1
	m.callStack = []callFrame{{APIVersion: "68.0"}, {APIVersion: "68.0"}}
	m.scopeStack = []map[string]Value{{}}
	m.testExecutionEntry.heapBase = 52_427_348
	m.heapLoops.caller = []heapDepartedValue{{value: Int(7)}}
	m.keepDeparted(1, "other", Int(9), 0)
	m.loadHeapLibraryCall("Pattern.compile")
	m.sampleLoad("Pattern")
	m.limits.heapQueryLoopUsed = true
	if got := m.sampleHeapSize(); got != 52_427_348+16+30+64 {
		t.Fatalf("reading = %d", got)
	}
	c := Class{Name: "Helper", APIVersion: "68.0"}
	c.SetSavedHeapLineBytes(1)
	err := m.checkSavedClassLoadHeap(&c)
	if fault, ok := err.(*RuntimeError); !ok || fault.Type != "System.LimitException" || m.limits.HeapSize != 52_427_363 {
		t.Fatalf("class load heap=%d err=%v", m.limits.HeapSize, err)
	}
}

func TestHeapDiscardedPlatformResult(t *testing.T) {
	const api = "68.0"
	for _, bound := range []bool{false, true} {
		defer SetBoundTier(bound)()
		m := New(nil)
		m.SetTraceEnabled(false)
		org := testDataOrg()
		m.SetOrg(&org)
		m.EnableTestContext()
		m.SetTraceEnabled(false)
		m.SetLimitMode(LimitModeStrict)
		c := Class{Name: "Meter", APIVersion: api, IsTest: true, Methods: map[string]Method{
			"warm": {IsStatic: true, APIVersion: api, ReturnType: "void", Program: compileHeapReviewProbe(t, api, "Pattern p = Pattern.compile('x');")},
			"measure": {IsStatic: true, APIVersion: api, ReturnType: "void", Program: compileHeapReviewProbe(t, api,
				"Integer a=Limits.getHeapSize(); warm(); warm(); Integer b=Limits.getHeapSize(); System.debug(b-a);")},
		}}
		c.SetSavedHeapLineBytes(1)
		if err := m.RegisterClass(c); err != nil {
			t.Fatal(err)
		}
		m.FreezeClassLookup()
		result, err := m.ExecuteTestInClass(compileHeapReviewProbe(t, api, "measure();"), c.Name)
		if got := heapDebugSample(t, result, err); got != 8+30 {
			t.Errorf("bound=%t growth=%d", bound, got)
		}
		if bound && len(m.boundFrames) == 0 {
			t.Fatal("helper did not run bound")
		}
	}
}

func TestHeapMaterializedKeysExcludeLaterWrites(t *testing.T) {
	const body = "Map<String,Integer> m=new Map<String,Integer>{'a'=>1}; List<String> keys=new List<String>(m.keySet()); Integer b=Limits.getHeapSize(); "
	for change, want := range map[string]int{
		"m.put('b',2);":                              8 + 8 + 1 + 8,
		"m.put('a',1);":                              8 + 8,
		"m.remove('a'); m.put('a',1);":               8 + 8,
		"m.clear(); m.put('a',1);":                   8 + 8,
		"m.putAll(new Map<String,Integer>{'a'=>2});": 8 + 8,
	} {
		got := savedFrameReading(t, "68.0", body+change+" Integer h=Limits.getHeapSize(); System.debug(h-b);")
		if got != want {
			t.Errorf("%s growth=%d want %d", change, got, want)
		}
	}
}

func TestHeapDescribeFieldOwner(t *testing.T) {
	seen := newHeapVisitSet()
	seen.savedEntry = true
	for _, tc := range []struct {
		owner, name string
		base        int
	}{
		{"Account", "Name", 52}, {"Contact", "Name", 52},
		{"Account", "Phone", 52}, {"Account", "Name", 48},
	} {
		v := Object("Schema.DescribeFieldResult")
		v.Fields["sObjectType"] = sObjectTypeToken(tc.owner)
		v.Fields["name"] = String(tc.name)
		if n, ok := nativeDescribeSize(v, seen); !ok || n != tc.base+len(tc.name) {
			t.Errorf("%s.%s size=%d", tc.owner, tc.name, n)
		}
	}
}

func TestHeapDiscardedKeyListsLeaveNoEntryIndex(t *testing.T) {
	m := savedHeapReaderVM()
	key := String("abc")
	source := Map()
	source.Coll.GetMap()[mapKey(key)] = Int(1)
	source.Coll.GetMapKeys()[mapKey(key)] = key
	keys := Set(key)
	m.bindMapKeySet(source, &keys)
	m.Globals["m"] = source
	before := m.sampleHeapSize()
	expected := *m.testExecutionEntry
	expected.heapSharedScalars = true
	for range 128 {
		m.sampleMapKeys(keys, List(key))
	}
	if !reflect.DeepEqual(*m.testExecutionEntry, expected) {
		t.Fatal("entry retained collection metadata")
	}
	if got := m.sampleHeapSize(); got != before-8 {
		t.Fatalf("discarded key lists changed heap by %d", got-before)
	}
}

func TestHeapLazyReaderDiscovery(t *testing.T) {
	defer SetBoundTier(true)()
	const api = "68.0"
	for _, reader := range []bool{false, true} {
		base := New(nil)
		base.SetTraceEnabled(false)
		set := NewLazyClassSet(2)
		platform, ok := set.Add(Class{Name: "Passive", PlatformType: true}, func() Class {
			t.Fatal("reader discovery built a platform shell")
			return Class{}
		})
		if !ok || base.RegisterClass(platform) != nil {
			t.Fatal("platform registration failed")
		}
		body := "String example = 'Limits.getHeapSize()';"
		if reader {
			body = "Integer h = System.Limits.getHeapSize();"
		}
		program := compileHeapReviewProbe(t, api, body)
		builds := 0
		header := Class{Name: "Worker", APIVersion: api, Interfaces: []string{"Database.Batchable<Integer>"}}
		project, ok := set.Add(header, func() Class {
			builds++
			c := header
			c.Methods = map[string]Method{
				"run": {IsStatic: true, APIVersion: api, ReturnType: "void", Program: program},
			}
			return c
		})
		if !ok || base.RegisterClass(project) != nil {
			t.Fatal("project registration failed")
		}
		c := Class{Name: "Meter", APIVersion: api, IsTest: true, Methods: map[string]Method{
			"measure": {IsStatic: true, APIVersion: api, ReturnType: "void", Program: compileHeapReviewProbe(t, api, "String s='a'; s+='b';")},
		}}
		c.SetSavedHeapLineBytes(1)
		if err := base.RegisterClass(c); err != nil {
			t.Fatal(err)
		}
		base.FreezeClassLookup()
		for range 2 {
			m := base.CloneRuntimeFrozenShared(nil)
			org := testDataOrg()
			m.SetOrg(&org)
			m.SetTraceEnabled(false)
			m.EnableTestContext()
			m.SetLimitMode(LimitModeStrict)
			if _, err := m.ExecuteTestInClass(compileHeapReviewProbe(t, api, "measure();"), c.Name); err != nil {
				t.Fatal(err)
			}
			if !reader && (len(m.boundFrames) == 0 || m.heapReaders != nil) {
				t.Fatal("ordinary test lost bound execution or retained reader state")
			}
			restore := m.retainFinishedTestHeap()
			if m.heapMaySample != reader || m.readsHeap(body) != reader {
				t.Errorf("late job tracking=%t want %t", m.heapMaySample, reader)
			}
			// NATIVE async_callback_heap/org.tsv:47,217,868. A late scheduled batch
			// uses the flag before executing the callback that reads the heap.
			batch := m.savedBatchContext(AsyncJob{Kind: "ScheduledBatch", Object: Object("Worker")}, false)
			if reader && batch.scheduling != 36 || !reader && batch.scheduling != 0 {
				t.Errorf("reader=%t scheduling cost=%d", reader, batch.scheduling)
			}
			restore()
		}
		if builds != 1 {
			t.Errorf("project builds = %d, want one shared build", builds)
		}
	}
}
