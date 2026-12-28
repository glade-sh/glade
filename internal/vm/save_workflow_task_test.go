package vm

import (
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// NATIVE workflow_task_and_assigned_lead/org.tsv:354-449.
// A rejected task retries within the task batch, then the source retries.
func TestSaveAttemptWorkflowTasks(t *testing.T) {
	for _, atomic := range []bool{false, true} {
		name, save, want := "partial", `
			Database.SaveResult[] saved=Database.update(rows,false);
			System.assertEquals(false,saved[0].isSuccess());
			System.assertEquals('task refused',saved[0].getErrors()[0].getMessage());
			System.assert(saved[1].isSuccess());
			System.assertEquals(2,[SELECT COUNT() FROM Task]);`, "A2 B2 T1 B1 T1 A1 B1 T1"
		if atomic {
			name, save, want = "atomic", `
			try { update rows; System.assert(false); }
			catch(DmlException e) { System.assertEquals(0,e.getDmlIndex(0)); }
			System.assertEquals(1,[SELECT COUNT() FROM Task]);`, "A2 B2 T1 B1 T1"
		}
		t.Run(name, func(t *testing.T) {
			f := newAsyncLedgerFixture(t, "journal", false)
			storage.EnsureStandardObject(f.org, "Task")
			account := f.org.Objects["Account"]
			account.Definition.WorkflowRules = []storage.WorkflowRule{{
				Name: "Reminder", Active: true,
				Criteria: []storage.WorkflowCriteriaItem{{Field: "Description", Operation: "equals", Value: "current"}},
				Tasks:    []storage.WorkflowTask{{Name: "Reminder", Subject: "marker", Status: "Not Started", Priority: "Normal"}},
			}}
			f.org.Objects["Account"] = account
			for _, trigger := range []Trigger{
				{Name: "CheckSource", Object: "Account", Timing: triggerTimingBefore, Operation: "update", Program: f.compile(`System.debug('A'+Trigger.size);`)},
				{Name: "CheckTask", Object: "Task", Timing: triggerTimingBefore, Operation: "insert", Program: f.compile(`
					if(Trigger.new[0].Subject=='marker') {
						System.debug('B'+Trigger.size);
						for(Task row:Trigger.new) {
							Id parent=row.WhatId;
							if([SELECT Name FROM Account WHERE Id=:parent].Name=='reject') row.addError('task refused');
						}
					}`)},
				{Name: "LogTask", Object: "Task", Timing: triggerTimingAfter, Operation: "insert", Program: f.compile(`if(Trigger.new[0].Subject=='marker') System.debug('T'+Trigger.size);`)},
			} {
				if err := f.machine.RegisterTrigger(trigger); err != nil {
					t.Fatal(err)
				}
			}
			result := f.run(`
				Account a=new Account(Name='bad'),b=new Account(Name='good');
				Account[] rows=new Account[]{a,b};
				insert rows;
				insert new Task(Subject='older',WhatId=a.Id,Priority='Normal',Status='Not Started');
				a.Name='reject'; a.Description='current'; b.Description='current';` + save + `
				System.assertEquals('bad',[SELECT Name FROM Account WHERE Id=:a.Id].Name);
				System.assertEquals(1,[SELECT COUNT() FROM Task WHERE Subject='older']);
				a.Name='next'; update a;
				System.assertEquals(2,[SELECT COUNT() FROM Task WHERE WhatId=:a.Id]);`)
			if got := strings.Join(result.Debug, " "); got != want+" A1 B1 T1" {
				t.Fatalf("task attempts %q", got)
			}
		})
	}
}
