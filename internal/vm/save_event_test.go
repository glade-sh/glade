package vm

import (
	"errors"
	"slices"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func saveEventMachine() *VM {
	m := New(nil)
	org := testDataOrg()
	for topic, behavior := range map[string]string{"Notice__e": "PublishAfterCommit", "Signal__e": "PublishImmediately"} {
		org.Objects[topic] = storage.ObjectState{
			Definition: storage.ObjectDefinition{APIName: topic, Metadata: map[string]string{"publishBehavior": behavior},
				Fields: map[string]storage.Field{"EventUuid": {APIName: "EventUuid", Type: storage.FieldString}}},
			Records: map[storage.ID]storage.Record{},
		}
	}
	m.SetOrg(&org)
	return m
}

// NATIVE single_topic_callbacks/org.tsv. Delivery can drain and refill
// the queue between two marks. A length cannot identify the publications.
func TestSaveAttemptEventCallbacks(t *testing.T) {
	m := saveEventMachine()
	m.EnableTestContext()
	callback, err := CompileAnonymous(`for (String id : result.getEventUuids()) insert new Account(Name=id);`)
	if err != nil {
		t.Fatal(err)
	}
	if err := m.RegisterClass(Class{Name: "Receipts", Methods: map[string]Method{
		"onSuccess": {Name: "Receipts.onSuccess", ClassName: "Receipts", ReturnType: "void", Params: []Param{{Name: "result", Type: "eventbus.SuccessResult"}}, Program: callback},
	}}); err != nil {
		t.Fatal(err)
	}
	result := &Result{}
	publish := func(topic string, n int) []string {
		t.Helper()
		rows := make([]Value, n)
		for i := range rows {
			rows[i] = Object(topic)
		}
		if _, err := m.eventBusPublish([]Value{List(rows...), Object("Receipts")}, result); err != nil {
			t.Fatal(err)
		}
		cb := m.testContext.EventPublishes
		if len(cb) == 0 || len(cb[len(cb)-1].EventUUIDs) != n {
			t.Fatal("missing callback IDs")
		}
		return slices.Clone(cb[len(cb)-1].EventUUIDs)
	}
	deliver := func() {
		t.Helper()
		body, err := CompileAnonymous("Test.getEventBus().deliver();")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := m.Execute(body); err != nil {
			t.Fatal(err)
		}
	}
	prior := publish("Notice__e", 1)
	outer := m.beginDMLRollbackPoint(true, false)
	deliver()
	if len(m.testContext.EventPublishes) != 0 || len(m.Org.Objects["Account"].Records) != 1 {
		t.Fatal("first delivery did not run the earlier callback")
	}
	inner := m.beginDMLRollbackPoint(true, false)
	ids := publish("Notice__e", 2)
	ids = append(ids, publish("Signal__e", 1)...)
	if err := m.restoreSaveAttempt(inner); err != nil {
		t.Fatal(err)
	}
	if err := m.restoreSaveAttempt(outer); err != nil {
		t.Fatal(err)
	}
	if got := len(m.testContext.PlatformEvents); got != 3 {
		t.Fatalf("pending %d, want 3", got)
	}
	if len(m.testContext.EventPublishes) != 2 || m.testContext.PlatformEventPublishes != 4 {
		t.Fatalf("pending callbacks %d, publications %d", len(m.testContext.EventPublishes), m.testContext.PlatformEventPublishes)
	}
	deliver()
	deliver()
	seen := map[string]int{}
	for _, a := range m.Org.Objects["Account"].Records {
		seen[a.Fields["Name"].String]++
	}
	for _, id := range ids {
		if id == "" || seen[id] != 1 {
			t.Fatalf("callback count %d", seen[id])
		}
	}
	if seen[prior[0]] > 1 || len(m.testContext.EventPublishes) != 0 {
		t.Fatal("delivered callback was requeued")
	}
}

// NATIVE publication_callbacks/org.tsv. One callback cannot span topics.
func TestSaveAttemptMixedTopicCallback(t *testing.T) {
	m := saveEventMachine()
	m.EnableTestContext()
	_, err := m.eventBusPublish([]Value{List(Object("Signal__e"), Object("Notice__e")), Object("Receipts")}, &Result{})
	var fault *apexThrowError
	if !errors.As(err, &fault) || fault.value.Type != "System.UnexpectedException" || fault.Error() != "All events in the sObject list must be from the same event topic to use the publish callback" {
		t.Fatalf("mixed callback error = %v", err)
	}
	if len(m.testContext.PlatformEvents) != 0 || len(m.testContext.EventPublishes) != 0 {
		t.Fatal("rejected list queued")
	}
}

// v0.5.4 accepts several topics with an access level, and no native row covers
// this overload. Each topic has its own outcome after a rollback.
func TestMixedTopicCallbackWithAccessLevel(t *testing.T) {
	for _, api := range []string{"49.0", "50.0", "62.0", "68.0"} {
		mixed := func(m *VM) {
			t.Helper()
			m.currentMethod = Method{APIVersion: api, SavedAPIVersion: api}
			rows, err := m.eventBusPublishRoute([]Value{List(Object("Signal__e"), Object("Notice__e"), Object("Signal__e")), Object("Receipts")}, &Result{}, true, eventBusPublishAccessLevel)
			if err != nil || len(rows.Coll.GetList()) != 3 {
				t.Fatalf("API %s: mixed publication = %v", api, err)
			}
		}
		m := saveEventMachine()
		point := m.beginDMLRollbackPoint(true, false)
		mixed(m)
		if err := m.restoreSaveAttempt(point); err != nil {
			t.Fatal(err)
		}
		got := map[bool]int{}
		for _, job := range m.localAsyncJobs {
			if job.publishCallback != nil {
				got[job.publishCallback.Fail] += len(job.publishCallback.EventUUIDs)
			}
		}
		if got[false] != 2 || got[true] != 1 {
			t.Fatalf("API %s: %d successes and %d failures, want the two immediate events to succeed", api, got[false], got[true])
		}
		m = saveEventMachine()
		m.EnableTestContext()
		mixed(m)
		if test := m.testContext; len(test.PlatformEvents) != 3 || len(test.EventPublishes) != 1 || len(test.EventPublishes[0].EventUUIDs) != 3 {
			t.Fatalf("API %s: the test did not queue the events and their callback", api)
		}
	}
}

// A callback is copied as a Queueable is: one object stays one object.
func TestPublishCallbackKeepsSharedReferences(t *testing.T) {
	m := saveEventMachine()
	node := Object("Box")
	const depth = 12
	for range depth {
		next := Object("Box")
		next.Fields["left"], next.Fields["right"] = node, node
		node = next
	}
	m.queuePublishCallback("Notice__e", node, nil)
	copied := m.localAsyncJobs[0].publishCallback.Callback
	refs := map[uint64]bool{}
	var visit func(Value)
	visit = func(v Value) {
		if refs[v.Ref] {
			return
		}
		refs[v.Ref] = true
		for _, child := range v.Fields {
			visit(child)
		}
	}
	visit(copied)
	if copied.Ref == node.Ref || len(refs) != depth+1 {
		t.Fatalf("%d objects in the copy, want %d new ones", len(refs), depth+1)
	}
}

func TestSaveAttemptLocalEventReceipts(t *testing.T) {
	m := saveEventMachine()
	var seen []string
	m.ObserveLocalPlatformEvents(func(row storage.Record) { seen = append(seen, row.Fields["EventUuid"].String) })
	publish := func(topic, uuid string) {
		m.observeLocalPlatformEvents([]storage.Record{{Object: topic, Fields: map[string]storage.Value{"EventUuid": storage.StringValue(uuid)}}})
	}
	publish("Notice__e", "prior")
	point := m.beginDMLRollbackPoint(true, false)
	publish("Notice__e", "discard")
	publish("Signal__e", "immediate")
	subscriber := m.asyncMark()
	publish("Notice__e", "subscriber")
	m.commitAsyncSince(subscriber, asyncSubscriberCommit)
	publish("Notice__e", "later")
	if err := m.restoreSaveAttempt(point); err != nil {
		t.Fatal(err)
	}
	m.DeliverCommittedLocalPlatformEvents()
	m.DeliverCommittedLocalPlatformEvents()
	if !slices.Equal(seen, []string{"immediate", "prior", "subscriber"}) {
		t.Fatalf("receipts %v", seen)
	}
}

// NATIVE parent_publication_commit/org.tsv:36-41,60-65,84-89,108-113.
// The host drains after the save. Only the discarded notice fails.
func TestSaveAttemptLocalPublishCallbacks(t *testing.T) {
	m := saveEventMachine()
	methods := map[string]Method{}
	for name, typ := range map[string]string{"onSuccess": "SuccessResult", "onFailure": "FailureResult"} {
		callback, err := CompileAnonymous("for (String id : result.getEventUuids()) insert new Account(Name='" + name + "'+id);")
		if err != nil {
			t.Fatal(err)
		}
		methods[name] = Method{Name: "Receipts." + name, ClassName: "Receipts", ReturnType: "void", Params: []Param{{Name: "result", Type: "eventbus." + typ}}, Program: callback}
	}
	if err := m.RegisterClass(Class{Name: "Receipts", Methods: methods}); err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{}
	result := &Result{}
	publish := func(topic, outcome string) {
		t.Helper()
		row, err := m.eventBusPublish([]Value{Object(topic), Object("Receipts")}, result)
		if err != nil {
			t.Fatal(err)
		}
		if row.Fields["errors"].Coll.GetList()[0].Fields["statusCode"].Text != "OPERATION_WITH_CALLBACK_ENQUEUED" {
			t.Error("missing callback acknowledgement")
		}
		uuid := row.Fields[sobjectEventOperationIDField].Text
		if uuid == "" || want[outcome+uuid] {
			t.Fatal("missing or repeated event identity")
		}
		want[outcome+uuid] = true
	}
	publish("Notice__e", "onSuccess")
	outer := m.beginDMLRollbackPoint(true, false)
	inner := m.beginDMLRollbackPoint(true, false)
	publish("Notice__e", "onFailure")
	publish("Signal__e", "onSuccess")
	m.finishDMLRollbackPoint(inner)
	if err := m.restoreSaveAttempt(outer); err != nil {
		t.Fatal(err)
	}
	publish("Notice__e", "onSuccess")
	publish("Signal__e", "onSuccess")
	if len(m.Org.Objects["Account"].Records) != 0 {
		t.Fatal("callback ran before drain")
	}
	for range 2 {
		if err := m.DrainAsync(result); err != nil {
			t.Fatal(err)
		}
	}
	for _, a := range m.Org.Objects["Account"].Records {
		key := a.Fields["Name"].String
		if !want[key] {
			t.Fatal("unexpected or repeated callback")
		}
		delete(want, key)
	}
	if len(want) != 0 {
		t.Fatalf("%d callbacks missing", len(want))
	}
}
