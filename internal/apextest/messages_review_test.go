package apextest

import (
	"path/filepath"
	"testing"
)

func runMessagesReview(t *testing.T, api string, files map[string]string, methods int) {
	t.Helper()
	root := t.TempDir()
	for name, source := range files {
		kind := "ApexClass"
		if filepath.Ext(name) == ".trigger" {
			kind = "ApexTrigger"
		}
		writeFile(t, filepath.Join(root, name), source)
		writeFile(t, filepath.Join(root, name+"-meta.xml"), "<"+kind+"><apiVersion>"+api+"</apiVersion><status>Active</status></"+kind+">")
	}
	run := Run(loadTestIndex(t, root), Options{NoDiskCache: true})
	if got := run.Summary(); got.Total != methods || got.Passed != methods {
		t.Fatalf("API %s: summary=%+v, problem=%s", api, got, firstRunProblem(run))
	}
}

// Both forms of allowFieldTruncation cut at the same length, and Apex saved
// before API 50 keeps a subject that the catalog gives no length.
func TestMessagesWorkOrderSubjectLength(t *testing.T) {
	const both = `@IsTest private class SubjectTest {
@IsTest static void truncates() {
  Database.DMLOptions options = new Database.DMLOptions(); options.allowFieldTruncation = true;
  WorkOrder first = new WorkOrder(Subject = 'x'.repeat(256)); System.assert(Database.insert(first, options).isSuccess());
  WorkOrder second = new WorkOrder(Subject = 'x'.repeat(256)); second.setOptions(options); insert second;
  for (WorkOrder stored : [SELECT Subject FROM WorkOrder]) { System.assertEquals(255, stored.Subject.length()); }
  // The space that storage trims goes first, and the last letter fits.
  String padded = ' ' + 'x'.repeat(254) + 'Z';
  WorkOrder third = new WorkOrder(Subject = padded); third.setOptions(options); insert third;
  WorkOrder fourth = new WorkOrder(Subject = padded); Database.insert(fourth, options);
  for (WorkOrder stored : [SELECT Subject FROM WorkOrder WHERE Id IN (:third.Id, :fourth.Id)]) { System.assert(stored.Subject.endsWith('Z'), stored.Subject); }
}
}`
	runMessagesReview(t, "67.0", map[string]string{"SubjectTest.cls": both}, 1)
	runMessagesReview(t, "49.0", map[string]string{"SubjectTest.cls": `@IsTest private class SubjectTest {
@IsTest static void keeps() {
  WorkOrder row = new WorkOrder(Subject = 'x'.repeat(256)); insert row;
  System.assertEquals(256, [SELECT Subject FROM WorkOrder WHERE Id = :row.Id].Subject.length());
}
}`}, 1)
}

// An assertion that fails after addError still leaves the other row of a
// partial insert: only an Apex throw rejects the batch.
func TestMessagesAssertAfterAddErrorKeepsOtherRow(t *testing.T) {
	runMessagesReview(t, "67.0", map[string]string{
		"RefuseRow.trigger": `trigger RefuseRow on Account (before insert) {
  if (Trigger.new[0].Name == 'bad') { Trigger.new[0].addError('refused'); System.assert(false); }
}`,
		"RefuseRowTest.cls": `@IsTest private class RefuseRowTest {
@IsTest static void partial() {
  List<Database.SaveResult> results = Database.insert(new List<Account>{ new Account(Name = 'bad'), new Account(Name = 'good') }, false);
  System.assertEquals('refused', results[0].getErrors()[0].getMessage());
  System.assert(results[1].isSuccess());
}
}`,
	}, 1)
}

// A refused delete names its records only to a user who can read them.
func TestMessagesRestrictedDeleteNamesOnlyReadableRecords(t *testing.T) {
	root := t.TempDir()
	object := func(name, label, sharing string) {
		writeFile(t, filepath.Join(root, "objects", name, name+".object-meta.xml"), `<CustomObject xmlns="http://soap.sforce.com/2006/04/metadata"><label>`+label+`</label><pluralLabel>`+label+`s</pluralLabel><nameField><label>Name</label><type>Text</type></nameField><deploymentStatus>Deployed</deploymentStatus><sharingModel>`+sharing+`</sharingModel></CustomObject>`)
	}
	object("Keep__c", "Keep", "ReadWrite")
	object("Held__c", "Held", "Private")
	writeFile(t, filepath.Join(root, "objects", "Held__c", "fields", "Keep__c.field-meta.xml"), `<CustomField xmlns="http://soap.sforce.com/2006/04/metadata"><fullName>Keep__c</fullName><label>Keep</label><type>Lookup</type><referenceTo>Keep__c</referenceTo><relationshipName>Holds</relationshipName><deleteConstraint>Restrict</deleteConstraint></CustomField>`)
	writeFile(t, filepath.Join(root, "HeldTest.cls"), `@IsTest private class HeldTest {
static String refusal(Keep__c parent) { return Database.delete(parent, false, AccessLevel.SYSTEM_MODE).getErrors()[0].getMessage(); }
@IsTest static void names() {
  Keep__c parent = new Keep__c(Name = 'kept'); insert as system parent;
  insert as system new Held__c(Name = 'secret', Keep__c = parent.Id);
  System.assert(refusal(parent).contains('secret'), refusal(parent));
  Profile standard = [SELECT Id FROM Profile WHERE Name = 'Standard User'];
  User other = new User(Alias = 'oth', Email = 'o@example.com', EmailEncodingKey = 'UTF-8', LastName = 'Other', LanguageLocaleKey = 'en_US', LocaleSidKey = 'en_US', ProfileId = standard.Id, TimeZoneSidKey = 'GMT', Username = 'held-other@example.com');
  System.runAs(other) {
    String hidden = refusal(parent);
    System.assert(!hidden.contains('secret') && !hidden.contains('kept'), hidden);
  }
}
}`)
	writeFile(t, filepath.Join(root, "HeldTest.cls-meta.xml"), `<ApexClass><apiVersion>67.0</apiVersion></ApexClass>`)
	run := Run(loadTestIndex(t, root), Options{NoDiskCache: true})
	if got := run.Summary(); got.Total != 1 || got.Passed != 1 {
		t.Fatalf("summary=%+v, problem=%s", got, firstRunProblem(run))
	}
}
