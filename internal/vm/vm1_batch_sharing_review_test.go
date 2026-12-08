package vm

import (
	"fmt"
	"runtime"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/ir"
	"github.com/glade-sh/glade/internal/storage"
)

func TestCommittedReadOnlyBatchScopesBoundSharingWork(t *testing.T) {
	const rows, chunks = 2048, 128
	machine := committedBatchSharingMachine(t, rows)
	submission := committedBatchSharingSubmission(t, machine, chunks, "System.assertEquals(1, scope.size());")
	result, err := machine.Execute(submission)
	if err != nil {
		t.Fatal(err)
	}

	// The budget covers the whole drain, including query materialization,
	// worker records, and the start and final sharing reconciliations.
	// Rebuilding rule/share maps per read-only chunk exceeds it.
	const allocationBudget = 32 << 20
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	if err := machine.DrainCommittedAsync(&result, func() error { return nil }); err != nil {
		t.Fatal(err)
	}
	runtime.ReadMemStats(&after)
	if got := after.TotalAlloc - before.TotalAlloc; got > allocationBudget {
		t.Fatalf("read-only batch allocated %d bytes, budget %d", got, allocationBudget)
	}

	assertCommittedBatchSharingChunks(t, machine, chunks)
}

func TestFailedBatchPublicationsBoundSharingWork(t *testing.T) {
	const rows, chunks = 2048, 128
	machine := committedBatchSharingMachine(t, rows)
	const event = "UnobservedSignal__e"
	machine.Org.Objects[event] = storage.ObjectState{Definition: storage.ObjectDefinition{
		APIName: event, KeyPrefix: "e00", Metadata: map[string]string{"publishBehavior": "PublishAfterCommit"},
	}}
	submission := committedBatchSharingSubmission(t, machine, chunks, `
		System.assert(EventBus.publish(new UnobservedSignal__e()).isSuccess());
		System.assert(false, 'expected phase fault');
	`)
	result, err := machine.Execute(submission)
	if err != nil {
		t.Fatal(err)
	}
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	if err := machine.DrainCommittedAsync(&result, func() error { return nil }); err != nil {
		t.Fatal(err)
	}
	runtime.ReadMemStats(&after)
	allocated := after.TotalAlloc - before.TotalAlloc
	t.Logf("drain allocated %d bytes", allocated)
	if allocated > 32<<20 {
		t.Errorf("drain allocated %d bytes, budget %d", allocated, 32<<20)
	}
	for _, row := range machine.Org.Objects["AsyncApexJob"].Records {
		if row.Fields["JobType"].String == "BatchApex" {
			if row.Fields["NumberOfErrors"].Integer != chunks || row.Fields["JobItemsProcessed"].Integer != chunks ||
				!strings.Contains(row.Fields["ExtendedStatus"].String, "expected phase fault") {
				t.Fatalf("unexpected batch outcome: errors=%d processed=%d detail=%q", row.Fields["NumberOfErrors"].Integer,
					row.Fields["JobItemsProcessed"].Integer, row.Fields["ExtendedStatus"].String)
			}
			return
		}
	}
	t.Fatal("missing BatchApex parent")
}

func TestCommittedBatchScopeWritesShareBeforeNextChunk(t *testing.T) {
	machine := committedBatchSharingMachine(t, 2)
	submission := committedBatchSharingSubmission(t, machine, 2, `
		Case current = (Case) scope[0];
		if (current.Id == '500000000000001') {
			current.Subject = 'No longer matches';
			update current;
		} else {
			Id first = '500000000000001';
			System.assertEquals(0, [SELECT COUNT() FROM CaseShare WHERE CaseId = :first AND RowCause = 'Rule']);
		}
	`)
	result, err := machine.Execute(submission)
	if err != nil {
		t.Fatal(err)
	}
	if err := machine.DrainCommittedAsync(&result, func() error { return nil }); err != nil {
		t.Fatal(err)
	}
	assertCommittedBatchSharingChunks(t, machine, 2)
}

func TestCommittedBatchScopeSeesImmediateSubscriberSharing(t *testing.T) {
	for _, state := range []string{"versioned", "unversioned"} {
		t.Run(state, func(t *testing.T) {
			machine := committedBatchSharingMachine(t, 2)
			if state == "unversioned" {
				cases := machine.Org.Objects["Case"]
				machine.Org.Objects["Case"] = storage.ObjectState{Definition: cases.Definition, Records: cases.Records}
			}
			registerBatchSharingSubscriber(t, machine)
			submission := committedBatchSharingSubmission(t, machine, 2, `
				Case current = (Case) scope[0];
				Id first = '500000000000001';
				if (current.Id == first) {
					EventBus.publish(new BatchSharingUpdate__e());
				} else {
					Case changed = [SELECT Subject FROM Case WHERE Id = :first];
					System.assertEquals('No longer matches', changed.Subject);
					System.assertEquals(0, [SELECT COUNT() FROM CaseShare WHERE CaseId = :first AND RowCause = 'Rule']);
				}
			`)
			result, err := machine.Execute(submission)
			if err != nil {
				t.Fatal(err)
			}
			if err := machine.DrainCommittedAsync(&result, func() error { return nil }); err != nil {
				t.Fatal(err)
			}
			assertCommittedBatchSharingChunks(t, machine, 2)
		})
	}
}

func TestFailedBatchChunkSubscriberSharingSurvivesRollback(t *testing.T) {
	machine := committedBatchSharingMachine(t, 3)
	registerBatchSharingSubscriber(t, machine)
	submission := committedBatchSharingSubmission(t, machine, 3, `
        Case current = (Case)scope[0];
        Id first = '500000000000001';
        if (current.Id == first) {
            EventBus.publish(new BatchSharingUpdate__e());
            System.assert(false, 'first chunk fails');
        } else {
            Case changed = [SELECT Subject FROM Case WHERE Id = :first];
            System.assertEquals('No longer matches', changed.Subject);
            System.assertEquals(0, [SELECT COUNT() FROM CaseShare WHERE CaseId = :first AND RowCause = 'Rule']);
        }
    `)
	result, err := machine.Execute(submission)
	if err != nil {
		t.Fatal(err)
	}
	if err := machine.DrainCommittedAsync(&result, func() error { return nil }); err != nil {
		t.Fatal(err)
	}
	assertOneFailedSharingChunk(t, machine)
}

func TestFailedQueryLocatorChunkErrorTriggerReconcilesSharing(t *testing.T) {
	machine := committedBatchSharingMachine(t, 3)
	registerCaseUpdateTrigger(t, machine, "BatchApexErrorEvent")
	submission := committedBatchSharingSubmission(t, machine, 3, `
		Case current = (Case)scope[0];
		Id first = '500000000000001';
		if (current.Id == first) {
			System.assert(false, 'first chunk fails');
		} else if (current.Id == '500000000000003') {
			Case changed = [SELECT Subject FROM Case WHERE Id = :first];
			System.assertEquals('No longer matches', changed.Subject);
			System.assertEquals(0, [SELECT COUNT() FROM CaseShare WHERE CaseId = :first AND RowCause = 'Rule']);
		}
	`, "Database.RaisesPlatformEvents")
	result, err := machine.Execute(submission)
	if err != nil {
		t.Fatal(err)
	}
	if err := machine.DrainCommittedAsync(&result, func() error { return nil }); err != nil {
		t.Fatal(err)
	}
	assertOneFailedSharingChunk(t, machine)
}

func assertOneFailedSharingChunk(t *testing.T, machine *VM) {
	t.Helper()
	for _, row := range machine.Org.Objects["AsyncApexJob"].Records {
		if row.Fields["JobType"].String == "BatchApex" {
			if got := row.Fields["NumberOfErrors"].Integer; got != 1 || row.Fields["JobItemsProcessed"].Integer != 3 {
				t.Fatalf("expected one failed chunk out of three, got %d errors and %d processed", got, row.Fields["JobItemsProcessed"].Integer)
			}
			return
		}
	}
	t.Fatal("missing BatchApex parent")
}

func registerBatchSharingSubscriber(t *testing.T, machine *VM) {
	t.Helper()
	const event = "BatchSharingUpdate__e"
	machine.Org.Objects[event] = storage.ObjectState{
		Definition: storage.ObjectDefinition{
			APIName: event, KeyPrefix: "e00",
			Metadata: map[string]string{"publishBehavior": "PublishImmediately"},
		},
		Records: map[storage.ID]storage.Record{},
	}
	registerCaseUpdateTrigger(t, machine, event)
}

func registerCaseUpdateTrigger(t *testing.T, machine *VM, event string) {
	t.Helper()
	trigger, err := CompileAnonymous(`
				Id first = '500000000000001';
				Case changed = [SELECT Id, Subject FROM Case WHERE Id = :first];
				changed.Subject = 'No longer matches';
				update changed;
			`)
	if err != nil {
		t.Fatal(err)
	}
	if err := machine.RegisterTrigger(Trigger{
		Name: "BatchSharingUpdateTrigger", Object: event, Timing: triggerTimingAfter,
		Operation: "insert", Program: trigger,
	}); err != nil {
		t.Fatal(err)
	}
}

func committedBatchSharingMachine(t *testing.T, rows int) *VM {
	t.Helper()
	org := storage.NewOrgState()
	for _, name := range []string{"Case", "CaseShare", "Group"} {
		storage.EnsureStandardObject(&org, name)
	}
	const groupID = storage.ID("00G000000000001")
	group := org.Objects["Group"]
	group.PutRecord(groupID, storage.Record{ID: groupID, Object: "Group", Fields: map[string]storage.Value{
		"DeveloperName": storage.StringValue("BatchReaders"),
		"Type":          storage.StringValue("Regular"),
	}})
	org.Objects["Group"] = group
	cases, shares := org.Objects["Case"], org.Objects["CaseShare"]
	cases.Definition.CriteriaSharingRules = []storage.CriteriaSharingRule{{
		Name: "MatchingCases", TargetGroup: "BatchReaders", AccessLevel: "Read",
		Criteria: []storage.CriteriaSharingCondition{{Field: "Subject", Operation: "equals", Value: "Match"}},
	}}
	for i := 1; i <= rows; i++ {
		caseID := storage.ID(fmt.Sprintf("500%012d", i))
		shareID := storage.ID(fmt.Sprintf("00o%012d", i))
		cases.PutRecord(caseID, storage.Record{ID: caseID, Object: "Case", Fields: map[string]storage.Value{
			"Subject": storage.StringValue("Match"), "Status": storage.StringValue("New"), "Origin": storage.StringValue("Web"),
		}})
		shares.PutRecord(shareID, storage.Record{ID: shareID, Object: "CaseShare", CriteriaSharingOwned: true, Fields: map[string]storage.Value{
			"CaseId": storage.IDValue(caseID), "UserOrGroupId": storage.IDValue(groupID),
			"CaseAccessLevel": storage.StringValue("Read"), "RowCause": storage.StringValue("Rule"),
		}})
	}
	org.Objects["Case"], org.Objects["CaseShare"] = cases, shares
	machine := New(nil)
	machine.SetOrg(&org)
	return machine
}

func committedBatchSharingSubmission(t *testing.T, machine *VM, chunks int, execute string, interfaces ...string) ir.Program {
	t.Helper()
	compile := func(source string) ir.Program {
		program, err := CompileAnonymous(source)
		if err != nil {
			t.Fatal(err)
		}
		return program
	}
	const name = "SharingWorkBatch"
	context := Param{Name: "context", Type: "Database.BatchableContext"}
	start := compile(fmt.Sprintf("return Database.getQueryLocator([SELECT Id, Subject FROM Case ORDER BY Id LIMIT %d]);", chunks))
	if err := machine.RegisterClass(Class{Name: name, Interfaces: append([]string{"Database.Batchable<SObject>"}, interfaces...), Methods: map[string]Method{
		"start":   {Name: name + ".start", ClassName: name, ReturnType: "Database.QueryLocator", Params: []Param{context}, Program: start},
		"execute": {Name: name + ".execute", ClassName: name, ReturnType: "void", Params: []Param{context, {Name: "scope", Type: "List<SObject>"}}, Program: compile(execute)},
		"finish":  {Name: name + ".finish", ClassName: name, ReturnType: "void", Params: []Param{context}},
	}}); err != nil {
		t.Fatal(err)
	}
	return compile("Database.executeBatch(new SharingWorkBatch(), 1);")
}

func assertCommittedBatchSharingChunks(t *testing.T, machine *VM, want int) {
	t.Helper()
	for _, row := range machine.Org.Objects["AsyncApexJob"].Records {
		if row.Fields["JobType"].String != "BatchApex" {
			continue
		}
		if row.Fields["Status"].String != "Completed" || row.Fields["NumberOfErrors"].Integer != 0 ||
			row.Fields["JobItemsProcessed"].Integer != int64(want) {
			t.Fatalf("batch status=%v processed=%v errors=%v detail=%v", row.Fields["Status"], row.Fields["JobItemsProcessed"], row.Fields["NumberOfErrors"], row.Fields["ExtendedStatus"])
		}
		return
	}
	t.Fatal("missing BatchApex parent job")
}
