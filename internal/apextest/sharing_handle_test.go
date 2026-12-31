package apextest

import "testing"

// A page must see the same generated rows as the count at creation.
func TestSharingHandleOwnerRows(t *testing.T) {
	runSharingProgram(t, nil, `@IsTest private class SharingCheck {
 @IsTest static void checkRows() {
 Account a = new Account(Name='Only');
 insert as system a;
 String q = 'SELECT Id,AccountId FROM AccountShare WHERE RowCause = \'Owner\' WITH SYSTEM_MODE';
 Database.Cursor cursor = Database.getCursor(q);
 System.assertEquals(1,cursor.getNumRecords());
 List<SObject> page = cursor.fetch(0,1);
 System.assertEquals(1,page.size());
 System.assertEquals(a.Id,((AccountShare)page[0]).AccountId);
 Database.QueryLocatorIterator it = Database.getQueryLocator(q).iterator();
 System.assert(it.hasNext());
 AccountShare owner = (AccountShare)it.next();
 System.assertEquals(page[0].Id,owner.Id);
 System.assert(!it.hasNext());
 }
 }`)
}

// Open as a reader, read on as the administrator, who may do so when the reader
// has started the iterator (hidden_parent_access/fetch.tsv). Child predicates
// must still use the reader, even after leaving the declaring frame.
func TestSharingLocatorChildPredicate(t *testing.T) {
	runSharingProgram(t, nil, `@IsTest private with sharing class SharingCheck {
 @TestSetup static void setup() {
 JsKit.setup();
 Contact c = [SELECT Id FROM Contact WHERE LastName='kown' WITH SYSTEM_MODE];
 c.OwnerId = JsKit.u().Id;
 update as system c;
 insert as system new Case(Subject='hidden',ContactId=c.Id);
 }
 static Database.QueryLocator open(String op) {
 return Database.getQueryLocator('SELECT Id,(SELECT Id FROM Contacts WHERE Id '+op+' (SELECT ContactId FROM Case)) FROM Account WITH SYSTEM_MODE');
 }
 @IsTest static void checkRows() {
 Database.QueryLocatorIterator yes; Database.QueryLocatorIterator no;
 System.runAs(JsKit.u()) { yes = open('IN').iterator(); no = open('NOT IN').iterator(); }
 Database.QueryLocatorIterator it = yes;
 Account first = (Account)it.next();
 System.assertEquals(0, first.Contacts.size());
 System.assert(!it.hasNext());
 it = no;
 Account second = (Account)it.next();
 System.assertEquals(1, second.Contacts.size());
 System.assert(!it.hasNext());
 System.assertEquals(1,[SELECT COUNT() FROM Case WHERE Subject='hidden' WITH SYSTEM_MODE]);
 }
 }`)
}

// Rollback removes the reader and one row. The started iterator must refresh the
// survivor. Another user cannot fetch the cursor (hidden_parent_access/fetch.tsv).
func TestSharingHandleAfterReaderRollback(t *testing.T) {
	runSharingProgram(t, nil, `@IsTest private class SharingCheck {
 @IsTest static void checkRows() {
 Account a = new Account(Name='original');
 insert as system a;
 Savepoint s = Database.setSavepoint();
 Database.Cursor cursor;
 Database.QueryLocatorIterator it;
 System.runAs(new User(LastName='Temporary',ProfileId=UserInfo.getProfileId())) {
   update as system new Account(Id=a.Id,Name='changed');
   insert as system new Account(Name='gone');
   String q = 'SELECT Id,Name FROM Account WITH SYSTEM_MODE ORDER BY Name';
   cursor = Database.getCursor(q);
   it = Database.getQueryLocator(q).iterator();
   System.assertEquals(2,cursor.getNumRecords());
 }
 Database.rollback(s);
 String said;
 try { cursor.fetch(0,2); } catch (System.FatalCursorException e) { said = e.getMessage(); }
 System.assertEquals('Only the user who executed the original query can access additional results.',said);
 System.assert(it.hasNext());
 System.assertEquals('original',((Account)it.next()).Name);
 System.assert(!it.hasNext());
 }
 }`)
}
