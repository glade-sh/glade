package apextest

import (
	"path/filepath"
	"testing"
)

// What else hangs on a change of a list or set, now that all holders share one:
// the search results of a test, a call whose equals() changes the set, and calls
// that change nothing.
func TestSideEffectsOfASharedCollection(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"62.0"}`)
	class := func(name, source string) {
		path := filepath.Join(root, "force-app/main/default/classes", name+".cls")
		writeFile(t, path, source)
		writeFile(t, path+"-meta.xml", `<?xml version="1.0" encoding="UTF-8"?><ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>62.0</apiVersion><status>Active</status></ApexClass>`)
	}
	class("Shelf", `public class Shelf {
	public static List<Account> rows; public static Set<String> names; public static Set<Moody> moods;
	public List<Account> own; public Set<String> ownNames;
	public static void addRow(String n) { rows.add(new Account(Name = n)); }
	public static void addName(String n) { names.add(n); }
}`)
	class("Moody", `public class Moody {
	public static Boolean armed = false;
	public Integer n;
	public Moody(Integer n) { this.n = n; }
	public Boolean equals(Object other) {
		if (armed) { armed = false; Shelf.moods.clear(); }
		return ((Moody) other).n == n;
	}
	public Integer hashCode() { return 1; }
}`)
	class("ShelfTest", `@IsTest private class ShelfTest {
	static Integer found() { return Search.query('FIND \'Owned*\' IN NAME FIELDS RETURNING Contact(Id)')[0].size(); }
	@IsTest static void searchResultsFollowTheList() {
		Contact one = new Contact(LastName = 'Owned One'); Contact two = new Contact(LastName = 'Owned Two');
		insert new List<Contact>{ one, two };
		List<String> texts = new List<String>();
		Test.setFixedSearchResults(texts);
		texts.add(one.Id);
		System.assertEquals(1, found());
		List<Id> ids = new List<Id>{ one.Id };
		Test.setFixedSearchResults(ids);
		ids.add(two.Id);
		System.assertEquals(2, found());
		ids.clear();
		System.assertEquals(0, found());
	}
	static void arm() { Shelf.moods = new Set<Moody>{ new Moody(1), new Moody(2), new Moody(3) }; Moody.armed = true; }
	@IsTest static void equalsClearsDuringRemove() { arm(); System.assert(Shelf.moods.remove(new Moody(2))); System.assertEquals(2, Shelf.moods.size()); }
	@IsTest static void equalsClearsDuringRemoveAll() { arm(); System.assert(Shelf.moods.removeAll(new List<Moody>{ new Moody(2) })); System.assertEquals(2, Shelf.moods.size()); }
	@IsTest static void equalsClearsDuringRetainAll() { arm(); System.assert(Shelf.moods.retainAll(new List<Moody>{ new Moody(2) })); System.assertEquals(1, Shelf.moods.size()); }
	@IsTest static void equalsClearsDuringAdd() { arm(); System.assert(Shelf.moods.add(new Moody(4))); System.assertEquals(4, Shelf.moods.size()); }
	@IsTest static void equalsClearsDuringAddAll() { arm(); System.assert(Shelf.moods.addAll(new List<Moody>{ new Moody(4) })); System.assertEquals(4, Shelf.moods.size()); }
	@IsTest static void callsThatRemoveNothing() {
		Shelf.names = new Set<String>{ 'a', 'b' };
		Shelf held = new Shelf(); held.ownNames = Shelf.names;
		Shelf.names.retainAll(new Set<String>{ 'a', 'b' });
		Shelf.addName('c');
		System.assertEquals(3, held.ownNames.size());
		Shelf.names.removeAll(new Set<String>{ 'q' });
		Shelf.addName('d'); Shelf.addName('e');
		System.assertEquals(5, held.ownNames.size());
	}
	@IsTest static void emptyDeepClone() {
		List<Account> made = new List<Account>{ new Account(Name = 'a') };
		made.clear();
		Shelf.rows = made.deepClone();
		Shelf held = new Shelf(); held.own = Shelf.rows;
		Shelf.addRow('x');
		System.assertEquals(1, held.own.size());
		System.assertEquals(0, made.size());
	}
	@IsTest static void childRowsOfAChildlessRow() {
		Account parent = new Account(Name = 'p');
		insert parent;
		Shelf.rows = [SELECT Id, (SELECT Id FROM ChildAccounts) FROM Account WHERE Id = :parent.Id].ChildAccounts;
		Shelf held = new Shelf(); held.own = Shelf.rows;
		Shelf.addRow('x'); Shelf.addRow('y');
		System.assertEquals(2, held.own.size());
		held.own.add(new Account(Name = 'z'));
		System.assertEquals(3, Shelf.rows.size());
	}
	@IsTest static void listAfterALargeUpdate() {
		Shelf.rows = new List<Account>();
		for (Integer i = 0; i < 205; i++) { Shelf.addRow('n' + i); }
		Shelf held = new Shelf(); held.own = Shelf.rows;
		insert Shelf.rows;
		for (Account row : Shelf.rows) { row.Phone = '1'; }
		update Shelf.rows;
		Shelf.addRow('y'); Shelf.addRow('z');
		System.assertEquals(207, held.own.size());
		System.assertEquals(207, Shelf.rows.size());
	}
}`)
	run := Run(loadTestIndex(t, root), Options{NoDiskCache: true, Parallelism: 1})
	for _, excluded := range run.ExcludedClasses {
		t.Errorf("%s line %d: %s", excluded.ClassName, excluded.Line, excluded.Message)
	}
	ran := 0
	for _, suite := range run.Suites {
		for _, c := range suite.Cases {
			ran++
			if c.Problem != nil {
				t.Errorf("%s: %s", c.MethodName, c.Problem.Message)
			}
		}
	}
	if ran != 10 {
		t.Errorf("%d methods ran, want 10", ran)
	}
}
