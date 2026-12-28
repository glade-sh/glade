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

// Open as a reader, fetch as the administrator. Child predicates must
// still use the reader, even after leaving the declaring frame.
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
 Database.QueryLocator yes; Database.QueryLocator no;
 System.runAs(JsKit.u()) { yes = open('IN'); no = open('NOT IN'); }
 Database.QueryLocatorIterator it = yes.iterator();
 Account first = (Account)it.next();
 System.assertEquals(0, first.Contacts.size());
 System.assert(!it.hasNext());
 it = no.iterator();
 Account second = (Account)it.next();
 System.assertEquals(1, second.Contacts.size());
 System.assert(!it.hasNext());
 System.assertEquals(1,[SELECT COUNT() FROM Case WHERE Subject='hidden' WITH SYSTEM_MODE]);
 }
 }`)
}

// Rollback removes the reader and one row. Both handles must refresh the survivor.
func TestSharingHandleAfterReaderRollback(t *testing.T) {
	runSharingProgram(t, nil, `@IsTest private class SharingCheck {
 @IsTest static void checkRows() {
 Account a = new Account(Name='original');
 insert as system a;
 Savepoint s = Database.setSavepoint();
 Database.Cursor cursor;
 Database.QueryLocator locator;
 System.runAs(new User(LastName='Temporary',ProfileId=UserInfo.getProfileId())) {
   update as system new Account(Id=a.Id,Name='changed');
   insert as system new Account(Name='gone');
   String q = 'SELECT Id,Name FROM Account WITH SYSTEM_MODE ORDER BY Name';
   cursor = Database.getCursor(q);
   locator = Database.getQueryLocator(q);
   System.assertEquals(2,cursor.getNumRecords());
 }
 Database.rollback(s);
 List<SObject> page = cursor.fetch(0,2);
 System.assertEquals(1,page.size());
 System.assertEquals('original',((Account)page[0]).Name);
 Database.QueryLocatorIterator it = locator.iterator();
 System.assert(it.hasNext());
 System.assertEquals('original',((Account)it.next()).Name);
 System.assert(!it.hasNext());
 }
 }`)
}
