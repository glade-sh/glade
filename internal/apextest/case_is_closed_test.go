package apextest

import (
	"encoding/json"
	"path/filepath"
	"testing"
)

// Case.IsClosed follows Status on insert and update, before workflow rules read the
// record. The rule marks a case whose IsClosed equals false.
func TestRunCaseIsClosedFollowsStatus(t *testing.T) {
	root := t.TempDir()
	objects := filepath.Join(root, "force-app/main/default")
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"62.0","packageDirectories":[{"path":"force-app","default":true}]}`)
	writeFile(t, filepath.Join(objects, "objects/Case/fields/Mark__c.field-meta.xml"), `<CustomField xmlns="http://soap.sforce.com/2006/04/metadata"><fullName>Mark__c</fullName><label>Mark</label><type>Text</type><length>20</length></CustomField>`)
	writeFile(t, filepath.Join(objects, "standardValueSets/CaseStatus.standardValueSet-meta.xml"), `<StandardValueSet xmlns="http://soap.sforce.com/2006/04/metadata">
<sorted>false</sorted>
<standardValue><fullName>New</fullName><default>true</default><label>New</label><closed>false</closed></standardValue>
<standardValue><fullName>Resolved</fullName><default>false</default><label>Resolved</label><closed>true</closed></standardValue>
<standardValue><fullName>Closed</fullName><default>false</default><label>Closed</label><closed>true</closed></standardValue>
</StandardValueSet>`)
	writeFile(t, filepath.Join(objects, "workflows/Case.workflow-meta.xml"), `<Workflow xmlns="http://soap.sforce.com/2006/04/metadata">
<fieldUpdates><fullName>Mark</fullName><field>Mark__c</field><formula>"open"</formula><name>Mark</name><operation>Formula</operation></fieldUpdates>
<rules><fullName>Open</fullName><actions><name>Mark</name><type>FieldUpdate</type></actions><active>true</active>
<criteriaItems><field>Case.IsClosed</field><operation>equals</operation><value>False</value></criteriaItems>
<triggerType>onAllChanges</triggerType></rules>
</Workflow>`)
	writeFile(t, filepath.Join(objects, "classes/CaseClosedTest.cls"), `@IsTest private class CaseClosedTest {
  private static void check(Id id, Boolean closed, String mark) {
    Case c = [SELECT IsClosed, Mark__c FROM Case WHERE Id = :id];
    System.assertEquals(closed, c.IsClosed, 'IsClosed');
    System.assertEquals(mark, c.Mark__c, 'rule');
  }
  @IsTest static void insertOpenAndClosed() {
    Case open = new Case(Status = 'New');
    Case closed = new Case(Status = 'Closed');
    Case custom = new Case(Status = 'Resolved');
    insert new List<Case>{open, closed, custom};
    check(open.Id, false, 'open');
    check(closed.Id, true, null);
    check(custom.Id, true, null);
    System.assertEquals(1, [SELECT COUNT() FROM Case WHERE IsClosed = false]);
  }
  @IsTest static void closeAndReopenByUpdate() {
    Case c = new Case(Status = 'New');
    insert c;
    update new Case(Id = c.Id, Status = 'Resolved', Mark__c = null);
    check(c.Id, true, null);
    update new Case(Id = c.Id, Subject = 'unchanged status');
    check(c.Id, true, null);
    update new Case(Id = c.Id, Status = 'New');
    check(c.Id, false, 'open');
  }
  @IsTest static void twoHundred() {
    List<Case> cases = new List<Case>();
    for (Integer i = 0; i < 200; i++) cases.add(new Case(Status = Math.mod(i, 2) == 0 ? 'New' : 'Closed'));
    insert cases;
    System.assertEquals(100, [SELECT COUNT() FROM Case WHERE IsClosed = true]);
    System.assertEquals(100, [SELECT COUNT() FROM Case WHERE IsClosed = false AND Mark__c = 'open']);
    System.assertEquals(0, [SELECT COUNT() FROM Case WHERE IsClosed = true AND Mark__c != null]);
  }
}
`)
	writeFile(t, filepath.Join(objects, "classes/CaseClosedTest.cls-meta.xml"), `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>62.0</apiVersion><status>Active</status></ApexClass>`)
	run := Run(loadTestIndex(t, root), Options{})
	if got := run.Summary(); got.Total != 3 || got.Passed != 3 {
		data, _ := json.Marshal(run)
		t.Fatalf("Case.IsClosed: %s", data)
	}
}

// Without a CaseStatus value set in the project, the status Closed is closed.
func TestRunCaseIsClosedWithoutValueSet(t *testing.T) {
	root := t.TempDir()
	classes := filepath.Join(root, "force-app/main/default/classes")
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"62.0","packageDirectories":[{"path":"force-app","default":true}]}`)
	writeFile(t, filepath.Join(classes, "CaseClosedDefaultTest.cls"), `@IsTest private class CaseClosedDefaultTest {
  @IsTest static void closedStatus() {
    Case open = new Case(Status = 'New');
    Case closed = new Case(Status = 'Closed');
    insert new List<Case>{open, closed};
    System.assertEquals(closed.Id, [SELECT Id FROM Case WHERE IsClosed = true].Id);
    System.assertEquals(open.Id, [SELECT Id FROM Case WHERE IsClosed = false].Id);
  }
}
`)
	writeFile(t, filepath.Join(classes, "CaseClosedDefaultTest.cls-meta.xml"), `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>62.0</apiVersion><status>Active</status></ApexClass>`)
	run := Run(loadTestIndex(t, root), Options{})
	if got := run.Summary(); got.Total != 1 || got.Passed != 1 {
		data, _ := json.Marshal(run)
		t.Fatalf("Case.IsClosed: %s", data)
	}
}
