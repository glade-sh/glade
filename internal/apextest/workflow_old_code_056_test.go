package apextest

import "testing"

// The rules of an object save all rows of a request once, whatever the version of the code
// that saves: the update triggers run once and count one query. workflow_many/org.tsv
// insert_w_201 and upsert_order workflowOld show the one run at 50.0, 62.0, 67.0 and 68.0;
// a workflow is not Apex and has no version of its own.
func TestWorkflowSavesAllRowsOnceForCodeOfAnyVersion(t *testing.T) {
	files := func(api string) map[string]string {
		return map[string]string{
			"force-app/main/default/triggers/LedgerCount.trigger":          `trigger LedgerCount on Account (before update, after update) { List<Contact> found = [SELECT Id FROM Contact LIMIT 1]; }`,
			"force-app/main/default/triggers/LedgerCount.trigger-meta.xml": `<ApexTrigger xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>` + api + `</apiVersion><status>Active</status></ApexTrigger>`,
			"force-app/main/default/workflows/Account.workflow-meta.xml": `<Workflow xmlns="http://soap.sforce.com/2006/04/metadata">
<fieldUpdates><fullName>FillSite</fullName><field>Site</field><formula>Name</formula><name>Fill Site</name><notifyAssignee>false</notifyAssignee><operation>Formula</operation><protected>false</protected></fieldUpdates>
<rules><fullName>Site empty</fullName><actions><name>FillSite</name><type>FieldUpdate</type></actions><active>true</active><criteriaItems><field>Account.Site</field><operation>equals</operation></criteriaItems><triggerType>onAllChanges</triggerType></rules></Workflow>`,
		}
	}
	classes := map[string]string{"LedgerCountTest": `@IsTest private class LedgerCountTest { @IsTest static void once() {
    List<Account> rows = new List<Account>();
    for (Integer i = 0; i < 60; i++) rows.add(new Account(Name='Row ' + i));
    insert rows;
    System.assertEquals(2, Limits.getQueries());
    System.assertEquals('Row 59', [SELECT Site FROM Account WHERE Id = :rows[59].Id].Site);
}}`}
	for _, api := range []string{"37.0", "49.0", "50.0", "62.0"} {
		t.Run(api, func(t *testing.T) {
			index := flowRefsIndex(t, api, classes, files(api))
			result := Run(index, Options{SelectedClasses: []string{"LedgerCountTest"}, NoDiskCache: true, Parallelism: 1})
			if result.Summary().Total != 1 || result.Summary().Failed != 0 {
				t.Fatalf("%s", firstRunProblem(result))
			}
		})
	}
}

// Code saved before API 50 keeps the turn of the update triggers for a field update that
// writes the value the field has, as in v0.5.4. Later code has none (process_builder ord
// and seq rows, ancestor_workflow_score quiet1).
func TestWorkflowThatChangesNothingKeepsTheTurnOfOldCode(t *testing.T) {
	files := map[string]string{
		"force-app/main/default/workflows/Account.workflow-meta.xml": `<Workflow xmlns="http://soap.sforce.com/2006/04/metadata">
<fieldUpdates><fullName>SameSite</fullName><field>Site</field><formula>Site</formula><name>Same Site</name><notifyAssignee>false</notifyAssignee><operation>Formula</operation><protected>false</protected></fieldUpdates>
<rules><fullName>Always</fullName><actions><name>SameSite</name><type>FieldUpdate</type></actions><active>true</active><formula>true</formula><triggerType>onAllChanges</triggerType></rules></Workflow>`,
		"force-app/main/default/triggers/QuietCount.trigger": `trigger QuietCount on Account (after update) { List<Contact> found = [SELECT Id FROM Contact LIMIT 1]; }`,
	}
	for api, runs := range map[string]string{"37.0": "1", "62.0": "0"} {
		t.Run(api, func(t *testing.T) {
			files["force-app/main/default/triggers/QuietCount.trigger-meta.xml"] = `<ApexTrigger xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>` + api + `</apiVersion><status>Active</status></ApexTrigger>`
			classes := map[string]string{"QuietCountTest": `@IsTest private class QuietCountTest { @IsTest static void turns() {
    insert new List<Account>{new Account(Name='One', Site='s'), new Account(Name='Two', Site='s')};
    System.assertEquals(` + runs + `, Limits.getQueries());
}}`}
			result := Run(flowRefsIndex(t, api, classes, files), Options{SelectedClasses: []string{"QuietCountTest"}, NoDiskCache: true, Parallelism: 1})
			if result.Summary().Total != 1 || result.Summary().Failed != 0 {
				t.Fatalf("%s", firstRunProblem(result))
			}
		})
	}
}
