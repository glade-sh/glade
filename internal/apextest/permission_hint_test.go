package apextest

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/lsp"
	"github.com/glade-sh/glade/internal/testreport"
	"github.com/glade-sh/glade/internal/vm"
)

const permissionHintClass = `@IsTest private class PermissionHintTest {
 static User plain(String name) { return of('Minimum Access - Salesforce', name); }
 static User of(String profile, String name) {
  Profile p = [SELECT Id FROM Profile WHERE Name = :profile];
  User u = new User(Alias='hint', Email=name+'@example.com', LastName=name, Username=name+'@hint.example.com',
   ProfileId=p.Id, TimeZoneSidKey='GMT', LocaleSidKey='en_US', EmailEncodingKey='UTF-8', LanguageLocaleKey='en_US');
  insert u;
  return u;
 }
 static User with(String name, String setName) { User u = plain(name); assign(u, setName); return u; }
 static void assign(User u, String setName) {
  System.runAs(new User(Id = UserInfo.getUserId())) {
   PermissionSet ps = [SELECT Id FROM PermissionSet WHERE Name = :setName];
   insert new PermissionSetAssignment(AssigneeId=u.Id, PermissionSetId=ps.Id);
  }
 }
 @IsTest static void query() {
  System.runAs(plain('query')) { List<Invoice__c> rows = [SELECT Id, Secret__c, Amount__c FROM Invoice__c WITH USER_MODE]; }
 }
 @IsTest static void queryOneField() {
  System.runAs(with('field', 'Invoice_Reader')) { List<Invoice__c> rows = [SELECT Id, Secret__c, Amount__c FROM Invoice__c WITH SECURITY_ENFORCED]; }
 }
 @IsTest static void filterNotAsked() {
  System.runAs(with('filter', 'Invoice_Reader')) { List<Invoice__c> rows = [SELECT Secret__c FROM Invoice__c WHERE Flag__c = true WITH SECURITY_ENFORCED]; }
 }
 @IsTest static void filterAsked() {
  System.runAs(with('filterum', 'Invoice_Reader')) { List<Invoice__c> rows = [SELECT Id FROM Invoice__c WHERE Flag__c = true WITH USER_MODE]; }
 }
 @IsTest static void misspelled() {
  System.runAs(with('misspelled', 'Invoice_Reader')) { List<SObject> rows = Database.query('SELECT Nothing__c FROM Invoice__c', AccessLevel.USER_MODE); }
 }
 @IsTest static void childLookup() {
  System.runAs(with('child', 'Link_Viewer')) { List<Parcel__c> rows = [SELECT Id, (SELECT Id FROM Links__r) FROM Parcel__c WITH SECURITY_ENFORCED]; }
 }
 @IsTest static void write() {
  System.runAs(with('write', 'Invoice_Reader')) { insert as user new Invoice__c(Amount__c = 1); }
 }
 @IsTest static void writeField() {
  System.runAs(with('writefield', 'Invoice_Admin')) { insert as user new Invoice__c(Amount__c = 1, Secret__c = 'x'); }
 }
 @IsTest static void upsertExisting() {
  Invoice__c row = new Invoice__c(Name = 'old');
  insert row;
  System.runAs(with('upsertold', 'Invoice_Reader')) { upsert as user new Invoice__c(Id = row.Id, Name = 'Changed'); }
 }
 @IsTest static void upsertNew() {
  System.runAs(with('upsertnew', 'Invoice_Reader')) { upsert as user new Invoice__c(Name = 'New'); }
 }
 @IsTest static void otherUser() {
  User other = of('Standard User', 'other'), actor = of('Standard User', 'actor');
  System.runAs(actor) { update new User(Id = other.Id, Title = 'Changed'); }
 }
 @IsTest static void inTrigger() {
  System.runAs(with('trigger', 'Invoice_Admin')) { insert as user new Invoice__c(Name = 'in trigger'); }
 }
 @IsTest static void partial() {
  System.runAs(plain('partial')) {
   Database.SaveResult r = Database.insert(new Invoice__c(Amount__c = 1), false, AccessLevel.USER_MODE);
   Assert.isTrue(r.isSuccess(), 'saved');
  }
 }
 @IsTest static void stripped() {
  System.runAs(with('strip', 'Invoice_Reader')) {
   SObjectAccessDecision d = Security.stripInaccessible(AccessType.READABLE, new List<Invoice__c>{ new Invoice__c(Secret__c = 'x') });
   Assert.areEqual(true, d.getRemovedFields().isEmpty(), 'nothing removed');
  }
 }
 @IsTest static void stripRefused() {
  System.runAs(plain('striprefused')) { Security.stripInaccessible(AccessType.CREATABLE, new List<Invoice__c>{ new Invoice__c(Secret__c = 'x') }); }
 }
 @IsTest static void described() {
  System.runAs(plain('describe')) { Assert.isTrue(Schema.sObjectType.Invoice__c.isCreateable(), 'may create'); }
 }
 @IsTest static void fieldDescribed() {
  System.runAs(with('fielddescribe', 'Invoice_Reader')) { Assert.isTrue(Schema.sObjectType.Invoice__c.fields.Secret__c.isAccessible(), 'may read'); }
 }
 @IsTest static void adminDescribed() {
  Assert.isTrue(Schema.sObjectType.Contact.fields.Title.isAccessible(), 'may read');
 }
 @IsTest static void dynamicDescribed() {
  System.runAs(with('dynamic', 'Invoice_Reader')) {
   Schema.DescribeSObjectResult d = Schema.getGlobalDescribe().get('Invoice__c').getDescribe();
   Boolean create = d.isCreateable();
   Assert.isTrue(d.fields.getMap().get('Secret__c').getDescribe().isAccessible(), 'may read');
  }
 }
 @IsTest static void describeOfAnother() {
  Schema.DescribeSObjectResult d;
  Schema.DescribeFieldResult f;
  System.runAs(plain('taker')) { d = Invoice__c.SObjectType.getDescribe(); f = Invoice__c.Secret__c.getDescribe(); }
  System.runAs(plain('asker')) {
   Boolean create = d.isCreateable();
   Assert.isTrue(f.isAccessible(), 'may read');
  }
 }
 @IsTest static void describeOfAnotherByAdmin() {
  Schema.DescribeSObjectResult d;
  System.runAs(plain('taken')) { d = Invoice__c.SObjectType.getDescribe(); }
  Assert.isTrue(d.isCreateable(), 'may create');
 }
 @IsTest static void neverWritable() {
  Assert.isTrue(Schema.sObjectType.Account.fields.CreatedDate.isUpdateable(), 'may write');
 }
 @IsTest static void assignedLater() {
  User u = plain('later');
  System.runAs(u) { Boolean seen = Schema.sObjectType.Invoice__c.isAccessible(); }
  assign(u, 'Invoice_Reader');
  System.runAs(u) { List<Invoice__c> rows = [SELECT Secret__c FROM Invoice__c WITH USER_MODE]; }
 }
 @IsTest static void expectedRefusal() {
  System.runAs(plain('caught')) {
   try { List<Invoice__c> rows = [SELECT Id FROM Invoice__c WITH USER_MODE]; Assert.fail('no refusal'); }
   catch (QueryException e) { }
  }
  Assert.areEqual(1, 2, 'something else');
 }
 @IsTest static void caughtThenOther() {
  User a = with('first', 'Invoice_Reader'), b = with('second', 'Link_Viewer');
  System.runAs(a) {
   try { List<Invoice__c> rows = [SELECT Secret__c FROM Invoice__c WITH SECURITY_ENFORCED]; }
   catch (QueryException e) { }
  }
  System.runAs(b) { List<Link__c> rows = [SELECT Parcel__c FROM Link__c WITH SECURITY_ENFORCED]; }
 }
 @IsTest static void rethrown() {
  User a = with('rethrow', 'Invoice_Reader'), b = with('handled', 'Link_Viewer');
  QueryException kept;
  System.runAs(a) {
   try { List<Invoice__c> rows = [SELECT Secret__c FROM Invoice__c WITH SECURITY_ENFORCED]; } catch (QueryException e) { kept = e; }
  }
  System.runAs(b) {
   try { List<Link__c> rows = [SELECT Parcel__c FROM Link__c WITH SECURITY_ENFORCED]; } catch (QueryException e) { }
  }
  throw kept;
 }
 @IsTest static void finallyOther() {
  System.runAs(with('finally', 'Link_Viewer')) {
   try { List<Link__c> rows = [SELECT Parcel__c FROM Link__c WITH SECURITY_ENFORCED]; }
   finally {
    try { List<Link__c> rows = [SELECT Note__c FROM Link__c WITH SECURITY_ENFORCED]; } catch (QueryException e) { }
   }
  }
 }
 @IsTest static void finallyOtherRow() {
  User u = with('finallyrow', 'Link_Clerk');
  Parcel__c foreign = new Parcel__c(Name = 'Foreign');
  insert foreign;
  Link__c row = new Link__c(Name = 'mine');
  insert row;
  System.runAs(u) {
   try { insert as user new Link__c(Name = 'New', Parcel__c = foreign.Id); }
   finally {
    try { foreign.Name = 'Changed'; update as user foreign; } catch (DmlException e) { }
   }
  }
 }
 @IsTest static void grantedSince() {
  User u = with('since', 'Link_Viewer');
  QueryException kept;
  System.runAs(u) {
   try { List<Link__c> rows = [SELECT Parcel__c, Note__c FROM Link__c WITH SECURITY_ENFORCED]; } catch (QueryException e) { kept = e; }
  }
  assign(u, 'Link_Clerk');
  throw kept;
 }
 class WrappedException extends Exception { }
 @IsTest static void cause() {
  System.runAs(with('cause', 'Invoice_Reader')) {
   try { List<Invoice__c> rows = [SELECT Secret__c FROM Invoice__c WITH SECURITY_ENFORCED]; }
   catch (QueryException e) { throw new WrappedException('Could not load', e); }
  }
 }
 @IsTest static void repeatedText() {
  System.runAs(with('repeated', 'Invoice_Reader')) {
   try { List<Invoice__c> rows = [SELECT Secret__c FROM Invoice__c WITH SECURITY_ENFORCED]; }
   catch (QueryException e) { Assert.fail(e.getMessage()); }
  }
 }
 static Ledger__c foreignLedger() { Ledger__c row = new Ledger__c(Name = 'mine'); insert row; return row; }
 @IsTest static void sharing() {
  User u = with('sharing', 'Ledger_Editor');
  Ledger__c row = foreignLedger();
  System.runAs(u) { row.Name = 'theirs'; update as user row; }
 }
 @IsTest static void sharingTwo() {
  User u = with('sharingtwo', 'Ledger_Editor');
  List<Ledger__c> rows = new List<Ledger__c>{ foreignLedger(), foreignLedger() };
  System.runAs(u) { for (Ledger__c row : rows) row.Name = 'theirs'; update as user rows; }
 }
 @IsTest static void sharingDelete() {
  User u = with('sharingdelete', 'Ledger_Editor');
  Ledger__c row = foreignLedger();
  System.runAs(u) { delete as user row; }
 }
 @IsTest static void hiddenParentUpdate() {
  User u = with('hiddenupdate', 'Link_Clerk');
  Parcel__c foreign = new Parcel__c(Name = 'Foreign');
  insert foreign;
  Link__c own = new Link__c(Name = 'Own', OwnerId = u.Id);
  insert own;
  System.runAs(u) { update as user new Link__c(Id = own.Id, Parcel__c = foreign.Id); }
 }
 @IsTest static void hiddenParentInsert() {
  User u = with('hiddeninsert', 'Link_Clerk');
  Parcel__c foreign = new Parcel__c(Name = 'Foreign');
  insert foreign;
  System.runAs(u) { insert as user new Link__c(Name = 'New', Parcel__c = foreign.Id); }
 }
 @IsTest static void hiddenParentPartial() {
  User u = with('hiddenpartial', 'Link_Clerk');
  Parcel__c foreign = new Parcel__c(Name = 'Foreign');
  insert foreign;
  System.runAs(u) {
   Database.SaveResult r = Database.insert(new Link__c(Name = 'New', Parcel__c = foreign.Id), false, AccessLevel.USER_MODE);
   Assert.isTrue(r.isSuccess(), 'saved');
  }
 }
 @IsTest static void hiddenMaster() {
  User u = with('master', 'Ledger_Editor');
  Ledger__c foreign = foreignLedger();
  System.runAs(u) { insert as user new Entry__c(Name = 'New', Ledger__c = foreign.Id); }
 }
 @IsTest static void movedJunction() {
  User u = with('moved', 'Seat_Editor');
  Room__c hidden = new Room__c(Name = 'hidden'), open = new Room__c(Name = 'open', OwnerId = u.Id);
  insert new List<Room__c>{ hidden, open };
  Guest__c guest = new Guest__c(Name = 'guest', OwnerId = u.Id);
  insert guest;
  Seat__c seat = new Seat__c(Name = 'seat', Room__c = hidden.Id, Guest__c = guest.Id);
  insert seat;
  System.runAs(u) { update as user new Seat__c(Id = seat.Id, Room__c = open.Id); }
 }
 @IsTest static void search() {
  System.runAs(plain('search')) { List<List<SObject>> rows = [FIND 'alpha' IN ALL FIELDS RETURNING Invoice__c(Id) WITH USER_MODE]; }
 }
 @IsTest static void bareAsset() {
  System.runAs(of('Bare', 'asset')) { List<Asset> rows = [SELECT Id FROM Asset WITH USER_MODE]; }
 }
 @IsTest static void bareContract() {
  System.runAs(of('Bare', 'contract')) { List<Contract> rows = [SELECT Id FROM Contract WITH USER_MODE]; }
 }
 @IsTest static void bareOrganization() {
  System.runAs(of('Bare', 'organization')) { List<Organization> rows = [SELECT Id FROM Organization WITH USER_MODE]; }
 }
 @IsTest static void sameLocalName() {
  System.runAs(with('local', 'Pkg_Only')) { List<Account> rows = [SELECT Secret__c FROM Account WITH USER_MODE]; }
 }
 @IsTest static void passes() {
  System.runAs(plain('passes')) { Assert.isFalse(Schema.sObjectType.Invoice__c.isAccessible()); }
 }
}
`

var permissionHintIDs = regexp.MustCompile(`record [a-zA-Z0-9]{18}`)

func lacks(name, sets, rights string) string {
	return "Glade hint: user " + name + "@hint.example.com (profile Minimum Access - Salesforce; permission sets: " + sets + ") lacks:" + rights
}

func mayBeRelated(name, sets, rights string) string {
	return "Glade hint, may be related: earlier in this test, user " + name + "@hint.example.com (profile Minimum Access - Salesforce; permission sets: " + sets + ") was refused:" + rights
}

const (
	noGrant    = ": no permission set or profile of the org lists it in its permissions"
	readSecret = "\n  - read field Invoice__c.Secret__c (query WITH SECURITY_ENFORCED)" + noGrant
	readLink   = "\n  - read field Link__c.Parcel__c (query WITH SECURITY_ENFORCED): granted by permission set Link_Clerk"
	readParcel = "\n  - read access to Parcel__c record ID, named in Link__c.Parcel__c (sharing): the owner has it, or a share or sharing rule gives it"
)

var permissionHintWant = map[string]string{
	"query": lacks("query", "none", "\n  - read object Invoice__c (query in user mode): granted by permission sets Invoice_Admin, Invoice_Reader and profile Auditor"+
		"\n  - read field Invoice__c.Secret__c (query in user mode)"+noGrant+
		"\n  - read field Invoice__c.Amount__c (query in user mode): granted by permission sets Invoice_Admin, Invoice_Reader"),
	"queryOneField":  lacks("field", "Invoice_Reader", readSecret),
	"filterNotAsked": lacks("filter", "Invoice_Reader", readSecret),
	"filterAsked":    lacks("filterum", "Invoice_Reader", "\n  - read field Invoice__c.Flag__c (query in user mode)"+noGrant),
	"misspelled":     "",
	"childLookup":    lacks("child", "Link_Viewer", readLink),
	"write":          lacks("write", "Invoice_Reader", "\n  - create object Invoice__c (DML insert in user mode): granted by permission set Invoice_Admin"),
	"writeField":     lacks("writefield", "Invoice_Admin", "\n  - edit field Invoice__c.Secret__c (DML insert in user mode)"+noGrant),
	"partial": mayBeRelated("partial", "none", "\n  - read object Invoice__c (DML insert in user mode): granted by permission sets Invoice_Admin, Invoice_Reader and profile Auditor"+
		"\n  - create object Invoice__c (DML insert in user mode): granted by permission set Invoice_Admin"),
	"upsertExisting": lacks("upsertold", "Invoice_Reader", "\n  - edit object Invoice__c (DML upsert in user mode): granted by permission set Invoice_Admin"),
	// Create or Edit would pass the check, and the record has no Id to tell.
	"upsertNew": "",
	// Record sharing does not decide who edits a user.
	"otherUser": "",
	"inTrigger": lacks("trigger", "Invoice_Admin", readSecret),
	"stripped": mayBeRelated("strip", "Invoice_Reader", "\n  - read field Invoice__c.Flag__c (removed by stripInaccessible)"+noGrant+
		"\n  - read field Invoice__c.Secret__c (removed by stripInaccessible)"+noGrant),
	"stripRefused":   lacks("striprefused", "none", "\n  - create object Invoice__c (stripInaccessible): granted by permission set Invoice_Admin"),
	"described":      mayBeRelated("describe", "none", "\n  - create object Invoice__c (isCreateable() returned false): granted by permission set Invoice_Admin"),
	"fieldDescribed": mayBeRelated("fielddescribe", "Invoice_Reader", "\n  - read field Invoice__c.Secret__c (isAccessible() returned false)"+noGrant),
	// Only the describe refuses the administrator what the deployed profile denies.
	"adminDescribed": "Glade hint, may be related: earlier in this test, user system@example.invalid (profile System Administrator; permission sets: none) was refused:" +
		"\n  - read field Contact.Title (isAccessible() returned false): granted by permission sets AncCrmIntegrationUser, FieldServiceMobileStandardPermSet",
	"neverWritable": "",
	"dynamicDescribed": mayBeRelated("dynamic", "Invoice_Reader", "\n  - create object Invoice__c (isCreateable() returned false): granted by permission set Invoice_Admin"+
		"\n  - read field Invoice__c.Secret__c (isAccessible() returned false)"+noGrant),
	// The answers are those of the user who took the describe, not of the one
	// who asks.
	"describeOfAnother":        "",
	"describeOfAnotherByAdmin": "",
	"assignedLater":            lacks("later", "Invoice_Reader", "\n  - read field Invoice__c.Secret__c (query in user mode)"+noGrant),
	// A refusal that Apex caught explains only the same exception or one it caused.
	"expectedRefusal": "",
	"caughtThenOther": lacks("second", "Link_Viewer", readLink),
	"rethrown":        lacks("rethrow", "Invoice_Reader", readSecret),
	"finallyOther":    lacks("finally", "Link_Viewer", readLink),
	"finallyOtherRow": lacks("finallyrow", "Link_Clerk", readParcel),
	// The check could only tell what is missing after the assignment.
	"grantedSince": "",
	"cause":        lacks("cause", "Invoice_Reader", readSecret),
	"repeatedText": mayBeRelated("repeated", "Invoice_Reader", readSecret),
	"sharing": lacks("sharing", "Ledger_Editor", "\n  - edit access to Ledger__c record ID (sharing): the owner has it, or a share or sharing rule gives it"+
		"; access to all records is granted by permission set Ledger_All"),
	"sharingTwo": lacks("sharingtwo", "Ledger_Editor", "\n  - edit access to Ledger__c record ID (sharing): the owner has it, or a share or sharing rule gives it"+
		"; access to all records is granted by permission set Ledger_All"),
	"sharingDelete": lacks("sharingdelete", "Ledger_Editor", "\n  - delete access to Ledger__c record ID (sharing): the owner has it, or a role above the owner"+
		"; access to all records is granted by permission set Ledger_All"),
	"hiddenParentUpdate":  lacks("hiddenupdate", "Link_Clerk", readParcel),
	"hiddenParentInsert":  lacks("hiddeninsert", "Link_Clerk", readParcel),
	"hiddenParentPartial": mayBeRelated("hiddenpartial", "Link_Clerk", readParcel),
	"hiddenMaster": lacks("master", "Ledger_Editor", "\n  - edit access to Ledger__c record ID, named in Entry__c.Ledger__c (sharing): the owner has it, or a share or sharing rule gives it"+
		"; access to all records is granted by permission set Ledger_All"),
	"movedJunction":    lacks("moved", "Seat_Editor", "\n  - read access to Room__c record ID, named in Seat__c.Room__c before the change (sharing): the owner has it, or a share or sharing rule gives it"),
	"search":           lacks("search", "none", "\n  - read object Invoice__c (search in user mode): granted by permission sets Invoice_Admin, Invoice_Reader and profile Auditor"),
	"bareAsset":        strings.Replace(lacks("asset", "none", "\n  - read object Asset (query in user mode)"+noGrant), "Minimum Access - Salesforce", "Bare", 1),
	"bareContract":     strings.Replace(lacks("contract", "none", "\n  - read object Contract (query in user mode)"+noGrant), "Minimum Access - Salesforce", "Bare", 1),
	"bareOrganization": strings.Replace(lacks("organization", "none", "\n  - read object Organization (query in user mode): the object has no permissions of its own; View Setup and Configuration in the profile or a permission set opens it"), "Minimum Access - Salesforce", "Bare", 1),
	"sameLocalName":    lacks("local", "Pkg_Only", "\n  - read field Account.Secret__c (query in user mode)"+noGrant),
}

// permissionHintProject writes the project of the hint tests with one class
// saved at the given version.
func permissionHintProject(t *testing.T, version, class string) string {
	t.Helper()
	root := t.TempDir()
	const ns = ` xmlns="http://soap.sforce.com/2006/04/metadata"`
	base := filepath.Join(root, "force-app", "main", "default")
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"62.0","packageDirectories":[{"path":"force-app","default":true}]}`)
	object := func(name, sharing string) {
		writeFile(t, filepath.Join(base, "objects", name, name+".object-meta.xml"), `<CustomObject`+ns+`><label>`+name+`</label><pluralLabel>`+name+`</pluralLabel><nameField><label>Name</label><type>Text</type></nameField><deploymentStatus>Deployed</deploymentStatus><sharingModel>`+sharing+`</sharingModel></CustomObject>`)
	}
	field := func(object, name, body string) {
		writeFile(t, filepath.Join(base, "objects", object, "fields", name+".field-meta.xml"), `<CustomField`+ns+`><fullName>`+name+`</fullName><label>`+name+`</label>`+body+`</CustomField>`)
	}
	const text = `<type>Text</type><length>80</length>`
	object("Invoice__c", "ReadWrite")
	field("Invoice__c", "Secret__c", text)
	field("Invoice__c", "Amount__c", `<type>Number</type><precision>10</precision><scale>0</scale>`)
	field("Invoice__c", "Flag__c", `<type>Checkbox</type><defaultValue>false</defaultValue>`)
	object("Ledger__c", "Private")
	object("Entry__c", "ControlledByParent")
	field("Entry__c", "Ledger__c", `<type>MasterDetail</type><referenceTo>Ledger__c</referenceTo><relationshipName>Entries</relationshipName><relationshipOrder>0</relationshipOrder><writeRequiresMasterRead>false</writeRequiresMasterRead>`)
	object("Parcel__c", "Private")
	object("Link__c", "ReadWrite")
	field("Link__c", "Parcel__c", `<type>Lookup</type><referenceTo>Parcel__c</referenceTo><relationshipName>Links</relationshipName>`)
	field("Link__c", "Note__c", text)
	object("Room__c", "Private")
	object("Guest__c", "Private")
	object("Seat__c", "ControlledByParent")
	for i, master := range []string{"Room__c", "Guest__c"} {
		field("Seat__c", master, fmt.Sprintf(`<type>MasterDetail</type><referenceTo>%s</referenceTo><relationshipName>Seats</relationshipName><relationshipOrder>%d</relationshipOrder><reparentableMasterDetail>true</reparentableMasterDetail><writeRequiresMasterRead>true</writeRequiresMasterRead>`, master, i))
	}
	field("Account", "Secret__c", text)
	field("Account", "pkg__Secret__c", text)
	set := func(name string, grants ...string) {
		var objects, fields strings.Builder
		for _, grant := range grants {
			target, flags, _ := strings.Cut(grant, "=")
			has := func(flag string) bool { return strings.Contains(flags, flag) }
			if strings.Contains(target, ".") {
				fmt.Fprintf(&fields, `<fieldPermissions><editable>%t</editable><field>%s</field><readable>true</readable></fieldPermissions>`, has("e"), target)
				continue
			}
			fmt.Fprintf(&objects, `<objectPermissions><allowCreate>%t</allowCreate><allowDelete>%t</allowDelete><allowEdit>%t</allowEdit><allowRead>true</allowRead><modifyAllRecords>%t</modifyAllRecords><object>%s</object><viewAllRecords>%t</viewAllRecords></objectPermissions>`,
				has("c"), has("d"), has("e"), has("A"), target, has("A"))
		}
		writeFile(t, filepath.Join(base, "permissionsets", name+".permissionset-meta.xml"), `<PermissionSet`+ns+`>`+fields.String()+`<label>`+name+`</label>`+objects.String()+`</PermissionSet>`)
	}
	set("Invoice_Reader", "Invoice__c=r", "Invoice__c.Amount__c=r")
	set("Invoice_Admin", "Invoice__c=rce", "Invoice__c.Amount__c=re")
	set("Ledger_Editor", "Ledger__c=rced", "Entry__c=rced")
	set("Ledger_All", "Ledger__c=rcedA", "Entry__c=rced")
	set("Seat_Editor", "Room__c=rce", "Guest__c=rce", "Seat__c=rced")
	set("Link_Viewer", "Parcel__c=r", "Link__c=r")
	set("Link_Clerk", "Parcel__c=rce", "Link__c=rce", "Link__c.Parcel__c=re")
	set("Pkg_Only", "Account=r", "Account.pkg__Secret__c=r")
	writeFile(t, filepath.Join(base, "profiles", "Bare.profile-meta.xml"), `<Profile`+ns+`><custom>true</custom><userLicense>Salesforce</userLicense></Profile>`)
	writeFile(t, filepath.Join(base, "profiles", "Auditor.profile-meta.xml"), `<Profile`+ns+`><custom>true</custom><userLicense>Salesforce</userLicense><userPermissions><enabled>true</enabled><name>ViewAllData</name></userPermissions></Profile>`)
	writeFile(t, filepath.Join(base, "triggers", "InvoiceTrigger.trigger"), `trigger InvoiceTrigger on Invoice__c (after insert) {
 if (Trigger.new[0].Name == 'in trigger') { List<Invoice__c> rows = [SELECT Secret__c FROM Invoice__c WITH SECURITY_ENFORCED]; }
}`)
	writeFile(t, filepath.Join(base, "triggers", "InvoiceTrigger.trigger-meta.xml"), `<ApexTrigger`+ns+`><apiVersion>62.0</apiVersion><status>Active</status></ApexTrigger>`)
	writeFile(t, filepath.Join(base, "profiles", "Admin.profile-meta.xml"), `<Profile`+ns+`><fieldPermissions><editable>false</editable><field>Contact.Title</field><readable>false</readable></fieldPermissions></Profile>`)
	writeFile(t, filepath.Join(base, "classes", "PermissionHintTest.cls"), class)
	writeFile(t, filepath.Join(base, "classes", "PermissionHintTest.cls-meta.xml"), `<ApexClass`+ns+`><apiVersion>`+version+`</apiVersion></ApexClass>`)
	return root
}

func casesByMethod(run testreport.Run) map[string]testreport.Case {
	cases := map[string]testreport.Case{}
	for _, suite := range run.Suites {
		for _, c := range suite.Cases {
			cases[c.MethodName] = c
		}
	}
	return cases
}

func compareHints(t *testing.T, cases map[string]testreport.Case, want map[string]string) {
	t.Helper()
	for method, hint := range want {
		c, ok := cases[method]
		if !ok || c.Problem == nil {
			t.Errorf("%s: no failure: %+v", method, c)
			continue
		}
		got := permissionHintIDs.ReplaceAllString(c.Problem.Hint, "record ID")
		if got != hint {
			t.Errorf("%s: %s: %s\ngot\n%s\nwant\n%s", method, c.Problem.Type, c.Problem.Message, got, hint)
		}
		if strings.Contains(c.Problem.Message, "Glade") {
			t.Errorf("%s: the Apex message changed: %s", method, c.Problem.Message)
		}
	}
}

func TestPermissionHint(t *testing.T) {
	root := permissionHintProject(t, "62.0", permissionHintClass)
	for _, tier := range []string{"interpreter", "bound"} {
		t.Run(tier, func(t *testing.T) {
			defer vm.SetBoundTier(tier == "bound")()
			run := Run(loadTestIndex(t, root), Options{NoDiskCache: true})
			cases := casesByMethod(run)
			compareHints(t, cases, permissionHintWant)
			// The exception and the hint speak of the same row.
			if c := cases["sharingTwo"]; c.Problem != nil {
				if id := permissionHintIDs.FindString(c.Problem.Hint); id == "" || !strings.Contains(c.Problem.Message, strings.TrimPrefix(id, "record ")) {
					t.Errorf("sharingTwo: %q does not name the row of %q", id, c.Problem.Message)
				}
			}
			if c := cases["passes"]; c.Status != testreport.StatusPass {
				t.Errorf("passes: %+v", c.Problem)
			}
			var report, console strings.Builder
			if err := testreport.WriteJSON(&report, run); err != nil {
				t.Fatal(err)
			}
			if err := testreport.WriteConsole(&console, run); err != nil {
				t.Fatal(err)
			}
			for name, text := range map[string]string{"JSON": report.String(), "console": console.String()} {
				if !strings.Contains(text, "Glade hint: user query@hint.example.com") {
					t.Errorf("%s lacks the hint:\n%s", name, text)
				}
			}
			if !slices.ContainsFunc(lsp.TestDiagnostics(run), func(d diagnostic.Diagnostic) bool { return strings.Contains(d.Message, "Glade hint") }) {
				t.Error("the editor's problem list lacks the hint")
			}
		})
	}
}

// Code saved before API 50 keeps the parents that 0.5.4 accepted, so there is
// no refusal to explain.
func TestPermissionHintBelowAPI50(t *testing.T) {
	class := `@IsTest private class PermissionHintTest {
 @IsTest static void hiddenParent() {
  Profile p = [SELECT Id FROM Profile WHERE Name = 'Minimum Access - Salesforce'];
  User u = new User(Alias='hint', Email='old@example.com', LastName='old', Username='old@hint.example.com',
   ProfileId=p.Id, TimeZoneSidKey='GMT', LocaleSidKey='en_US', EmailEncodingKey='UTF-8', LanguageLocaleKey='en_US');
  insert u;
  Parcel__c foreign = new Parcel__c(Name = 'Foreign');
  insert foreign;
  System.runAs(u) { insert new Link__c(Name = 'New', Parcel__c = foreign.Id); }
  System.assertEquals(1, 2);
 }
}
`
	root := permissionHintProject(t, "49.0", class)
	compareHints(t, casesByMethod(Run(loadTestIndex(t, root), Options{NoDiskCache: true})), map[string]string{"hiddenParent": ""})
}

// A Campaign needs the Marketing User flag of the user before any grant. No
// permission set gives it, so there is nothing to advise.
func TestPermissionHintLeavesUserFlagsAlone(t *testing.T) {
	class := `@IsTest private class PermissionHintTest {
 @IsTest static void campaign() {
  Profile p = [SELECT Id FROM Profile WHERE Name = 'System Administrator'];
  User u = new User(Alias='hint', Email='flag@example.com', LastName='flag', Username='flag@hint.example.com', UserPermissionsMarketingUser=false,
   ProfileId=p.Id, TimeZoneSidKey='GMT', LocaleSidKey='en_US', EmailEncodingKey='UTF-8', LanguageLocaleKey='en_US');
  insert u;
  System.runAs(u) { insert new Campaign(Name = 'c'); }
 }
}
`
	root := permissionHintProject(t, "67.0", class)
	compareHints(t, casesByMethod(Run(loadTestIndex(t, root), Options{NoDiskCache: true})), map[string]string{"campaign": ""})
}

// The hint speaks of the permission sets that the run captured, not of the
// files as they are when a test fails.
func TestPermissionHintUsesCapturedMetadata(t *testing.T) {
	class := `@IsTest private class PermissionHintTest {
 @IsTest static void query() {
  Profile p = [SELECT Id FROM Profile WHERE Name = 'Minimum Access - Salesforce'];
  User u = new User(Alias='hint', Email='edit@example.com', LastName='edit', Username='edit@hint.example.com',
   ProfileId=p.Id, TimeZoneSidKey='GMT', LocaleSidKey='en_US', EmailEncodingKey='UTF-8', LanguageLocaleKey='en_US');
  insert u;
  System.runAs(u) { List<Invoice__c> rows = [SELECT Id FROM Invoice__c WITH USER_MODE]; }
 }
}
`
	root := permissionHintProject(t, "62.0", class)
	set := filepath.Join(root, "force-app/main/default/permissionsets/Invoice_Reader.permissionset-meta.xml")
	run := Run(loadTestIndex(t, root), Options{NoDiskCache: true, Progress: func(event TestProgress) {
		if event.Event == "compile_done" {
			if err := os.WriteFile(set, []byte(`<PermissionSet xmlns="http://soap.sforce.com/2006/04/metadata"><label>none</label></PermissionSet>`), 0o600); err != nil {
				t.Error(err)
			}
		}
	}})
	compareHints(t, casesByMethod(run), map[string]string{
		"query": "Glade hint: user edit@hint.example.com (profile Minimum Access - Salesforce; permission sets: none) lacks:\n  - read object Invoice__c (query in user mode): granted by permission sets Invoice_Admin, Invoice_Reader and profile Auditor",
	})
}
