package apextest

import "testing"

const namedMaps = `public class NamedMaps {
    public class Row { public Integer n; public Row() { n = 0; } }
    public Map<Id, SObject> kept;
    public Object loose;

    public static Map<Id, SObject> byId(String name, List<SObject> rows) {
        Map<Id, SObject> made = (Map<Id, SObject>) Type.forName('Map<Id, ' + name + ' >').newInstance();
        made.putAll(rows);
        return made;
    }
    public static Map<String, SObject> byText(String name, String field, List<SObject> rows) {
        Map<String, SObject> made = (Map<String, SObject>) Type.forName('Map<String, ' + name + ' >').newInstance();
        for (SObject row : rows) { made.put(String.valueOf(row.get(field)), row); }
        return made;
    }
}`

const namedMapsTest = `@IsTest
private class NamedMapsTest {
    private static List<Account> accounts() {
        List<Account> rows = new List<Account>{ new Account(Name = 'a'), new Account(Name = 'b') };
        insert rows;
        return rows;
    }
    @IsTest static void standardObjectByAnySpelling() {
        List<SObject> rows = accounts();
        for (String name : new List<String>{ 'Account', 'account', 'Schema.Account' }) {
            Map<Id, Account> back = (Map<Id, Account>) NamedMaps.byId(name, rows);
            System.assertEquals(2, back.size(), name);
            Map<String, Account> text = (Map<String, Account>) NamedMaps.byText(name, 'Name', rows);
            System.assertEquals('b', text.get('b').Name, name);
        }
        Map<Id, SObject> small = (Map<Id, SObject>) Type.forName('map<id,account>').newInstance();
        System.assertEquals(0, ((Map<Id, Account>) small).size());
    }
    @IsTest static void customAndOtherObjects() {
        List<Shelf__c> shelves = new List<Shelf__c>{ new Shelf__c(Name = 's') };
        insert shelves;
        System.assertEquals(1, ((Map<Id, Shelf__c>) NamedMaps.byId('Shelf__c', shelves)).size());
        System.assertEquals(1, ((Map<String, Shelf__c>) NamedMaps.byText('Shelf__c', 'Name', shelves)).size());
        System.assertEquals(1, ((Map<String, Contract>) NamedMaps.byText('Contract', 'Status', new List<Contract>{ new Contract(Status = 'Draft') })).size());
    }
    // The type is the one the map was made with, wherever it was in between.
    @IsTest static void onItsWay() {
        List<Account> rows = accounts();
        NamedMaps keeper = new NamedMaps();
        keeper.kept = NamedMaps.byId('Account', rows);
        keeper.loose = keeper.kept;
        System.assertEquals(2, ((Map<Id, Account>) keeper.kept).size());
        System.assertEquals(2, ((Map<Id, Account>) keeper.loose).size());
        System.assertEquals(2, ((Map<Id, Account>) keeper.kept.clone()).size());
        System.assertEquals(2, ((Map<Id, Account>) keeper.kept.deepClone()).size());
        keeper.kept.putAll(new Map<Id, Account>(rows));
        keeper.kept.putAll(NamedMaps.byId('Account', rows));
        System.assertEquals(2, ((Map<Id, Account>) keeper.kept).size());
        Map<String, SObject> text = NamedMaps.byText('Account', 'Name', rows);
        Map<String, Account> back = (Map<String, Account>) text;
        System.assert((Object) back === (Object) text);
        back.remove('a');
        System.assertEquals(1, text.size());
    }
    @IsTest static void assignedWithoutACast() {
        Map<Id, SObject> contracts = new Map<Id, Contract>();
        System.assertEquals(0, ((Map<Id, Contract>) contracts).size());
        Map<String, SObject> sets = new Map<String, PermissionSet>{ 'p' => new PermissionSet(Name = 'p') };
        System.assertEquals('p', ((Map<String, PermissionSet>) sets).get('p').Name);
        Map<String, Object> numbers = new Map<String, Integer>{ 'one' => 1 };
        System.assertEquals(1, ((Map<String, Integer>) numbers).get('one'));
    }
    @IsTest static void otherValues() {
        Map<String, Object> classes = (Map<String, Object>) Type.forName('Map<String, NamedMaps.Row >').newInstance();
        classes.put('r', new NamedMaps.Row());
        System.assertEquals(0, ((Map<String, NamedMaps.Row>) classes).get('r').n);
        Map<String, Object> numbers = (Map<String, Object>) Type.forName('Map<String, Integer >').newInstance();
        numbers.put('one', 1);
        System.assertEquals(1, ((Map<String, Integer>) numbers).get('one'));
    }
    @IsTest static void listsAndSets() {
        List<Account> rows = accounts();
        List<SObject> wide = (List<SObject>) Type.forName('List<Account >').newInstance();
        wide.addAll(rows);
        wide.add(rows[0]);
        System.assertEquals(3, ((List<Account>) wide).size());
        List<SObject> shelves = (List<SObject>) Type.forName('List<Shelf__c>').newInstance();
        shelves.add(new Shelf__c(Name = 's'));
        System.assertEquals('s', ((List<Shelf__c>) shelves)[0].Name);
        System.assertEquals(3, ((List<Account>) wide.clone()).size());
        Set<Id> ids = (Set<Id>) Type.forName('Set<Id>').newInstance();
        ids.add(rows[0].Id);
        Object loose = ids;
        System.assert(((Set<Id>) loose).contains(rows[0].Id));
        Set<String> texts = (Set<String>) Type.forName('Set<String >').newInstance();
        texts.addAll(new List<String>{ 'x', 'y' });
        loose = texts.clone();
        System.assertEquals(2, ((Set<String>) loose).size());
    }
    @IsTest static void read() {
        String text = '{"a":{"Name":"json"}}';
        Map<String, SObject> deserialized = (Map<String, SObject>) JSON.deserialize(text, Type.forName('Map<String, Account >'));
        System.assertEquals('json', ((Map<String, Account>) deserialized).get('a').Name);
        Map<String, SObject> parsed = (Map<String, SObject>) JSON.createParser(text).readValueAs(Type.forName('Map<String, Account >'));
        System.assertEquals('json', ((Map<String, Account>) parsed).get('a').Name);
        List<SObject> listed = (List<SObject>) JSON.deserialize('[{"Name":"json"}]', Type.forName('List<Account >'));
        System.assertEquals('json', ((List<Account>) listed)[0].Name);
    }
}`

// A map that is made by the name of its type, or assigned to a wider type, can be
// cast back to the type it was made with, wherever it was in between. A cast that
// reads the type by which it is held would refuse it.
func TestACollectionKeepsTheTypeOfItsName(t *testing.T) {
	const api = "67.0"
	index := flowRefsIndex(t, api, map[string]string{"NamedMaps": namedMaps, "NamedMapsTest": namedMapsTest}, map[string]string{
		"force-app/main/default/objects/Shelf__c/Shelf__c.object-meta.xml": `<CustomObject xmlns="http://soap.sforce.com/2006/04/metadata"><label>Shelf</label><pluralLabel>Shelves</pluralLabel><nameField><label>Name</label><type>Text</type></nameField><deploymentStatus>Deployed</deploymentStatus><sharingModel>ReadWrite</sharingModel></CustomObject>`,
	})
	ran := 0
	for _, suite := range Run(index, Options{SelectedClasses: []string{"NamedMapsTest"}, NoDiskCache: true}).Suites {
		for _, c := range suite.Cases {
			ran++
			if c.Problem != nil {
				t.Errorf("%s: %s", c.MethodName, c.Problem.Message)
			}
		}
	}
	if ran != 7 {
		t.Errorf("%d methods ran, want 7", ran)
	}
}
