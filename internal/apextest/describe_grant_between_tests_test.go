package apextest

import (
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

const grantBetweenTestsClass = `@IsTest public class GrantTests {
  static String flags(Schema.SObjectField f) { Schema.DescribeFieldResult d = f.getDescribe(); return (d.isAccessible() ? 'r' : '-') + (d.isCreateable() ? 'c' : '-') + (d.isUpdateable() ? 'u' : '-') + ' '; }
  public static void run(Boolean granted) {
    User u = new User(Username = 'grant.' + System.now().getTime() + '@example.invalid', Alias = 'grant', Email = 'grant@example.invalid', LastName = 'Grant',
      ProfileId = [SELECT Id FROM Profile WHERE Name = 'Minimum Access - Salesforce' LIMIT 1].Id, TimeZoneSidKey = 'America/Los_Angeles', LocaleSidKey = 'en_US', EmailEncodingKey = 'UTF-8', LanguageLocaleKey = 'en_US');
    insert u;
    PermissionSet grants = new PermissionSet(Name = 'Granted', Label = 'Granted');
    insert grants;
    insert new PermissionSetAssignment(AssigneeId = u.Id, PermissionSetId = grants.Id);
    User me = new User(Id = UserInfo.getUserId());
    String seen = '';
    System.runAs(u) {
      seen += flags(Crate__c.CreatedDate);
      if (granted) { System.runAs(me) { insert new ObjectPermissions(ParentId = grants.Id, SObjectType = 'Crate__c', PermissionsRead = true, PermissionsCreate = true, PermissionsEdit = true); } }
      seen += flags(Crate__c.Name) + flags(Crate__c.Id) + flags(Crate__c.Needed__c);
    }
    System.assert(false, 'GB|' + seen);
  }
}`

// A test that describes a field, writes a grant and describes other fields sees
// them with the grant. Tests that write none do not, whichever ran first.
func TestAGrantWrittenAfterADescribeStaysInTheTest(t *testing.T) {
	defer vm.SetKeptDescribeVerification(false)()
	files := map[string]string{
		"objects/Crate__c/Crate__c.object-meta.xml":        gapObject("Crate", ""),
		"objects/Crate__c/fields/Needed__c.field-meta.xml": `<CustomField xmlns="http://soap.sforce.com/2006/04/metadata"><fullName>Needed__c</fullName><label>Needed</label><type>Text</type><length>10</length><required>true</required></CustomField>`,
		"classes/GrantTests.cls":                           grantBetweenTestsClass,
		"classes/GrantTests.cls-meta.xml":                  gapClassMeta("62.0"),
	}
	for _, order := range []string{"plain grant plain", "grant plain grant"} {
		var body strings.Builder
		for i, kind := range strings.Fields(order) {
			body.WriteString("  @IsTest static void " + string(rune('a'+i)) + kind + "() { GrantTests.run(" + map[bool]string{true: "true", false: "false"}[kind == "grant"] + "); }\n")
		}
		files["classes/OrderTest.cls"] = "@IsTest private class OrderTest {\n" + body.String() + "}"
		files["classes/OrderTest.cls-meta.xml"] = gapClassMeta("62.0")
		alone := map[string]string{}
		for _, filter := range []string{"OrderTest.a" + strings.Fields(order)[0], "OrderTest.b" + strings.Fields(order)[1], ""} {
			for _, suite := range Run(loadTestIndex(t, gapNeighborProject(t, "62.0", files)), Options{SelectedClasses: []string{"OrderTest"}, Filter: filter, NoDiskCache: true, Parallelism: 1}).Suites {
				for _, c := range suite.Cases {
					kind := c.MethodName[1:]
					_, got, ok := strings.Cut(c.Problem.Message, "GB|")
					if !ok {
						t.Fatalf("%s: %s", c.MethodName, c.Problem.Message)
					}
					if filter != "" {
						alone[kind] = got
					} else if got != alone[kind] {
						t.Errorf("order %q, %s: %s, alone %s", order, c.MethodName, got, alone[kind])
					}
				}
			}
		}
		if len(alone) != 2 || alone["plain"] == alone["grant"] {
			t.Fatalf("the grant makes no difference: %v", alone)
		}
	}
}
