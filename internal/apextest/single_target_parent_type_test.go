package apextest

import (
	"path/filepath"
	"strings"
	"testing"
)

// OpportunityContactRole.ContactId has one target: its queried parent is a
// Contact, not Name. Opportunity.ContactId has no relationship name, so a query
// cannot go through it (lookup_parent_types/org.tsv). Code saved before API 50
// keeps the JSON and the answer of Glade 0.5.4.
func TestQueriedSingleTargetParentKeepsItsType(t *testing.T) {
	for api, want := range map[string][2]string{"49.0": {"Name", "no"}, "53.0": {"Contact", "yes"}} {
		t.Run(api, func(t *testing.T) { queriedSingleTargetParent(t, api, want[0], want[1]) })
	}
}

func queriedSingleTargetParent(t *testing.T, api, jsonType, refused string) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"53.0","packageDirectories":[{"path":"force-app","default":true}]}`)
	class := filepath.Join(root, "force-app", "main", "default", "classes", "ParentTypeProbe.cls")
	writeFile(t, class, strings.NewReplacer("JSON_TYPE", jsonType, "REFUSED", refused).Replace(`@IsTest private class ParentTypeProbe {
  private static void isContact(SObject row) {
    System.assertEquals(Contact.SObjectType, row.getSObject('Contact').getSObjectType());
  }
  @IsTest static void run() {
    Contact c = new Contact(LastName = 'x');
    insert c;
    Opportunity o = new Opportunity(Name = 'o', StageName = 'Prospecting', CloseDate = Date.today(), ContactId = c.Id);
    insert o;
    insert new OpportunityContactRole(OpportunityId = o.Id, ContactId = c.Id);
    isContact(Database.query('SELECT Contact.Name FROM OpportunityContactRole')[0]);
    isContact([SELECT (SELECT Contact.Name FROM OpportunityContactRoles) FROM Opportunity].OpportunityContactRoles[0]);
    System.assertEquals('JSON_TYPE', JSON.serialize([SELECT Contact.Name FROM OpportunityContactRole][0].Contact).substringBetween('"type":"', '"'));
    String refused = 'no';
    try { isContact(Database.query('SELECT Contact.Name FROM Opportunity')[0]); } catch (QueryException e) { refused = 'yes'; }
    System.assertEquals('REFUSED', refused);
  }
}`))
	writeFile(t, class+"-meta.xml", `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+api+`</apiVersion><status>Active</status></ApexClass>`)
	run := Run(loadTestIndex(t, root), Options{SelectedClasses: []string{"ParentTypeProbe"}, NoDiskCache: true, Parallelism: 1})
	if summary := run.Summary(); summary.Total != 1 || summary.Passed != 1 {
		t.Fatalf("%+v %s", summary, firstRunProblem(run))
	}
}
