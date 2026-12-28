package apextest

import (
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

// A detail has no owner of its own: after its master moves to another user, the
// former owner neither sees nor deletes it and the new owner does both.
// NATIVE user_record_access_detail/org.tsv:5 oaPrivE, no access through a
// hidden master and Delete through an owned one.
func TestDetailDeleteFollowsMaster(t *testing.T) {
	root := t.TempDir()
	base := filepath.Join(root, "force-app/main/default")
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"67.0"}`)
	const object = `<?xml version="1.0" encoding="UTF-8"?><CustomObject xmlns="http://soap.sforce.com/2006/04/metadata"><label>%s</label><pluralLabel>%s</pluralLabel><deploymentStatus>Deployed</deploymentStatus><nameField><label>Name</label><type>Text</type></nameField><sharingModel>%s</sharingModel></CustomObject>`
	writeFile(t, filepath.Join(base, "objects/DelM__c/DelM__c.object-meta.xml"), fill(object, "M", "Ms", "Private"))
	writeFile(t, filepath.Join(base, "objects/DelL__c/DelL__c.object-meta.xml"), fill(object, "L", "Ls", "ControlledByParent"))
	writeFile(t, filepath.Join(base, "objects/DelL__c/fields/M__c.field-meta.xml"), `<?xml version="1.0" encoding="UTF-8"?><CustomField xmlns="http://soap.sforce.com/2006/04/metadata"><fullName>M__c</fullName><label>M</label><type>MasterDetail</type><referenceTo>DelM__c</referenceTo><relationshipName>Ls</relationshipName></CustomField>`)
	grants := ""
	for _, name := range []string{"DelM__c", "DelL__c"} {
		grants += "<objectPermissions><object>" + name + "</object><allowCreate>true</allowCreate><allowRead>true</allowRead><allowEdit>true</allowEdit><allowDelete>true</allowDelete><viewAllRecords>false</viewAllRecords><modifyAllRecords>false</modifyAllRecords></objectPermissions>"
	}
	writeFile(t, filepath.Join(base, "permissionsets/DelAll.permissionset-meta.xml"), `<?xml version="1.0" encoding="UTF-8"?><PermissionSet xmlns="http://soap.sforce.com/2006/04/metadata"><label>DelAll</label>`+grants+`</PermissionSet>`)
	writeFile(t, filepath.Join(base, "classes/DelTest.cls"), `@IsTest private class DelTest {
  static User person(String name) {
    Id std = [SELECT Id FROM Profile WHERE Name='Standard User'].Id;
    User u = new User(LastName=name, Alias=name, Email=name+'@example.invalid', Username=name+'@example.invalid.apparent', ProfileId=std, TimeZoneSidKey='America/Los_Angeles', LocaleSidKey='en_US', EmailEncodingKey='UTF-8', LanguageLocaleKey='en_US');
    insert u;
    insert new PermissionSetAssignment(AssigneeId=u.Id, PermissionSetId=[SELECT Id FROM PermissionSet WHERE Name='DelAll'].Id);
    return u;
  }
  // A denial may fail the row or raise the statement exception.
  static Boolean edit(DelL__c row) {
    try { return Database.update(new DelL__c(Id=row.Id, Name='x'), false).isSuccess(); } catch (Exception e) { return false; }
  }
  static Boolean remove(DelL__c row) {
    try { return Database.delete(row, false).isSuccess(); } catch (Exception e) { return false; }
  }
  @IsTest static void transfer() {
    User a, b;
    System.runAs(new User(Id=UserInfo.getUserId())) { a = person('dela'); b = person('delb'); }
    DelM__c m; DelL__c one, two;
    System.runAs(a) {
      m = new DelM__c(Name='m'); insert m;
      one = new DelL__c(M__c=m.Id); two = new DelL__c(M__c=m.Id); insert new List<DelL__c>{ one, two };
    }
    update new DelM__c(Id=m.Id, OwnerId=b.Id);
    String former, next;
    System.runAs(a) {
      Boolean edited = edit(one);
      Boolean removed = remove(one);
      former = 'sees=' + Database.countQuery('SELECT COUNT() FROM DelL__c WITH USER_MODE') + ' edit=' + edited + ' delete=' + removed;
    }
    System.runAs(b) {
      next = 'delete=' + remove(two);
    }
    System.assertEquals('sees=0 edit=false delete=false', former);
    System.assertEquals('delete=true', next);
  }
}`)
	writeFile(t, filepath.Join(base, "classes/DelTest.cls-meta.xml"), `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>67.0</apiVersion><status>Active</status></ApexClass>`)
	index := loadTestIndex(t, root)
	for _, tier := range []string{"interpreter", "bound"} {
		t.Run(tier, func(t *testing.T) {
			defer vm.SetBoundTier(tier == "bound")()
			report := Run(index, Options{NoDiskCache: true})
			ran := 0
			for _, suite := range report.Suites {
				for _, c := range suite.Cases {
					ran++
					if c.Problem != nil {
						t.Error(c.Problem.Message)
					}
				}
			}
			if ran != 1 {
				t.Fatalf("%d tests ran", ran)
			}
		})
	}
}
