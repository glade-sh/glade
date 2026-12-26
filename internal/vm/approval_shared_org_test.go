package vm

import (
	"encoding/json"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// A request can run on a copy that shares its rows with the org it was cloned
// from. Approvals on the copy must not show in the original.
func TestApprovalProcessLeavesTheClonedOrgAlone(t *testing.T) {
	run := func(org *storage.OrgState, source string) {
		t.Helper()
		program, err := CompileAnonymous(source)
		if err != nil {
			t.Fatal(err)
		}
		machine := New(nil)
		machine.SetOrg(org)
		if _, err := machine.Execute(program); err != nil {
			t.Fatal(err)
		}
	}
	org := testDataOrg()
	testSeedApprovalMetadata(t, &org)
	run(&org, `insert new Account(Name = 'First'); insert new Account(Name = 'Second');
		Approval.ProcessSubmitRequest submit = new Approval.ProcessSubmitRequest();
		submit.setObjectId([SELECT Id FROM Account WHERE Name = 'First'].Id);
		submit.setSkipEntryCriteria(true);
		submit.setNextApproverIds(new List<Id>{ '005000000000002' });
		Approval.process(submit);`)
	names := []string{"ProcessInstance", "ProcessInstanceWorkitem", "ProcessInstanceStep", "ProcessInstanceHistory"}
	rows := func() string {
		t.Helper()
		tables := make(map[string]map[storage.ID]storage.Record)
		for _, name := range names {
			tables[name] = org.Objects[name].Records
		}
		raw, err := json.Marshal(tables)
		if err != nil {
			t.Fatal(err)
		}
		return string(raw)
	}
	before := rows()
	for name, source := range map[string]string{
		"approve": `
		Approval.ProcessWorkitemRequest work = new Approval.ProcessWorkitemRequest();
		work.setWorkitemId([SELECT Id FROM ProcessInstanceWorkitem LIMIT 1].Id);
		work.setAction('Approve');
		Approval.process(work);`,
		"submit": `
		Approval.ProcessSubmitRequest submit = new Approval.ProcessSubmitRequest();
		submit.setObjectId([SELECT Id FROM Account WHERE Name = 'Second'].Id);
		submit.setSkipEntryCriteria(true);
		submit.setNextApproverIds(new List<Id>{ '005000000000002' });
		Approval.process(submit);`,
	} {
		t.Run(name, func(t *testing.T) {
			copied := org.CloneCopyOnWrite()
			run(&copied, source)
			if after := rows(); after != before {
				t.Fatalf("the original org changed\nbefore: %s\nafter:  %s", before, after)
			}
		})
	}
}
