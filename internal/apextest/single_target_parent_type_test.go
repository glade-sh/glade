package apextest

import (
	"path/filepath"
	"testing"
)

// Opportunity.ContactId and OpportunityContactRole.ContactId have one target:
// their queried parent is a Contact, not Name.
func TestQueriedSingleTargetParentKeepsItsType(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"53.0","packageDirectories":[{"path":"force-app","default":true}]}`)
	class := filepath.Join(root, "force-app", "main", "default", "classes", "ParentTypeProbe.cls")
	writeFile(t, class, `@IsTest private class ParentTypeProbe {
  private static void isContact(SObject row) {
    System.assertEquals(Contact.SObjectType, row.getSObject('Contact').getSObjectType());
  }
  @IsTest static void run() {
    Contact c = new Contact(LastName = 'x');
    insert c;
    Opportunity o = new Opportunity(Name = 'o', StageName = 'Prospecting', CloseDate = Date.today(), ContactId = c.Id);
    insert o;
    insert new OpportunityContactRole(OpportunityId = o.Id, ContactId = c.Id);
    isContact([SELECT Contact.Name FROM Opportunity]);
    isContact(Database.query('SELECT Contact.Name FROM OpportunityContactRole')[0]);
    isContact([SELECT (SELECT Contact.Name FROM OpportunityContactRoles) FROM Opportunity].OpportunityContactRoles[0]);
    // The JSON text stays as in Glade 0.5.4.
    System.assert(JSON.serialize([SELECT Contact.Name FROM Opportunity]).contains('"type":"Name"'));
  }
}`)
	writeFile(t, class+"-meta.xml", `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>53.0</apiVersion><status>Active</status></ApexClass>`)
	run := Run(loadTestIndex(t, root), Options{SelectedClasses: []string{"ParentTypeProbe"}, NoDiskCache: true, Parallelism: 1})
	if summary := run.Summary(); summary.Total != 1 || summary.Passed != 1 {
		t.Fatalf("%+v %s", summary, firstRunProblem(run))
	}
}
