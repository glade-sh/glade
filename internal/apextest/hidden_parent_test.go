package apextest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const hiddenParentKit = `
 static void prepare() {
 JsKit.setup();
 update as system new JsP__c(Id=JsKit.id('JsP__c','adm1'),N__c=7);
 }
 static String look(List<SObject> rows, String field) {
 List<String> out = new List<String>();
 for (SObject row : rows) {
 SObject up = row.getSObject('P__r');
 out.add(row.get('Name') + ':' + (row.get('P__c') != null) + ':' + (up == null ? 'none' : String.valueOf(up.get(field))));
 }
 return String.join(out, ',');
 }
 static List<SObject> drain(Database.QueryLocator locator) {
 List<SObject> out = new List<SObject>();
 Database.QueryLocatorIterator it = locator.iterator();
 while (it.hasNext()) out.add(it.next());
 return out;
 }`

// The reader sees JsL ladm and lown, and of their parents own1 but not adm1.
// The lookup stays, the hidden parent is null
// (hierarchy_sharing/org.tsv H01, external_sharing/org.tsv kin).
func TestHiddenParentIsNullOnEveryRoute(t *testing.T) {
	runSharingProgram(t, nil, `@IsTest private with sharing class SharingCheck {`+hiddenParentKit+`
 without sharing class Open {
 List<SObject> system(String q) { return Database.query(q, AccessLevel.SYSTEM_MODE); }
 }
 @IsTest static void checkRows() {
 prepare();
 String q = 'SELECT Name,P__c,P__r.N__c FROM JsL__c ORDER BY Name';
 String all = 'ladm:true:7,lown:true:1';
 String some = 'ladm:true:none,lown:true:1';
 System.assertEquals(all, look(Database.query(q, AccessLevel.SYSTEM_MODE), 'N__c'), 'administrator');
 System.runAs(JsKit.u()) {
 List<JsL__c> typed = [SELECT Name,P__c,P__r.N__c FROM JsL__c WITH USER_MODE ORDER BY Name];
 System.assertEquals(some, look(typed, 'N__c'), 'static');
 System.assertEquals(null, typed[0].P__r);
 System.assertEquals(null, typed[0].P__r.N__c);
 System.assertEquals(1, typed[1].P__r.N__c);
 System.assertEquals(some, look(Database.query(q, AccessLevel.USER_MODE), 'N__c'), 'AccessLevel');
 System.assertEquals(some, look(Database.queryWithBinds(q, new Map<String,Object>(), AccessLevel.USER_MODE), 'N__c'), 'queryWithBinds');
 System.assertEquals(some, look(Database.query(q), 'N__c'), 'with sharing');
 System.assertEquals(some, look(Database.query(q, AccessLevel.SYSTEM_MODE), 'N__c'), 'with sharing in system mode');
 System.assertEquals(some, look(drain(Database.getQueryLocator(q, AccessLevel.USER_MODE)), 'N__c'), 'locator');
 System.assertEquals(some, look(Database.getCursor(q, AccessLevel.USER_MODE).fetch(0, 2), 'N__c'), 'cursor');
 System.assertEquals(all, look(new Open().system(q), 'N__c'), 'without sharing');
 }
 Database.QueryLocatorIterator started;
 System.runAs(JsKit.u()) { started = Database.getQueryLocator(q, AccessLevel.USER_MODE).iterator(); }
 List<SObject> fetched = new List<SObject>();
 while (started.hasNext()) fetched.add(started.next());
 System.assertEquals(some, look(fetched, 'N__c'), 'fetched by the administrator');
 }
 }`)
}

// The name of a hidden parent shows (job_sharing/org.tsv "l=ladm:true:adm1",
// also at 67.0 and 68.0 where user mode is the default), nothing else does.
func TestHiddenParentKeepsItsName(t *testing.T) {
	runSharingProgram(t, nil, `@IsTest private with sharing class SharingCheck {`+hiddenParentKit+`
 @IsTest static void checkRows() {
 prepare();
 System.runAs(JsKit.u()) {
 for (String q : new List<String>{
 'SELECT Name,P__c,P__r.Name,P__r.N__c,P__r.CreatedBy.LastName FROM JsL__c ORDER BY Name',
 'SELECT Name,P__c,P__r.CreatedBy.LastName,P__r.N__c,P__r.Name FROM JsL__c ORDER BY Name'}) {
 for (List<SObject> rows : new List<List<SObject>>{
 Database.query(q, AccessLevel.USER_MODE), drain(Database.getQueryLocator(q, AccessLevel.USER_MODE))}) {
 System.assertEquals('ladm:true:adm1,lown:true:own1', look(rows, 'Name'));
 System.assertEquals('ladm:true:null,lown:true:1', look(rows, 'N__c'));
 System.assertEquals(null, rows[0].getSObject('P__r').getSObject('CreatedBy'));
 System.assertNotEquals(null, rows[1].getSObject('P__r').getSObject('CreatedBy'));
 }
 }
 System.assertEquals(1, [SELECT COUNT() FROM JsL__c WHERE P__r.Name = 'adm1' WITH USER_MODE]);
 }
 }
 }`)
}

// A group sees a hidden field as null, an aggregate function reads the stored
// value (hidden_parent_access/org.tsv q3_totals).
func TestHiddenParentInTotalsAndFunctions(t *testing.T) {
	runSharingProgram(t, nil, `@IsTest private with sharing class SharingCheck {`+hiddenParentKit+`
 @IsTest static void checkRows() {
 prepare();
 System.runAs(JsKit.u()) {
 AggregateResult total = Database.query('SELECT MAX(P__r.N__c) m, SUM(P__r.N__c) s, COUNT(P__r.N__c) c, COUNT(Id) n FROM JsL__c', AccessLevel.USER_MODE)[0];
 System.assertEquals(7, (Decimal) total.get('m'));
 System.assertEquals(8, (Decimal) total.get('s'));
 System.assertEquals(2, total.get('c'));
 System.assertEquals(2, total.get('n'));
 Set<String> groups = new Set<String>();
 for (AggregateResult g : Database.query('SELECT P__r.Name n, P__r.OwnerId v, COUNT(Id) c FROM JsL__c GROUP BY P__r.Name, P__r.OwnerId', AccessLevel.USER_MODE))
 groups.add(g.get('n') + ':' + (g.get('v') == null));
 System.assertEquals(new Set<String>{'adm1:true', 'own1:false'}, groups);
 List<SObject> shown = Database.query('SELECT Name, FORMAT(P__r.N__c) f FROM JsL__c ORDER BY Name', AccessLevel.USER_MODE);
 System.assertNotEquals('7', shown[0].get('f'));
 System.assertEquals('1', shown[1].get('f'));
 }
 }
 }`)
}

func TestHiddenParentInChildRowsAndTypeof(t *testing.T) {
	runSharingProgram(t, func(project string) {
		base := filepath.Join(project, "force-app", "main", "default")
		writeFile(t, filepath.Join(base, "objects", "JsL__c", "fields", "R__c.field-meta.xml"),
			`<CustomField xmlns="http://soap.sforce.com/2006/04/metadata"><fullName>R__c</fullName><label>R</label><type>Lookup</type><referenceTo>JsR__c</referenceTo><relationshipName>Lines</relationshipName><relationshipLabel>Lines</relationshipLabel><deleteConstraint>SetNull</deleteConstraint></CustomField>`)
		for _, name := range []string{"JsUse", "JsAll"} {
			path := filepath.Join(base, "permissionsets", name+".permissionset-meta.xml")
			body, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			writeFile(t, path, strings.Replace(string(body), "<fieldPermissions>",
				"<fieldPermissions><editable>true</editable><field>JsL__c.R__c</field><readable>true</readable></fieldPermissions><fieldPermissions>", 1))
		}
	}, `@IsTest private with sharing class SharingCheck {`+hiddenParentKit+`
 @IsTest static void checkRows() {
 prepare();
 Id reader = JsKit.u().Id;
 List<JsL__c> lines = [SELECT Id FROM JsL__c WITH SYSTEM_MODE];
 for (JsL__c line : lines) line.R__c = JsKit.id('JsR__c','r1');
 update as system lines;
 Account closed = new Account(Id=JsKit.id('Account','aadm'), Phone='5550100');
 update as system closed;
 insert as system new Task(Subject='call', WhatId=closed.Id, OwnerId=reader);
 System.runAs(new User(Id=reader)) {
 List<SObject> desks = Database.query('SELECT Name,(SELECT Name,P__c,P__r.N__c FROM Lines__r ORDER BY Name) FROM JsR__c WHERE Name = \'r1\'', AccessLevel.USER_MODE);
 System.assertEquals('ladm:true:none,lown:true:1', look(desks[0].getSObjects('Lines__r'), 'N__c'));
 List<SObject> calls = Database.query('SELECT Id, WhatId, TYPEOF What WHEN Account THEN Phone END FROM Task', AccessLevel.USER_MODE);
 System.assertEquals(1, calls.size());
 System.assertEquals(closed.Id, calls[0].get('WhatId'));
 System.assertEquals(null, calls[0].getSObject('What'));
 calls = Database.query('SELECT Id, TYPEOF What WHEN Account THEN Name, Phone END FROM Task', AccessLevel.USER_MODE);
 System.assertEquals('aadm', calls[0].getSObject('What').get('Name'));
 System.assertEquals(null, calls[0].getSObject('What').get('Phone'));
 }
 }
 }`)
}

func TestHiddenParentInSearchRows(t *testing.T) {
	runSharingProgram(t, nil, `@IsTest private with sharing class SharingCheck {`+hiddenParentKit+`
 @IsTest static void checkRows() {
 prepare();
 List<Id> found = new List<Id>();
 for (JsL__c line : [SELECT Id FROM JsL__c WITH SYSTEM_MODE]) found.add(line.Id);
 System.runAs(JsKit.u()) {
 Test.setFixedSearchResults(found);
 String find = 'FIND \'x*\' IN ALL FIELDS RETURNING JsL__c(Name,P__c,P__r.N__c ORDER BY Name)';
 System.assertEquals('ladm:true:none,lown:true:1', look(Search.query(find, AccessLevel.USER_MODE)[0], 'N__c'));
 System.assertEquals('ladm:true:none,lown:true:1', look(Search.query(find)[0], 'N__c'));
 }
 }
 }`)
}

// A guest reads only its own User record, whatever the class declares
// (vm/testdata/guest_user_contract/org.tsv soqlRows). A parent User follows.
func TestGuestReadsNoFieldsOfAParentUser(t *testing.T) {
	runSharingProgram(t, func(project string) {
		writeFile(t, filepath.Join(project, "glade.yml"), "org:\n  features: [Sites]\n")
	}, `@IsTest private without sharing class SharingCheck {
 static List<SObject> ask(String fields) {
 Id me = UserInfo.getUserId();
 return Database.query('SELECT ' + fields + ' FROM User WHERE Id = :me', AccessLevel.SYSTEM_MODE);
 }
 @IsTest static void checkRows() {
 Profile p = [SELECT Id FROM Profile WHERE UserType = 'Guest' ORDER BY Name LIMIT 1];
 User guest = new User(Alias='gst',Email='o@example.invalid',EmailEncodingKey='UTF-8',LanguageLocaleKey='en_US',LastName='Doe',LocaleSidKey='en_US',ProfileId=p.Id,TimeZoneSidKey='America/Los_Angeles',Username='gu'+Crypto.getRandomLong()+'@example.invalid');
 insert as system guest;
 System.assertNotEquals(null, [SELECT CreatedBy.Email FROM User WHERE Id = :guest.Id WITH SYSTEM_MODE].CreatedBy.Email);
 System.runAs(guest) {
 System.assertEquals(null, ask('Id,CreatedBy.Email')[0].getSObject('CreatedBy'));
 SObject creator = ask('Id,CreatedBy.Name,CreatedBy.Email')[0].getSObject('CreatedBy');
 System.assertNotEquals(null, creator.get('Name'));
 System.assertEquals(null, creator.get('Email'));
 }
 }
 }`)
}

// Sharing hides a parent only where Glade knows that no grant reaches the user.
// A Case shared with the user himself opens its Account in Salesforce
// (sharing_grants/org.tsv has it for a group), the models are public or follow
// an object that Glade does not follow.
func TestParentShowsWhereSharingIsNotKnown(t *testing.T) {
	runSharingProgram(t, func(project string) {
		for object, model := range map[string]string{"Campaign": "FullAccess", "Pricebook2": "ReadSelect", "Asset": "ControlledByParent"} {
			writeFile(t, filepath.Join(project, "force-app", "main", "default", "objects", object, object+".object-meta.xml"),
				`<CustomObject xmlns="http://soap.sforce.com/2006/04/metadata"><sharingModel>`+model+`</sharingModel></CustomObject>`)
		}
	}, `@IsTest private with sharing class SharingCheck {
 static Object ask(String q, String parent, String field) {
 List<SObject> rows = Database.query(q, AccessLevel.SYSTEM_MODE);
 System.assertEquals(1, rows.size(), q);
 SObject up = rows[0].getSObject(parent);
 return up == null ? null : up.get(field);
 }
 @IsTest static void checkRows() {
 JsKit.setup();
 Id reader = JsKit.u().Id;
 Account closed = new Account(Name='closed', Phone='5550100');
 insert as system closed;
 Campaign c = new Campaign(Name='open', Status='Planned');
 insert as system c;
 Pricebook2 book = new Pricebook2(Name='book', IsActive=true);
 insert as system book;
 Asset thing = new Asset(Name='thing', SerialNumber='77', AccountId=closed.Id);
 insert as system thing;
 insert as system new Opportunity(Name='mine', StageName='Prospecting', CloseDate=Date.newInstance(2030,1,1), OwnerId=reader, CampaignId=c.Id, Pricebook2Id=book.Id);
 insert as system new Case(Subject='mine', OwnerId=reader, AssetId=thing.Id);
 Case shared = new Case(Subject='shared', AccountId=closed.Id);
 insert as system shared;
 insert as system new CaseShare(CaseId=shared.Id, UserOrGroupId=reader, CaseAccessLevel='Read');
 insert as system new Task(Subject='call', WhatId=JsKit.id('Account','aadm'), OwnerId=reader);
 System.runAs(new User(Id=reader)) {
 System.assertEquals('Planned', ask('SELECT Campaign.Status FROM Opportunity WHERE Name = \'mine\'', 'Campaign', 'Status'));
 System.assertEquals(true, ask('SELECT Pricebook2.IsActive FROM Opportunity WHERE Name = \'mine\'', 'Pricebook2', 'IsActive'));
 System.assertEquals('77', ask('SELECT Asset.SerialNumber FROM Case WHERE Subject = \'mine\'', 'Asset', 'SerialNumber'));
 System.assertEquals('5550100', ask('SELECT Account.Phone FROM Case WHERE Subject = \'shared\'', 'Account', 'Phone'));
 System.assertEquals(null, ask('SELECT TYPEOF What WHEN Account THEN Phone END FROM Task', 'What', 'Phone'), 'nothing reaches this one');
 }
 }
 }`)
}

// The same guest: a locator that is read outside of the System.runAs block, and
// a search in a class without sharing.
func TestGuestReadsNoParentUserOnOtherRoutes(t *testing.T) {
	runSharingProgram(t, func(project string) {
		writeFile(t, filepath.Join(project, "glade.yml"), "org:\n  features: [Sites]\n")
	}, `@IsTest private without sharing class SharingCheck {
 without sharing class Open {
 SObject find(Id me) {
 Test.setFixedSearchResults(new List<Id>{me});
 return Search.query('FIND \'gu*\' IN ALL FIELDS RETURNING User(Id,CreatedBy.Name,CreatedBy.Email)', AccessLevel.SYSTEM_MODE)[0][0];
 }
 }
 @IsTest static void checkRows() {
 Profile p = [SELECT Id FROM Profile WHERE UserType = 'Guest' ORDER BY Name LIMIT 1];
 User guest = new User(Alias='gst',Email='o@example.invalid',EmailEncodingKey='UTF-8',LanguageLocaleKey='en_US',LastName='Doe',LocaleSidKey='en_US',ProfileId=p.Id,TimeZoneSidKey='America/Los_Angeles',Username='gu'+Crypto.getRandomLong()+'@example.invalid');
 insert as system guest;
 Database.QueryLocatorIterator started;
 SObject found;
 System.runAs(guest) {
 Id me = UserInfo.getUserId();
 started = Database.getQueryLocator('SELECT Id,CreatedBy.Name,CreatedBy.Email FROM User WHERE Id = :me', AccessLevel.SYSTEM_MODE).iterator();
 found = new Open().find(me);
 }
 for (SObject row : new List<SObject>{found, started.next()}) {
 System.assertNotEquals(null, row.getSObject('CreatedBy').get('Name'));
 System.assertEquals(null, row.getSObject('CreatedBy').get('Email'), row == found ? 'search' : 'locator');
 }
 }
 }`)
}
