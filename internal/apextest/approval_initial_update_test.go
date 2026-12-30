package apextest

import (
	"path/filepath"
	"strings"
	"testing"
)

// NATIVE save_ends_values/org.tsv:39 istest 62.0. The submission is a
// normal journaled write. Unknown request shapes keep the hosted route.
func TestApprovalInitialUpdateBoundaries(t *testing.T) {
	for _, c := range []struct{ name, api, call string }{
		{"rollback", "62.0", "Approval.process(q, false)"},
		{"earlier", "61.0", "Approval.process(q, false)"},
		{"later", "63.0", "Approval.process(q, false)"},
		{"atomic", "62.0", "Approval.process(q, true)"},
		{"list", "62.0", "Approval.process(new List<Approval.ProcessSubmitRequest>{q}, false)[0]"},
	} {
		t.Run(c.name, func(t *testing.T) {
			root := profileAccessProject(t, "testdata/conformance/save_ends_values", "", c.api)
			class := filepath.Join(root, "force-app/main/default/classes/SvTest.cls")
			writeFile(t, class, `@IsTest private class SvTest {
				@IsTest static void submit() {
					SvRow__c row = new SvRow__c(Name='sample', Mode__c='ap_num', N__c=123456.789);
					insert row;
					Savepoint sp = Database.setSavepoint();
					Approval.ProcessSubmitRequest q = new Approval.ProcessSubmitRequest();
					q.setObjectId(row.Id);
					q.setNextApproverIds(new List<Id>{UserInfo.getUserId()});
					Approval.ProcessResult result = `+c.call+`;
					System.assert(result.isSuccess());
					System.assertEquals(123457, [SELECT Num__c FROM SvRow__c WHERE Id=:row.Id].Num__c);
					Database.rollback(sp);
					System.assertEquals(null, [SELECT Num__c FROM SvRow__c WHERE Id=:row.Id].Num__c);
				}
			}`)
			run := Run(loadTestIndex(t, root), Options{SelectedClasses: []string{"SvTest"}, SelectedMethod: "submit", NoDiskCache: true})
			for _, suite := range run.Suites {
				for _, result := range suite.Cases {
					if result.MethodName != "submit" {
						continue
					}
					if c.name == "rollback" {
						if result.Problem != nil {
							t.Fatal(result.Problem.ResultMessage())
						}
					} else if result.Problem == nil || !strings.Contains(result.Problem.ResultMessage(), "Approval.process hosted approval engine routing") {
						t.Fatalf("want hosted routing, got %+v", result.Problem)
					}
					return
				}
			}
			t.Fatal("submission did not run")
		})
	}
}
