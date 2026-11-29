package resource

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/typesys"
)

func subscriberRecord(name, topic, source string) storage.Record {
	return storage.Record{Object: "EventBusSubscriber", MetadataSourceUnit: source, Fields: map[string]storage.Value{
		"Name": storage.StringValue(name), "Topic": storage.StringValue(topic),
		"Type": storage.StringValue("ApexTrigger"), "Status": storage.StringValue("Running"),
		"Position": storage.IntegerValue(1),
	}}
}

func projectSubscriberOrg(t *testing.T, records ...storage.Record) *storage.OrgState {
	t.Helper()
	org := &storage.OrgState{}
	storage.EnsureStandardObject(org, "EventBusSubscriber")
	state := org.Objects["EventBusSubscriber"]
	state.SetRecords(map[storage.ID]storage.Record{})
	for i, record := range records {
		id := storage.ID("0Y0000000000" + string(rune('A'+i)) + "AAA")
		record.ID = id
		state.PutRecord(id, record)
	}
	org.Objects["EventBusSubscriber"] = state
	return org
}

func subscriberNames(org *storage.OrgState) map[string]bool {
	out := map[string]bool{}
	for _, record := range org.Objects["EventBusSubscriber"].Records {
		out[record.Fields["Name"].String] = true
	}
	return out
}

func TestSyncProjectEventSubscribersNilInputs(t *testing.T) {
	SyncProjectEventSubscribers(nil, &storage.OrgState{})
	SyncProjectEventSubscribers(&storage.OrgState{}, nil)
	org := &storage.OrgState{}
	SyncProjectEventSubscribers(org, &storage.OrgState{})
	if _, ok := org.Objects["EventBusSubscriber"]; ok {
		t.Fatal("nothing to sync must not create the object")
	}
}

func TestSyncProjectEventSubscribersReplacesOwnedRowsOnly(t *testing.T) {
	source := storage.ProjectEventSubscriberSource + "01q000000000001AAA"
	projectOrg := projectSubscriberOrg(t,
		subscriberRecord("TriggerB", "Order__e", source),
		subscriberRecord("TriggerA", "Order__e", source),
		subscriberRecord("Unrelated", "Order__e", ""),
	)
	org := projectSubscriberOrg(t,
		subscriberRecord("Stale", "Old__e", storage.ProjectEventSubscriberSource+"01q000000000009AAA"),
		subscriberRecord("Existing", "Keep__e", ""),
	)
	SyncProjectEventSubscribers(org, projectOrg)
	names := subscriberNames(org)
	if !names["TriggerA"] || !names["TriggerB"] || !names["Existing"] || names["Stale"] || names["Unrelated"] {
		t.Fatalf("names after sync = %v", names)
	}
	for id, record := range org.Objects["EventBusSubscriber"].Records {
		if record.ID != id || id == "" {
			t.Fatalf("record %q has id %q", id, record.ID)
		}
	}

	// Syncing the same projection again keeps the same identities.
	before := map[string]storage.ID{}
	for id, record := range org.Objects["EventBusSubscriber"].Records {
		before[record.Fields["Name"].String] = id
	}
	SyncProjectEventSubscribers(org, projectOrg)
	for id, record := range org.Objects["EventBusSubscriber"].Records {
		if before[record.Fields["Name"].String] != id {
			t.Fatalf("%s changed id from %q to %q", record.Fields["Name"].String, before[record.Fields["Name"].String], id)
		}
	}
}

func TestSyncProjectEventSubscribersSkipsNameCollisionWithUnownedRow(t *testing.T) {
	source := storage.ProjectEventSubscriberSource + "01q000000000001AAA"
	projectOrg := projectSubscriberOrg(t, subscriberRecord("Same", "Order__e", source))
	org := projectSubscriberOrg(t, subscriberRecord("Same", "Order__e", ""))
	SyncProjectEventSubscribers(org, projectOrg)
	if got := len(org.Objects["EventBusSubscriber"].Records); got != 1 {
		t.Fatalf("records = %d, want only the unowned row", got)
	}
}

func TestSyncProjectEventSubscribersRemovesOwnedRowsWhenNoneDesired(t *testing.T) {
	source := storage.ProjectEventSubscriberSource + "01q000000000001AAA"
	org := projectSubscriberOrg(t, subscriberRecord("Owned", "Order__e", source), subscriberRecord("Keep", "Order__e", ""))
	SyncProjectEventSubscribers(org, &storage.OrgState{})
	names := subscriberNames(org)
	if names["Owned"] || !names["Keep"] {
		t.Fatalf("names = %v", names)
	}

	// With nothing owned and nothing desired the object is left alone.
	org = projectSubscriberOrg(t, subscriberRecord("Keep", "Order__e", ""))
	SyncProjectEventSubscribers(org, &storage.OrgState{})
	if !subscriberNames(org)["Keep"] {
		t.Fatal("unowned rows must remain")
	}
}

func TestApplyProjectEventSubscribersWithoutEventTriggers(t *testing.T) {
	if err := ApplyProjectEventSubscribers(nil, typesys.Index{}, nil); err != nil {
		t.Fatalf("nil org: %v", err)
	}
	source := storage.ProjectEventSubscriberSource + "01q000000000001AAA"
	org := projectSubscriberOrg(t, subscriberRecord("Owned", "Order__e", source), subscriberRecord("Keep", "Order__e", ""))
	if err := ApplyProjectEventSubscribers(org, typesys.Index{}, nil); err != nil {
		t.Fatal(err)
	}
	names := subscriberNames(org)
	if names["Owned"] || !names["Keep"] {
		t.Fatalf("names = %v", names)
	}
}

func TestEventSubscriberKeyIsCaseInsensitive(t *testing.T) {
	a := subscriberRecord("Name", "Topic__e", "")
	b := subscriberRecord("NAME", "topic__E", "")
	if eventSubscriberKey(a) != eventSubscriberKey(b) {
		t.Fatal("subscriber keys must ignore case")
	}
}
