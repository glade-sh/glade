package vm

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func savedFrameReading(t *testing.T, api, body string, classes ...Class) int {
	t.Helper()
	m := New(nil)
	m.SetTraceEnabled(false)
	m.SetLimitMode(LimitModeStrict)
	m.SetTraceEnabled(false)
	org := testDataOrg()
	account := org.Objects["Account"]
	account.Definition.Label = "Account"
	org.Objects["Account"] = account
	user := storage.Record{Object: "User", ID: storage.DefaultUserID, Fields: map[string]storage.Value{"IsActive": storage.BooleanValue(true)}}
	users := org.Objects["User"]
	users.Definition.APIName = "User"
	users.Records = map[storage.ID]storage.Record{user.ID: user}
	org.Objects["User"] = users
	m.SetOrg(&org)
	m.SetCurrentUser(user)
	m.EnableTestContext()
	entry := Class{Name: "SampleEntry", APIVersion: api, IsTest: true, Methods: map[string]Method{
		"measure": {IsStatic: true, APIVersion: api, ReturnType: "void", Program: compileHeapReviewProbe(t, api, body)},
	}}
	entry.SetSavedHeapLineBytes(1)
	for _, class := range append(classes, entry) {
		if err := m.RegisterClass(class); err != nil {
			t.Fatal(err)
		}
	}
	result, err := m.ExecuteTestInClass(compileHeapReviewProbe(t, api, "measure();"), entry.Name)
	return heapDebugSample(t, result, err)
}

func TestHeapDormantStaticInteger(t *testing.T) {
	for _, api := range []string{"50.0", "62.0", "66.0", "67.0", "68.0"} {
		other := Class{Name: "DeferredSetting", APIVersion: api, Access: "public", StaticFields: map[string]Field{
			"quota": {Name: "quota", Access: "public", Static: true, Type: "Integer", InitialValue: Int(61)},
		}, StaticInitializers: []Method{{Line: 2, APIVersion: api, Program: compileHeapReviewProbe(t, api, "quota = 73;")}}}
		const sample = "Integer used = Limits.getHeapSize(); System.debug(used);"
		base := savedFrameReading(t, api, sample)
		if got := savedFrameReading(t, api, sample, other); got != base {
			t.Errorf("%s dormant static = %d, want %d", api, got, base)
		}
		if got := savedFrameReading(t, api, "System.assertEquals(73, DeferredSetting.quota); "+sample, other); got != base+8 {
			t.Errorf("%s initialized static = %d, want %d", api, got, base+8)
		}
	}
}

func TestHeapLiteralPayloads(t *testing.T) {
	for _, tc := range []struct {
		body string
		want int
	}{
		{"String left = 'ocean'; String right = 'ocean';", 13},
		{"Id first = '001000000000007AAA'; Id second = '001000000000007AAA';", 16},
		{"Id first = '001000000000007AAA'; Id second = first;", 12},
		{"String left = 'oc'+'ean'; String right = 'oc'+'ean';", 13},
		{"String left = 'a\\nb'; String right = 'a\\nb';", 11},
		{"List<String> pair = new List<String>{'ocean','ocean'};", 25},
		{"List<String> pair = new List<String>{'ocean','Ocean'};", 30},
		{"String left = 'popo'; String right = 'po'.repeat(2);", 16},
		{"Account first = new Account(Name='reef'); Account second = new Account(Name='reef');", 40},
		{"Account first = new Account(Name='reef'); String text = 'reef';", 24},
		{"Map<String,String> index = new Map<String,String>{'reef'=>'reef'};", 24},
	} {
		body := "Integer start = Limits.getHeapSize(); " + tc.body + " Integer endSize = Limits.getHeapSize(); System.debug(endSize-start);"
		for _, api := range []string{"50.0", "62.0", "67.0", "68.0"} {
			if got := savedFrameReading(t, api, body); got != tc.want {
				t.Errorf("%s saved %s = %d, want %d", api, tc.body, got, tc.want)
			}
			m := New(nil)
			m.SetTraceEnabled(false)
			m.SetLimitMode(LimitModeStrict)
			result, err := m.Execute(compileHeapReviewProbe(t, api, body))
			if got := heapDebugSample(t, result, err); got != tc.want {
				t.Errorf("%s anonymous %s = %d, want %d", api, tc.body, got, tc.want)
			}
		}
	}
}

func TestHeapSavedPropertyDeclarations(t *testing.T) {
	for _, api := range []string{"50.0", "66.0", "67.0", "68.0"} {
		read := func(fields ...Field) int {
			helper := Class{Name: "Meter", Access: "public", APIVersion: api, Fields: map[string]Field{}, Methods: map[string]Method{
				"now": {IsStatic: true, Access: "public", APIVersion: api, ReturnType: "Integer", Program: compileHeapReviewProbe(t, api, "return Limits.getHeapSize();")},
			}}
			helper.SetSavedHeapLineBytes(1)
			for _, field := range fields {
				helper.Fields[field.Name] = field
			}
			return savedFrameReading(t, api, "Integer used = Meter.now(); System.debug(used);", helper)
		}
		base := read(Field{Name: "depth", Type: "Integer"})
		auto := Field{Name: "depth", Type: "Integer", Property: true, HasGetter: true, HasSetter: true}
		if got := read(auto) - base; got != 84 {
			t.Errorf("%s automatic = %d", api, got)
		}
		auto.Name = "r"
		second := auto
		second.Name = "s"
		if got := read(auto, second) - base; got != 96 {
			t.Errorf("%s pair = %d", api, got)
		}
		auto.Getter = &Method{Program: compileHeapReviewProbe(t, api, "return 17;")}
		if got := read(auto) - base; got != 84 {
			t.Errorf("%s custom getter = %d", api, got)
		}
		auto.Setter = &Method{Program: compileHeapReviewProbe(t, api, "Integer discarded = value;")}
		if got := read(auto) - base; got != 80 {
			t.Errorf("%s custom accessors = %d", api, got)
		}
	}
}

func TestHeapListInSavedHelper(t *testing.T) {
	for _, api := range []string{"50.0", "62.0", "66.0", "67.0", "68.0"} {
		read := func(body string) int {
			helper := Class{Name: "Readings", Access: "public", APIVersion: api, Methods: map[string]Method{
				"take": {IsStatic: true, Access: "public", APIVersion: api, ReturnType: "Integer", Program: compileHeapReviewProbe(t, api, body)},
			}}
			return savedFrameReading(t, api, "Integer used = Readings.take(); System.debug(used);", helper)
		}
		plain := read("return Limits.getHeapSize();")
		if got := read("List<Integer> trail = new List<Integer>{Limits.getHeapSize(), 42}; return trail[0];"); got != plain+4 {
			t.Errorf("%s unfinished list = %d, want %d", api, got, plain+4)
		}
	}
}

func TestHeapImplicitInvocation(t *testing.T) {
	for _, api := range []string{"50.0", "62.0", "66.0", "67.0", "68.0"} {
		plain := Class{Name: "Gauge", Access: "public", APIVersion: api}
		const sample = "Integer used = Limits.getHeapSize(); System.debug(used);"
		base := savedFrameReading(t, api, sample, plain)
		for _, body := range []string{"new Gauge(); ", "new Gauge(); new Gauge(); "} {
			if got := savedFrameReading(t, api, body+sample, plain); got != base+6 {
				t.Errorf("%s discarded invocation = %d, want %d", api, got, base+6)
			}
		}
		if got := savedFrameReading(t, api, "Gauge kept = new Gauge(); "+sample, plain); got != base+10 {
			t.Errorf("%s live invocation = %d, want %d", api, got, base+10)
		}
	}
}

func TestHeapAnonymousIntegerArgument(t *testing.T) {
	for _, api := range []string{"50.0", "62.0", "66.0", "67.0", "68.0"} {
		read := func(params []Param, args string) int {
			m := New(nil)
			m.SetTraceEnabled(false)
			m.SetLimitMode(LimitModeStrict)
			if err := m.RegisterClass(Class{Name: "Gauge", Access: "public", APIVersion: api, Methods: map[string]Method{
				"take": {IsStatic: true, Access: "public", APIVersion: api, ReturnType: "Integer", Params: params, Program: compileHeapReviewProbe(t, api, "return Limits.getHeapSize();")},
			}}); err != nil {
				t.Fatal(err)
			}
			result, err := m.Execute(compileHeapReviewProbe(t, api, "Integer reading = Gauge.take("+args+"); System.debug(reading);"))
			return heapDebugSample(t, result, err)
		}
		base := read(nil, "")
		if got := read([]Param{{Name: "width", Type: "Integer"}, {Name: "height", Type: "Integer"}}, "35, 19"); got != base+32 {
			t.Errorf("%s argument and parameter copies = %d, want %d", api, got, base+32)
		}
		if got := read([]Param{{Name: "label", Type: "String"}}, "'shore'"); got != base+5 {
			t.Errorf("%s text = %d, want %d", api, got, base+5)
		}
	}
}

func TestHeapSavedPlatformLoads(t *testing.T) {
	const sample = "Integer used = Limits.getHeapSize(); System.debug(used);"
	for _, api := range []string{"50.0", "62.0", "66.0", "67.0", "68.0"} {
		base := savedFrameReading(t, api, sample)
		for _, tc := range []struct {
			body string
			want int
		}{
			{"Math.random();", 230},
			{"Math.abs(-8); Math.random();", 230},
			{"Math.mod(17, 3); Math.max(9, 13);", 230},
			{"UserInfo.getTimeZone();", 126},
		} {
			if got := savedFrameReading(t, api, tc.body+sample) - base; got != tc.want {
				t.Errorf("%s %s growth = %d, want %d", api, tc.body, got, tc.want)
			}
		}
		if heapFrameCost(api) == 0 {
			for _, op := range []string{"Math.sqrt(9);", "Math.ceil(3.2);", "Math.round(8.3);"} {
				if got := savedFrameReading(t, api, op+sample) - base; got != 230 {
					t.Errorf("%s %s growth = %d", api, op, got)
				}
			}
			if got := savedFrameReading(t, api, "AccessLevel mode = AccessLevel.USER_MODE; "+sample) - base; got != 54 {
				t.Errorf("%s mode growth = %d", api, got)
			}
		}
	}
}

func TestHeapSavedCallbackLoads(t *testing.T) {
	for _, api := range []string{"50.0", "66.0", "67.0", "68.0"} {
		m := New(nil)
		m.SetTraceEnabled(false)
		m.SetLimitMode(LimitModeStrict)
		m.EnableTestContext()
		m.currentMethod = Method{ClassName: "Meter", APIVersion: api}
		entry := &testExecutionEntry{className: "Meter", heapClass: "Meter", heapBase: 174}
		m.testExecutionEntry = entry
		m.heapMaySample = true // Direct callback setup bypasses execute.
		m.rememberIntegerMathResult(Int(12), nil)
		m.limits.heapIntegerMathLoaded = false // stopTest installs callback limits
		m.currentAsyncKind = "BatchApex"
		entry.asyncHeap = &savedAsyncHeap{}
		if got := m.sampleHeapOverhead(false, nil); got != 174+230 {
			t.Errorf("%s callback with warm Math = %d", api, got)
		}
		m.loadHeapLibraryCall("UserInfo.getTimeZone")
		if got := m.sampleHeapOverhead(false, nil); got != 174+230+105+15 {
			t.Errorf("%s callback with time zone = %d", api, got)
		}
		if err := m.RegisterClass(Class{Name: "Work", APIVersion: api, Interfaces: []string{"Database.Batchable<Integer>"}}); err != nil {
			t.Fatal(err)
		}
		direct := m.savedBatchContext(AsyncJob{Kind: "BatchApex", Object: Object("Work")}, false)
		scheduled := m.savedBatchContext(AsyncJob{Kind: "ScheduledBatch", Object: Object("Work")}, false)
		if got := scheduled.context + scheduled.scheduling - direct.context; got != 36 {
			t.Errorf("%s scheduled context growth = %d", api, got)
		}
	}
}

func TestHeapRelayKeepsClosedString(t *testing.T) {
	for _, bound := range []bool{false, true} {
		t.Run(Bool(bound).String(), func(t *testing.T) {
			defer SetBoundTier(bound)()
			for _, api := range []string{"50.0", "62.0", "66.0", "67.0", "68.0"} {
				read := func(anonymous bool, prefix string) int {
					method := func(body string) Method {
						return Method{IsStatic: true, Access: "public", APIVersion: api, ReturnType: "Integer", Program: compileHeapReviewProbe(t, api, body)}
					}
					relay := Class{Name: "Relay", Access: "public", APIVersion: api, Methods: map[string]Method{
						"forward": method(prefix + " return Observer.readNow();"),
					}}
					observer := Class{Name: "Observer", Access: "public", APIVersion: api, Methods: map[string]Method{
						"readNow": method("return Limits.getHeapSize();"),
					}}
					const body = "Integer first = Limits.getHeapSize(); Integer last = Relay.forward(); System.debug(last);"
					if !anonymous {
						return savedFrameReading(t, api, body, relay, observer)
					}
					m := New(nil)
					m.SetTraceEnabled(false)
					m.SetLimitMode(LimitModeStrict)
					m.SetTraceEnabled(false)
					for _, class := range []Class{relay, observer} {
						if err := m.RegisterClass(class); err != nil {
							t.Fatal(err)
						}
					}
					result, err := m.Execute(compileHeapReviewProbe(t, api, body))
					return heapDebugSample(t, result, err)
				}
				for _, anonymous := range []bool{false, true} {
					base := read(anonymous, "")
					if got := read(anonymous, "if (true) { String hidden = 'tide'.repeat(7); }"); got != base+28 {
						t.Errorf("%s anonymous=%t growth = %d", api, anonymous, got-base)
					}
				}
			}
		})
	}
}

func TestHeapEntryOperandsAndFinally(t *testing.T) {
	for _, api := range []string{"50.0", "62.0", "66.0", "67.0", "68.0"} {
		const sample = "Integer reading = Limits.getHeapSize(); System.debug(reading);"
		base := savedFrameReading(t, api, sample)
		for _, tc := range []struct {
			body string
			want int
		}{
			{"Integer val = 23 + Limits.getHeapSize(); System.debug(val - 23);", 4},
			{"Integer amount = 14; Integer val = amount + Limits.getHeapSize(); System.debug(val - amount);", 12},
			{"try { String hidden = 'bay'; } finally {} " + sample, 7},
			{"try {} finally { String hidden = 'bay'; } " + sample, 7},
		} {
			if got := savedFrameReading(t, api, tc.body) - base; got != tc.want {
				t.Errorf("%s %s growth = %d, want %d", api, tc.body, got, tc.want)
			}
		}
	}
}

func TestHeapImplicitDerivedFrame(t *testing.T) {
	for _, api := range []string{"50.0", "62.0", "66.0", "67.0", "68.0"} {
		parent := Class{Name: "ParentMeter", APIVersion: api, Access: "public", Modifiers: []string{"virtual"}, Constructors: []Method{{
			Name: "ParentMeter", ClassName: "ParentMeter", Access: "public", APIVersion: api, IsConstructor: true,
			Program: compileHeapReviewProbe(t, api, "Integer reading = Limits.getHeapSize(); System.debug(reading);"),
		}}}
		child := Class{Name: "ChildMeter", APIVersion: api, Access: "public", SuperClass: parent.Name}
		base := savedFrameReading(t, api, "new ParentMeter();", parent, child)
		if got := savedFrameReading(t, api, "new ChildMeter();", parent, child); got != base+heapFrameCost(api) {
			t.Errorf("%s derived invocation = %d, base = %d", api, got, base)
		}
	}
}

func TestHeapDescribeLabelAndPrefix(t *testing.T) {
	for _, api := range []string{"50.0", "62.0", "66.0", "67.0", "68.0"} {
		read := func(body string) int {
			return savedFrameReading(t, api, "Schema.DescribeSObjectResult info = Account.SObjectType.getDescribe(); "+body+" Integer reading = Limits.getHeapSize(); System.debug(reading);")
		}
		base := read("")
		for _, tc := range []struct {
			body string
			want int
		}{
			{"info.getKeyPrefix();", 7},
			{"String key = info.getKeyPrefix();", 4},
			{"info.getLabel();", 11},
			{"String title = info.getLabel();", 4},
			{"info.getLabel(); info.getLabel();", 11},
		} {
			if got := read(tc.body) - base; got != tc.want {
				t.Errorf("%s %s growth = %d, want %d", api, tc.body, got, tc.want)
			}
		}
	}
}

func TestHeapSavedRunAsReturn(t *testing.T) {
	for _, api := range []string{"50.0", "62.0", "66.0", "67.0", "68.0"} {
		const start = "User actor = new User(Id=UserInfo.getUserId()); System.runAs(actor) { String content = 'coast'; "
		const sample = "Integer reading = Limits.getHeapSize(); System.debug(reading);"
		inside := savedFrameReading(t, api, start+sample+" }")
		after := savedFrameReading(t, api, start+" } "+sample)
		if after-inside != 4 {
			t.Errorf("%s runAs inside = %d, returned = %d", api, inside, after)
		}
	}
}

func TestHeapSavedMapIDKey(t *testing.T) {
	for _, api := range []string{"50.0", "62.0", "66.0", "67.0", "68.0"} {
		const start = "Id actor = UserInfo.getUserId(); Map<Id,Object> scores = new Map<Id,Object>(); "
		const sample = "Integer reading = Limits.getHeapSize(); System.debug(reading);"
		base := savedFrameReading(t, api, start+sample)
		if got := savedFrameReading(t, api, start+"scores.put(actor, 33); "+sample); got-base != 16 {
			t.Errorf("%s entry with shared Id = %d", api, got-base)
		}
	}
}

func TestHeapIntegerBatchScopeGrowth(t *testing.T) {
	m := New(nil)
	m.SetTraceEnabled(false)
	m.testExecutionEntry = &testExecutionEntry{heapClass: "Entry", asyncHeap: &savedAsyncHeap{}}
	if err := m.RegisterClass(Class{Name: "Counter", APIVersion: "68.0", Interfaces: []string{"Database.Batchable<Integer>"}}); err != nil {
		t.Fatal(err)
	}
	m.savedBatch = m.savedBatchContext(AsyncJob{Kind: "BatchApex", Object: Object("Counter")}, false)
	m.savedBatch.scope = List(Int(23))
	for _, tc := range []struct {
		items []Value
		want  int
	}{
		{nil, 4},
		{[]Value{Int(23)}, 12},
		{[]Value{Int(23), Int(14)}, 20},
		{[]Value{Int(99), Int(14)}, 28},
		{[]Value{Int(23), Null}, 20},
		{[]Value{Null, Null, Null}, 16},
		{[]Value{Int(23), Int(14), Int(15), Int(19)}, 36},
	} {
		live := List(tc.items...)
		live.Ref = m.savedBatch.scope.Ref
		m.Globals["numbers"] = live
		seen := newHeapVisitSet()
		seen.nativeValues, seen.sampleStrings = true, true
		got := m.batchScopeHeap(seen) + approxValueSizeSeen(live, seen) + seen.drain()
		if got != tc.want {
			t.Errorf("%d items = %d, want %d", len(tc.items), got, tc.want)
		}
	}
}

func TestHeapIntegerBatchSubmission(t *testing.T) {
	for _, api := range []string{"50.0", "62.0", "66.0", "67.0", "68.0"} {
		context := Param{Name: "context", Type: "Database.BatchableContext"}
		job := Class{Name: "Counter", APIVersion: api, Access: "public", Interfaces: []string{"Database.Batchable<Integer>"}, Methods: map[string]Method{
			"start":   {Access: "public", APIVersion: api, ReturnType: "Iterable<Integer>", Params: []Param{context}, Program: compileHeapReviewProbe(t, api, "return new List<Integer>{8, 11};")},
			"execute": {Access: "public", APIVersion: api, ReturnType: "void", Params: []Param{context, {Name: "numbers", Type: "List<Integer>"}}, Program: compileHeapReviewProbe(t, api, "return;")},
			"finish":  {Access: "public", APIVersion: api, ReturnType: "void", Params: []Param{context}, Program: compileHeapReviewProbe(t, api, "return;")},
		}}
		const sample = "Integer used = Limits.getHeapSize(); System.debug(used);"
		const prefix = "Test.startTest(); Counter work = new Counter(); "
		const submit = "Database.executeBatch(work, 200); "
		base := savedFrameReading(t, api, prefix+sample, job)
		if got := savedFrameReading(t, api, prefix+"Database.executeBatch(work, 20); "+sample, job); got != base {
			t.Errorf("%s unmeasured scope grew by %d", api, got-base)
		}
		if got := savedFrameReading(t, api, prefix+submit+sample, job); got-base != 41 {
			t.Errorf("%s launch growth = %d", api, got-base)
		}
	}
}

func TestHeapEmptyPlatformValues(t *testing.T) {
	for _, api := range []string{"50.0", "62.0", "66.0", "67.0", "68.0"} {
		const sample = "Integer reading = Limits.getHeapSize(); System.debug(reading);"
		base := savedFrameReading(t, api, sample)
		for _, tc := range []struct {
			typ             string
			original, empty int
		}{
			{"Http", 4, 0},
			{"HttpRequest", 87, 0},
			{"HttpResponse", 59, 4},
			{"Dom.Document", 12, 0},
			{"XmlStreamWriter", 118, 0},
		} {
			want := tc.empty
			if heapFrameCost(api) != 0 {
				want = tc.original
			}
			if got := savedFrameReading(t, api, tc.typ+" client = new "+tc.typ+"(); "+sample); got-base != want {
				t.Errorf("%s %s growth = %d, want %d", api, tc.typ, got-base, want)
			}
		}
		req := newHttpRequest()
		req.Fields["body"] = String("filled")
		if _, ok := emptyServiceBytes(req); ok {
			t.Fatal("a populated request lost its payload")
		}
	}
}

func TestHeapSharedLiteralReturnedFromHelper(t *testing.T) {
	for _, bound := range []bool{false, true} {
		t.Run(Bool(bound).String(), func(t *testing.T) {
			defer SetBoundTier(bound)()
			for _, api := range []string{"50.0", "62.0", "66.0", "67.0", "68.0"} {
				helper := Class{Name: "Words", Access: "public", APIVersion: api, Methods: map[string]Method{
					"word": {IsStatic: true, Access: "public", APIVersion: api, ReturnType: "String", Program: compileHeapReviewProbe(t, api, "return 'sea' + 'weed';")},
				}}
				got := savedFrameReading(t, api, "String held = 'seaweed'; Integer first = Limits.getHeapSize(); String nextWord = Words.word(); Integer last = Limits.getHeapSize(); System.debug(last-first);", helper)
				if got != 8 {
					t.Errorf("%s helper growth = %d", api, got)
				}
			}
		})
	}
}

func TestHeapSampleOverheadBounds(t *testing.T) {
	m := New(nil)
	m.SetTraceEnabled(false)
	m.SetLimitMode(LimitModeStrict)
	m.EnableTestContext()
	m.currentMethod = Method{ClassName: "Consumer", APIVersion: "66.0"}
	entry := &testExecutionEntry{className: "Consumer", heapClass: "Consumer", heapBase: 174}
	m.testExecutionEntry = entry
	m.Globals["words"] = List(String("bay"), String("bay"))
	// Prime the bound before the frame grows or either class loads.
	m.heapBoundEstimate()
	m.heapFrameTotal += heapFrameSize
	entry.heapBase += savedPropertyBytes(&Class{Fields: map[string]Field{"title": {Name: "title", Property: true, HasGetter: true}}})
	m.loadHeapLibrary("accesslevel")
	if bound, exact := m.heapBoundEstimate(), m.currentHeapSizeFullWalk(); bound < exact {
		t.Errorf("statement bound %d below exact %d", bound, exact)
	}
	m.currentTrigger = true
	h := &triggerHeap{}
	m.heapLoops.trigger = h
	m.heapLoops.writes = h
	m.heapBoundInvalidate("trigger")
	if bound, exact := m.triggerHeapBound(h, m.heapBoundEstimate(), 0), m.triggerHeapForLimit(h); bound < exact {
		t.Errorf("trigger bound %d below exact %d", bound, exact)
	}
}

func TestHeapReaderScope(t *testing.T) {
	const api = "68.0"
	m := New(nil)
	m.SetTraceEnabled(false)
	m.SetLimitMode(LimitModeStrict)
	body := compileHeapReviewProbe(t, api, `
		if (true) {
			List<Integer> sizes = new List<Integer>{1, 2};
			Integer next = sizes.size() + 1;
		}
	`)
	if err := m.RegisterClass(Class{Name: "Box", Access: "public", APIVersion: api, Methods: map[string]Method{
		"fill": {Access: "public", IsStatic: true, APIVersion: api, ReturnType: "void", Program: body},
	}}); err != nil {
		t.Fatal(err)
	}
	if _, err := m.Execute(compileHeapReviewProbe(t, api, "Box item = new Box(); Box.fill();")); err != nil {
		t.Fatal(err)
	}
	if m.heapMaySample || m.heapReaders != nil {
		t.Fatal("a program without a heap read enabled tracking")
	}
	if _, err := m.Execute(compileHeapReviewProbe(t, api, "Integer used = Limits.getHeapSize();")); err != nil {
		t.Fatal(err)
	}
	if m.heapMaySample {
		t.Fatal("anonymous entry left tracking enabled")
	}
	if err := m.RegisterClass(Class{Name: "Scale", Access: "public", APIVersion: api, Methods: map[string]Method{
		"measure": {Access: "public", IsStatic: true, APIVersion: api, ReturnType: "Integer",
			Program: compileHeapReviewProbe(t, api, "return Limits.getHEAPSize();")},
	}}); err != nil {
		t.Fatal(err)
	}
	if !m.CloneRuntime(nil).heapMaySample {
		t.Fatal("clone lost a registered heap reader")
	}
}

func TestNestedIntegerScopeFootprint(t *testing.T) {
	first := List(Int(1))
	for _, tc := range []struct {
		items []Value
		want  int
	}{
		{[]Value{List()}, 20},
		{[]Value{first}, 28},
		{[]Value{List(Int(4), Int(6), Int(9))}, 44},
		{[]Value{first, List(Int(1)), List(Int(1))}, 60},
	} {
		got, ok := nestedScopeSize("List<Integer>.scope", tc.items, newHeapVisitSet())
		if !ok || got != tc.want {
			t.Errorf("nested scope = %d (%t), want %d", got, ok, tc.want)
		}
	}
}
