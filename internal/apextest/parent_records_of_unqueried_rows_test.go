package apextest

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

const parentRowsState = `public class ParentRows {
	public static List<Integer> batches = new List<Integer>();
	public static List<String> owners = new List<String>();
	public static String reads(Case c) {
		return c.Owner.FirstName + ' ' + c.Owner.Name + ' ' + c.Owner.DeveloperName + ' ' + c.Owner.Profile.Name + ' ' + (c.getSObject('Owner') == null);
	}
}`

const parentRowsAction = `public class ParentRowsAction {
	public class Request { @InvocableVariable public List<Contact> contacts; }
	@InvocableMethod public static void run(List<Request> requests) {
		Contact c = requests[0].contacts[0];
		ParentRows.owners.add(c.Account.Name + ' ' + (c.Account.Parent == null) + ' ' + c.Account.ParentId + ' ' + c.Account.get('ParentId'));
	}
}`

const parentRowsFlow = `<?xml version="1.0" encoding="UTF-8"?>
<Flow xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>62.0</apiVersion><actionCalls><name>Act</name><label>Act</label><locationX>0</locationX><locationY>0</locationY><actionName>ParentRowsAction</actionName><actionType>apex</actionType><flowTransactionModel>CurrentTransaction</flowTransactionModel><inputParameters><name>contacts</name><value><elementReference>Found</elementReference></value></inputParameters></actionCalls><interviewLabel>ParentRowsFlow</interviewLabel><label>ParentRowsFlow</label><processType>AutoLaunchedFlow</processType><recordLookups><name>Found</name><label>Found</label><locationX>0</locationX><locationY>0</locationY><assignNullValuesIfNoRecordsFound>false</assignNullValuesIfNoRecordsFound><connector><targetReference>Act</targetReference></connector><filterLogic>and</filterLogic><filters><field>LastName</field><operator>EqualTo</operator><value><stringValue>C</stringValue></value></filters><getFirstRecordOnly>false</getFirstRecordOnly><object>Contact</object><storeOutputAutomatically>true</storeOutputAutomatically></recordLookups><start><locationX>0</locationX><locationY>0</locationY><connector><targetReference>Found</targetReference></connector></start><status>Active</status></Flow>`

const parentRowsTest = `@IsTest
private class ParentRowsTest {
	static void say(Object text) { System.assert(false, 'OBS|' + text); }
	static String linked(String lastName) {
		List<Contact> found = [SELECT Account.Name FROM Contact WHERE LastName = :lastName];
		return found.isEmpty() ? 'not saved' : '' + found[0].Account?.Name;
	}
	@IsTest static void ignoredParentKeepsTheRuns() {
		Account p = new Account(Name = 'P');
		insert p;
		ParentRows.batches.clear();
		Database.insert(new List<SObject>{ new Account(Name = 'A'), new Contact(LastName = 'C', Account = p), new Account(Name = 'B') }, false, AccessLevel.SYSTEM_MODE);
		say(ParentRows.batches + ' ' + linked('C'));
	}
	@IsTest static void refusedNameKeepsTheRuns() {
		Database.insert(new List<SObject>{ new Account(Name = 'A'), new Contact(LastName = 'C', Account = new Account(Name = 'B')), new Account(Name = 'B') }, false);
		say(ParentRows.batches + ' ' + linked('C'));
	}
	static String assets(List<SObject> rows) {
		List<String> said = new List<String>();
		for (Database.SaveResult r : Database.insert(rows, false)) { said.add(r.isSuccess() ? 'saved' : r.getErrors()[0].getStatusCode() + ' ' + r.getErrors()[0].getMessage()); }
		for (Asset a : [SELECT Contact.LastName FROM Asset]) { said.add('asset of ' + a.Contact?.LastName); }
		return String.join(said, ', ');
	}
	@IsTest static void childAfterItsParentWithoutTriggers() {
		Account a = new Account(Name = 'A');
		insert a;
		say(assets(new List<SObject>{ new Contact(LastName = 'C', ConExt__c = 'x', AccountId = a.Id), new Asset(Name = 'A', Contact = new Contact(ConExt__c = 'x')) }));
	}
	@IsTest static void childBeforeItsParentWithoutTriggers() {
		say(assets(new List<SObject>{ new Asset(Name = 'A', Contact = new Contact(ConExt__c = 'x')), new Contact(LastName = 'C', ConExt__c = 'x') }));
	}
	@IsTest static void parentInTheSameRun() {
		insert new List<Contact>{ new Contact(LastName = 'C', ConExt__c = 'x'), new Contact(LastName = 'D', ReportsTo = new Contact(ConExt__c = 'x')) };
		say([SELECT ReportsTo.LastName FROM Contact WHERE LastName = 'D'].ReportsTo?.LastName);
	}
	@IsTest static void ownerInATrigger() {
		insert new Case(Subject = 's');
		say(ParentRows.owners);
	}
	@IsTest static void parentsOfSavedRecords() {
		Contact c = new Contact(LastName = 'C');
		insert c;
		Account a = new Account(Name = 'A', Industry = 'Energy');
		insert a;
		Case k = new Case(Subject = 's');
		insert k;
		Task t = new Task(Subject = 's', WhoId = c.Id, WhatId = a.Id);
		insert t;
		say(ParentRows.reads(k) + ', ' + t.Who.Name + ' ' + t.Who.FirstName + ' ' + t.Who.Type + ' ' + (t.getSObject('Who') == null)
			+ ', ' + t.What.Name + ' ' + t.What.Type + ' ' + (t.getSObject('What') == null) + ', ' + t.Owner.Name + ' ' + t.Owner.FirstName);
	}
	@IsTest static void parentThatAFlowHandsOver() {
		Account a = new Account(Name = 'A');
		insert a;
		insert new Contact(LastName = 'C', AccountId = a.Id);
		Flow.Interview.createInterview('ParentRowsFlow', new Map<String, Object>()).start();
		say(ParentRows.owners);
	}
	static String lookup(SObject record, Boolean dynamicRead) {
		try {
			Object id = dynamicRead ? record.get('ParentId') : ((Account) record).ParentId;
			return id == null ? 'null' : 'Id';
		} catch (SObjectException e) {
			return e.getMessage().substringAfterLast(' ');
		}
	}
	static String both(String fields) {
		String prefixed = 'Account.' + String.join(fields.split(', '), ', Account.');
		Contact c = Database.query('SELECT ' + prefixed + ' FROM Contact WHERE LastName = \'C\'');
		Account root = Database.query('SELECT ' + fields + ' FROM Account WHERE Name = \'P\'');
		return '\n' + fields + ': ' + lookup(c.Account, false) + ' ' + lookup(c.Account, true) + ', ' + lookup(root, false) + ' ' + lookup(root, true);
	}
	static String all(Id grandparent) {
		Account p = new Account(Name = 'P', ParentId = grandparent);
		insert p;
		insert new Contact(LastName = 'C', AccountId = p.Id);
		return both('Name') + both('Name, ParentId') + both('Name, Parent.Name');
	}
	@IsTest static void lookupOfAQueriedParent() {
		Account g = new Account(Name = 'G');
		insert g;
		say(all(g.Id));
	}
	@IsTest static void emptyLookupOfAQueriedParent() {
		say(all(null));
	}
	@IsTest static void typedReadOfAnOmittedLookup() {
		Account p = new Account(Name = 'P');
		insert p;
		insert new Contact(LastName = 'C', AccountId = p.Id);
		Contact c = [SELECT Account.Name FROM Contact WHERE LastName = 'C'];
		String said = '';
		try { said += c.Account.ParentId; } catch (SObjectException e) { said += e.getMessage().substringAfterLast(' '); }
		try { said += ' ' + c.Account.OwnerId; } catch (SObjectException e) { said += ' ' + e.getMessage().substringAfterLast(' '); }
		try { said += ' ' + c.Account.Industry; } catch (SObjectException e) { said += ' ' + e.getMessage().substringAfterLast(' '); }
		say(said);
	}
}`

func parentRowsKey(name string) string {
	return `<CustomField xmlns="http://soap.sforce.com/2006/04/metadata"><fullName>` + name + `</fullName><externalId>true</externalId><label>Ext</label><length>20</length><type>Text</type><unique>true</unique></CustomField>`
}

// The rows of a save and the reads around a parent record that no query loaded,
// in the interpreter and in bound bodies.
//
// NATIVE internal/apextest/testdata/conformance/parents_and_totals_rows/org.tsv TprMixSysT.savedVariable, TprDuoT.acceptedContactFirstPartial, TprReadContactT istest 50.0, 62.0, 67.0, 68.0
// NATIVE internal/apextest/testdata/conformance/parent_of_unqueried_record/org.tsv ParTriggerT.lifeOfCase istest 50.0, 62.0, 67.0, 68.0
func TestParentRecordsAroundASave(t *testing.T) {
	root := t.TempDir()
	base := filepath.Join(root, "force-app/main/default")
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"62.0"}`)
	for path, body := range map[string]string{
		"classes/ParentRows.cls":                          parentRowsState,
		"classes/ParentRowsAction.cls":                    parentRowsAction,
		"flows/ParentRowsFlow.flow-meta.xml":              parentRowsFlow,
		"objects/Contact/fields/ConExt__c.field-meta.xml": parentRowsKey("ConExt__c"),
		"classes/ParentRowsTest.cls":                      parentRowsTest,
		"triggers/ParentRowsAccount.trigger":              "trigger ParentRowsAccount on Account (before insert) { ParentRows.batches.add(Trigger.new.size()); }",
		"triggers/ParentRowsCase.trigger":                 "trigger ParentRowsCase on Case (before insert, after insert) { for (Case c : Trigger.new) { ParentRows.owners.add(c.Owner.FirstName + ' ' + c.Owner.DeveloperName + ' ' + c.Owner.Profile.Name + ' ' + ParentRows.reads(c)); } }",
	} {
		writeFile(t, filepath.Join(base, path), body)
	}
	const owner = "null null null null true"
	const reads = "\nName: Account.ParentId Account.ParentId, Account.ParentId Account.ParentId\n"
	want := map[string]string{
		"ignoredParentKeepsTheRuns":           "(1, 1) null",
		"refusedNameKeepsTheRuns":             "(1, 1) not saved",
		"childAfterItsParentWithoutTriggers":  "saved, saved, asset of C",
		"childBeforeItsParentWithoutTriggers": "INVALID_FIELD Foreign key external ID: x not found for field ConExt__c in entity Contact, saved",
		"parentInTheSameRun":                  "C",
		"parentThatAFlowHandsOver":            "(A true null null)",
		"ownerInATrigger":                     "(null null null " + owner + ", null null null " + owner + ")",
		"parentsOfSavedRecords":               owner + ", null null null true, null null true, null null",
		"lookupOfAQueriedParent":              reads + "Name, ParentId: Id Id, Id Id\nName, Parent.Name: Id Id, Id Id",
		"emptyLookupOfAQueriedParent":         reads + "Name, ParentId: null null, null null\nName, Parent.Name: null null, null null",
		"typedReadOfAnOmittedLookup":          "Account.ParentId Account.OwnerId Account.Industry",
	}
	index := loadTestIndex(t, root)
	for _, bound := range []bool{false, true} {
		restore := vm.SetBoundTier(bound)
		got := map[string]string{}
		for _, suite := range Run(index, Options{NoDiskCache: true, Parallelism: 1}).Suites {
			for _, c := range suite.Cases {
				got[c.MethodName] = "no answer"
				if c.Problem != nil {
					got[c.MethodName] = c.Problem.Type + ": " + c.Problem.Message
					if _, said, ok := strings.Cut(c.Problem.Message, "OBS|"); ok {
						got[c.MethodName] = said
					}
				}
			}
		}
		restore()
		for name, answer := range want {
			if got[name] != answer {
				t.Errorf("bound %v, %s:\ngot  %q\nwant %q", bound, name, got[name], answer)
			}
		}
	}
}
