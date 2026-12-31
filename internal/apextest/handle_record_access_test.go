package apextest

import (
	"path/filepath"
	"testing"
)

// The pages of a query locator and of a cursor answer UserRecordAccess fields
// as the query itself does, for the user who opened them. No captured row has
// this projection on a page; a page returns the fields that its query selects.
func TestHandlePagesKeepUserRecordAccess(t *testing.T) {
	runSharingProgram(t, nil, `@IsTest private with sharing class SharingCheck {
 static String look(List<SObject> rows) {
 List<String> out = new List<String>();
 for (SObject row : rows) {
 SObject access = row.getSObject('UserRecordAccess');
 out.add(row.get('Name') + ':' + access.get('HasReadAccess') + access.get('HasEditAccess') + access.get('MaxAccessLevel'));
 }
 return String.join(out, ',');
 }
 static String lookUp(List<SObject> rows) {
 List<String> out = new List<String>();
 for (SObject row : rows) out.add(row.get('Name') + ':' + row.getSObject('P__r').getSObject('UserRecordAccess').get('HasEditAccess'));
 return String.join(out, ',');
 }
 static List<SObject> drain(Database.QueryLocator locator) {
 List<SObject> out = new List<SObject>();
 Database.QueryLocatorIterator it = locator.iterator();
 while (it.hasNext()) out.add(it.next());
 return out;
 }
 @IsTest static void checkRows() {
 JsKit.setup();
 String q = 'SELECT Name,UserRecordAccess.HasReadAccess,UserRecordAccess.HasEditAccess,UserRecordAccess.MaxAccessLevel FROM JsP__c ORDER BY Name';
 String up = 'SELECT Name,P__r.UserRecordAccess.HasEditAccess FROM JsL__c ORDER BY Name';
 Database.QueryLocatorIterator started;
 String direct;
 System.runAs(JsKit.u()) {
 direct = look(Database.query(q, AccessLevel.USER_MODE));
 System.assert(direct.startsWith('edit:truetrue') && direct.contains(',read:truefalseRead'), direct);
 System.assertEquals(direct, look(drain(Database.getQueryLocator(q, AccessLevel.USER_MODE))), 'locator');
 System.assertEquals(direct, look(Database.getCursor(q, AccessLevel.USER_MODE).fetch(0, 4)), 'cursor');
 // Without a mode a page answers as system mode does, at every version
 // (hidden_parent_access/org.tsv q6_pages).
 System.assertEquals(look(Database.query(q, AccessLevel.SYSTEM_MODE)), look(drain(Database.getQueryLocator(q))), 'default mode');
 System.assertEquals(look(Database.query(q, AccessLevel.SYSTEM_MODE)), look(drain(Database.getQueryLocator(q, AccessLevel.SYSTEM_MODE))), 'system mode');
 System.assertEquals(lookUp(Database.query(up, AccessLevel.USER_MODE)), lookUp(drain(Database.getQueryLocator(up, AccessLevel.USER_MODE))), 'parent');
 started = Database.getQueryLocator(q, AccessLevel.USER_MODE).iterator();
 }
 // The administrator who reads on gets the answers of the reader who opened.
 List<SObject> rest = new List<SObject>();
 while (started.hasNext()) rest.add(started.next());
 System.assertEquals(direct, look(rest));
 }
 }`)
}

// Contact kown is read through its private Account. A default-mode query of a
// "with sharing" class reports Transfer before API 67, one that names the mode
// or runs at 67 reports Read (g2p_shared_contact_query_forms/org.tsv). The
// class that opened the handle decides, not the one that fetches.
func TestHandlePagesFollowTheOpener(t *testing.T) {
	runSharingProgram(t, func(project string) {
		for name, class := range map[string][2]string{"Early": {"with sharing", "62.0"}, "Late": {"with sharing", "68.0"}, "Open": {"without sharing", "62.0"}} {
			base := filepath.Join(project, "force-app", "main", "default", "classes", "Page"+name+".cls")
			writeFile(t, base, `public `+class[0]+` class Page`+name+` {
 public static final String Q = 'SELECT UserRecordAccess . MaxAccessLevel FROM Contact WHERE LastName = \'shared\'';
 public static Database.QueryLocator plain() { return Database.getQueryLocator(Q); }
 public static Database.QueryLocator user() { return Database.getQueryLocator(Q, AccessLevel.USER_MODE); }
 public static String direct() { return level(Database.query(Q)[0]); }
 public static String directUser() { return level(Database.query(Q, AccessLevel.USER_MODE)[0]); }
 public static String next(Database.QueryLocator l) { return level(l.iterator().next()); }
 static String level(SObject row) { return (String) row.getSObject('UserRecordAccess').get('MaxAccessLevel'); }
 }`)
			writeFile(t, base+"-meta.xml", `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+class[1]+`</apiVersion><status>Active</status></ApexClass>`)
		}
	}, `@IsTest private class SharingCheck {
 @IsTest static void checkRows() {
 JsKit.setup();
 Id reader = JsKit.u().Id;
 Account a = new Account(Name='shared');
 insert as system a;
 insert as system new Contact(LastName='shared', AccountId=a.Id);
 insert as system new AccountShare(AccountId=a.Id, UserOrGroupId=reader, AccountAccessLevel='Read', OpportunityAccessLevel='None', CaseAccessLevel='None');
 System.runAs(new User(Id=reader)) {
 System.assertEquals('Transfer', PageEarly.direct());
 System.assertEquals('Read', PageEarly.directUser());
 System.assertEquals('Read', PageLate.direct());
 System.assertEquals('Read', PageEarly.next(PageEarly.user()), 'AccessLevel argument');
 System.assertEquals('Transfer', PageLate.next(PageEarly.plain()), 'opened at 62');
 System.assertEquals('Transfer', PageOpen.next(PageEarly.plain()), 'fetched without sharing');
 System.assertEquals('Transfer', PageEarly.next(PageLate.plain()), 'opened at 68 without a mode');
 System.assertEquals('Read', PageEarly.next(PageLate.user()), 'opened at 68 in user mode');
 }
 }
 }`)
}
