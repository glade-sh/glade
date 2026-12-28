package apextest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Check the saved records separately from trigger grouping and fault text.
func TestFlowParentSaveControls(t *testing.T) {
	files := map[string]string{}
	for _, name := range []string{"flows/MarkParent.flow-meta.xml", "flows/UserDeleteOne.flow-meta.xml", "flows/DeleteOne.flow-meta.xml", "objects/Account/Account.object-meta.xml"} {
		path := filepath.Join("force-app/main/default", name)
		data, err := os.ReadFile(filepath.Join("testdata/conformance/flow_save_boundaries", path))
		if err != nil {
			t.Fatal(err)
		}
		files[path] = string(data)
	}
	const source = `@IsTest private without sharing class SaveControls {
        @IsTest static void manyParents() {
            List<Account> parents = new List<Account>();
            for (Integer i=0;i<151;i++) parents.add(new Account(Name='group'));
            insert parents;
            List<Contact> children = new List<Contact>();
            for (Account parent : parents) children.add(new Contact(LastName='mark',AccountId=parent.Id));
            insert children;
            List<Account> saved = [SELECT Description FROM Account WHERE Name='group'];
            System.assertEquals(151,saved.size());
            for (Account a : saved) System.assertEquals('marked',a.Description);
        }
        @IsTest static void privateParent() {
            Account hidden = new Account(Name='hidden');
            insert hidden;
            User reader = new User(ProfileId=[SELECT Id FROM Profile WHERE Name='Standard User' LIMIT 1].Id,LastName='Reader');
            System.runAs(reader) {
                System.assertEquals(0,[SELECT count() FROM Account WHERE Id=:hidden.Id WITH USER_MODE]);
                Boolean failed = false;
                try {
                    Flow.Interview.createInterview('UserDeleteOne', new Map<String,Object>{'chosen'=>new Account(Id=hidden.Id)}).start();
                } catch (Exception e) {
                    failed = true;
                }
                System.assert(failed);
            }
            System.assertEquals(1,[SELECT count() FROM Account WHERE Id=:hidden.Id]);
        }
    }`
	index := flowRefsIndex(t, "67.0", map[string]string{"SaveControls": source}, files)
	inBothTiers(t, func(t *testing.T) {
		for _, method := range []string{"manyParents", "privateParent"} {
			t.Run(method, func(t *testing.T) {
				run := Run(index, Options{SelectedClasses: []string{"SaveControls"}, SelectedMethod: method, NoDiskCache: true, Parallelism: 1})
				if s := run.Summary(); s.Total != 1 || s.Passed != 1 {
					t.Fatalf("%+v %s", s, firstRunProblem(run))
				}
			})
		}
	})
}

// NATIVE flow_save_boundaries/org.tsv pairtrue, pairfalse anonymous 50.0 62.0 67.0 68.0.
// A failed action undoes its first save too. The caller's earlier work remains.
func TestFlowActionRollbackBoundary(t *testing.T) {
	const path = "force-app/main/default/flows/CreatePair.flow-meta.xml"
	flow, err := os.ReadFile(filepath.Join("testdata/conformance/flow_save_boundaries", path))
	if err != nil {
		t.Fatal(err)
	}
	// Also reach the rollback path on hosts which require a declared variable.
	withInput := strings.Replace(string(flow), "</Flow>", `<variables><name>note</name><dataType>String</dataType><isInput>true</isInput></variables></Flow>`, 1)
	files := map[string]string{
		path: withInput,
		"force-app/main/default/triggers/RejectSecond.trigger": `trigger RejectSecond on Account (before insert) {
            for (Account row : Trigger.new) if (row.Name == 'second') row.addError('refused');
        }`,
	}
	checkApexStatements(t, "66.0", map[string]string{}, files, `
        insert new Account(Name='before');
        Integer statements = Limits.getDmlStatements();
        Integer rows = Limits.getDmlRows();
        Invocable.Action action = Invocable.Action.createCustomAction('flow','CreatePair');
        Invocable.Action.Result result = action.invoke()[0];
        System.assertEquals(false,result.isSuccess());
        System.assertEquals('FIELD_CUSTOM_VALIDATION_EXCEPTION',result.getErrors()[0].getCode());
        System.assertEquals(statements,Limits.getDmlStatements());
        System.assertEquals(rows,Limits.getDmlRows());
        System.assertEquals(1,[SELECT count() FROM Account WHERE Name='before']);
        System.assertEquals(0,[SELECT count() FROM Account WHERE Name IN ('first','second')]);
    `)
}

// NATIVE flow_save_boundaries/org.tsv:2-65 istest and anonymous 50.0 62.0 67.0 68.0.
// An action edits its input objects in place. Flow field assignments copy the path.
func TestFlowSaveBoundariesNativeConformance(t *testing.T) {
	inBothTiers(t, func(t *testing.T) { compareCapturedAnswers(t, "flow_save_boundaries") })
}
