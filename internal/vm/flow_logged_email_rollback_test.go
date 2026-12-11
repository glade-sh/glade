package vm

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestLoggedFlowEmailOccupiedTask(t *testing.T) {
	for _, spelling := range []string{"15", "canonical 18", "alternate 18"} {
		t.Run(spelling, func(t *testing.T) {
			org := storage.NewOrgState()
			storage.EnsureDeterministicPlatformData(&org)
			for _, name := range []string{"Account", "EmailMessage", "EmailMessageRelation", "Task"} {
				storage.EnsureStandardObject(&org, name)
			}
			ids := storage.NewRuntimeIDGeneratorForOrg(&org)
			first, err := ids.Next("Task")
			if err != nil {
				t.Fatal(err)
			}
			imported := first
			switch spelling {
			case "canonical 18":
				imported = storage.ID(storage.ID18(string(first)))
			case "alternate 18":
				imported = storage.ID(string(first) + "ZZZ")
			}
			fixture := storage.NewFixture()
			fixture.Objects = []storage.FixtureObject{{Name: "Task", Records: []storage.FixtureRecord{{ID: imported}}}}
			if err := storage.ApplyFixture(&org, fixture); err != nil {
				t.Fatal(err)
			}
			send := storage.FlowAction{Name: "Send", ActionType: "emailSimple", Inputs: []storage.WorkflowFieldUpdate{
				{Name: "emailAddresses", LiteralValue: "recipient@example.com"},
				{Name: "relatedRecordId", SourceField: "Id"},
				{Name: "logEmailOnSend", LiteralValue: "true"},
			}}
			accounts := org.Objects["Account"]
			accounts.Definition.FlowRules = []storage.FlowRule{{Name: "AfterSave", Active: true, TriggerType: "RecordAfterSave", RecordTriggerType: "Create",
				Steps: []storage.FlowStep{{Kind: "action", Action: send}},
			}}
			org.Objects["Account"] = accounts
			machine := New(nil)
			machine.SetOrg(&org)
			_, err = runTaskNotificationProgram(t, machine, `Database.SaveResult saved = Database.insert(new Account(Name='Parent'), false);
				System.assert(saved.isSuccess());
				Id parent = saved.getId();
				EmailMessage email = [SELECT ActivityId FROM EmailMessage WHERE RelatedToId = :parent];
				System.assertEquals(1, [SELECT COUNT() FROM Task WHERE Id = :email.ActivityId AND WhatId = :parent]);`)
			if err != nil {
				t.Fatal(err)
			}
			next, err := ids.Next("Task")
			tasks := org.Objects["Task"].Records
			if err != nil || len(tasks) != 2 || tasks[imported].ID != imported || tasks[next].ID != next {
				t.Fatal("expected the imported identity and one linked Task at the next free slot")
			}
		})
	}
}
