package vm

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// Exercise the same terminal save from record and child interviews.
// NATIVE flow_save_boundaries/org.tsv parents2false and parents2true.
func TestFlowRecordBatchTargets(t *testing.T) {
	for _, bound := range []bool{false, true} {
		t.Run(map[bool]string{false: "interpreter", true: "bound"}[bound], func(t *testing.T) {
			t.Cleanup(SetBoundTier(bound))
			for _, op := range []string{"update", "delete"} {
				for _, route := range []string{"direct", "child"} {
					t.Run(op+"/"+route, func(t *testing.T) {
						match := []storage.WorkflowCriteriaItem{{Field: "Name", Operation: "equals", SourceField: "Name"}}
						step := storage.FlowStep{Kind: "recordDelete", RecordDelete: storage.FlowRecordDelete{Name: "Save", ObjectName: "FC__c", Criteria: match}}
						if op == "update" {
							step = storage.FlowStep{Kind: "recordUpdate", RecordUpdate: storage.FlowRecordUpdate{Name: "Save", ObjectName: "FC__c", Criteria: match, InputAssignments: []storage.WorkflowFieldUpdate{{Field: "Tag__c", LiteralValue: "updated"}}}}
						}
						var child storage.FlowRule
						if route == "child" {
							child = storage.FlowRule{Name: "Child", Active: true, ProcessType: "AutoLaunchedFlow", Steps: []storage.FlowStep{step}}
							step = storage.FlowStep{Kind: "subflow", Subflow: storage.FlowSubflow{Name: "Call", FlowName: child.Name}}
						}
						machine := flowCreateInputVM(t, []storage.FlowStep{step})
						if route == "child" {
							machine.Org.Metadata.Flows = []storage.FlowRule{child}
						}
						machine.SetLimitMode(LimitModeStrict)
						runFlowCreateInput(t, machine, `
                            insert new List<FC__c>{new FC__c(Name='red'),new FC__c(Name='blue')};
                            Integer statements=Limits.getDmlStatements(), rows=Limits.getDmlRows();
                            insert new List<Account>{new Account(Name='red'),new Account(Name='blue')};
                            System.assertEquals(statements+2, Limits.getDmlStatements());
                            System.assertEquals(rows+4, Limits.getDmlRows());
                        `)
						for _, row := range machine.Org.Objects["FC__c"].Records {
							if op == "delete" && !row.System.IsDeleted || op == "update" && row.Fields["Tag__c"].String != "updated" {
								t.Fatal("missing save")
							}
						}
					})
				}
			}
		})
	}
}
