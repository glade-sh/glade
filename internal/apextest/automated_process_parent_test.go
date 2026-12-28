package apextest

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

// A platform event trigger runs as Automated Process. No capture covers its
// access to a parent that someone else owns; v0.5.4 did not check it, and
// automated_process_user_mode has userModeInsert=ok from 65.0 on.
func TestAutomatedProcessParentSharing(t *testing.T) {
	// The answers are those of v0.5.4.
	const want = "insert=ok lookup=ok user=ok child=ok update=ok upsert=ok relook=ok delete=ok undelete=ok children=3"
	const object = `<?xml version="1.0" encoding="UTF-8"?><CustomObject xmlns="http://soap.sforce.com/2006/04/metadata"><label>%s</label><pluralLabel>%s</pluralLabel><deploymentStatus>Deployed</deploymentStatus><nameField><label>Name</label><type>Text</type></nameField><sharingModel>%s</sharingModel></CustomObject>`
	const field = `<?xml version="1.0" encoding="UTF-8"?><CustomField xmlns="http://soap.sforce.com/2006/04/metadata"><fullName>%s</fullName><label>L</label>%s</CustomField>`
	for _, api := range []string{"62.0", "67.0", "68.0"} {
		root := t.TempDir()
		base := filepath.Join(root, "force-app/main/default")
		writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"`+api+`"}`)
		obj := func(name, sharing string) {
			writeFile(t, filepath.Join(base, "objects", name, name+".object-meta.xml"), fill(object, name, name, sharing))
		}
		fld := func(objectName, name, body string) {
			writeFile(t, filepath.Join(base, "objects", objectName, "fields", name+".field-meta.xml"), fill(field, name, body))
		}
		obj("ApParent__c", "Private")
		obj("ApChild__c", "ControlledByParent")
		obj("ApItem__c", "ReadWrite")
		fld("ApChild__c", "P__c", `<type>MasterDetail</type><referenceTo>ApParent__c</referenceTo><relationshipName>Kids</relationshipName>`)
		fld("ApItem__c", "P__c", `<type>Lookup</type><referenceTo>ApParent__c</referenceTo><relationshipName>Items</relationshipName>`)
		writeFile(t, filepath.Join(base, "objects/ApEvt__e/ApEvt__e.object-meta.xml"), `<?xml version="1.0" encoding="UTF-8"?><CustomObject xmlns="http://soap.sforce.com/2006/04/metadata"><label>E</label><pluralLabel>E</pluralLabel><deploymentStatus>Deployed</deploymentStatus><eventType>HighVolume</eventType><publishBehavior>PublishAfterCommit</publishBehavior></CustomObject>`)
		fld("ApEvt__e", "Owner__c", `<type>Text</type><length>18</length>`)
		writeFile(t, filepath.Join(base, "triggers/ApEvtTrigger.trigger"), `trigger ApEvtTrigger on ApEvt__e (after insert) {
  String out = '';
  for (ApEvt__e e : Trigger.new) {
    ApParent__c p = new ApParent__c(Name='p', OwnerId=e.Owner__c); insert p;
    ApParent__c q = new ApParent__c(Name='q', OwnerId=e.Owner__c); insert q;
    Database.SaveResult kid = Database.insert(new ApChild__c(P__c=p.Id), false);
    Database.SaveResult item = Database.insert(new ApItem__c(P__c=p.Id), false);
    out += 'insert=' + (kid.isSuccess() ? 'ok' : String.valueOf(kid.getErrors()[0].getStatusCode()));
    out += ' lookup=' + (item.isSuccess() ? 'ok' : String.valueOf(item.getErrors()[0].getStatusCode()));
    Database.SaveResult um = Database.insert(new ApChild__c(P__c=p.Id), false, AccessLevel.USER_MODE);
    out += ' user=' + (um.isSuccess() ? 'ok' : String.valueOf(um.getErrors()[0].getStatusCode()));
    ApChild__c c = new ApChild__c(P__c=p.Id); insert c;
    out += ' child=ok';
    Database.SaveResult up = Database.update(new ApChild__c(Id=c.Id, Name='n'), false);
    out += ' update=' + (up.isSuccess() ? 'ok' : String.valueOf(up.getErrors()[0].getStatusCode()));
    Database.UpsertResult us = Database.upsert(new ApChild__c(Id=c.Id, Name='m'), false);
    out += ' upsert=' + (us.isSuccess() ? 'ok' : String.valueOf(us.getErrors()[0].getStatusCode()));
    ApItem__c it = new ApItem__c(); insert it;
    Database.SaveResult re = Database.update(new ApItem__c(Id=it.Id, P__c=q.Id), false);
    out += ' relook=' + (re.isSuccess() ? 'ok' : String.valueOf(re.getErrors()[0].getStatusCode()));
    Database.DeleteResult de = Database.delete(c, false);
    out += ' delete=' + (de.isSuccess() ? 'ok' : String.valueOf(de.getErrors()[0].getStatusCode()));
    Database.UndeleteResult ud = Database.undelete(c.Id, false);
    out += ' undelete=' + (ud.isSuccess() ? 'ok' : String.valueOf(ud.getErrors()[0].getStatusCode()));
  }
  insert as system new Account(Name='ApLog', Description=out);
}`)
		writeFile(t, filepath.Join(base, "triggers/ApEvtTrigger.trigger-meta.xml"), `<ApexTrigger xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+api+`</apiVersion><status>Active</status></ApexTrigger>`)
		writeFile(t, filepath.Join(base, "classes/ApParentTest.cls"), `@IsTest private class ApParentTest {
  @IsTest static void report() {
    Test.startTest(); EventBus.publish(new ApEvt__e(Owner__c=UserInfo.getUserId())); Test.stopTest();
    List<Account> logs = [SELECT Description FROM Account WHERE Name='ApLog'];
    System.assert(false, 'RESULT ' + (logs.isEmpty() ? 'none' : logs[0].Description) + ' children=' + [SELECT COUNT() FROM ApChild__c WITH SYSTEM_MODE] + ' END');
  }
}`)
		writeFile(t, filepath.Join(base, "classes/ApParentTest.cls-meta.xml"), `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+api+`</apiVersion><status>Active</status></ApexClass>`)
		// An ordinary user still needs the parent: the detail of another user's
		// private row is refused.
		writeFile(t, filepath.Join(base, "classes/ApOrdinaryTest.cls"), `@IsTest private class ApOrdinaryTest {
  @IsTest static void report() {
    ApParent__c p = new ApParent__c(Name='p'); insert as system p;
    Profile std = [SELECT Id FROM Profile WHERE Name='Standard User'];
    User u = new User(LastName='u', Alias='apu', Email='apu@example.invalid', Username='apu@example.invalid.apparent', ProfileId=std.Id, TimeZoneSidKey='America/Los_Angeles', LocaleSidKey='en_US', EmailEncodingKey='UTF-8', LanguageLocaleKey='en_US');
    System.runAs(new User(Id=UserInfo.getUserId())) {
      insert u;
      insert new PermissionSetAssignment(AssigneeId=u.Id, PermissionSetId=[SELECT Id FROM PermissionSet WHERE Name='ApKids'].Id);
    }
    String out;
    System.runAs(u) {
      Database.SaveResult kid = Database.insert(new ApChild__c(P__c=p.Id), false);
      out = kid.isSuccess() ? 'ok' : String.valueOf(kid.getErrors()[0].getStatusCode());
    }
    System.assert(false, 'ORDINARY ' + out + ' END');
  }
}`)
		writeFile(t, filepath.Join(base, "classes/ApOrdinaryTest.cls-meta.xml"), `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+api+`</apiVersion><status>Active</status></ApexClass>`)
		grants := ""
		for _, name := range []string{"ApParent__c", "ApChild__c"} {
			grants += "<objectPermissions><object>" + name + "</object><allowCreate>true</allowCreate><allowRead>true</allowRead><allowEdit>false</allowEdit><allowDelete>false</allowDelete><viewAllRecords>false</viewAllRecords><modifyAllRecords>false</modifyAllRecords></objectPermissions>"
		}
		writeFile(t, filepath.Join(base, "permissionsets/ApKids.permissionset-meta.xml"), `<?xml version="1.0" encoding="UTF-8"?><PermissionSet xmlns="http://soap.sforce.com/2006/04/metadata"><label>ApKids</label>`+grants+`</PermissionSet>`)
		index := loadTestIndex(t, root)
		for _, tier := range []string{"interpreter", "bound"} {
			t.Run(api+"/"+tier, func(t *testing.T) {
				defer vm.SetBoundTier(tier == "bound")()
				report := Run(index, Options{NoDiskCache: true})
				got := map[string]string{}
				for _, suite := range report.Suites {
					for _, c := range suite.Cases {
						if c.Problem != nil {
							got[c.ClassName] = c.Problem.Message
						}
					}
				}
				if !strings.Contains(got["ApParentTest"], "RESULT "+want+" END") {
					t.Errorf("got %s, want %s", got["ApParentTest"], want)
				}
				if refused := "ORDINARY INSUFFICIENT_ACCESS_ON_CROSS_REFERENCE_ENTITY END"; !strings.Contains(got["ApOrdinaryTest"], refused) {
					t.Errorf("got %s, want %s", got["ApOrdinaryTest"], refused)
				}
			})
		}
	}
}

// fill replaces each %s in order.
func fill(format string, values ...string) string {
	for _, value := range values {
		format = strings.Replace(format, "%s", value, 1)
	}
	return format
}
