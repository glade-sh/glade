package apextest

import (
	"path/filepath"
	"testing"
)

func TestSharingLeadEditAfterTransfer(t *testing.T) {
	runSharingProgram(t, func(project string) {
		writeFile(t, filepath.Join(project, "force-app/main/default/objects/Lead/Lead.object-meta.xml"),
			"<CustomObject><sharingModel>Private</sharingModel></CustomObject>")
	}, `@IsTest private with sharing class SharingCheck {
 @TestSetup static void setup() { JsKit.setup(); }
 @IsTest static void checkRows() {
 User reader = JsKit.u();
 Id other;
 System.runAs(new User(LastName='Other',ProfileId=UserInfo.getProfileId())) {
   other = UserInfo.getUserId();
 }
 Lead l = new Lead(LastName='Transfer',Company='Example');
 insert as system l;
 insert as system new LeadShare(LeadId=l.Id,UserOrGroupId=reader.Id,LeadAccessLevel='Edit',RowCause='Manual');
 update as system new Lead(Id=l.Id,OwnerId=other);
 System.runAs(reader) {
   try {
     update as system new Lead(Id=l.Id,Description='after');
     System.assert(false,'the former grantee could still edit');
   } catch (DmlException e) {
     System.assertEquals('INSUFFICIENT_ACCESS_ON_CROSS_REFERENCE_ENTITY',String.valueOf(e.getDmlType(0)));
   }
 }
 }
 }`)
}

// A direct rule cannot open an unlinked Contact for a transfer either.
func TestSharingUnlinkedContactTransfer(t *testing.T) {
	runSharingProgram(t, func(project string) {
		base := filepath.Join(project, "force-app/main/default")
		writeFile(t, filepath.Join(base, "objects/Contact/Contact.object-meta.xml"),
			"<CustomObject><sharingModel>Private</sharingModel></CustomObject>")
		writeFile(t, filepath.Join(base, "sharingRules/Contact.sharingRules-meta.xml"), `<SharingRules>
 <sharingOwnerRules><fullName>ReadContacts</fullName><accessLevel>Read</accessLevel>
 <label>Read contacts</label><sharedFrom><group>Owners</group></sharedFrom>
 <sharedTo><group>Readers</group></sharedTo></sharingOwnerRules></SharingRules>`)
	}, `@IsTest private with sharing class SharingCheck {
 @TestSetup static void setup() { JsKit.setup(); }
 @IsTest static void checkRows() {
 User reader = JsKit.u();
 Group owners = new Group(Name='Owners',DeveloperName='Owners',Type='Regular');
 Group readers = new Group(Name='Readers',DeveloperName='Readers',Type='Regular');
 insert as system new List<Group>{owners,readers};
 insert as system new List<GroupMember>{
   new GroupMember(GroupId=owners.Id,UserOrGroupId=UserInfo.getUserId()),
   new GroupMember(GroupId=readers.Id,UserOrGroupId=reader.Id)};
 Id loose = [SELECT Id FROM Contact WHERE LastName='kloose' WITH SYSTEM_MODE].Id;
 System.runAs(reader) {
   System.assertEquals(0,[SELECT COUNT() FROM Contact WHERE Id=:loose WITH SYSTEM_MODE]);
   try {
     update as system new Contact(Id=loose,OwnerId=UserInfo.getUserId());
     System.assert(false,'a rule let the reader take an unlinked Contact');
   } catch (DmlException e) {
     System.assertEquals('INSUFFICIENT_ACCESS_ON_CROSS_REFERENCE_ENTITY',String.valueOf(e.getDmlType(0)));
   }
 }
 }
 }`)
}
