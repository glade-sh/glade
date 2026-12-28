package vm

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/ir"
	"github.com/glade-sh/glade/internal/storage"
)

// Use a different caller, payload and set of statics from heap_inside_trigger.
// With no arguments or preloaded statics the first reading contains only the
// saved transaction and the two method frames.
func TestHeapTriggerActivations(t *testing.T) {
	for _, api := range []string{"50.0", "62.0", "66.0", "67.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			compile := func(source string) ir.Program {
				t.Helper()
				p, err := CompileAnonymousWithOptions(source, CompileOptions{APIVersion: api})
				if err != nil {
					t.Fatal(err)
				}
				return p
			}
			method := func(source string) Method {
				return Method{IsStatic: true, APIVersion: api, ReturnType: "void", Access: "public", Program: compile(source)}
			}
			frames := 0
			if (apexversion.Range{Since: 67}).Allows(api) {
				frames = 10
			}
			for _, tc := range []struct {
				name, body string
				want       []int
			}{
				{"one", "insert rows;", []int{143, 171}},
				{"partial", "Database.insert(rows, false);", []int{143, 171}},
				{"two", "rows.add(new Account(Name = 'def')); insert rows;", []int{151, 197}},
				{"held", "held = rows; rows = null; insert held;", []int{143 + 23, 171 + 23}},
				{"ordinary", "observe();", []int{8 + 23 + frames + frames/2}},
				{"two chunks", `
					for (Integer i = 0; i < 200; i++) {
						rows.add(new Account(Name = 'longer ' + i, Description = 'q'.repeat(80)));
					}
					insert rows;
					update rows;
				`, []int{1735, 5345, 143, 171, 11362, 10562, 218, 214}},
				{"two upsert chunks", `
					for (Integer i = 0; i < 200; i++) rows.add(new Account(Name = 'row ' + i));
					upsert rows;
					upsert rows;
				`, []int{1735, 5345, 143, 171, 11362, 10562, 218, 214}},
			} {
				t.Run(tc.name, func(t *testing.T) {
					m := New(nil)
					m.SetTraceEnabled(false)
					org := testDataOrg()
					m.SetOrg(&org)
					m.EnableTestContext()
					m.SetLimitMode(LimitModeStrict)
					entry := Class{Name: "SaveTest", IsTest: true, APIVersion: api, Methods: map[string]Method{
						"check": method("Saver.run();"),
					}}
					entry.SetSavedHeapLineBytes(1)
					if err := m.RegisterClass(entry); err != nil {
						t.Fatal(err)
					}
					if err := m.RegisterClass(Class{Name: "Saver", APIVersion: api, Access: "public",
						StaticFields: map[string]Field{"held": {Name: "held", Static: true, Type: "List<Account>", Value: Null}},
						Methods: map[string]Method{
							"run": method(`
								Integer start = Limits.getHeapSize();
								System.debug(start);
								List<Account> rows = new List<Account>{new Account(Name = 'abc')};
							` + tc.body),
							"observe": method("System.debug(Limits.getHeapSize());"),
						},
					}); err != nil {
						t.Fatal(err)
					}
					for _, op := range []string{"insert", "update"} {
						for _, timing := range []string{"before", "after"} {
							if err := m.RegisterTrigger(Trigger{Name: "Measure", Object: "Account", Operation: op, Timing: timing,
								APIVersion: api, Program: compile("Integer sizeNow = Limits.getHeapSize(); System.debug(sizeNow);")}); err != nil {
								t.Fatal(err)
							}
						}
					}
					result, err := m.ExecuteTestInClass(compile("check();"), entry.Name)
					if err != nil {
						t.Fatal(err)
					}
					var got []int
					for _, text := range result.Debug {
						n, err := strconv.Atoi(text)
						if err != nil {
							t.Fatal(err)
						}
						got = append(got, n-savedTestEntrySize-1)
					}
					if want := append([]int{frames}, tc.want...); !slices.Equal(got, want) {
						t.Fatalf("bytes above saved entry = %v, want %v", got, want)
					}
				})
			}
		})
	}
}

// A constructed example, independent of the capture programs. The caller
// builds the list three methods down. Only the handler frame, trigger
// locals, loop slot and stores survive alongside the activation and statics.
func TestHeapTriggerServiceAndHandler(t *testing.T) {
	const api = "67.0"
	m := New(nil)
	m.SetTraceEnabled(false)
	org := queryNumericMutationTestOrg()
	m.SetOrg(&org)
	m.EnableTestContext()
	m.SetLimitMode(LimitModeStrict)
	method := func(body string) Method {
		return Method{IsStatic: true, Access: "public", APIVersion: api, ReturnType: "void", Program: compileHeapSelector(t, body)}
	}
	entry := Class{Name: "ServiceTest", IsTest: true, APIVersion: api, Methods: map[string]Method{
		"check": method("AccountService.run();"),
	}}
	entry.SetSavedHeapLineBytes(1)
	if err := m.RegisterClass(entry); err != nil {
		t.Fatal(err)
	}
	if err := m.RegisterClass(Class{Name: "AccountService", Access: "public", APIVersion: api, Methods: map[string]Method{
		"run":     method("prepare();"),
		"prepare": method("saveRows();"),
		"saveRows": method(`
			List<Account> rows = new List<Account>();
			for (Integer i = 0; i < 37; i++) rows.add(new Account(Name = 'row ' + i));
			insert rows;
		`),
	}}); err != nil {
		t.Fatal(err)
	}
	apply := method(`
		for (Account row : items) {
			row.Description = note;
			row.NumberOfEmployees = 7;
		}
		System.debug(Limits.getHeapSize());
	`)
	apply.Params = []Param{{Name: "items", Type: "List<Account>"}, {Name: "note", Type: "String"}}
	if err := m.RegisterClass(Class{Name: "AccountHandler", Access: "public", APIVersion: api,
		StaticFields: map[string]Field{"samples": {Name: "samples", Access: "public", Type: "List<Integer>", Static: true, Value: List()}},
		Methods:      map[string]Method{"apply": apply},
	}); err != nil {
		t.Fatal(err)
	}
	if err := m.RegisterTrigger(Trigger{Name: "FillFields", Object: "Account", Operation: "insert", Timing: "before", APIVersion: api,
		Program: compileHeapSelector(t, `
			Integer measured = Limits.getHeapSize();
			System.debug(measured);
			AccountHandler.samples.add(measured);
			AccountHandler.apply(Trigger.new, 'ready');
			System.debug(Limits.getHeapSize());
		`),
	}); err != nil {
		t.Fatal(err)
	}
	result, err := m.ExecuteTestInClass(compileHeapSelector(t, "check();"), entry.Name)
	if err != nil {
		t.Fatal(err)
	}
	const (
		start  = savedTestEntrySize + 1 + 135 + 37*(4+4) + 4 // line, activation, rows, empty list
		live   = start + 8 + 4                               // shared Integer and list slot
		fields = 37 * ((4 + len("Description") + len("ready")) + (4 + len("NumberOfEmployees") + 4))
		inside = live + fields + 5 + len("ready") + 4 // handler frame, argument and loop slot
	)
	want := []string{fmt.Sprint(start), fmt.Sprint(inside), fmt.Sprint(live + fields)}
	if !slices.Equal(result.Debug, want) {
		t.Fatalf("service trigger readings %v, want %v", result.Debug, want)
	}
}

func TestHeapTriggerUncapturedContexts(t *testing.T) {
	const api = "67.0"
	for _, shape := range []string{"delete", "undelete", "upsert", "nested", "row local", "row static", "anonymous", "async",
		"mixed API", "sharing", "runAs", "relay", "scalar", "dynamic", "explicit cap"} {
		t.Run(shape, func(t *testing.T) {
			m := New(nil)
			m.SetTraceEnabled(false)
			org := testDataOrg()
			m.SetOrg(&org)
			m.EnableTestContext()
			m.SetLimitMode(LimitModeStrict)
			m.testExecutionEntry = &testExecutionEntry{heapClass: "Entry", depth: 1, heapBase: savedTestEntrySize}
			m.callStack = []callFrame{{APIVersion: api}, {APIVersion: api}}
			m.currentMethod = Method{APIVersion: api, IsStatic: true}
			m.dmlEntryKind = dmlEntryStatement
			trigger := Trigger{Name: "Measure", Object: "Account", Operation: "insert", Timing: "before", APIVersion: api}
			row := storage.Record{Object: "Account", Fields: map[string]storage.Value{"Name": storage.StringValue(strings.Repeat("x", 100))}}
			rows := []storage.Record{row}
			var old []storage.Record
			listType := "List<Account>"
			prefix := ""
			switch shape {
			case "delete":
				trigger.Operation, old = "delete", rows
			case "undelete":
				trigger.Operation, trigger.Timing = "undelete", "after"
			case "scalar":
				listType = ""
			case "dynamic":
				listType = "List<SObject>"
			case "explicit cap":
				m.SetLimitCaps(defaultLimitCaps())
			case "relay":
				m.callStack = append(m.callStack, callFrame{APIVersion: api})
			case "nested":
				m.triggerDepth = 1
			case "row local":
				prefix = "Account item = Trigger.new[0];"
			case "row static":
				if err := m.RegisterClass(Class{Name: "CacheRows", APIVersion: api, Access: "public",
					StaticFields: map[string]Field{"item": {Name: "item", Static: true, Type: "Account", Access: "public", Value: Null}},
				}); err != nil {
					t.Fatal(err)
				}
				prefix = "CacheRows.item = Trigger.new[0];"
			case "anonymous":
				m.testExecutionEntry = nil
			case "async":
				m.currentAsyncKind = "Queueable"
			case "mixed API":
				m.callStack[0].APIVersion = "66.0"
			case "sharing":
				m.currentMethod.declaredSharing = true
			case "runAs":
				m.testContext.RunAsDepth = 1
			}
			// Legacy samples walk all context roots together. An alias
			// of a row is already visited through the list.
			seen := newHeapVisitSet()
			seen.sampleStrings = true
			want := heapLocalSize(triggerContext(trigger, rows, old), seen) + heapFrameCost(api)
			switch shape {
			case "row local", "row static", "relay", "sharing", "mixed API":
				// The activation excludes the whole saving stack.
				want = savedTestEntrySize + 143
			case "delete", "undelete":
				want = savedTestEntrySize + 171
			}
			trigger.Program = compileHeapSelector(t, prefix+"System.debug(Limits.getHeapSize());")
			if err := m.RegisterTrigger(trigger); err != nil {
				t.Fatal(err)
			}
			result := &Result{}
			var err error
			if shape == "upsert" {
				// Upsert dispatches its classified groups directly.
				_, err = m.runTriggers(trigger.Timing, trigger.Operation, rows, old, result)
			} else {
				byID := trigger.Operation == "update" || trigger.Operation == "delete"
				_, _, err = m.runTriggersByObject(trigger.Timing, trigger.Operation, rows, old, 0, byID, listType, result)
			}
			if err != nil {
				t.Fatal(err)
			}
			if len(result.Debug) != 1 || result.Debug[0] != fmt.Sprint(want) {
				t.Fatalf("got %v, want %d bytes", result.Debug, want)
			}
		})
	}
}

// Exercise the actual typed assignment and method dispatch paths. The input
// already has a Description. Its old length does not offset the first write.
// NATIVE trigger_heap_calls_writes/org.tsv:306-337, trigger_heap_contexts/org.tsv:1200-1257.
func TestHeapTriggerWriteAndRetention(t *testing.T) {
	const api = "67.0"
	for _, tc := range []struct {
		name, body string
		want       []int
	}{
		{"replace", `
			Trigger.new[0].Description='x';
			System.debug(Limits.getHeapSize());
			Trigger.new[0].Description='x'.repeat(30001);
			System.debug(Limits.getHeapSize());
		`, []int{143, 159, 30159, 171}},
		{"dynamic overwrite", `
			Account a=Trigger.new[0];
			a.put('Description','x');
			System.debug(Limits.getHeapSize());
			a.Description='y'.repeat(30001);
			System.debug(Limits.getHeapSize());
		`, []int{143, 159, 30159, 171}},
		{"collection views", `
			List<SObject> rows=Trigger.new;
			rows[0].put('Description','x');
			System.debug(Limits.getHeapSize());
			Trigger.new[0].Description += 'y';
			System.debug(Limits.getHeapSize());
		`, []int{143, 159, 160, 171}},
		{"second trigger", `
			Trigger.new[0].Name='another';
			System.debug(Limits.getHeapSize());
		`, []int{143, 158, 143, 171}},
		{"held list and row", `
			List<Account> allRows=Trigger.new;
			Account first=allRows[0];
			System.debug(Limits.getHeapSize());
		`, []int{143, 143, 171}},
		{"handler", `
			Integer beforeCall=Limits.getHeapSize();
			Watcher.keep(Trigger.new);
			System.debug(Limits.getHeapSize());
		`, []int{143, 156, 156, 151, 183}},
		{"later reading", `
			Integer again=Limits.getHeapSize();
			Watcher.samples.add(again);
			System.debug(Limits.getHeapSize());
		`, []int{147, 167, 187}},
		// NATIVE trigger_heap_contexts/org.tsv:942-1005,1070-1133.
		// The first reading is live in the trigger and the list. The
		// second is only in the trigger, including during the handler.
		{"recorded reading", `
			Watcher.samples.add(measured);
			Integer nextRead=Limits.getHeapSize();
			System.debug(nextRead);
			Watcher.keep(Trigger.new);
			System.debug(Limits.getHeapSize());
		`, []int{147, 159, 172, 172, 167, 199}},
		{"released reading", `
			Watcher.samples.add(measured);
			measured=null;
			System.debug(Limits.getHeapSize());
		`, []int{147, 159, 187}},
		{"ordinary integer", `
			Watcher.samples.add(measured+0);
			System.debug(Limits.getHeapSize());
		`, []int{147, 167, 187}},
		{"successive saves", `Trigger.new[0].Name='x'; System.debug(Limits.getHeapSize());`, []int{143, 152, 171, 143, 152, 171}},
		{"second full group", `
			for(Account a: Trigger.new) a.Description='x';
			System.debug(Limits.getHeapSize());
		`, []int{1735, 4939, 5345, 1735, 4939, 5345}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := New(nil)
			m.SetTraceEnabled(false)
			org := testDataOrg()
			m.SetOrg(&org)
			m.EnableTestContext()
			m.SetLimitMode(LimitModeStrict)
			method := func(body string) Method {
				return Method{IsStatic: true, Access: "public", APIVersion: api, ReturnType: "void", Program: compileHeapSelector(t, body)}
			}
			keep := method("System.debug(Limits.getHeapSize()); held=items; System.debug(Limits.getHeapSize());")
			keep.Params = []Param{{Name: "items", Type: "List<Account>"}}
			setup := "List<Account> items = new List<Account>{new Account(Name='a',Description='old text')}; insert items;"
			before := "System.debug(Limits.getHeapSize());"
			switch tc.name {
			case "recorded reading", "released reading", "ordinary integer", "later reading":
				setup = "Watcher.samples=new List<Integer>();" + setup
				before = "Integer measured=Limits.getHeapSize(); System.debug(measured);"
			case "successive saves":
				setup += " insert new List<Account>{new Account(Name='b')};"
			case "second full group":
				setup = "List<Account> items = new List<Account>(); for(Integer i=0;i<400;i++) items.add(new Account(Name='a'+i)); insert items;"
			}
			entry := Class{Name: "SaveTest", IsTest: true, APIVersion: api, Methods: map[string]Method{"check": method("Watcher.save();")}}
			entry.SetSavedHeapLineBytes(1)
			if err := m.RegisterClass(entry); err != nil {
				t.Fatal(err)
			}
			if err := m.RegisterClass(Class{Name: "Watcher", APIVersion: api, Access: "public", StaticFields: map[string]Field{
				"held":    {Name: "held", Type: "List<Account>", Static: true, Value: Null},
				"samples": {Name: "samples", Type: "List<Integer>", Access: "public", Static: true, Value: Null},
			}, Methods: map[string]Method{"save": method(setup), "keep": keep}}); err != nil {
				t.Fatal(err)
			}
			for _, timing := range []string{"before", "after"} {
				body := "System.debug(Limits.getHeapSize());"
				if timing == "before" {
					body = before + tc.body
				}
				if err := m.RegisterTrigger(Trigger{Name: "Observe", Object: "Account", Timing: timing, Operation: "insert", APIVersion: api, Program: compileHeapSelector(t, body)}); err != nil {
					t.Fatal(err)
				}
			}
			if tc.name == "second trigger" {
				if err := m.RegisterTrigger(Trigger{Name: "ObserveAgain", Object: "Account", Timing: "before", Operation: "insert",
					APIVersion: api, Program: compileHeapSelector(t, "System.debug(Limits.getHeapSize());")}); err != nil {
					t.Fatal(err)
				}
			}
			result, err := m.ExecuteTestInClass(compileHeapSelector(t, "check();"), entry.Name)
			if err != nil {
				t.Fatal(err)
			}
			var got []int
			for _, s := range result.Debug {
				n, err := strconv.Atoi(s)
				if err != nil {
					t.Fatal(err)
				}
				got = append(got, n-savedTestEntrySize-1)
			}
			if !slices.Equal(got, tc.want) {
				t.Fatalf("trigger readings %v, want %v", got, tc.want)
			}
		})
	}
}

// Distinct calls can return the same number. Neither the numeric result
// nor the saved entry's bounded overwrite counter identifies an allocation.
func TestHeapTriggerReadingIdentity(t *testing.T) {
	m := New(nil)
	m.SetTraceEnabled(false)
	m.EnableTestContext()
	m.SetLimitMode(LimitModeStrict)
	m.testExecutionEntry = &testExecutionEntry{heapClass: "Entry", depth: 1, heapBase: savedTestEntrySize}
	m.callStack = []callFrame{{APIVersion: "66.0"}, {APIVersion: "66.0"}}
	m.currentMethod = Method{APIVersion: "66.0", IsStatic: true}
	m.dmlEntryKind = dmlEntryStatement
	tr := Trigger{Object: "Account", Timing: "before", Operation: "update", APIVersion: "66.0"}
	m.heapLoops.trigger = m.listTriggerHeap(tr, 13, "List<Account>")
	if m.heapLoops.trigger == nil {
		t.Fatal("missing activation")
	}
	m.currentTrigger = true
	m.triggerGlobals = m.Globals
	m.limits.heapSampleCount = maxTrackedHeapSamples + 1
	first, _ := m.limitValue("getHeapSize")
	second, _ := m.limitValue("getHeapSize")
	if !first.Equal(second) || first.Int != savedTestEntrySize+162+13*56 {
		t.Fatalf("two identical heaps gave %d and %d", first.Int, second.Int)
	}
	m.Globals["reading"] = first
	m.Globals["history"] = List(first, second)
	if got, want := m.sampleHeapSize(), int(first.Int)+4+2*4+2*8; got != want {
		t.Fatalf("shared reading and independent equal reading = %d, want %d", got, want)
	}
}

func TestHeapTriggerLimitAndUnwind(t *testing.T) {
	const api = "67.0"
	for _, tc := range []struct {
		name, body string
		limit      bool
	}{
		{"at limit", "Trigger.new[0].Description='x'.repeat(30000);", false},
		{"over limit", "Trigger.new[0].Description='x'.repeat(30001);", true},
		{"exception", "Trigger.new[0].Description='x'; throw new IllegalArgumentException('stop');", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := New(nil)
			m.SetTraceEnabled(false)
			org := testDataOrg()
			m.SetOrg(&org)
			m.EnableTestContext()
			m.SetLimitMode(LimitModeStrict)
			// Keep the boundary at exactly 30,000 bytes. The original
			// one-byte Name is still held when Description is assigned.
			m.testExecutionEntry = &testExecutionEntry{heapClass: "Entry", className: "Entry", depth: 1, heapBase: nativeHeapThreshold - 143 - len("a") - 15 - 30000}
			m.callStack = []callFrame{{APIVersion: api}, {APIVersion: api}}
			m.currentMethod = Method{ClassName: "Saver", APIVersion: api, IsStatic: true}
			m.dmlEntryKind = dmlEntryStatement
			if err := m.RegisterTrigger(Trigger{Name: "Change", Object: "Account", Timing: "before", Operation: "insert", APIVersion: api, Program: compileHeapSelector(t, tc.body)}); err != nil {
				t.Fatal(err)
			}
			rows := []storage.Record{{Object: "Account", Fields: map[string]storage.Value{"Name": storage.StringValue("a")}}}
			before := m.currentHeapSize()
			_, _, err := m.runTriggersByObject("before", "insert", rows, nil, 0, false, "List<Account>", &Result{})
			if tc.limit {
				fault, ok := err.(*RuntimeError)
				if !ok || fault.Type != "System.LimitException" || m.limits.HeapSize != nativeHeapThreshold+1 {
					t.Fatalf("heap %d, error %v", m.limits.HeapSize, err)
				}
			} else if tc.name == "exception" {
				if err == nil || !strings.Contains(err.Error(), "stop") {
					t.Fatalf("expected trigger exception, got %v", err)
				}
			} else if err != nil {
				t.Fatal(err)
			}
			if m.heapLoops.trigger != nil || m.currentTrigger || m.currentHeapSize() != before {
				t.Fatal("trigger heap escaped its activation")
			}
		})
	}
}

func TestHeapAnonymousPendingString(t *testing.T) {
	m := New(nil)
	m.SetTraceEnabled(false)
	m.SetLimitMode(LimitModeStrict)
	result, err := m.Execute(compileHeapSelector(t, `
		System.debug('before=' + Limits.getHeapSize());
		System.debug('live=' + Limits.getHeapSize());
	`))
	if err != nil || len(result.Debug) != 2 {
		t.Fatalf("anonymous reads %v, error %v", result.Debug, err)
	}
	before, firstErr := strconv.Atoi(strings.TrimPrefix(result.Debug[0], "before="))
	live, lastErr := strconv.Atoi(strings.TrimPrefix(result.Debug[1], "live="))
	if firstErr != nil || lastErr != nil || before-live != len("before=")-len("live=") {
		t.Fatalf("expected the pending labels to differ by two bytes, got %v", result.Debug)
	}
}

func TestHeapTriggerAnonymousOperand(t *testing.T) {
	const api = "62.0"
	m := New(nil)
	m.SetTraceEnabled(false)
	m.SetLimitMode(LimitModeStrict)
	m.anonymousEntry, m.anonymousHeap.api = true, api
	m.currentMethod = Method{APIVersion: api, IsStatic: true}
	m.callStack = []callFrame{{APIVersion: api}}
	m.scopeStack = []map[string]Value{{"output": String("")}}
	m.triggerDepth, m.dmlEntryKind = 1, dmlEntryStatement
	m.anonymousHeap.bytes = anonymousEntrySize
	m.currentMethod.ClassName = "Saver"
	tr := Trigger{Operation: "insert", Timing: "before", Object: "Account", APIVersion: api}
	base := m.sampleHeapSize()
	for _, n := range []int{0, 17, 4096} {
		if n != 0 {
			m.heapPending = []heapDepartedValue{{value: String(strings.Repeat("x", n))}}
		}
		held := m.sampleHeapSize() - base
		m.heapLoops.trigger = m.listTriggerHeap(tr, 1, "List<Account>")
		if m.heapLoops.trigger == nil {
			t.Fatal("missing anonymous activation")
		}
		m.currentTrigger = true
		m.startTriggerHeap(m.heapLoops.trigger, m.Globals)
		checked, sampled := m.heapOverhead()-anonymousEntrySize, m.sampleHeapSize()-anonymousEntrySize
		if held != n || checked != 140 || sampled != 140 {
			t.Fatalf("operand %d: held %d, checked %d, sampled %d", n, held, checked, sampled)
		}
		m.heapLoops.trigger, m.currentTrigger = nil, false
	}
}

// These are the activation charges alone, before the user statics and
// relative to the transaction. Suspended frame counts and versions
// affect the caller's reading, never the trigger's per-row charge.
func TestHeapTriggerCallerPrices(t *testing.T) {
	const api = "62.0"
	for _, tc := range []struct {
		name, operation, timing string
		want                    int
	}{
		{"direct", "insert", "before", 148},
		{"database", "insert", "after", 176},
		{"partial", "insert", "before", 148},
		{"delete", "delete", "before", 176},
		{"undelete", "undelete", "after", 176},
		{"relay", "insert", "before", 143},
		{"instance", "insert", "before", 149},
		{"queue", "insert", "before", 159},
		{"batch", "insert", "before", 206},
		{"other batch scope", "insert", "before", 206},
		{"different user", "insert", "before", 0},
		{"other database operation", "update", "before", 0},
		{"other instance operation", "update", "before", 224},
		{"different relay API", "insert", "before", 143},
		{"different trigger API", "insert", "before", 148},
		{"remapped trigger API", "insert", "before", 0},
		{"different caller API", "insert", "before", 148},
		{"remapped caller API", "insert", "before", 0},
		{"third helper", "insert", "before", 143},
		{"future", "insert", "before", 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := New(nil)
			m.SetTraceEnabled(false)
			m.EnableTestContext()
			m.SetLimitMode(LimitModeStrict)
			m.testExecutionEntry = &testExecutionEntry{className: "Entry", heapClass: "Entry", depth: 1, heapBase: savedTestEntrySize}
			m.callStack = []callFrame{{APIVersion: api}}
			m.currentMethod = Method{ClassName: "Entry", APIVersion: api, IsStatic: true}
			m.triggerDepth, m.dmlEntryKind = 1, dmlEntryStatement
			tr := Trigger{Operation: tc.operation, Timing: tc.timing, Object: "Account", APIVersion: api}
			push := func() {
				m.scopeStack = append(m.scopeStack, m.Globals)
				m.Globals = make(map[string]Value)
				m.callStack = append(m.callStack, callFrame{APIVersion: api})
				m.currentMethod.ClassName = "Saver"
			}
			switch tc.name {
			case "database", "other database operation":
				m.dmlEntryKind = dmlEntryDatabase
			case "partial":
				m.dmlEntryKind = dmlEntryDatabasePartial
			case "instance", "other instance operation":
				push()
				m.currentMethod.IsStatic = false
				m.Globals["this"] = Object("Saver")
				m.testExecutionEntry.heapInstanceCalled = true
			case "relay", "different relay API", "third helper":
				push()
				push()
				if tc.name == "different relay API" {
					m.callStack[1].APIVersion = "63.0"
				}
				if tc.name == "third helper" {
					push()
				}
			case "different user":
				m.testContext.RunAsDepth = 1
				m.permRunnerUserID = "other"
			case "different trigger API":
				tr.APIVersion = "67.0"
			case "remapped trigger API":
				tr.SavedAPIVersion = "61.0"
			case "different caller API":
				m.currentMethod.APIVersion, m.callStack[0].APIVersion = "67.0", "67.0"
			case "remapped caller API":
				m.currentMethod.SavedAPIVersion = "61.0"
			case "future":
				m.currentAsyncKind = "Future"
			case "queue", "batch", "other batch scope":
				m.testExecutionEntry.asyncHeap = &savedAsyncHeap{depth: 1}
				m.currentAsyncKind = "Queueable"
				if tc.name != "queue" {
					m.currentAsyncKind = "BatchApex"
					m.savedBatch.scope = List(Int(1))
					if tc.name == "other batch scope" {
						m.savedBatch.scope = List(Int(1), Int(2))
					}
				}
			}
			h := m.listTriggerHeap(tr, 1, "List<Account>")
			if tc.want == 0 && h != nil || tc.want != 0 && (h == nil || -h.discount != tc.want) {
				t.Fatalf("activation %+v, want %d bytes (zero means legacy walk)", h, tc.want)
			}
		})
	}
}

// These programs check the VM's allocation and alias contracts. Only the
// pressure outcome and the typed stores have corresponding native rows.
func TestHeapTriggerMutations(t *testing.T) {
	defer SetHeapFullWalkVerification(true, false)()
	const api = "67.0"
	const insert = "insert new List<Account>{new Account(Name='a')};"
	const update = "List<Account> rows=new List<Account>{new Account(Name='a')}; insert rows; update rows;"
	const start = savedTestEntrySize + 1 + 5 + 143
	run := func(t *testing.T, save, op, body string) ([]int, error) {
		t.Helper()
		m := New(nil)
		m.SetTraceEnabled(false)
		org := queryNumericMutationTestOrg()
		m.SetOrg(&org)
		m.EnableTestContext()
		m.SetLimitMode(LimitModeStrict)
		method := func(src string) Method {
			return Method{IsStatic: true, Access: "public", APIVersion: api, ReturnType: "void", Program: compileHeapSelector(t, src)}
		}
		entry := Class{Name: "SaveTest", APIVersion: api, IsTest: true, Methods: map[string]Method{"check": method(save)}}
		entry.SetSavedHeapLineBytes(1)
		if err := m.RegisterClass(entry); err != nil {
			t.Fatal(err)
		}
		inspect := method("System.debug(Limits.getHeapSize());")
		inspect.Params = []Param{{Name: "notes", Type: "List<String>"}}
		if err := m.RegisterClass(Class{Name: "AccountCache", Access: "public", APIVersion: api,
			StaticFields: map[string]Field{"held": {Name: "held", Type: "List<Account>", Static: true, Access: "public", Value: Null}},
			Methods:      map[string]Method{"inspect": inspect},
		}); err != nil {
			t.Fatal(err)
		}
		tr := Trigger{Name: "Observe", Object: "Account", Timing: "before", Operation: op, APIVersion: api, Program: compileHeapSelector(t, body)}
		if strings.Contains(body, "fill();") {
			fill := method("Trigger.new[0].Description='y'.repeat(30001);")
			fill.Name, fill.ClassName, fill.SourceContextBound = "Observe.fill", tr.Name, true
			tr.LocalMethods = map[string]Method{TriggerMethodKey("fill", 0): fill}
		}
		if err := m.RegisterTrigger(tr); err != nil {
			t.Fatal(err)
		}
		result, err := m.ExecuteTestInClass(compileHeapSelector(t, "check();"), entry.Name)
		var readings []int
		for _, line := range result.Debug {
			n, parseErr := strconv.Atoi(line)
			if parseErr != nil {
				t.Fatal(parseErr)
			}
			readings = append(readings, n)
		}
		return readings, err
	}
	read := func(t *testing.T, save, op, body string, count int) []int {
		t.Helper()
		got, err := run(t, save, op, body)
		if err != nil || len(got) != count {
			t.Fatalf("got %v, error %v, want %d readings", got, err, count)
		}
		return got
	}
	t.Run("clear", func(t *testing.T) {
		got := read(t, insert, "insert", `
			Account a=Trigger.new[0];
			a.Description='x'.repeat(30001);
			a.clear();
			a.Name='a';
			System.debug(Limits.getHeapSize());
		`, 1)
		if got[0] != start+9 {
			t.Fatalf("after clear = %d, want %d", got[0], start+9)
		}
	})
	t.Run("local method", func(t *testing.T) {
		for _, prefix := range []string{"", "Trigger.new[0].Description='x';"} {
			got := read(t, insert, "insert", prefix+"fill(); System.debug(Limits.getHeapSize());", 1)
			if got[0] != start+30016 {
				t.Fatalf("after fill = %d, want %d", got[0], start+30016)
			}
		}
	})
	t.Run("shared handler argument", func(t *testing.T) {
		got := read(t, insert, "insert", `
			List<String> notes=new List<String>{'x'.repeat(30001)};
			AccountCache.inspect(notes);
		`, 1)
		if got[0] != start+5+30009 {
			t.Fatalf("handler = %d, want %d", got[0], start+5+30009)
		}
	})
	t.Run("retained after exception", func(t *testing.T) {
		got := read(t, "try {"+insert+`} catch (DmlException e) {}
			AccountCache.held[0].Description='x';
			System.debug(Limits.getHeapSize());
			AccountCache.held[0].Description='y'.repeat(30001);
			System.debug(Limits.getHeapSize());`, "insert", `
			AccountCache.held=Trigger.new;
			throw new IllegalArgumentException('stop');
		`, 2)
		if got[1]-got[0] != 30000 {
			t.Fatalf("retained readings %v, want growth of 30000", got)
		}
	})
	t.Run("first overwrite through newMap", func(t *testing.T) {
		got := read(t, update, "update", `
			System.debug(Limits.getHeapSize());
			Trigger.newMap.get(Trigger.new[0].Id).Name += 'b';
			System.debug(Limits.getHeapSize());
			Trigger.new[0].Name = 'c';
			System.debug(Limits.getHeapSize());
		`, 3)
		if got[1]-got[0] != 10 || got[2]-got[0] != 9 {
			t.Fatalf("readings %v, want one Name slot with two bytes then one", got)
		}
	})
	t.Run("dynamic field and map", func(t *testing.T) {
		measure := func(n int) []int {
			return read(t, update, "update", fmt.Sprintf(`
				Account a=Trigger.new[0];
				a.Description='x';
				a.NumberOfEmployees=7;
				a.AnnualRevenue=123.45;
				a.put('Description','y'.repeat(%d));
				System.debug(Limits.getHeapSize());
				Trigger.newMap.put(a.Id,new Account(Description='z'.repeat(%d)));
				System.debug(Limits.getHeapSize());
			`, n, n), 2)
		}
		short, long := measure(1), measure(30001)
		if long[0]-short[0] != 30000 || long[1]-short[1] != 60000 {
			t.Fatalf("short %v, long %v, want deltas 30000 and 60000", short, long)
		}
	})
	t.Run("update pressure", func(t *testing.T) {
		// NATIVE trigger_heap_calls_writes/org.tsv:514-529. The full
		// program uses separate locals instead of a list.
		const save = `
			List<Account> rows=new List<Account>();
			for(Integer i=0;i<200;i++) rows.add(new Account(Name='row '+i,Description=String.valueOf(1000+i).repeat(25)));
			insert rows;
			update rows;`
		got, err := run(t, save, "update", `
			List<String> held=new List<String>();
			for(Integer i=0;i<10;i++) held.add(String.valueOf(i).repeat(5000000));
			held.add('k'.repeat(2400000));
			System.debug(Limits.getHeapSize());
		`)
		if err == nil || !strings.Contains(err.Error(), "Apex heap size too large") || len(got) != 0 {
			t.Fatalf("readings %v, error %v, want a heap limit before the sample", got, err)
		}
	})
}

func TestHeapBooleanFirstReadBeforeSave(t *testing.T) {
	for _, saved := range []bool{false, true} {
		m := New(nil)
		m.SetTraceEnabled(false)
		org := testDataOrg()
		m.SetOrg(&org)
		m.SetLimitMode(LimitModeStrict)
		method := func(body string) Method {
			return Method{IsStatic: true, Access: "public", APIVersion: "67.0", ReturnType: "void", Program: compileHeapSelector(t, body)}
		}
		if err := m.RegisterClass(Class{Name: "Flags", APIVersion: "67.0", Access: "public",
			StaticFields: map[string]Field{
				"ready": {Name: "ready", Type: "Boolean", Access: "public", Static: true, Value: Bool(true)},
				"rows":  {Name: "rows", Type: "List<Account>", Access: "public", Static: true, Value: Null},
			},
			StaticInitializers: []Method{method("rows=new List<Account>();")},
		}); err != nil {
			t.Fatal(err)
		}
		const body = `
			System.debug(Limits.getHeapSize());
			Integer n=Flags.rows.size();
			System.debug(Limits.getHeapSize());
			insert new List<Account>{new Account(Name='a')};`
		if err := m.RegisterTrigger(Trigger{Name: "EmptyAccount", Object: "Account", Operation: "insert", Timing: "before", APIVersion: "67.0"}); err != nil {
			t.Fatal(err)
		}
		var result Result
		var err error
		if saved {
			m.EnableTestContext()
			entry := Class{Name: "FlagsTest", IsTest: true, APIVersion: "67.0", Methods: map[string]Method{"check": method(body)}}
			entry.SetSavedHeapLineBytes(1)
			if err := m.RegisterClass(entry); err != nil {
				t.Fatal(err)
			}
			result, err = m.ExecuteTestInClass(compileHeapSelector(t, "check();"), entry.Name)
		} else {
			result, err = m.Execute(compileHeapSelector(t, body))
		}
		if err != nil || len(result.Debug) != 2 {
			t.Fatalf("saved %t, readings %v, error %v", saved, result.Debug, err)
		}
		first, err1 := strconv.Atoi(result.Debug[0])
		last, err2 := strconv.Atoi(result.Debug[1])
		if err1 != nil || err2 != nil || last-first != 4+8+5 {
			t.Fatalf("saved %t, readings %v, want an empty list, an Integer and a cold Boolean", saved, result.Debug)
		}
	}
}

// These programs exercise the VM's identity and liveness contracts. The
// captures do not measure the extra aliases or the intermediate payload.
func TestHeapTriggerAcrossActivations(t *testing.T) {
	defer SetHeapFullWalkVerification(true, false)()
	const save = "insert new List<Account>{new Account(Name='a',Description='z'.repeat(30000))};"
	const bulk = `
		List<Account> rows=new List<Account>();
		for(Integer i=0;i<200;i++)
			rows.add(new Account(Name='a',Description=String.valueOf(1000+i).repeat(25)));
		insert rows;`
	run := func(t *testing.T, api, body, before, after, child string) ([]int, error) {
		t.Helper()
		compile := func(source string) ir.Program {
			t.Helper()
			p, err := CompileAnonymousWithOptions(source, CompileOptions{APIVersion: api})
			if err != nil {
				t.Fatal(err)
			}
			return p
		}
		m := New(nil)
		m.SetTraceEnabled(false)
		org := testDataOrg()
		org.Objects["Contact"] = storage.ObjectState{
			Definition: storage.ObjectDefinition{APIName: "Contact", KeyPrefix: "003", Fields: map[string]storage.Field{
				"LastName": {APIName: "LastName", Type: storage.FieldString},
			}},
			Records: make(map[storage.ID]storage.Record),
		}
		m.SetOrg(&org)
		m.EnableTestContext()
		m.SetLimitMode(LimitModeStrict)
		entry := Class{Name: "SaveTest", IsTest: true, APIVersion: api, Methods: map[string]Method{
			"check": {IsStatic: true, Access: "public", APIVersion: api, ReturnType: "void", Program: compile(body)},
		}}
		entry.SetSavedHeapLineBytes(1)
		if err := m.RegisterClass(entry); err != nil {
			t.Fatal(err)
		}
		if err := m.RegisterClass(Class{Name: "Bridge", Access: "public", APIVersion: api, StaticFields: map[string]Field{
			"pending":  {Name: "pending", Type: "Account", Static: true, Access: "public", Value: Null},
			"held":     {Name: "held", Type: "List<Account>", Static: true, Access: "public", Value: Null},
			"readings": {Name: "readings", Type: "List<Integer>", Static: true, Access: "public", Value: Null},
		}}); err != nil {
			t.Fatal(err)
		}
		for _, tr := range []struct{ object, timing, source string }{
			{"Account", "before", before}, {"Account", "after", after}, {"Contact", "before", child},
		} {
			if tr.source == "" {
				continue
			}
			if err := m.RegisterTrigger(Trigger{Name: "Observe" + tr.object, Object: tr.object, Operation: "insert",
				Timing: tr.timing, APIVersion: api, Program: compile(tr.source)}); err != nil {
				t.Fatal(err)
			}
		}
		result, err := m.ExecuteTestInClass(compile("check();"), entry.Name)
		var readings []int
		for _, line := range result.Debug {
			n, parseErr := strconv.Atoi(line)
			if parseErr != nil {
				t.Fatal(parseErr)
			}
			readings = append(readings, n)
		}
		return readings, err
	}
	t.Run("mixed insert runs keep the ordinary heap", func(t *testing.T) {
		measure := func(n int) []int {
			body := fmt.Sprintf(`insert new List<SObject>{
				new Account(Name='a',Description='x'.repeat(%d)),
				new Contact(LastName='child'),
				new Account(Name='b',Description='y'.repeat(%d))};`, n, n)
			got, err := run(t, "62.0", body, "System.debug(Limits.getHeapSize());", "", "")
			if err != nil || len(got) != 2 {
				t.Fatalf("mixed insert readings %v, error %v", got, err)
			}
			return got
		}
		short, long := measure(1), measure(101)
		for i := range short {
			if long[i]-short[i] != 100 {
				t.Fatalf("run %d dropped the original text: %v to %v", i, short, long)
			}
		}
	})
	t.Run("write through scalar insert", func(t *testing.T) {
		got, err := run(t, "62.0", save, `
			Bridge.pending=Trigger.new[0];
			System.debug(Limits.getHeapSize());
			insert new Contact(LastName='child');
			System.debug(Limits.getHeapSize());
			Trigger.new[0].Description='yy';
			System.debug(Limits.getHeapSize());
		`, "", "Account a=Bridge.pending; a.Description='x';")
		if err != nil || len(got) != 3 || got[1]-got[0] != 16 || got[2]-got[0] != 17 {
			t.Fatalf("readings %v, error %v, want growth of 16 then 17", got, err)
		}
	})
	t.Run("alias before static list", func(t *testing.T) {
		got, err := run(t, "62.0", save+`
			System.debug(Limits.getHeapSize());
			Account alias=Bridge.held[0];
			System.debug(Limits.getHeapSize());
			alias=null;
			System.debug(Limits.getHeapSize());
			alias=Bridge.held[0];
			Bridge.held=null;
			System.debug(Limits.getHeapSize());
		`, "Bridge.held=Trigger.new;", "", "")
		if err != nil || len(got) != 4 || got[1] != got[0] || got[2] != got[0] || got[3]-got[0] < 30000 {
			t.Fatalf("readings %v, error %v, want original fields only after dropping the list", got, err)
		}
	})
	t.Run("first read of later activation", func(t *testing.T) {
		got, err := run(t, "62.0", "Bridge.readings=new List<Integer>();"+save,
			"Bridge.readings.add(Limits.getHeapSize());", `
			Integer previous=Bridge.readings[0];
			System.debug(Limits.getHeapSize());
			System.debug(Limits.getHeapSize());
			Bridge.readings.add(previous);
			System.debug(Limits.getHeapSize());
		`, "")
		const first = savedTestEntrySize + 1 + 5 + 171 + 16
		if err != nil || !slices.Equal(got, []int{first, first, first + 4}) {
			t.Fatalf("readings %v, error %v, want one shared Integer from the start", got, err)
		}
	})
	t.Run("frame before API step", func(t *testing.T) {
		got, err := run(t, "66.0", "insert new List<Account>{new Account(Name='a')};",
			"System.debug(Limits.getHeapSize());", "", "")
		if err != nil || !slices.Equal(got, []int{323}) {
			t.Fatalf("readings %v, error %v, want 323", got, err)
		}
	})
	t.Run("history per row", func(t *testing.T) {
		got, err := run(t, "67.0", bulk, `
			List<Integer> history=new List<Integer>();
			for(Account a:Trigger.new) history.add(Limits.getHeapSize());
			System.debug(history.size());
			System.debug(history[199]-history[0]);
		`, "", "")
		if err != nil || !slices.Equal(got, []int{200, 199 * 12}) {
			t.Fatalf("history %v, error %v, want twelve bytes per append", got, err)
		}
	})
	t.Run("insert pressure", func(t *testing.T) {
		for _, tail := range []int{2404000, 2407000} {
			got, err := run(t, "62.0", bulk, fmt.Sprintf(`
				List<String> parts=new List<String>();
				for(Integer i=0;i<10;i++) parts.add(String.valueOf(i).repeat(5000000));
				parts.add('k'.repeat(%d));
				System.debug(Limits.getHeapSize());
			`, tail), "", "")
			if tail == 2404000 {
				// Saved transaction, activation, loop slot, list and eleven slots.
				const reading = 52404000 + 175 + 1740 + 4 + 4 + 11*4
				if err != nil || !slices.Equal(got, []int{reading}) {
					t.Fatalf("readings %v, error %v, want %d before adding the 20200 original bytes", got, err, reading)
				}
			} else if err == nil || !strings.Contains(err.Error(), "Apex heap size too large") || len(got) != 0 {
				t.Fatalf("readings %v, error %v, want a limit before the sample", got, err)
			}
		}
	})
}

func TestHeapBooleanLiteralLoad(t *testing.T) {
	for _, tc := range []struct {
		name, access              string
		list, unused, final, warm bool
		want                      int
	}{
		{"store with unused list", "Cache.enabled=false;", true, true, false, false, 9},
		{"store", "Cache.enabled=false;", true, false, false, false, 9},
		{"literal alone", "Cache.enabled=false;", false, false, false, false, 5},
		{"read", "Boolean flag=Cache.enabled;", false, false, false, false, 10},
		{"method", "Cache.touch();", false, false, false, false, 5},
		{"final", "Cache.touch();", false, false, true, false, 0},
		{"warm", "Cache.touch();", false, false, false, true, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := New(nil)
			m.SetTraceEnabled(false)
			org := testDataOrg()
			m.SetOrg(&org)
			m.EnableTestContext()
			m.SetLimitMode(LimitModeStrict)
			method := func(body string) Method {
				return Method{IsStatic: true, Access: "public", APIVersion: "67.0", ReturnType: "void", Program: compileHeapSelector(t, body)}
			}
			flag := Field{Name: "enabled", Type: "Boolean", Access: "public", Static: true, Value: Bool(true)}
			if tc.final {
				flag.Modifiers = []string{"final"}
			}
			cache := Class{Name: "Cache", Access: "public", APIVersion: "67.0", StaticFields: map[string]Field{"enabled": flag}, Methods: map[string]Method{"touch": method("return;")}}
			if tc.list {
				cache.StaticFields["records"] = Field{Name: "records", Type: "List<Account>", Static: true, Value: Null}
				cache.StaticInitializers = []Method{method("records=new List<Account>();")}
			}
			if tc.unused {
				cache.StaticFields["unused"] = Field{Name: "unused", Type: "List<Integer>", Static: true, Value: Null}
			}
			if err := m.RegisterClass(cache); err != nil {
				t.Fatal(err)
			}
			if err := m.RegisterTrigger(Trigger{Name: "EmptySave", Object: "Account", Operation: "insert", Timing: "before", APIVersion: "67.0"}); err != nil {
				t.Fatal(err)
			}
			prefix := ""
			if tc.warm {
				prefix = "Cache.touch();"
			}
			entry := Class{Name: "SaveTest", IsTest: true, APIVersion: "67.0", Methods: map[string]Method{
				"check": method(prefix + "System.debug(Limits.getHeapSize());" + tc.access + `
					System.debug(Limits.getHeapSize());
					Cache.touch();
					System.debug(Limits.getHeapSize());
					insert new List<Account>{new Account(Name='a')};`),
			}}
			entry.SetSavedHeapLineBytes(1)
			if err := m.RegisterClass(entry); err != nil {
				t.Fatal(err)
			}
			result, err := m.ExecuteTestInClass(compileHeapSelector(t, "check();"), entry.Name)
			if err != nil || len(result.Debug) != 3 {
				t.Fatalf("readings %v, error %v", result.Debug, err)
			}
			first, e1 := strconv.Atoi(result.Debug[0])
			last, e2 := strconv.Atoi(result.Debug[1])
			if e1 != nil || e2 != nil || last-first != tc.want || result.Debug[1] != result.Debug[2] {
				t.Fatalf("readings %v, want one increase of %d", result.Debug, tc.want)
			}
		})
	}
}

func TestHeapBooleanLiteralInTrigger(t *testing.T) {
	for _, save := range []string{"insert new Account(Name='a');", "insert new List<Account>{new Account(Name='a')};"} {
		m := New(nil)
		m.SetTraceEnabled(false)
		org := testDataOrg()
		m.SetOrg(&org)
		m.EnableTestContext()
		m.SetLimitMode(LimitModeStrict)
		entry := Class{Name: "SaveTest", IsTest: true, APIVersion: "67.0", Methods: map[string]Method{
			"check": {IsStatic: true, Access: "public", APIVersion: "67.0", ReturnType: "void", Program: compileHeapSelector(t, save)},
		}}
		entry.SetSavedHeapLineBytes(1)
		if err := m.RegisterClass(entry); err != nil {
			t.Fatal(err)
		}
		if err := m.RegisterClass(Class{Name: "Flags", Access: "public", APIVersion: "67.0", StaticFields: map[string]Field{
			"ready": {Name: "ready", Type: "Boolean", Static: true, Access: "public", Value: Bool(false)},
		}}); err != nil {
			t.Fatal(err)
		}
		if err := m.RegisterTrigger(Trigger{Name: "UseFlag", Object: "Account", Timing: "before", Operation: "insert", APIVersion: "67.0",
			Program: compileHeapSelector(t, `
				System.debug(Limits.getHeapSize());
				Flags.ready=true;
				System.debug(Limits.getHeapSize());
			`)}); err != nil {
			t.Fatal(err)
		}
		result, err := m.ExecuteTestInClass(compileHeapSelector(t, "check();"), entry.Name)
		if err != nil || len(result.Debug) != 2 {
			t.Fatalf("%s: readings %v, error %v", save, result.Debug, err)
		}
		first, e1 := strconv.Atoi(result.Debug[0])
		last, e2 := strconv.Atoi(result.Debug[1])
		if e1 != nil || e2 != nil || last-first != 5 {
			t.Fatalf("%s: readings %v, want five bytes", save, result.Debug)
		}
	}
}

func TestHeapTriggerReadingAccount(t *testing.T) {
	defer SetHeapFullWalkVerification(true, false)()
	m := New(nil)
	m.SetTraceEnabled(false)
	m.SetLimitMode(LimitModeStrict)
	m.currentTrigger, m.heapWindow = true, true
	m.currentMethod = Method{APIVersion: "62.0"}
	rows := make([]storage.Record, 200)
	for i := range rows {
		rows[i] = storage.Record{Object: "Account", Fields: map[string]storage.Value{"Name": storage.StringValue(fmt.Sprintf("a%d", i))}}
	}
	m.Globals = triggerContext(Trigger{Object: "Account", Operation: "insert", Timing: "before"}, rows, nil)
	m.triggerGlobals = m.Globals
	h := &triggerHeap{discount: -1735}
	m.heapLoops.trigger = h
	m.startTriggerHeap(h, m.Globals)
	m.Globals["history"] = List()
	first, _ := m.limitValue("getHeapSize")
	m.Globals["history"] = List(first, first)
	m.Globals["previous"] = first
	before, _ := m.limitValue("getHeapSize")
	a := m.heapAccount
	if a == nil || a.records || m.hb.probeWalks || before.Int != first.Int+16 {
		t.Fatalf("no incremental sample or wrong shared charge: %d to %d", first.Int, before.Int)
	}
	for _, row := range m.Globals["Trigger.new"].Coll.GetList() {
		m.Globals["alias"] = row
		got, _ := m.limitValue("getHeapSize")
		if got.Int != before.Int || m.heapAccount != a || m.hb.probeWalks {
			t.Fatalf("lost the account or changed the reading: %d to %d", before.Int, got.Int)
		}
	}
	// The same account must price the original Name until its first
	// write, and must never add either replacement a second time.
	row := m.Globals["Trigger.new"].Coll.GetList()[0]
	for _, name := range []string{"x", "yy"} {
		m.setExplicitSObjectFieldValue(&row, "Name", String(name))
		want := int(before.Int) + 4 + len("Name") + len(name)
		if got := m.sampleHeapSize(); got != want || m.heapAccount != a {
			t.Fatalf("after overwrite: heap %d, want %d in the original account", got, want)
		}
		if got := m.triggerHeapForLimit(h); got != want+688 {
			t.Fatalf("limit charge %d, want %d plus the 199 untouched names", got, want)
		}
	}
}

// The discount only contains fields priced at entry. Recalculation writes
// the same field through both the list and the single-record APIs.
func TestHeapTriggerOriginalFieldWrites(t *testing.T) {
	m := New(nil)
	m.SetTraceEnabled(false)
	org := testDataOrg()
	account := org.Objects["Account"]
	account.Definition.Fields["Echo__c"] = storage.Field{APIName: "Echo__c", Type: storage.FieldCalculated, DisplayType: "STRING", Formula: "Name"}
	org.Objects["Account"] = account
	m.SetOrg(&org)
	m.SetLimitMode(LimitModeStrict)
	rows := []storage.Record{{Object: "Account", Fields: map[string]storage.Value{
		"Name": storage.StringValue("a"), "Echo__c": storage.StringValue("previous"),
	}}}
	frame := triggerContext(Trigger{Object: "Account", Timing: "before", Operation: "update"}, rows, nil)
	list := frame["Trigger.new"]
	row := list.Coll.GetList()[0]
	row.Fields["Description"] = String("default")
	markDefaultedSObjectField(&row, "Description")
	h := &triggerHeap{}
	m.heapLoops.trigger = h
	m.startTriggerHeap(h, frame)
	m.setExplicitSObjectFieldValue(&row, "Description", String("x"))
	if h.text != len("a")+len("previous") {
		t.Fatalf("default was never discounted, remaining text = %d", h.text)
	}
	if _, err := m.recalculateFormulaList([]Value{list}); err != nil {
		t.Fatal(err)
	}
	if row.Fields["Echo__c"].Text != "a" || h.text != 1 {
		t.Fatalf("recalculated field %v, remaining text = %d", row.Fields["Echo__c"], h.text)
	}
	if result := m.recalculateFormulaSObject(row); !result.Fields["success"].Bool || h.text != 1 {
		t.Fatalf("second recalculation, remaining text = %d", h.text)
	}
}

// Counting the memory of a trigger does not change what a recalculation writes,
// even next to a field of the same name in another namespace.
func TestHeapTriggerRecalculationWritesTheSameFields(t *testing.T) {
	fields := func(counted bool) string {
		m := New(nil)
		m.SetTraceEnabled(false)
		org := testDataOrg()
		account := org.Objects["Account"]
		account.Definition.Fields["pkg__Echo__c"] = storage.Field{APIName: "pkg__Echo__c", Type: storage.FieldCalculated, DisplayType: "STRING", Formula: "Name"}
		account.Definition.Fields["Echo__c"] = storage.Field{APIName: "Echo__c", Type: storage.FieldString}
		org.Objects["Account"] = account
		m.SetOrg(&org)
		m.SetLimitMode(LimitModeStrict)
		frame := triggerContext(Trigger{Object: "Account", Timing: "before", Operation: "update"}, []storage.Record{{Object: "Account", Fields: map[string]storage.Value{
			"Name": storage.StringValue("a"), "Echo__c": storage.StringValue("written"),
		}}}, nil)
		if counted {
			h := &triggerHeap{}
			m.heapLoops.trigger = h
			m.startTriggerHeap(h, frame)
		}
		row := frame["Trigger.new"].Coll.GetList()[0]
		if result := m.recalculateFormulaSObject(row); !result.Fields["success"].Bool {
			t.Fatalf("counted %t: %v", counted, result)
		}
		var out []string
		for name, value := range row.Fields {
			if !isInternalSObjectField(name) {
				out = append(out, name+"="+value.String())
			}
		}
		slices.Sort(out)
		return strings.Join(out, " ")
	}
	if with, without := fields(true), fields(false); with != without {
		t.Errorf("a counted recalculation left %q, another %q", with, without)
	}
}

func TestHeapBooleanLiteralFields(t *testing.T) {
	m := New(nil)
	m.SetTraceEnabled(false)
	m.SetLimitMode(LimitModeStrict)
	class := Class{StaticFields: map[string]Field{
		"early":    {Static: true, Type: "Boolean", InitialValue: Bool(false)},
		"late":     {Static: true, Type: "System.Boolean", InitialValue: Bool(true), InitializerLine: 6},
		"constant": {Static: true, Type: "Boolean", InitialValue: Bool(true), Modifiers: []string{"final"}},
		"property": {Static: true, Type: "Boolean", InitialValue: Bool(true), Property: true},
		"missing":  {Static: true, Type: "Boolean", InitialValue: Null},
		"assigned": {Static: true, Type: "Boolean", InitialValue: Null, Value: Bool(true)},
		"boxed":    {Static: true, Type: "Object", InitialValue: Bool(true)},
	}}
	if got := m.heapStaticInitializationBytes(&class); got != 0 {
		t.Fatalf("before first reading: %d", got)
	}
	m.limits.heapSampleCount = 1
	if got := m.heapStaticInitializationBytes(&class); got != 10 {
		t.Fatalf("two folded Boolean fields: %d, want 10", got)
	}
}

// A statement of a trigger measures the heap only near its limit. Otherwise a
// handler that visits each row costs rows times statements.
func TestHeapTriggerStatementsUseTheBound(t *testing.T) {
	// The bound decides only in the fast mode without the full walk. Set both,
	// so that a run which compares figures still checks this.
	defer SetHeapFullWalkVerification(false, false)()
	defer SetHeapBoundForTest("fast", false, 0)()
	for _, bound := range []bool{true, false} {
		restore := SetBoundTier(bound)
		m := New(nil)
		m.SetTraceEnabled(false)
		org := testDataOrg()
		m.SetOrg(&org)
		m.SetLimitMode(LimitModeStrict)
		m.IgnoreLimitViolations()
		method := func(params []Param, body string) Method {
			return Method{IsStatic: true, Access: "public", APIVersion: "62.0", ReturnType: "void", Params: params, Program: compileHeapSelector(t, body)}
		}
		if err := m.RegisterClass(Class{Name: "Handler", APIVersion: "62.0", Access: "public", Methods: map[string]Method{
			"run": method([]Param{{Name: "rows", Type: "List<Account>"}}, `
				String prefix='abc'; Integer total=0;
				for(Account a:rows) { String name=prefix+a.Name; total+=name.length(); one(a,total); }`),
			"one": method([]Param{{Name: "a", Type: "Account"}, {Name: "n", Type: "Integer"}}, `
				String text='n'+n; a.Description=text; Integer size=text.length();`),
		}}); err != nil {
			t.Fatal(err)
		}
		if err := m.RegisterTrigger(Trigger{Name: "Rows", Object: "Account", Operation: "insert", Timing: "before", APIVersion: "62.0",
			Program: compileHeapSelector(t, "Handler.run(Trigger.new);")}); err != nil {
			t.Fatal(err)
		}
		skips := func() int {
			heapBoundStats.mu.Lock()
			defer heapBoundStats.mu.Unlock()
			return heapBoundStats.events["trigger skipped"]
		}
		before := skips()
		_, err := m.Execute(compileHeapSelector(t, `
			List<Account> rows=new List<Account>();
			for(Integer i=0;i<200;i++) rows.add(new Account(Name='row '+i));
			insert rows;`))
		restore()
		if err != nil {
			t.Fatal(err)
		}
		if skipped := skips() - before; skipped < 200 {
			t.Errorf("bound %t: %d statements went without a measurement, want at least one for each row", bound, skipped)
		}
	}
}

// Values that share a Ref are replaced together after a call. Neither the
// marker of a trigger's rows nor a reading has one, so that a list stays a list.
func TestHeapTriggerMarksHaveNoRef(t *testing.T) {
	for _, bound := range []bool{true, false} {
		restore := SetBoundTier(bound)
		m := New(nil)
		m.SetTraceEnabled(false)
		org := testDataOrg()
		m.SetOrg(&org)
		m.SetLimitMode(LimitModeStrict)
		method := func(params []Param, body string) Method {
			return Method{IsStatic: true, Access: "public", APIVersion: "62.0", ReturnType: "String", Params: params, Program: compileHeapSelector(t, body)}
		}
		if err := m.RegisterClass(Class{Name: "Handler", APIVersion: "62.0", Access: "public",
			StaticFields: map[string]Field{"saved": {Name: "saved", Type: "List<Account>", Access: "public", Static: true, Value: Null}},
			Methods: map[string]Method{
				"run": method([]Param{{Name: "rows", Type: "List<Account>"}}, `
				Account mine=rows[0]; Integer now=Limits.getHeapSize(); Account other=saved[0];
				other.Description='written'; String said=show(mine)+wide(now);
				System.debug(rows.size()); System.debug(now==Limits.getHeapSize()?'same':'other'); return said;`),
				"show": method([]Param{{Name: "a", Type: "SObject"}}, "return (String)a.get('Description');"),
				"wide": method([]Param{{Name: "n", Type: "Long"}}, "n=n+1; return String.valueOf(n);"),
			}}); err != nil {
			t.Fatal(err)
		}
		if err := m.RegisterTrigger(Trigger{Name: "Rows", Object: "Account", Operation: "insert", Timing: "before", APIVersion: "62.0",
			Program: compileHeapSelector(t, `
				Handler.run(Trigger.new);
				for(Object row:Trigger.new) System.debug(row instanceof Account);`)}); err != nil {
			t.Fatal(err)
		}
		result, err := m.Execute(compileHeapSelector(t, `
			Handler.saved=new List<Account>{new Account(Name='a'),new Account(Name='b')};
			insert Handler.saved;`))
		restore()
		if err != nil {
			t.Fatalf("bound %t: %v", bound, err)
		}
		if got := strings.Join(result.Debug, " "); !strings.HasPrefix(got, "2 ") || !strings.HasSuffix(got, " true true") {
			t.Errorf("bound %t: the handler said %q, want the size of its list first and two rows last", bound, got)
		}
	}
}

// NATIVE trigger_heap_calls_writes/org.tsv:690-697. The pending literal
// cancels between the helper and both activations. Only the parameter drops.
func TestHeapTriggerAnonymousInteger(t *testing.T) {
	for _, api := range []string{"50.0", "62.0", "67.0", "68.0"} {
		read := func(arg string, params ...Param) []int {
			t.Helper()
			m := New(nil)
			m.SetTraceEnabled(false)
			m.SetLimitMode(LimitModeStrict)
			org := testDataOrg()
			m.SetOrg(&org)
			body := compileHeapReviewProbe(t, api, `
				Integer start = Limits.getHeapSize();
				System.debug(start);
				List<Account> rows = new List<Account>{new Account(Name='shore')};
				insert rows;
				System.debug(Limits.getHeapSize());
			`)
			if err := m.RegisterClass(Class{Name: "Saver", Access: "public", APIVersion: api, Methods: map[string]Method{
				"save": {Access: "public", IsStatic: true, APIVersion: api, ReturnType: "void", Params: params, Program: body},
			}}); err != nil {
				t.Fatal(err)
			}
			for _, timing := range []string{"before", "after"} {
				if err := m.RegisterTrigger(Trigger{Name: "Observe", Object: "Account", Timing: timing, Operation: "insert",
					APIVersion: api, Program: compileHeapReviewProbe(t, api, "Integer used = Limits.getHeapSize(); System.debug(used);")}); err != nil {
					t.Fatal(err)
				}
			}
			result, err := m.Execute(compileHeapReviewProbe(t, api, "Saver.save("+arg+");"))
			if err != nil {
				t.Fatal(err)
			}
			var sizes []int
			for _, text := range result.Debug {
				n, err := strconv.Atoi(text)
				if err != nil {
					t.Fatal(err)
				}
				sizes = append(sizes, n)
			}
			return sizes
		}
		base := read("")
		got := read("17", Param{Name: "quantity", Type: "Integer"})
		if len(base) != 4 || len(got) != 4 {
			t.Fatalf("%s readings %v, %v", api, base, got)
		}
		for i, want := range []int{16, 8, 8, 16} {
			if got[i]-base[i] != want {
				t.Errorf("%s reading %d grew by %d, want %d", api, i, got[i]-base[i], want)
			}
		}
	}
}
