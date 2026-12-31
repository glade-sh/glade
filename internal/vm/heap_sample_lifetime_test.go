package vm

import (
	"strings"
	"testing"
)

func TestSeparateHeapLiteralChecks(t *testing.T) {
	for _, bound := range []bool{false, true} {
		defer SetBoundTier(bound)()
		for _, literal := range []string{"'" + strings.Repeat("m", 1024) + "'", "'" + strings.Repeat("\\n", 1024) + "'", "'" + strings.Repeat("p", 512) + "' + '" + strings.Repeat("q", 512) + "'"} {
			m := New(nil)
			m.SetTraceEnabled(false)
			m.SetLimitMode(LimitModeStrict)
			caps := defaultLimitCaps()
			caps.HeapSize = 1500
			m.SetLimitCaps(caps)
			_, err := m.Execute(compileHeapReviewProbe(t, "62.0", "String first="+literal+"; String second="+literal+";"))
			if err == nil || !strings.Contains(err.Error(), "Too many heapSize") {
				t.Errorf("bound=%t: %v", bound, err)
			}
		}
	}
}

func TestHeapRelayFirstReadInBranch(t *testing.T) {
	const api = "62.0"
	method := func(source string) Method {
		return Method{IsStatic: true, Access: "public", APIVersion: api, ReturnType: "Integer", Program: compileHeapReviewProbe(t, api, source)}
	}
	read := func(extra string) int {
		observer := Class{Name: "Gauge", Access: "public", APIVersion: api, Methods: map[string]Method{"readNow": method("return Limits.getHeapSize();")}}
		relay := Class{Name: "Bridge", Access: "public", APIVersion: api, Methods: map[string]Method{"run": method("if(true){" + extra + " Gauge.readNow(); } return Gauge.readNow();")}}
		return savedFrameReading(t, api, "Integer n=Bridge.run(); System.debug(n);", observer, relay)
	}
	for _, bound := range []bool{false, true} {
		defer SetBoundTier(bound)()
		if delta := read("String text='sea'.repeat(11);") - read(""); delta != 0 {
			t.Errorf("bound=%t: retained %d", bound, delta)
		}
	}
}

func TestHeapSampleClassCharges(t *testing.T) {
	m := New(nil)
	m.SetTraceEnabled(false)
	m.SetLimitMode(LimitModeStrict)
	m.EnableTestContext()
	m.currentMethod = Method{ClassName: "Reader", APIVersion: "62.0"}
	m.testExecutionEntry = &testExecutionEntry{className: "Reader", heapClass: "Reader", heapBase: 174}
	initial := m.heapRootOverhead(true)
	m.testExecutionEntry.heapSampleExtra = 84
	m.heapSampleFrames = 5
	if n := m.heapRootOverhead(true); n != initial {
		t.Fatalf("statement grew by %d", n-initial)
	}
	if n := m.sampleHeapOverhead(false, nil); n != initial+89 {
		t.Fatalf("sample grew by %d", n-initial)
	}
}

func TestHeapSavedObjectLifetimes(t *testing.T) {
	for _, bound := range []bool{false, true} {
		defer SetBoundTier(bound)()
		for _, tc := range []struct {
			typ, expr  string
			once, held int
		}{
			{"Pattern", "Pattern.compile('[z]+')", 30, 16},
			{"JSONParser", "JSON.createParser('[44]')", 103, 16},
			{"JSONGenerator", "JSON.createGenerator(false)", 154, 16},
			{"Database.DMLOptions", "new Database.DMLOptions()", 369, 32},
			{"LoggingLevel", "LoggingLevel.WARN", 189, 0},
			{"AccessType", "AccessType.READABLE", 100, 0},
			{"System.Location", "Location.newInstance(8,9)", 0, 12},
			{"Savepoint", "Database.setSavepoint()", 0, 16},
		} {
			body := "Integer base=Limits.getHeapSize(); " + tc.typ + " a=" + tc.expr + "; Integer one=Limits.getHeapSize(); a=null; Integer two=Limits.getHeapSize(); a=" + tc.expr + "; Integer three=Limits.getHeapSize(); "
			for expr, want := range map[string]int{"one-base": 8 + tc.once + tc.held, "two-base": 16 + tc.once, "three-two": 8 + tc.held} {
				if got := savedFrameReading(t, "62.0", body+"System.debug("+expr+");"); got != want {
					t.Errorf("%s bound=%t %s: got %d want %d", tc.typ, bound, expr, got, want)
				}
			}
		}
	}
}

func TestSampleScalarCopies(t *testing.T) {
	for _, bound := range []bool{false, true} {
		defer SetBoundTier(bound)()
		for _, tc := range []struct {
			prefix, body string
			want         int
		}{
			// NATIVE async_callback_heap/org.tsv:759-760. The saved read and both copies cost eight bytes each.
			{"Integer n=71;", "Integer m=n; Integer k=m;", 24},
			{"Integer n=71;", "Integer m=n+0; Integer k=71;", 24},
			{"Map<String,Integer> m=new Map<String,Integer>{'nut'=>47};", "Map<String,Integer> c=m.clone();", 20},
			{"Map<String,Integer> m=new Map<String,Integer>{'pear'=>47};", "Map<String,Integer> c=new Map<String,Integer>(m); m.put('pear',47);", 28},
			{"Map<String,Integer> m=new Map<String,Integer>{'pear'=>47};", "List<String> names=new List<String>(m.keySet());", 12},
			{"Account a=new Account(Name='Rain'); insert a;", "Id i=a.Id; Id j=a.Id; Id alias=j; String s=a.Id;", 16},
		} {
			if got := savedQuerySample(t, "62.0", tc.prefix+"Integer opening=Limits.getHeapSize(); "+tc.body+" Integer finish=Limits.getHeapSize(); System.debug(finish-opening);", bound); got != tc.want {
				t.Errorf("bound=%t %s: got %d want %d", bound, tc.body, got, tc.want)
			}
		}
	}
}

func TestSampleQueryPages(t *testing.T) {
	for _, bound := range []bool{false, true} {
		for _, tc := range []struct {
			body string
			want int
		}{
			{"for(Account a:[SELECT Id FROM Account]){System.debug(Limits.getHeapSize()-opening);break;}", 208},
			{"for(List<Account> page:[SELECT Id FROM Account]){} System.debug(Limits.getHeapSize()-opening);", 121},
			{"for(Account a:Database.query('SELECT Id FROM Account')){} System.debug(Limits.getHeapSize()-opening);", 84},
			{"Database.Cursor c=Database.getCursor('SELECT Id FROM Account'); List<SObject> page=c.fetch(0,1); System.debug(Limits.getHeapSize()-opening);", 327},
		} {
			prefix := "insert new List<Account>{new Account(Name='R'), new Account(Name='B')}; Integer opening=Limits.getHeapSize(); "
			if got := savedQuerySample(t, "62.0", prefix+tc.body, bound); got != tc.want {
				t.Errorf("bound=%t %s: got %d want %d", bound, tc.body, got, tc.want)
			}
		}
	}
}

func TestHeapDormantStaticWriteTargets(t *testing.T) {
	const api = "66.0"
	const sample = "Integer now=Limits.getHeapSize(); System.debug(now);"
	base := savedFrameReading(t, api, sample)
	for _, tc := range []struct {
		block string
		want  int
	}{
		{"quota=7;", 8}, {"if(true){quota=7;}", 16}, {"Integer tmp=7;", 16}, {"quota=2+5;", 16},
	} {
		c := Class{Name: "Capacity", Access: "public", APIVersion: api, StaticFields: map[string]Field{
			"quota": {Name: "quota", Static: true, Type: "Integer", InitialValue: Int(8)},
			"spare": {Name: "spare", Static: true, Type: "Integer", InitialValue: Int(9)},
		}, StaticInitializers: []Method{{Line: 3, APIVersion: api, Program: compileHeapReviewProbe(t, api, tc.block)}}}
		if got := savedFrameReading(t, api, sample, c) - base; got != tc.want {
			t.Errorf("%s: got %d want %d", tc.block, got, tc.want)
		}
	}
}

func TestHeapRestoreLiteralField(t *testing.T) {
	fields := map[string]Field{
		"word":    {Name: "word", Type: "String", File: "Labels.cls", InitialValue: String(strings.Clone("oak")), Value: String(strings.Clone("oak"))},
		"other":   {Name: "other", Type: "String", File: "Labels.cls", InitialValue: String("x"), Value: String("oak")},
		"runtime": {Name: "runtime", Type: "String", InitialValue: String("oak"), Value: String("oak")},
	}
	RestoreLiteralText(nil, []Class{{Name: "Labels", StaticFields: fields}}, nil)
	for name, field := range fields {
		if (field.Value.optionalChecked == &literalMarker) != (name == "word") || field.Value.optionalChecked != field.InitialValue.optionalChecked {
			t.Errorf("marker on %s", name)
		}
	}
}

func TestHeapRegisteredEntry(t *testing.T) {
	const api = "62.0"
	for _, unused := range []bool{false, true} {
		m := New(nil)
		m.SetTraceEnabled(false)
		m.SetOrg(strictHeapChildLoopOrg(t))
		m.SetLimitMode(LimitModeStrict)
		m.EnableTestContext()
		c := Class{Name: "Meter", IsTest: true, APIVersion: api}
		c.SetSavedHeapLineBytes(1)
		if unused {
			c.Methods = map[string]Method{"unused": {IsStatic: true, APIVersion: api, ReturnType: "Integer", Program: compileHeapReviewProbe(t, api, "return Limits.getHeapSize();")}}
		}
		if err := m.RegisterClass(c); err != nil {
			t.Fatal(err)
		}
		body := compileHeapReviewProbe(t, api, "insert new Account(Name='Oak'); String q='SELECT Id FROM Account'; Integer b=Limits.getHeapSize(); for(Account a:Database.query(q,AccessLevel.SYSTEM_MODE)){} Integer n=Limits.getHeapSize(); System.debug(n-b);")
		if err := m.RegisterMethod(Method{Name: "Meter.capture", ClassName: c.Name, IsStatic: true, APIVersion: api, ReturnType: "void", Program: body}); err != nil {
			t.Fatal(err)
		}
		if hasHeapCall("/*Limits.getHeapSize()*/ String s='getHeapSize';") {
			t.Error("comment or text enabled tracking")
		}
		result, err := m.ExecuteTestInClass(compileHeapReviewProbe(t, api, "capture();"), c.Name)
		if got := heapDebugSample(t, result, err); got != 132 {
			t.Errorf("unused=%v got %d", unused, got)
		}
	}
}

func TestHeapTypeLoadOrder(t *testing.T) {
	for _, lexicalFirst := range []bool{true, false} {
		m := New(nil)
		m.SetTraceEnabled(false)
		m.SetLimitMode(LimitModeStrict)
		m.currentMethod = Method{ClassName: "Reader", APIVersion: "62.0"}
		e := &testExecutionEntry{className: "Reader", heapClass: "Reader", heapBase: 174}
		m.testExecutionEntry = e
		m.heapMaySample = true
		initial := m.sampleHeapSize()
		if lexicalFirst {
			m.sampleLoad("Type")
		}
		m.loadHeapLibraryCall("JSON.deserialize")
		m.sampleLoad("Type")
		for range 2 {
			if got := m.sampleHeapSize() - initial; got != 39+24 {
				t.Errorf("lexical first %t: Type and JSON added %d", lexicalFirst, got)
			}
		}
		if e.heapBase != 174+39+24 {
			t.Errorf("class load changed the statement base to %d", e.heapBase)
		}
	}
}

func TestHeapLiteralFieldOrigin(t *testing.T) {
	for _, bound := range []bool{false, true} {
		for _, tc := range []struct {
			body string
			want int
		}{
			{"String s='foam'; Account a=new Account(Name='foam');", 24},
			{"Account a=new Account(Name='foam'); String s='fo'+'am';", 24},
			{"String s='foam'; Account a=new Account(Name='foam'); Account b=new Account(Name='foam');", 36},
			{"String s='fofo'; Account a=new Account(Name='fo'.repeat(2));", 28},
		} {
			got := savedQuerySample(t, "62.0", "Integer b0=Limits.getHeapSize(); "+tc.body+" Integer b1=Limits.getHeapSize(); System.debug(b1-b0);", bound)
			if got != tc.want {
				t.Errorf("bound=%t %s: got %d want %d", bound, tc.body, got, tc.want)
			}
		}
	}
}

func TestHeapLiteralSampleAndLimit(t *testing.T) {
	m := New(nil)
	m.SetTraceEnabled(false)
	m.SetLimitMode(LimitModeStrict)
	m.currentMethod = Method{ClassName: "Reader", APIVersion: "67.0"}
	m.testExecutionEntry = &testExecutionEntry{className: "Reader", heapClass: "Reader", heapBase: 174}
	m.heapMaySample, m.heapWindow = true, true
	base := m.sampleHeapSize()
	m.Globals["first"] = sourceLiteral(String(strings.Clone("salt")))
	m.Globals["other"] = cloneValuePreserveRefs(sourceLiteral(String(strings.Clone("salt"))))
	m.heapSampleFrames = 5
	for range 2 {
		if got := m.sampleHeapSize() - base; got != 4+5 {
			t.Errorf("explicit reading grew by %d", got)
		}
		if got := m.heapForLimit() - base; got != 8 {
			t.Errorf("limit reading grew by %d", got)
		}
	}
}

func TestHeapActivePageAndLimit(t *testing.T) {
	m := New(nil)
	m.SetTraceEnabled(false)
	m.SetLimitMode(LimitModeStrict)
	m.currentMethod = Method{ClassName: "Reader", APIVersion: "67.0"}
	m.testExecutionEntry = &testExecutionEntry{className: "Reader", heapClass: "Reader", heapBase: 174}
	m.heapMaySample = true
	base := m.heapForLimit()
	m.limits.heapSampleLoopUsed = true
	m.keepDeparted(1, "query", List(Int(1)), 64)
	if got := m.sampleHeapSize() - base; got != 64+64+4+4+8 {
		t.Errorf("active page added %d", got)
	}
	if got := m.heapForLimit() - base; got != 0 {
		t.Errorf("page changed the class load checkpoint by %d", got)
	}
}

// The first AccessType value loads the enum, whatever gives it, in both tiers.
// Its name costs nothing more. A helper that a trigger calls loads nothing.
func TestAccessTypeLoadsWithItsFirstValue(t *testing.T) {
	for _, bound := range []bool{false, true} {
		defer SetBoundTier(bound)()
		for body, want := range map[string]int{
			"": 8, "AccessType a = AccessType.READABLE;": 108, "AccessType a = AccessType.valueOf('READABLE');": 108,
			"String s = AccessType.READABLE.name();": 108, "AccessType a = AccessType.READABLE; String s = a.name();": 108,
			"if (AccessType.READABLE == AccessType.UPDATABLE) { System.debug(1); }": 108,
		} {
			if got := savedFrameReading(t, "62.0", "Integer opening = Limits.getHeapSize(); "+body+" Integer finish = Limits.getHeapSize(); System.debug(finish - opening);"); got != want {
				t.Errorf("bound=%t %q: %d, want %d", bound, body, got, want)
			}
		}
	}
	machine := New(nil)
	machine.EnableTestContext()
	machine.heapMaySample, machine.limitCaps.nativeDefaults = true, true
	machine.currentMethod = Method{ClassName: "Reader", APIVersion: "62.0"}
	machine.testExecutionEntry = &testExecutionEntry{className: "Reader", heapClass: "Reader"}
	constant, _ := builtinEnumStaticValue("AccessType", "READABLE")
	for _, tc := range []struct {
		name            string
		trigger, runAs  int
		wantLibraryLoad bool
	}{{"helper of a trigger", 1, 0, false}, {"System.runAs", 0, 1, false}, {"the test", 0, 0, true}} {
		machine.triggerDepth, machine.testContext.RunAsDepth = tc.trigger, tc.runAs
		machine.noteEnumConstant(constant)
		if got := machine.testExecutionEntry.heapLibraries["AccessType"]; got != tc.wantLibraryLoad {
			t.Errorf("%s: loaded %v", tc.name, got)
		}
	}
}
