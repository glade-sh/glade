package dml

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// One delivery can start several interviews of a Flow. Their inserts
// share a trigger batch. A later delivery starts another one.
func TestFlowEventSaveBatch(t *testing.T) {
	org := testOrg()
	rule := storage.FlowRule{Name: "Make", Active: true, TriggerType: "PlatformEvent", Steps: []storage.FlowStep{
		{Kind: "recordCreate", RecordCreate: storage.FlowRecordCreate{Name: "Save", ObjectName: "Account", InputAssignments: []storage.WorkflowFieldUpdate{{Field: "Name", LiteralValue: "from event"}}}},
	}}
	org.Objects["Requested__e"] = storage.ObjectState{Definition: storage.ObjectDefinition{APIName: "Requested__e", Metadata: map[string]string{"publishBehavior": "PublishImmediately"}, FlowRules: []storage.FlowRule{rule}}}
	engine := NewEngine(&org)
	var batches []int
	engine.FlowDML = func(op string, rows []storage.Record, _ Options) ([]Result, error) {
		if op != "insert" {
			t.Fatalf("got %s", op)
		}
		batches = append(batches, len(rows))
		host := NewEngine(&org)
		return host.Insert(rows), nil
	}
	event := storage.Record{Object: "Requested__e"}
	for _, delivery := range [][]storage.Record{{event, event}, {event}} {
		if err := engine.ApplyPlatformEventFlows(delivery); err != nil {
			t.Fatal(err)
		}
	}
	if len(batches) != 2 || batches[0] != 2 || batches[1] != 1 || len(org.Objects["Account"].Records) != 3 {
		t.Fatalf("batches %v, saved %d", batches, len(org.Objects["Account"].Records))
	}
}
