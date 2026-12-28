package apextest

import (
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
)

// One case for every run-time and save refusal of 0.5.5 that has no row below
// API 50: a class saved at 41.0 passes as with Glade 0.5.4, the same class
// saved at 67.0 is refused.
func TestNewRefusalsOfSavesAndQueriesStartAtTheFloor(t *testing.T) {
	const longName = "String n = 'x'.repeat(300); "
	cases := map[string]string{
		"SelfParent":      "Account a = new Account(Name='A'); insert a; a.ParentId = a.Id; update a;",
		"SharedKey":       "insert new List<Account>{ new Account(Name='a', Code__c='dup'), new Account(Name='b', Code__c='dup') }; insert new Contact(LastName='C', Account=new Account(Code__c='dup'));",
		"QueueInGroup":    "Group g = new Group(Name='g', Type='Regular'); Group q = new Group(Name='q', Type='Queue'); insert new List<Group>{ g, q }; insert new GroupMember(GroupId=g.Id, UserOrGroupId=q.Id);",
		"TemplateName":    "for (String n : new List<String>{'A','B'}) { insert new EmailTemplate(Name=n, DeveloperName='Same_Key', TemplateType='text', FolderId=UserInfo.getUserId()); }",
		"LongName":        longName + "Account a = new Account(Name='a'); insert a; a.Name = n; update a;",
		"HiddenMaster":    "Vault__c v = new Vault__c(Name='v'); insert v; System.runAs(Fixtures.other()) { insert new Line__c(Master__c=v.Id); }",
		"HiddenLookup":    "Vault__c v = new Vault__c(Name='v'); insert v; System.runAs(Fixtures.other()) { insert new Note__c(Vault__c=v.Id); }",
		"RecordRing":      "Account a = new Account(Name='a'); a.Parent = a; String s = JSON.serialize(a);",
		"TwoTopics":       "EventBus.publish(new List<SObject>{ new First__e(), new Second__e() }, new Fixtures.Callback());",
		"PolymorphicPath": "List<SObject> rows = Database.query('SELECT Owner.Username FROM Case');",
		"AliasCollision":  "Account a = new Account(Name='a'); insert a; insert new Opportunity(Name='o', AccountId=a.Id, StageName='Prospecting', Type='New Customer', CloseDate=Date.today()); List<Account> rows = Database.query('SELECT Id, (SELECT Id, toLabel(Type) AccountId FROM Opportunities) FROM Account WITH USER_MODE');",
		"ChildAlias":      "List<SObject> rows = Database.query('SELECT Id, (SELECT Id FROM Contacts__r) FROM Account');",
		"Workload":        "insert new Workload();",
		"AccountTeam":     "Account a = new Account(Name='a'); insert a; Contact c = new Contact(LastName='c', AccountId=a.Id); insert c; Profile p = [SELECT Id FROM Profile WHERE UserType='CspLitePortal' LIMIT 1]; User u = new User(Username='portal@example.invalid', Email='portal@example.invalid', LastName='P', Alias='portal', ProfileId=p.Id, ContactId=c.Id, TimeZoneSidKey='GMT', LocaleSidKey='en_US', EmailEncodingKey='UTF-8', LanguageLocaleKey='en_US'); insert u; insert new AccountTeamMember(AccountId=a.Id, UserId=u.Id, TeamMemberRole='Sales Rep');",
		"LockUser":        "List<User> rows = [SELECT Id FROM User LIMIT 1 FOR UPDATE];",
		"QuotedDatetime":  "List<Account> rows = [SELECT Id FROM Account WHERE CreatedDate > '2020-01-01T00:00:00Z'];",
		"SafeWrite":       "Fixtures.Node node = new Fixtures.Node(); node?.self().value = 1;",
	}
	for _, api := range []string{"41.0", "67.0"} {
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			write := func(path, body string) { writeFile(t, filepath.Join(root, "force-app", "main", "default", path), body) }
			apex := func(dir, name, ext, kind, body string) {
				write(filepath.Join(dir, name+ext), body)
				write(filepath.Join(dir, name+ext+"-meta.xml"), "<"+kind+" xmlns=\"http://soap.sforce.com/2006/04/metadata\"><apiVersion>"+api+"</apiVersion><status>Active</status></"+kind+">")
			}
			object := func(name, extra string) {
				write("objects/"+name+"/"+name+".object-meta.xml", "<CustomObject xmlns=\"http://soap.sforce.com/2006/04/metadata\"><label>"+name+"</label><pluralLabel>"+name+"</pluralLabel>"+extra+"</CustomObject>")
			}
			field := func(object, name, body string) {
				write("objects/"+object+"/fields/"+name+".field-meta.xml", "<CustomField xmlns=\"http://soap.sforce.com/2006/04/metadata\"><fullName>"+name+"</fullName><label>"+name+"</label>"+body+"</CustomField>")
			}
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"`+api+`"}`)
			const named = "<nameField><label>Name</label><type>Text</type></nameField>"
			object("Vault__c", named+"<deploymentStatus>Deployed</deploymentStatus><sharingModel>Private</sharingModel>")
			object("Line__c", named+"<deploymentStatus>Deployed</deploymentStatus><sharingModel>ControlledByParent</sharingModel>")
			object("Note__c", named+"<deploymentStatus>Deployed</deploymentStatus><sharingModel>ReadWrite</sharingModel>")
			field("Line__c", "Master__c", "<type>MasterDetail</type><referenceTo>Vault__c</referenceTo><relationshipName>Lines</relationshipName>")
			field("Note__c", "Vault__c", "<type>Lookup</type><referenceTo>Vault__c</referenceTo><relationshipName>Notes</relationshipName>")
			field("Account", "Code__c", "<type>Text</type><length>20</length><externalId>true</externalId>")
			object("First__e", "<deploymentStatus>Deployed</deploymentStatus><eventType>HighVolume</eventType>")
			object("Second__e", "<deploymentStatus>Deployed</deploymentStatus><eventType>HighVolume</eventType>")
			apex("triggers", "ShortName", ".trigger", "ApexTrigger", "trigger ShortName on Account (before update) { for (Account a : Trigger.new) { if (a.Name.length() > 255) { a.Name = a.Name.substring(0, 10); } } }")
			apex("classes", "Fixtures", ".cls", "ApexClass", `public class Fixtures {
    public class Node { public Integer value; public Node self() { return this; } }
    public class Callback implements EventBus.EventPublishSuccessCallback { public void onSuccess(EventBus.SuccessResult result) {} }
    public static User other() {
        Profile p = [SELECT Id FROM Profile WHERE Name = 'Standard User'];
        User u = new User(Username='other@example.invalid', Email='other@example.invalid', LastName='Other', Alias='other', ProfileId=p.Id,
            TimeZoneSidKey='GMT', LocaleSidKey='en_US', EmailEncodingKey='UTF-8', LanguageLocaleKey='en_US');
        insert u;
        return u;
    }
}`)
			for name, statements := range cases {
				apex("classes", name+"Test", ".cls", "ApexClass", "@IsTest private with sharing class "+name+"Test { @IsTest static void run() { "+statements+" } }")
			}
			index := loadTestIndex(t, root)
			passed := map[string]bool{}
			problems := map[string]string{}
			report := Run(index, Options{NoDiskCache: true, Parallelism: 1})
			for _, suite := range report.Suites {
				for _, c := range suite.Cases {
					passed[suite.Name] = c.Status == testreport.StatusPass
					if c.Problem != nil {
						problems[suite.Name] = c.Problem.Type + ": " + c.Problem.Message
					}
				}
			}
			for name := range cases {
				if passed[name+"Test"] != (api == "41.0") {
					t.Errorf("%s: passed=%t %s", name, passed[name+"Test"], problems[name+"Test"])
				}
			}
			if t.Failed() {
				for _, excluded := range report.ExcludedClasses {
					t.Logf("excluded %s: %s", excluded.ClassName, excluded.Message)
				}
			}
		})
	}
}

// A declared package's prefix and a label under a prefix read the project's own
// name before API 50.
func TestNewRefusalsOfPackageNamesStartAtTheFloor(t *testing.T) {
	for _, api := range []string{"41.0", "67.0"} {
		for name, statements := range map[string]string{
			"twin field": "List<Child__c> rows = [SELECT pkg__Tag__c FROM Child__c];",
			"own label":  "System.assertEquals('hello', System.Label.pkg.Greeting);",
		} {
			t.Run(api+"/"+name, func(t *testing.T) {
				root := t.TempDir()
				write := func(path, body string) { writeFile(t, filepath.Join(root, path), body) }
				const ns = " xmlns=\"http://soap.sforce.com/2006/04/metadata\""
				write("sfdx-project.json", `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"`+api+`"}`)
				if name == "twin field" {
					write("glade.yml", "project:\n  externalNamespaces: [pkg]\n")
				}
				write("force-app/main/default/objects/Child__c/Child__c.object-meta.xml", "<CustomObject"+ns+"><label>Child</label><pluralLabel>Children</pluralLabel><nameField><label>Name</label><type>Text</type></nameField><deploymentStatus>Deployed</deploymentStatus><sharingModel>ReadWrite</sharingModel></CustomObject>")
				write("force-app/main/default/objects/Child__c/fields/Tag__c.field-meta.xml", "<CustomField"+ns+"><fullName>Tag__c</fullName><label>Tag</label><type>Text</type><length>20</length></CustomField>")
				write("force-app/main/default/labels/CustomLabels.labels-meta.xml", "<CustomLabels"+ns+"><labels><fullName>Greeting</fullName><language>en_US</language><protected>false</protected><shortDescription>g</shortDescription><value>hello</value></labels></CustomLabels>")
				write("force-app/main/default/classes/NamesTest.cls", "@IsTest private class NamesTest { @IsTest static void run() { "+statements+" } }")
				write("force-app/main/default/classes/NamesTest.cls-meta.xml", "<ApexClass"+ns+"><apiVersion>"+api+"</apiVersion><status>Active</status></ApexClass>")
				passed, problem := false, ""
				report := Run(loadTestIndex(t, root), Options{NoDiskCache: true, Parallelism: 1})
				for _, suite := range report.Suites {
					for _, c := range suite.Cases {
						passed = c.Status == testreport.StatusPass
						if c.Problem != nil {
							problem = c.Problem.Message
						}
					}
				}
				for _, excluded := range report.ExcludedClasses {
					problem = excluded.Message
				}
				if passed != (api == "41.0") {
					t.Errorf("passed=%t %s", passed, problem)
				}
			})
		}
	}
}

// Before API 50 a declared package's prefix reads the local name in a record
// write and a search as it does in a query, and a query locator keeps the
// rules of the class that opened it.
func TestEarlierRoutesKeepTheirAnswerBeforeTheFloor(t *testing.T) {
	const ns = " xmlns=\"http://soap.sforce.com/2006/04/metadata\""
	root := t.TempDir()
	write := func(path, body string) { writeFile(t, filepath.Join(root, path), body) }
	class := func(name, api, body string) {
		write("force-app/main/default/classes/"+name+".cls", body)
		write("force-app/main/default/classes/"+name+".cls-meta.xml", "<ApexClass"+ns+"><apiVersion>"+api+"</apiVersion><status>Active</status></ApexClass>")
	}
	write("sfdx-project.json", `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"62.0"}`)
	write("glade.yml", "project:\n  externalNamespaces: [pkg]\n")
	write("force-app/main/default/objects/Child__c/Child__c.object-meta.xml", "<CustomObject"+ns+"><label>Child</label><pluralLabel>Children</pluralLabel><nameField><label>Name</label><type>Text</type></nameField><deploymentStatus>Deployed</deploymentStatus><sharingModel>ReadWrite</sharingModel><enableSearch>true</enableSearch></CustomObject>")
	write("force-app/main/default/objects/Child__c/fields/Tag__c.field-meta.xml", "<CustomField"+ns+"><fullName>Tag__c</fullName><label>Tag</label><type>Text</type><length>20</length></CustomField>")
	class("PutTest", "49.0", "@IsTest private class PutTest { @IsTest static void run() { Child__c c = new Child__c(); c.put('pkg__Tag__c', 'red'); System.assertEquals('red', c.Tag__c); System.assertEquals('red', c.get('pkg__Tag__c')); } }")
	class("SearchRowsTest", "49.0", "@IsTest private class SearchRowsTest { @IsTest static void run() { List<List<SObject>> found = Search.query('FIND {needle} RETURNING Child__c(pkg__Tag__c)'); System.assertEquals(1, found.size()); } }")
	class("Opener", "49.0", "public class Opener { public static Database.QueryLocator open() { return Database.getQueryLocator('SELECT Id, (SELECT Id FROM Contacts) FROM User LIMIT 1'); } }")
	class("LocatorTest", "62.0", "@IsTest private class LocatorTest { @IsTest static void run() { System.assert(Opener.open().iterator().hasNext()); } }")
	report := Run(loadTestIndex(t, root), Options{NoDiskCache: true, Parallelism: 1})
	passed := 0
	for _, suite := range report.Suites {
		for _, c := range suite.Cases {
			if c.Status == testreport.StatusPass {
				passed++
			} else if c.Problem != nil {
				t.Errorf("%s: %s", suite.Name, c.Problem.Message)
			}
		}
	}
	for _, excluded := range report.ExcludedClasses {
		t.Errorf("excluded %s: %s", excluded.ClassName, excluded.Message)
	}
	if passed != 3 {
		t.Errorf("passed %d of 3", passed)
	}
}

// Answers of 0.5.5 with no row below API 50: a class saved at 41.0 gets the
// answer of Glade 0.5.4, a class saved at 67.0 the captured one.
func TestNewAnswersStartAtTheFloor(t *testing.T) {
	const acct = "Account a = new Account(Name='A'); insert a; "
	missing := func(prefix string) string {
		return "Messaging.SingleEmailMessage m = new Messaging.SingleEmailMessage(); m.setToAddresses(new List<String>{'" + prefix + "000000000000AAA'}); m.setSubject('t'); m.setPlainTextBody('t'); System.assertEquals(StatusCode.INVALID_EMAIL_ADDRESS, Messaging.sendEmail(new List<Messaging.Email>{m}, false)[0].getErrors()[0].getStatusCode());"
	}
	count := func(clause string) string {
		return "Integer n; try { List<Account> rows = [SELECT Id FROM Account " + clause + "]; System.assert(false); } catch (QueryException e) {}"
	}
	cases := map[string]string{
		"TypeOfWhat":  acct + "insert new Task(Subject='s', WhatId=a.Id); Task t = [SELECT What.Name FROM Task LIMIT 1]; System.assertEquals(Account.SObjectType, t.getSObject('What').getSObjectType());",
		"TypeOfWho":   "Contact k = new Contact(LastName='k'); insert k; insert new Task(Subject='s', WhoId=k.Id); Task t = [SELECT Who.Name FROM Task LIMIT 1]; System.assertEquals(Contact.SObjectType, t.getSObject('Who').getSObjectType());",
		"TypedEquals": "System.assert(new Card() == new Card()); Set<Card> s = new Set<Card>{ new Card() }; System.assert(s.contains(new Card())); Map<Card,Integer> m = new Map<Card,Integer>{ new Card() => 1 }; System.assert(m.containsKey(new Card()));",
		"NullLimit":   count("LIMIT :n"),
		"NullOffset":  count("LIMIT 5 OFFSET :n"),
		"MailContact": missing("003"),
		"MailAccount": missing("001"),
	}
	for _, api := range []string{"41.0", "67.0"} {
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			class := func(name, body string) {
				writeFile(t, filepath.Join(root, "force-app", "main", "default", "classes", name+".cls"), body)
				writeFile(t, filepath.Join(root, "force-app", "main", "default", "classes", name+".cls-meta.xml"), "<ApexClass xmlns=\"http://soap.sforce.com/2006/04/metadata\"><apiVersion>"+api+"</apiVersion><status>Active</status></ApexClass>")
			}
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"`+api+`"}`)
			class("Card", "public class Card { public Boolean equals(Card other) { return true; } public Integer hashCode() { return 1; } }")
			for name, statements := range cases {
				class(name+"Test", "@IsTest private class "+name+"Test { @IsTest static void run() { "+statements+" } }")
			}
			passed := map[string]bool{}
			problems := map[string]string{}
			for _, suite := range Run(loadTestIndex(t, root), Options{NoDiskCache: true, Parallelism: 1}).Suites {
				for _, c := range suite.Cases {
					passed[suite.Name] = c.Status == testreport.StatusPass
					if c.Problem != nil {
						problems[suite.Name] = c.Problem.Message
					}
				}
			}
			for name := range cases {
				if passed[name+"Test"] != (api == "41.0") {
					t.Errorf("%s: passed=%t %s", name, passed[name+"Test"], problems[name+"Test"])
				}
			}
		})
	}
}

// A package's own field is not the local field of the same name, so a search
// that asked for it has not read the local one.
func TestAPackageFieldBesideALocalOneStaysApart(t *testing.T) {
	const ns = " xmlns=\"http://soap.sforce.com/2006/04/metadata\""
	root := t.TempDir()
	write := func(path, body string) { writeFile(t, filepath.Join(root, path), body) }
	write("sfdx-project.json", `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"45.0"}`)
	write("glade.yml", "project:\n  externalNamespaces: [pkg]\n")
	for _, field := range []string{"Tag__c", "pkg__Tag__c"} {
		write("force-app/main/default/objects/Account/fields/"+field+".field-meta.xml", "<CustomField"+ns+"><fullName>"+field+"</fullName><label>"+field+"</label><type>Text</type><length>20</length></CustomField>")
	}
	write("force-app/main/default/classes/ApartTest.cls", "@IsTest private class ApartTest { @IsTest static void run() { Account a = new Account(Name='a', Tag__c='local'); insert a; Test.setFixedSearchResults(new List<Id>{a.Id}); SObject r = Search.query('FIND {sample} RETURNING Account(pkg__Tag__c)')[0][0]; try { r.get('Tag__c'); System.assert(false, 'read'); } catch (SObjectException e) {} } }")
	write("force-app/main/default/classes/ApartTest.cls-meta.xml", "<ApexClass"+ns+"><apiVersion>45.0</apiVersion><status>Active</status></ApexClass>")
	for _, suite := range Run(loadTestIndex(t, root), Options{NoDiskCache: true, Parallelism: 1}).Suites {
		for _, c := range suite.Cases {
			if c.Status != testreport.StatusPass {
				t.Errorf("%s", c.Problem.Message)
			}
		}
	}
}
