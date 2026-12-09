package dml

import (
	"slices"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func flowEmailActivityTestEngine(t *testing.T) (*Engine, storage.ID, storage.ID) {
	t.Helper()
	org := storage.NewOrgState()
	for _, object := range []string{"Account", "Contact"} {
		storage.EnsureStandardObject(&org, object)
	}
	engine := NewEngine(&org)
	seed := func(object, field string) storage.ID {
		t.Helper()
		result := engine.Insert([]storage.Record{{Object: object, Fields: map[string]storage.Value{field: storage.StringValue("Recipient")}}})[0]
		if !result.Success {
			t.Fatalf("seed %s: %+v", object, result)
		}
		return result.ID
	}
	account, contact := seed("Account", "Name"), seed("Contact", "LastName")
	// Prepare the activity schema after seeding the related objects. Installing
	// another standard object can invalidate Task's record-type preparation.
	for _, name := range []string{"EmailMessageRelation", "EmailMessage", "Task"} {
		storage.EnsureStandardObject(&org, name)
	}
	return &engine, account, contact
}

func sendTestFlowEmail(engine *Engine, related storage.ID, recipient string, address bool) error {
	input := "recipientId"
	if address {
		input = "emailAddresses"
	}
	action := storage.FlowAction{Name: "Send", ActionType: "emailSimple", Inputs: []storage.WorkflowFieldUpdate{
		{Name: "emailSubject", LiteralValue: "Test send"},
		{Name: "logEmailOnSend", LiteralValue: "true"},
		{Name: "relatedRecordId", LiteralValue: string(related)},
		{Name: input, LiteralValue: recipient},
	}}
	rule := storage.FlowRule{Name: "SendEmail", Active: true, ProcessType: "AutoLaunchedFlow",
		Steps: []storage.FlowStep{{Kind: "action", Action: action}},
	}
	_, err := engine.RunAutolaunchedFlowWithOutput(rule, FlowInterviewInput{})
	return err
}

func TestFlowEmailActivityPublishesOnlyCommittedChanges(t *testing.T) {
	engine, related, _ := flowEmailActivityTestEngine(t)
	var creates []string
	engine.ChangeObserver = func(op string, _, after storage.Record) {
		if op != "CREATE" {
			t.Errorf("unexpected operation %s", op)
		}
		creates = append(creates, after.Object)
	}
	if err := sendTestFlowEmail(engine, related, "invalid-address", true); err == nil {
		t.Fatal("invalid message address was accepted")
	}
	if len(creates) != 0 {
		t.Errorf("rolled-back send published %v", creates)
	}
	for _, object := range []string{"Task", "EmailMessage", "EmailMessageRelation"} {
		if len(engine.Org.Objects[object].Records) != 0 {
			t.Errorf("rolled-back send left a %s", object)
		}
	}
	if err := sendTestFlowEmail(engine, related, "test@example.invalid", true); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(creates, []string{"Task", "EmailMessage"}) {
		t.Errorf("successful send published %v", creates)
	}
}

func TestFlowEmailActivityPreparedSendsAvoidSnapshots(t *testing.T) {
	for _, route := range []string{"address", "recipientId"} {
		t.Run(route, func(t *testing.T) {
			engine, account, contact := flowEmailActivityTestEngine(t)
			address := route == "address"
			recipient := string(contact)
			if address {
				recipient = "test@example.invalid"
			} else {
				// Recipient-ID sends do not generate address relations.
				delete(engine.Org.Objects, "EmailMessageRelation")
			}
			if !storage.StandardObjectPrepared(engine.Org, "Task") || !storage.StandardObjectPrepared(engine.Org, "EmailMessage") ||
				address && !storage.StandardObjectPrepared(engine.Org, "EmailMessageRelation") {
				t.Fatal("activity schema is not prepared for the snapshot budget")
			}
			storage.ResetCloneStats()
			const sends = 20
			for i := 0; i < sends; i++ {
				if err := sendTestFlowEmail(engine, account, recipient, address); err != nil {
					t.Fatalf("send %d: %v", i+1, err)
				}
			}
			if got := storage.SnapshotCloneStats().CloneRollbackSnapshotCalls; got != 0 {
				t.Errorf("%d prepared sends took %d rollback snapshots", sends, got)
			}
			for _, name := range []string{"Task", "EmailMessage"} {
				if got := len(engine.Org.Objects[name].Records); got != sends {
					t.Errorf("stored %d %s records, want %d", got, name, sends)
				}
			}
		})
	}
}
