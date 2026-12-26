package apextest

import "testing"

// widerNames casts what a trigger gets back to its own type: from a parameter, a
// field and an Object, all of a wider type.
const widerNames = `public class WiderNames {
    public static List<String> said = new List<String>();
    private List<SObject> newRows, oldRows;
    private Map<Id, SObject> newById, oldById;
    private Object anyNewRows, anyOldRows, anyNew, anyOld;

    public WiderNames(List<SObject> newRows, List<SObject> oldRows, Map<Id, SObject> newById, Map<Id, SObject> oldById) {
        this.newRows = newRows; this.oldRows = oldRows; this.newById = newById; this.oldById = oldById;
        anyNewRows = newRows; anyOldRows = oldRows; anyNew = newById; anyOld = oldById;
    }
    private static String size(List<SObject> rows) { return rows == null ? '-' : String.valueOf(rows.size()); }
    private static String size(Map<Id, SObject> rows) { return rows == null ? '-' : String.valueOf(rows.size()); }

    public void accounts(String phase, Map<Id, SObject> newParam, Map<Id, SObject> oldParam) {
        List<Account> newList = (List<Account>) newRows, oldList = (List<Account>) oldRows;
        List<Account> newAny = (List<Account>) anyNewRows, oldAny = (List<Account>) anyOldRows;
        Map<Id, Account> a = (Map<Id, Account>) newParam, b = (Map<Id, Account>) oldParam;
        Map<Id, Account> c = (Map<Id, Account>) newById, d = (Map<Id, Account>) oldById;
        Map<Id, Account> e = (Map<Id, Account>) anyNew, f = (Map<Id, Account>) anyOld;
        System.assert(a === c && c === e && b === d && d === f, phase);
        System.assert(newList === newAny && oldList === oldAny, phase);
        if (a != null) { for (Account row : a.values()) { System.assertEquals(row.Name, c.get(row.Id).Name); } }
        said.add(phase + ' ' + size(newList) + size(oldList) + size(a) + size(b));
    }
    public void shelves(String phase, Map<Id, SObject> newParam, Map<Id, SObject> oldParam) {
        List<Shelf__c> newList = (List<Shelf__c>) newRows, oldList = (List<Shelf__c>) anyOldRows;
        Map<Id, Shelf__c> a = (Map<Id, Shelf__c>) newParam, b = (Map<Id, Shelf__c>) oldById;
        Map<Id, Shelf__c> c = (Map<Id, Shelf__c>) anyNew, d = (Map<Id, Shelf__c>) oldParam;
        System.assert(a === c && b === d, phase);
        said.add(phase + ' ' + size(newList) + size(oldList) + size(a) + size(b));
    }
}`

const widerNamesTest = `@IsTest
private class WiderNamesTest {
    private static String run(List<SObject> rows) {
        WiderNames.said.clear();
        insert rows; update rows; delete rows; undelete rows;
        return String.join(WiderNames.said, ', ');
    }
    @IsTest static void standardObject() {
        System.assertEquals('BEFORE_INSERT 2---, AFTER_INSERT 2-2-, BEFORE_UPDATE 2222, AFTER_UPDATE 2222, BEFORE_DELETE -2-2, AFTER_DELETE -2-2, AFTER_UNDELETE 2-2-',
            run(new List<Account>{ new Account(Name = 'a'), new Account(Name = 'b') }));
    }
    @IsTest static void customObject() {
        System.assertEquals('BEFORE_INSERT 2---, AFTER_INSERT 2-2-, BEFORE_UPDATE 2222, AFTER_UPDATE 2222, BEFORE_DELETE -2-2, AFTER_DELETE -2-2, AFTER_UNDELETE 2-2-',
            run(new List<Shelf__c>{ new Shelf__c(Name = 'a'), new Shelf__c(Name = 'b') }));
    }
    // Two chunks, and a row that is refused and tried again.
    @IsTest static void chunksAndRetries() {
        List<Account> rows = new List<Account>();
        for (Integer i = 0; i < 201; i++) { rows.add(new Account(Name = 'row ' + i)); }
        insert rows;
        rows[0].Name = 'refused';
        WiderNames.said.clear();
        Integer good = 0;
        for (Database.SaveResult r : Database.update(rows, false)) { good += r.isSuccess() ? 1 : 0; }
        System.assertEquals(200, good);
        System.assertEquals('BEFORE_UPDATE 200200200200', WiderNames.said[0]);
        System.assert(WiderNames.said.contains('AFTER_UPDATE 1111'), WiderNames.said);
    }
    // A save that a trigger of another save makes.
    @IsTest static void inAnotherSave() {
        insert new Shelf__c(Name = 'nested');
        System.assert(WiderNames.said.contains('AFTER_INSERT 1-1-'), WiderNames.said);
        System.assertEquals(1, [SELECT Id FROM Account WHERE Name = 'by a shelf'].size());
    }
    @IsTest static void event() {
        Test.startTest();
        EventBus.publish(new List<Ping__e>{ new Ping__e(), new Ping__e() });
        Test.stopTest();
        System.assertEquals(new List<String>{ 'events 2' }, WiderNames.said);
    }
    // Other lists and maps that a program gets as a wider one.
    @IsTest static void others() {
        Account parent = new Account(Name = 'parent');
        insert parent;
        insert new Contact(LastName = 'child', AccountId = parent.Id);
        List<SObject> queried = Database.query('SELECT Id, (SELECT Id FROM Contacts) FROM Account');
        List<Account> accounts = (List<Account>) queried;
        System.assertEquals(1, ((List<Contact>) accounts[0].getSObjects('Contacts')).size());
        Map<Id, SObject> made = new Map<Id, Account>(accounts);
        System.assertEquals(1, ((Map<Id, Account>) made).size());
        Object read = JSON.deserialize('{"' + parent.Id + '":{"Name":"json"}}', Map<Id, Account>.class);
        System.assertEquals('json', ((Map<Id, Account>) read).get(parent.Id).Name);
        Map<String, SObject> byName = new Map<String, Account>{ 'p' => parent };
        System.assertEquals('parent', ((Map<String, Account>) byName.clone()).get('p').Name);
        Object keys = made.keySet();
        System.assert(((Set<Id>) keys).contains(parent.Id));
        Object wide = new Map<Id, SObject>(queried);
        try { Map<Id, Account> narrow = (Map<Id, Account>) wide; System.assert(false, 'cast'); }
        catch (TypeException e) { System.assertEquals('Invalid conversion from runtime type Map<Id,SObject> to Map<Id,Account>', e.getMessage()); }
    }
}`

// A trigger gets lists and maps of its own object, whatever wider type they pass
// through. A handler that keeps them as List<SObject> and Map<Id, SObject> and
// casts them back is a common one. A Map<Id, SObject> that the program made
// itself cannot be cast.
// NATIVE internal/apextest/testdata/conformance/collection_after_a_cast/org.tsv CstIdRecordAsIdAccountT.run istest 50.0, 62.0, 67.0, 68.0
func TestATriggersListsAndMapsAreOfItsObject(t *testing.T) {
	const api = "67.0"
	trigger := func(name, object, events, body string) (string, string) {
		return "force-app/main/default/triggers/" + name + ".trigger", "trigger " + name + " on " + object + " (" + events + ") {\n" + body + "\n}"
	}
	const all = "before insert, after insert, before update, after update, before delete, after delete, after undelete"
	files := map[string]string{
		"force-app/main/default/objects/Shelf__c/Shelf__c.object-meta.xml": `<CustomObject xmlns="http://soap.sforce.com/2006/04/metadata"><label>Shelf</label><pluralLabel>Shelves</pluralLabel><nameField><label>Name</label><type>Text</type></nameField><deploymentStatus>Deployed</deploymentStatus><sharingModel>ReadWrite</sharingModel></CustomObject>`,
		"force-app/main/default/objects/Ping__e/Ping__e.object-meta.xml":   `<CustomObject xmlns="http://soap.sforce.com/2006/04/metadata"><label>Ping</label><pluralLabel>Pings</pluralLabel><deploymentStatus>Deployed</deploymentStatus><eventType>HighVolume</eventType><publishBehavior>PublishImmediately</publishBehavior></CustomObject>`,
	}
	for _, one := range [][4]string{
		{"WiderAccount", "Account", all, `    Map<Id, Account> newDirect = (Map<Id, Account>) Trigger.newMap, oldDirect = (Map<Id, Account>) Trigger.oldMap;
    new WiderNames(Trigger.new, Trigger.old, Trigger.newMap, Trigger.oldMap).accounts(Trigger.operationType.name(), Trigger.newMap, Trigger.oldMap);
    if (Trigger.isBefore && Trigger.isUpdate) { for (Account a : Trigger.new) { if (a.Name == 'refused') { a.addError('no'); } } }`},
		{"WiderShelf", "Shelf__c", all, `    Map<Id, Shelf__c> newDirect = (Map<Id, Shelf__c>) Trigger.newMap, oldDirect = (Map<Id, Shelf__c>) Trigger.oldMap;
    new WiderNames(Trigger.new, Trigger.old, Trigger.newMap, Trigger.oldMap).shelves(Trigger.operationType.name(), Trigger.newMap, Trigger.oldMap);
    if (Trigger.isAfter && Trigger.isInsert && Trigger.new[0].Name == 'nested') { insert new Account(Name = 'by a shelf'); }`},
		{"WiderPing", "Ping__e", "after insert", `    List<SObject> rows = Trigger.new;
    WiderNames.said.add('events ' + ((List<Ping__e>) rows).size());`},
	} {
		path, source := trigger(one[0], one[1], one[2], one[3])
		files[path], files[path+"-meta.xml"] = source, "<ApexTrigger><apiVersion>"+api+"</apiVersion></ApexTrigger>"
	}
	index := flowRefsIndex(t, api, map[string]string{"WiderNames": widerNames, "WiderNamesTest": widerNamesTest}, files)
	ran := 0
	for _, suite := range Run(index, Options{SelectedClasses: []string{"WiderNamesTest"}, NoDiskCache: true}).Suites {
		for _, c := range suite.Cases {
			ran++
			if c.Problem != nil {
				t.Errorf("%s: %s", c.MethodName, c.Problem.Message)
			}
		}
	}
	if ran != 6 {
		t.Errorf("%d methods ran, want 6", ran)
	}
}
