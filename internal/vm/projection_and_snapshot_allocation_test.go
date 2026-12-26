package vm

import (
	"fmt"
	"reflect"
	"runtime"
	"testing"

	"github.com/glade-sh/glade/internal/project"
)

func TestPrivacyGlobalDescribeReusesProjection(t *testing.T) {
	machine := newFinanceOrderProbeVM("58.0")
	machine.Org.Features = []string{project.StandardFieldEditionDeveloper, project.PlainDeveloperObjectShape}
	machine.EnableTestContext()
	machine.currentClass = "PrivacyProbe"
	machine.currentMethod = Method{ClassName: machine.currentClass, APIVersion: "58.0"}

	first := machine.globalDescribeMapValue()
	second := machine.globalDescribeMapValue()
	hidden := mapKey(String("privacyrtbfrequest"))
	if _, found := first.Coll.GetMap()[hidden]; found {
		t.Fatal("API 58 projection included PrivacyRTBFRequest")
	}
	if first.Ref == second.Ref {
		t.Fatal("separate calls returned the same map identity")
	}
	if !sameMapBacking(first.Coll.GetMap(), second.Coll.GetMap()) || !sameMapBacking(first.Coll.GetMapKeys(), second.Coll.GetMapKeys()) {
		t.Fatal("repeated lookup rebuilt the projected map or its key metadata")
	}

	machine.prepareSharedMapMutation(&first)
	clear(first.Coll.GetMap())
	if len(second.Coll.GetMap()) == 0 || len(machine.globalDescribeMapValue().Coll.GetMap()) != len(second.Coll.GetMap()) {
		t.Fatal("clearing one view changed another")
	}

	key := String("private")
	if _, _, err := machine.callValueMember("", machine.schemaGlobalDescribe(), "put", []Value{key, sObjectTypeToken("Account")}, &Result{}); err != nil {
		t.Fatal(err)
	}
	afterInsert := machine.globalDescribeMapValue()
	if _, found := afterInsert.Coll.GetMap()[mapKey(key)]; !found {
		t.Fatal("a raw map write was missing from the next projected view")
	}
	if _, _, err := machine.callValueMember("", machine.schemaGlobalDescribe(), "put", []Value{key, sObjectTypeToken("Contact")}, &Result{}); err != nil {
		t.Fatal(err)
	}
	if got := machine.globalDescribeMapValue().Coll.GetMap()[mapKey(key)].Fields["object"].Text; got != "Contact" {
		t.Fatalf("after raw overwrite, view has %q, want Contact", got)
	}
	if got := afterInsert.Coll.GetMap()[mapKey(key)].Fields["object"].Text; got != "Account" {
		t.Fatalf("raw overwrite changed retained view to %q", got)
	}
	if _, found := second.Coll.GetMap()[mapKey(key)]; found {
		t.Fatal("a raw map write changed a retained view")
	}
	// App/module holders can add an alias that named Apex must still omit.
	alias := String("PrivacyRTBFRequest")
	if _, _, err := machine.callValueMember("", machine.schemaGlobalDescribe(), "put", []Value{alias, sObjectTypeToken("Account")}, &Result{}); err != nil {
		t.Fatal(err)
	}
	if _, found := machine.globalDescribeMapValue().Coll.GetMap()[mapKey(alias)]; found {
		t.Fatal("projected view exposed a hidden alias from the raw map")
	}
	if _, _, err := machine.callValueMember("", machine.schemaGlobalDescribe(), "clear", nil, &Result{}); err != nil {
		t.Fatal(err)
	}
	empty := machine.globalDescribeMapValue()
	if _, _, err := machine.callValueMember("", machine.schemaGlobalDescribe(), "put", []Value{key, sObjectTypeToken("Account")}, &Result{}); err != nil {
		t.Fatal(err)
	}
	if len(empty.Coll.GetMap()) != 0 || len(empty.Coll.GetMapKeys()) != 0 {
		t.Fatal("a later raw write reached a retained empty projection")
	}
}

func TestPaginationCursorAllocatesOnePageBuffer(t *testing.T) {
	const count = 4096
	cursor := Object("Database.PaginationCursor")
	cursor.Fields["Records"] = List(make([]Value, count)...)
	machine := New(nil)
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	page, _, _, _, err := machine.databaseCursorFetch(cursor, "fetchPage", []Value{Int(0), Int(count)}, false)
	runtime.ReadMemStats(&after)
	if err != nil || len(page.Fields["records"].Coll.GetList()) != count {
		t.Fatalf("fetchPage returned %d rows, err = %v", len(page.Fields["records"].Coll.GetList()), err)
	}
	// Leave half a page of slack for the result fields and limit counters.
	pageBytes := uint64(count * reflect.TypeFor[Value]().Size())
	if allocated := after.TotalAlloc - before.TotalAlloc; allocated > pageBytes*3/2 {
		t.Fatalf("fetchPage allocated %d bytes for a %d-byte result slice", allocated, pageBytes)
	}
}

func TestCommittedQueueableDrainCopiesPendingQueueOnce(t *testing.T) {
	const callbacks = 50
	program, err := CompileAnonymous("System.assert(true);")
	if err != nil {
		t.Fatal(err)
	}
	drain := func(pending int) uint64 {
		machine := New(nil)
		org := testDataOrg()
		machine.SetOrg(&org)
		if err := machine.RegisterClass(Class{Name: "Worker", Methods: map[string]Method{
			"execute": {Name: "Worker.execute", ClassName: "Worker", ReturnType: "void", Program: program},
		}}); err != nil {
			t.Fatal(err)
		}
		// Jobs before the start index stay in the queue throughout the drain.
		jobs := make([]AsyncJob, pending+callbacks)
		for i := range callbacks {
			jobs[pending+i] = AsyncJob{ID: fmt.Sprintf("707%012d", i+1), Kind: "Queueable", Object: Object("Worker")}
		}
		var draining, chained bool
		var before, after runtime.MemStats
		runtime.ReadMemStats(&before)
		err := machine.drainAsyncJobsFrom(&Result{}, &jobs, pending, &draining, &chained, false, asyncPersistence{checkpoint: func() error { return nil }}, drainUnbounded)
		runtime.ReadMemStats(&after)
		if err != nil || len(jobs) != pending || machine.asyncJobsProcessed != callbacks {
			t.Fatalf("drained %d callbacks, %d pending, err = %v", machine.asyncJobsProcessed, len(jobs), err)
		}
		return after.TotalAlloc - before.TotalAlloc
	}
	const pending = 128
	// Warm both shapes so first-use allocations do not inflate the baseline.
	drain(0)
	drain(pending)
	baseline := drain(0)
	withPending := drain(pending)
	// Each committed callback needs one rollback snapshot. Allow 50% for
	// allocator rounding and variation in the callback's fixed costs.
	snapshotBytes := uint64(callbacks * pending * reflect.TypeFor[AsyncJob]().Size())
	if withPending > baseline+snapshotBytes*3/2 {
		t.Fatalf("drain allocated %d extra bytes for %d bytes of pending snapshots", withPending-baseline, snapshotBytes)
	}
}

func TestProjectedGlobalDescribeSharedTokenWrites(t *testing.T) {
	for _, shape := range []struct {
		name     string
		api      string
		features []string
	}{
		{"Privacy", "58.0", []string{project.StandardFieldEditionDeveloper, project.PlainDeveloperObjectShape}},
		{"Knowledge", "67.0", []string{project.StandardFieldEditionDeveloper, "Knowledge", "KnowledgeEnabled"}},
	} {
		org := describeShareOrg()
		org.Features = shape.features
		base, template := describeSharePrimedBaseWithOrg(t, org)
		for _, probe := range []struct {
			name  string
			setup string
			check string
		}{
			{"listAliases", `List<Map<String, Schema.SObjectType>> aliases = new List<Map<String, Schema.SObjectType>>{holder, holder};`, `
System.assertEquals('Contact', String.valueOf(aliases[0].get('account')), 'first list slot');
System.assertEquals('Contact', String.valueOf(aliases[1].get('account')), 'second list slot');`},
			{"retainedKeys", `Set<String> keys = holder.keySet();`, `
System.assert(keys.remove('contact'));
System.assert(!holder.containsKey('contact'));
System.assertEquals('Contact', String.valueOf(holder.get('account')), 'holder after key removal');`},
		} {
			t.Run(shape.name+"/"+probe.name, func(t *testing.T) {
				machine := describeShareClone(base, template)
				source := `Map<String, Schema.SObjectType> holder = Schema.getGlobalDescribe();
` + probe.setup + `
Schema.SObjectType token = holder.get('account');
token.object = 'Contact';
System.assertEquals('Contact', String.valueOf(holder.get('account')), 'holder after token edit');
` + probe.check
				program, err := CompileAnonymousWithOptions(source, CompileOptions{APIVersion: shape.api})
				if err != nil {
					t.Fatal(err)
				}
				if _, err := machine.ExecuteTestInClass(program, "ProjectionProbe"); err != nil {
					t.Fatal(err)
				}
			})
		}
	}
}
