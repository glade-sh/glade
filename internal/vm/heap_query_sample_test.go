package vm

import (
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/ir"
	"github.com/glade-sh/glade/internal/soql"
	"github.com/glade-sh/glade/internal/storage"
)

// Run a saved test with a fresh transaction and schema for each reading.
func savedQuerySample(t *testing.T, api, body string, bound bool) int {
	t.Helper()
	return savedQuerySampleWithHelper(t, api, body, "", bound)
}

func savedQuerySampleWithHelper(t *testing.T, api, body, helper string, bound bool) int {
	t.Helper()
	defer SetBoundTier(bound)()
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
	m.SetOrg(strictHeapChildLoopOrg(t))
	m.SetLimitMode(LimitModeStrict)
	m.EnableTestContext()
	methods := map[string]Method{
		"measure": {IsStatic: true, APIVersion: api, ReturnType: "void", Program: compile(body)},
	}
	if helper != "" {
		methods["collect"] = Method{IsStatic: true, APIVersion: api, ReturnType: "List<Object>", Program: compile(helper)}
	}
	if err := m.RegisterClass(Class{
		Name: "ProjectionSample", IsTest: true, APIVersion: api, savedClassHeap: savedClassHeap{SavedLineBytes: 1},
		Methods: methods,
	}); err != nil {
		t.Fatal(err)
	}
	result, err := m.ExecuteTestInClass(compile("measure();"), "ProjectionSample")
	return heapDebugSample(t, result, err)
}

// The helper itself never reads the heap. A bound method must carry the
// query and key identities across its return to the sampling caller.
func TestHeapQueryNamesAfterHelper(t *testing.T) {
	const body = `
Account company = new Account(Name='Falls');
insert as system company;
insert as system new Contact(LastName='Blue', AccountId=company.Id);
insert as system new Contact(LastName='Green', AccountId=company.Id);
List<Object> kept = collect();
Integer used = Limits.getHeapSize();
System.debug(used);`
	const helper = `
List<Object> result = new List<Object>();
for (SObject person : Database.query('SELECT Account.Name FROM Contact', AccessLevel.SYSTEM_MODE)) {
    for (SObject part : new List<SObject>{person, person.getSObject('Account')}) {
        List<String> fields = new List<String>();
        for (String key : part.getPopulatedFieldsAsMap().keySet()) fields.add(key);
        result.add(part);
        result.add(fields);
    }
}
return result;`
	for _, bound := range []bool{false, true} {
		empty := strings.Replace(helper, "fields.add(key)", "fields.add((String)null)", 1)
		base := savedQuerySampleWithHelper(t, "62.0", body, empty, bound)
		got := savedQuerySampleWithHelper(t, "62.0", body, helper, bound)
		if got-base != 13-2*9-6 {
			t.Errorf("bound=%t: key text delta %d, want -11", bound, got-base)
		}
	}
}

func TestHeapDynamicParentLoop(t *testing.T) {
	for _, tc := range []struct {
		api    string
		mode   string
		change int
	}{
		{"50.0", "", 0},
		{"62.0", ", AccessLevel.SYSTEM_MODE", 0},
		{"67.0", ", AccessLevel.SYSTEM_MODE", 0},
		{"68.0", ", AccessLevel.SYSTEM_MODE", 0},
		{"66.0", ", AccessLevel.SYSTEM_MODE", 0},
		{"62.0", "", 0},
	} {
		for _, bound := range []bool{false, true} {
			insert := "insert "
			if tc.mode != "" {
				insert = "insert as system "
			}
			sample := func(query string) int {
				return savedQuerySample(t, tc.api, `
Account company = new Account(Name='North');
`+insert+`company;
`+insert+`new Contact(LastName='West', AccountId=company.Id);
for (SObject item : Database.query('`+query+`'`+tc.mode+`)) {}
Integer used = Limits.getHeapSize();
System.debug(used);`, bound)
			}
			// Review finding 7: both discarded, unmeasured projections keep the ordinary nesting slot.
			got := sample("SELECT Account.Name FROM Contact") - sample("SELECT LastName FROM Contact")
			if got != tc.change {
				t.Errorf("API %s%s bound=%t: loop delta %d, want %d", tc.api, tc.mode, bound, got, tc.change)
			}
		}
	}
}

func TestHeapQueryIdString(t *testing.T) {
	for _, bound := range []bool{false, true} {
		sample := func(locals string) int {
			return savedQuerySample(t, "62.0", `
insert new Account(Name='East');
Account branch = [SELECT Name FROM Account LIMIT 1];
`+locals+`
Integer used = Limits.getHeapSize();
System.debug(used);`, bound)
		}
		base := sample("")
		for locals, want := range map[string]int{
			"String first = branch.Id; String again = branch.Id;": 0,
			"Id key = branch.Id;":        heapHandleSize,
			"String copy = branch.Name;": 0,
		} {
			if got := sample(locals) - base; got != want {
				t.Errorf("%s bound=%t: delta %d, want %d", locals, bound, got, want)
			}
		}
	}
}

func TestHeapChildProjection(t *testing.T) {
	for _, bound := range []bool{false, true} {
		sample := func(seed, fields string) int {
			return savedQuerySample(t, "62.0", `
Account business = new Account(Name='South');
insert business;
`+seed+`
business = [SELECT Id`+fields+` FROM Account LIMIT 1];
Integer used = Limits.getHeapSize();
System.debug(used);`, bound)
		}
		for _, seed := range []string{"", "insert new Contact(AccountId=business.Id, LastName='Lake');"} {
			want := 0
			if seed != "" {
				want = 72
			}
			got := sample(seed, ", (SELECT Id FROM Contacts)") - sample(seed, "")
			if got != want {
				t.Errorf("%s bound=%t: child delta %d, want %d", seed, bound, got, want)
			}
		}
	}
}

func queryRecordSample(values ...Value) int {
	seen := newHeapVisitSet()
	seen.nativeValues, seen.sampleStrings = true, true
	total := 0
	for _, v := range values {
		total += approxValueSizeSeen(v, seen)
	}
	return total + seen.drain()
}

func TestHeapQueryShortIdDisplay(t *testing.T) {
	row := Object("Account")
	raw := strings.Repeat("a", 15)
	row.Fields["Id"] = platformScalar("Id", raw)
	row.Fields[sobjectQueriedFieldsField] = queriedSObjectFieldsValue(row.Type, nil)
	row.soqlProjection = &soqlProjectionMetadata{heapQuery: 1, heapRoute: heapInlineQuery}
	if got := queryRecordSample(row, String(displayIDText(raw))); got != 46 {
		t.Fatalf("unrelated equal text costs its own bytes: got %d", got)
	}
	m := New(nil)
	m.SetTraceEnabled(false)
	m.currentMethod = Method{ClassName: "IdentitySample", APIVersion: "67.0"}
	m.testExecutionEntry = &testExecutionEntry{className: m.currentMethod.ClassName}
	id := coerceReadSchemaFieldIdentity(row, row.Fields["Id"], storage.Field{APIName: "Id", Type: storage.FieldID})
	m.Globals["row"] = row
	base := m.sampleHeapSize()
	m.Globals["first"] = m.queryIDString(id, raw)
	m.Globals["second"] = m.queryIDString(id, raw)
	if got := m.sampleHeapSize(); got != base {
		t.Errorf("shared display text = %d, row alone %d", got, base)
	}
}

func TestHeapRetainedProjectionNames(t *testing.T) {
	// Separate query rows sharing a parent. Both the lists and the
	// individual references remain live in the enclosing collection.
	company := Object("Account")
	company.Fields["Id"] = platformScalar("Id", strings.Repeat("a", 15))
	company.Fields["Name"] = String("North")
	company.Fields[sobjectParentProjectionField] = Bool(true)
	company.soqlProjection = &soqlProjectionMetadata{heapQuery: 1, heapRoute: heapSystemParent}
	company.Fields[sobjectQueriedFieldsField] = queriedSObjectFieldsValue(company.Type, map[string]bool{"name": true})
	m := New(nil)
	m.SetTraceEnabled(false)
	m.heapMaySample = true
	names := func(record Value) Value {
		t.Helper()
		fields, _, err := m.callSObjectMember(record, "getPopulatedFieldsAsMap", nil)
		if err != nil {
			t.Fatal(err)
		}
		list := List()
		for _, key := range fields.Coll.GetMapKeys() {
			list.SetList(append(list.Coll.GetList(), key))
		}
		return list
	}
	var rows, withNames []Value
	for _, letter := range []string{"b", "c"} {
		row := Object("Contact")
		row.Fields["Id"] = platformScalar("Id", strings.Repeat(letter, 15))
		row.Fields["Account"] = company
		row.Fields["AccountId"] = company.Fields["Id"]
		row.Fields[sobjectQueriedFieldsField] = queriedSObjectFieldsValue(row.Type, map[string]bool{"account": true, "accountid": true})
		row.soqlProjection = &soqlProjectionMetadata{heapQuery: 1, heapRoute: heapSystemParent, heapParentRef: company.Ref}
		rows = append(rows, row)
		withNames = append(withNames, names(row), row, names(company), company)
	}
	// Two pairs of five slots, two headers and three extra outer slots.
	// One query, two rows and one distinct parent share the key texts.
	if got := queryRecordSample(List(withNames...)) - queryRecordSample(List(rows...)); got != 2*40+13-2*9-6 {
		t.Errorf("shared parent name cost = %d", got)
	}
	if got := queryRecordSample(names(company)); got != 4+2*4+2+4 {
		t.Errorf("detached names = %d", got)
	}
}

func TestHeapProjectedOwner(t *testing.T) {
	row := Object("Contact")
	account := Object("Account")
	owner := Object("User")
	owner.Fields["Id"] = platformScalar("Id", strings.Repeat("a", 15))
	owner.Fields["Name"] = String("A different display name")
	owner.Fields[sobjectParentProjectionField] = Bool(true)
	account.Fields["OwnerId"] = owner.Fields["Id"]
	account.Fields["Name"] = String("Stone")
	account.Fields[sobjectParentProjectionField] = Bool(true)
	row.Fields["OwnerId"] = owner.Fields["Id"]
	row.Fields["Account"] = account
	row.Fields[sobjectQueriedFieldsField] = queriedSObjectFieldsValue(row.Type, map[string]bool{"ownerid": true})
	row.soqlProjection = &soqlProjectionMetadata{heapQuery: 1, heapRoute: heapSystemParent}
	base := queryRecordSample(row)
	row.Fields["Owner"] = owner
	paths := [][]string{{"Account", "Name"}, {"Account", "OwnerId"}, {"Owner", "Name"}}
	row.soqlProjection.rememberParentPaths(row, paths)
	if got := queryRecordSample(row); got != base {
		t.Errorf("owner lookup and owner view = %d, want %d", got, base)
	}
	row.soqlProjection = &soqlProjectionMetadata{heapQuery: 1, heapRoute: heapSystemParent}
	row.soqlProjection.rememberParentPaths(row, append(paths, []string{"Owner", "Alias"}))
	if got := queryRecordSample(row); got <= base {
		t.Errorf("wider projection lost its owner: %d", got)
	}
}

func TestHeapParentLoopReturn(t *testing.T) {
	for _, route := range []heapQueryRoute{heapSystemParent, heapPlainParent} {
		residual := heapPrices["SOQL.loop"].once + heapSlotSize
		if route == heapSystemParent {
			residual += heapPrices["SYSTEM_MODE"].once - heapPrices["accesslevel"].once
		}
		m := New(nil)
		m.SetTraceEnabled(false)
		m.currentMethod = Method{ClassName: "FrameSample", APIVersion: "62.0"}
		m.testExecutionEntry = &testExecutionEntry{className: m.currentMethod.ClassName, depth: 1}
		m.callStack = make([]callFrame, 2)
		caller := m.heapLoops
		base := m.sampleHeapSize()
		m.enterHeapLoop()
		row := Object("Contact")
		m.Globals["held"] = row
		base += approxValueSize(row)
		m.keepParentProjection(15, 1, route, []uint64{row.Ref})
		m.leaveHeapLoop()
		if delta := m.sampleHeapSize() - base; delta != residual+8 {
			t.Errorf("loop frame adds %d, want %d", delta, residual+8)
		}
		m.restoreHeapLoops(caller)
		if delta := m.sampleHeapSize() - base; delta != residual {
			t.Errorf("after return added %d, want %d", delta, residual)
		}
	}
}

func TestHeapQueryRouteBoundaries(t *testing.T) {
	for _, tc := range []struct {
		name string
		edit func(*VM)
	}{
		{"anonymous", func(m *VM) { m.testExecutionEntry = nil }},
		{"other class", func(m *VM) { m.currentMethod.ClassName = "Relay" }},
		{"with sharing", func(m *VM) {
			name := m.currentMethod.ClassName
			if err := m.RegisterClass(Class{Name: name, Modifiers: []string{"with sharing"}}); err != nil {
				t.Error(err)
			}
		}},
		{"runAs", func(m *VM) { m.testContext.RunAsDepth++ }},
		{"trigger", func(m *VM) { m.currentTrigger = true }},
		{"handler", func(m *VM) { m.heapLoops.trigger = &triggerHeap{} }},
		{"batch", func(m *VM) { m.currentAsyncKind = "BatchApex" }},
		{"explicit cap", func(m *VM) { m.SetLimitCaps(defaultLimitCaps()) }},
		{"earlier API", func(m *VM) { m.currentMethod.APIVersion = "49.0" }},
		{"later API", func(m *VM) { m.currentMethod.APIVersion = "69.0" }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := New(nil)
			m.SetTraceEnabled(false)
			m.currentMethod = Method{ClassName: "RouteSample", APIVersion: "67.0"}
			m.testExecutionEntry = &testExecutionEntry{className: m.currentMethod.ClassName, depth: 1}
			m.testContext = &TestContext{}
			m.heapMaySample = true
			system := soqlExecutionOptions{queryRoute: soqlDynamicQuery, directAccessLevel: true}
			if m.sampledQueryRoute(system, "USER_MODE") != 0 || m.sampledQueryRoute(system, "SYSTEM_MODE") != heapSystemParent {
				t.Fatal("wrong access mode")
			}
			tc.edit(m)
			if m.sampledQueryRoute(system, "SYSTEM_MODE") != 0 || m.sampledQueryRoute(soqlExecutionOptions{queryRoute: soqlInlineQuery}, "") != 0 {
				t.Fatal("unexpected saved query pricing")
			}
		})
	}
}

func TestHeapQueryStatementBound(t *testing.T) {
	defer SetHeapBoundForTest("verify", true, 1)()
	for _, bound := range []bool{false, true} {
		savedQuerySample(t, "62.0", `
Account company = new Account(Name='Hill');
insert company;
insert new Contact(AccountId=company.Id, LastName='Park');
Account result = [SELECT Id, (SELECT Id FROM Contacts) FROM Account];
String key = result.Id;
List<SObject> contactsFound = new List<SObject>();
for (SObject item : Database.query('SELECT Account.Name FROM Contact', AccessLevel.SYSTEM_MODE)) {
    contactsFound.add(item);
}
Integer used = Limits.getHeapSize();
System.debug(used);`, bound)
	}
	if skipped, _, failures := HeapBoundCountsForTest(); skipped == 0 || len(failures) != 0 {
		t.Errorf("statement checks compared %d, failures %v", skipped, failures)
	}
}

func TestHeapProfileLicenseProjection(t *testing.T) {
	license := Object("UserLicense")
	license.Fields[sobjectParentProjectionField] = Bool(true)
	license.Fields["Name"] = String("Salesforce")
	row := Object("PermissionSet")
	row.Fields["License"] = license
	filter := &soql.Condition{Field: "Profile.Name", Op: "=", Value: storage.StringValue("Standard User")}
	for _, tc := range []struct {
		fields []string
		where  *soql.Condition
		lookup string
	}{
		{[]string{"Id", "License.Name"}, filter, "License"},
		{[]string{"License.Name", "Id"}, filter, "License"},
		{[]string{"Id", "License.Name"}, nil, ""},
		{[]string{"Id", "License.Name", "Name"}, filter, ""},
		{[]string{"Id", "Profile.Name"}, filter, ""},
		{[]string{"Id", "License.Name"}, &soql.Condition{Field: "Profile.Name", Op: "!=", Value: filter.Value}, ""},
	} {
		p := soqlProjectionMetadata{}
		p.rememberInlineProjection(row, soql.Query{Object: row.Type, Fields: tc.fields, Where: tc.where})
		if p.heapLookupOnly != tc.lookup {
			t.Errorf("%v where %+v: lookup %q, want %q", tc.fields, tc.where, p.heapLookupOnly, tc.lookup)
		}
	}
	for _, missing := range []bool{false, true} {
		license.Fields["Name"] = Null
		if missing {
			delete(license.Fields, "Name")
		}
		p := soqlProjectionMetadata{}
		p.rememberInlineProjection(row, soql.Query{Object: row.Type, Fields: []string{"Id", "License.Name"}, Where: filter})
		if p.heapLookupOnly != "" {
			t.Errorf("missing=%t: suppressed a license without a name", missing)
		}
	}
}

func TestHeapMixedParentProjection(t *testing.T) {
	for _, reverse := range []bool{false, true} {
		child, root := Object("Account"), Object("Account")
		child.soqlProjection = &soqlProjectionMetadata{heapQuery: 1, heapRoute: heapPlainParent, heapParentRef: root.Ref, heapLookupOnly: "Owner"}
		root.soqlProjection = &soqlProjectionMetadata{heapQuery: 1, heapRoute: heapPlainParent}
		rows := []Value{child, root}
		if reverse {
			rows[0], rows[1] = rows[1], rows[0]
		}
		finishHeapParentProjection(rows)
		for _, row := range rows {
			if p := row.soqlProjection; p.heapLookupOnly != "" || p.heapParentRef != 0 || p.heapRoute.dynamic() {
				t.Errorf("reverse=%t: mixed projection kept %+v", reverse, p)
			}
		}
	}
}

func TestHeapParentProjectionAlias(t *testing.T) {
	for _, tc := range []struct {
		field string
		path  []string
		want  bool
	}{
		{"toLabel(Place__r.Shade__c) Display", []string{"Place__r", "Display"}, true},
		{"Place__r.Display", []string{"Place__r", "Display"}, false},
		{"Place__r.Shade__c", []string{"Place__r", "Shade__c"}, false},
		{"toLabel(Other__r.Shade__c) Display", []string{"Other__r", "Display"}, false},
	} {
		q := soql.Query{Fields: []string{"Place__r.Name", tc.field}}
		if got := measuredParentProjection(q, [][]string{{"Place__r", "Name"}, tc.path}); got != tc.want {
			t.Errorf("%s: measured=%t", tc.field, got)
		}
	}
}
