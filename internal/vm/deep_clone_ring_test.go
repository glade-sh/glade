package vm

import (
	"slices"
	"strings"
	"testing"
)

const accountsInARing = `
Account a1 = new Account(Name = 'one', Phone = '1'); Account a2 = new Account(Name = 'two', Phone = '2'); Account a3 = new Account(Name = 'three', Phone = '3');
a1.Parent = a2; a2.Parent = RING; a1.Id = IDENTITY;
List<Account> originals = new List<Account>{ a1, a2, a3 };
String seen = '';
for (Account a : originals) { seen += a.Name + ' ' + a.Phone + ' ' + a.Id + ' ' + (a.Parent == null ? 'none' : a.Parent.Name) + ' ' + (a.Parent === a1) + (a.Parent === a2) + (a.Parent === a3) + ' ' + a.getPopulatedFieldsAsMap().keySet() + '; '; }
`

const originalsAgain = `
String after = '';
for (Account a : originals) { after += a.Name + ' ' + a.Phone + ' ' + a.Id + ' ' + (a.Parent == null ? 'none' : a.Parent.Name) + ' ' + (a.Parent === a1) + (a.Parent === a2) + (a.Parent === a3) + ' ' + a.getPopulatedFieldsAsMap().keySet() + '; '; }
System.assertEquals(seen, after);
System.debug('compared');
`

func runAnonymousAt(t *testing.T, api, source string) []string {
	t.Helper()
	program, err := CompileAnonymousWithOptions(source, CompileOptions{APIVersion: api})
	if err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	org := testDataOrg()
	machine.SetOrg(&org)
	machine.SetLimitMode(LimitModeStrict)
	result, err := machine.Execute(program)
	if err != nil {
		t.Fatal(err)
	}
	return result.Debug
}

// A write to any record that a deep clone leads to reaches none of the originals,
// also where the originals name each other.
func TestWritesToADeepCloneReachNoOriginal(t *testing.T) {
	rings := map[string]string{"a ring of two": "a1", "a ring of three": "a3; a3.Parent = a1", "a record that names itself": "a2", "no ring": "null"}
	clones := map[string]string{
		"clone":                 "Account c = a1.clone(false, true);",
		"clone with Id":         "Account c = a1.clone(true, true); System.assertEquals(a1.Id, c.Id);",
		"List.deepClone":        "Account c = originals.deepClone()[0];",
		"Map.deepClone":         "Account c = new Map<String, Account>{ 'x' => a1 }.deepClone().get('x');",
		"clone of a clone":      "Account c = a1.clone(false, true).clone(false, true);",
		"clone of a list's row": "Account c = originals[0].clone(false, true, true, true);",
		"stripInaccessible":     "Account c = (Account) Security.stripInaccessible(AccessType.READABLE, new List<Account>{ a1 }).getRecords()[0];",
	}
	writes := map[string]string{
		"along the path": "c.Name = 'W'; if (c.Parent != null) { c.Parent.Name = 'W'; if (c.Parent.Parent != null) { c.Parent.Parent.Name = 'W'; c.Parent.Parent.Phone = null; if (c.Parent.Parent.Parent != null) { c.Parent.Parent.Parent.Name = 'W'; } } }",
		"step by step":   "Account at = c; for (Integer i = 0; i < 5 && at != null; i++) { at.Name = 'W' + i; at.Phone = null; at = at.Parent; }",
		"put":            "SObject at = c; for (Integer i = 0; i < 5 && at != null; i++) { at.put('Name', 'W' + i); at = at.getSObject('Parent'); }",
		"another parent": "Account at = c; for (Integer i = 0; i < 5 && at != null; i++) { Account following = at.Parent; at.Parent = new Account(Name = 'W'); at = following; }",
	}
	for _, api := range []string{"50.0", "62.0", "67.0"} {
		for ringName, ring := range rings {
			identity := map[bool]string{true: "'001000000000001AAA'", false: "null"}
			for cloneName, clone := range clones {
				for writeName, write := range writes {
					t.Run(strings.Join([]string{api, ringName, cloneName, writeName}, "/"), func(t *testing.T) {
						debug := runAnonymousAt(t, api, strings.NewReplacer("RING", ring, "IDENTITY", identity[cloneName == "clone with Id"]).Replace(accountsInARing)+clone+"\n"+write+originalsAgain)
						if !slices.Contains(debug, "compared") {
							t.Fatalf("got %q", debug)
						}
					})
				}
			}
		}
	}
}

// The copies name each other as the originals do, for each element of a list or
// map by itself. Only the record that is cloned loses its Id.
func TestADeepCloneKeepsWhoNamesWhom(t *testing.T) {
	const two = "Account a1 = new Account(Name = 'one'); Account a2 = new Account(Id = '001000000000002AAA', Name = 'two'); a1.Parent = a2; a2.Parent = a1; "
	for _, tc := range []struct{ name, source, want string }{
		{"a ring of two", two + "Account c = a1.clone(false, true); System.debug(c.Parent.Name + ' ' + (c.Parent.Parent === c) + ' ' + c.Parent.Parent.Name + ' ' + (c.Parent === a2) + ' ' + c.Parent.Id);", "two true one false 001000000000002AAA"},
		{"a ring of three", "Account a1 = new Account(Name = 'one'); Account a2 = new Account(Name = 'two'); Account a3 = new Account(Name = 'three'); a1.Parent = a2; a2.Parent = a3; a3.Parent = a1; Account c = a1.clone(false, true); System.debug('' + (c.Parent.Parent.Parent === c) + (c.Parent.Parent === a3));", "truefalse"},
		{"a record that names itself", "Account a1 = new Account(Name = 'one'); a1.Parent = a1; Account c = a1.clone(false, true); System.debug('' + (c.Parent === c) + (c.Parent === a1));", "truefalse"},
		{"without deep", two + "Account c = a1.clone(false, false); System.debug('' + (c.Parent === a2) + (c.Parent.Parent === a1));", "truetrue"},
		{"a parent held twice", "Account p = new Account(Name = 'p'); Account a1 = new Account(Name = 'one', Parent = p, MasterRecord = p); Account c = a1.clone(false, true); System.debug('' + (c.Parent === c.MasterRecord) + (c.Parent === p));", "truefalse"},
		{"List.deepClone", two + "List<Account> l = new List<Account>{ a1, a2 }.deepClone(true, true, true); System.debug('' + (l[0].Parent.Parent === l[0]) + (l[1].Parent.Parent === l[1]) + (l[0].Parent === l[1]) + ' ' + l[0].Parent.Id + ' ' + l[1].Id);", "truetruefalse 001000000000002AAA 001000000000002AAA"},
		{"Map.deepClone", two + "Map<String, Account> m = new Map<String, Account>{ 'x' => a1, 'y' => a2 }.deepClone(); System.debug('' + (m.get('x').Parent.Parent === m.get('x')) + (m.get('x').Parent === m.get('y')));", "truefalse"},
		{"the same record twice", "Account a1 = new Account(Name = 'one'); List<Account> l = new List<Account>{ a1, a1 }.deepClone(); System.debug('' + (l[0] === l[1]) + l.size());", "false2"},
		{"a parent of two rows", "Account p = new Account(Name = 'p'); List<Account> l = new List<Account>{ new Account(Name = 'x', Parent = p), new Account(Name = 'y', Parent = p) }.deepClone(); System.debug('' + (l[0].Parent === l[1].Parent) + (l[0].Parent === p) + l[1].Parent.Name);", "falsefalsep"},
	} {
		for _, api := range []string{"50.0", "62.0", "67.0"} {
			if debug := runAnonymousAt(t, api, tc.source); !slices.Contains(debug, tc.want) {
				t.Errorf("%s, API %s: got %q, want %q", tc.name, api, debug, tc.want)
			}
		}
	}
}

// clone(..., true) of a record has a list of its own with the child rows of the
// original, and parents of its own. A ring through the record closes at the clone.
//
// NATIVE internal/apextest/testdata/conformance/shared_parent_records/org.tsv ShrQueriedT.childOfClone istest 50.0, 62.0, 67.0, 68.0
func TestADeepCloneOfARecordSharesItsChildRows(t *testing.T) {
	record, parent, row := Object("Account"), Object("Account"), Object("Contact")
	record.Fields["Parent"], parent.Fields["Parent"] = parent, record
	row.Fields["Account"] = record
	record.Fields["Contacts"] = List(row)

	cloned := deepCloneRecord(record)
	rows := cloned.Fields["Contacts"]
	if rows.Ref == record.Fields["Contacts"].Ref || len(rows.Coll.GetList()) != 1 || rows.Coll.GetList()[0].Ref != row.Ref || !sameMapIdentity(rows.Coll.GetList()[0].Fields, row.Fields) {
		t.Errorf("the clone does not have its own list of the same rows: %v", rows)
	}
	if len(record.Fields["Contacts"].Coll.GetList()) != 1 {
		t.Errorf("the original lost its child rows")
	}
	back := cloned.Fields["Parent"].Fields["Parent"]
	if cloned.Fields["Parent"].Ref == parent.Ref || back.Ref != cloned.Ref || !sameMapIdentity(back.Fields, cloned.Fields) {
		t.Errorf("the ring of the clone does not close at the clone")
	}
}

// A list or a map can hold itself. The clone stops where it meets it again.
func TestADeepCloneStopsAtAListThatHoldsItself(t *testing.T) {
	account := Object("Account")
	account.Fields["Name"] = String("a")
	self := List(account, Null)
	self.Coll.GetList()[1] = self
	inner := List(Null)
	outer := List(account, inner)
	inner.Coll.GetList()[0] = outer
	entries := Map()
	entries.SetMapKeys(map[string]Value{"string:k": String("k")})
	entries.SetMapOrder([]string{"string:k"})
	entries.Coll.GetMap()["string:k"] = entries

	for name, value := range map[string]Value{"a list": self, "a map": entries, "a list in a list": outer} {
		cloned := deepCloneRecords(value)
		if cloned.Ref == value.Ref || cloned.Ref == 0 {
			t.Errorf("%s: the clone has the identity %d, the original %d", name, cloned.Ref, value.Ref)
		}
	}
	if cloned := deepCloneRecords(self); cloned.Coll.GetList()[0].Ref == account.Ref || cloned.Coll.GetList()[0].Fields["Name"].Text != "a" {
		t.Errorf("the account in the list was not copied: %v", cloned.Coll.GetList()[0])
	}
	for _, api := range []string{"50.0", "67.0"} {
		debug := runAnonymousAt(t, api, "Account a = new Account(Name = 'a'); List<Object> l = new List<Object>{ a }; l.add(l); List<Object> c = l.deepClone(); System.debug(c.size() + ' ' + (c[0] === a));")
		if !slices.Contains(debug, "2 false") {
			t.Errorf("API %s: got %q", api, debug)
		}
	}
}

// The clone of a ring weighs what the same records weigh when they are made one
// by one, and prints as the ring itself does.
func TestADeepCloneOfARingWeighsAndPrintsAsTheRing(t *testing.T) {
	for _, api := range []string{"50.0", "62.0", "67.0"} {
		weigh := func(second string) string {
			debug := runAnonymousAt(t, api, `
String one = 'one'; String two = 'two'; Account a1 = new Account(Name = one); Account a2 = new Account(Name = two); a1.Parent = a2; a2.Parent = a1; Account c; Account d;
Integer before = Limits.getHeapSize();
`+second+`
System.debug('grew ' + (Limits.getHeapSize() - before));
`)
			return debug[len(debug)-1]
		}
		made, cloned := weigh("c = new Account(Name = one); d = new Account(Name = two); c.Parent = d; d.Parent = c;"), weigh("c = a1.clone(false, true); d = c.Parent;")
		if made != cloned {
			t.Errorf("API %s: made %s, cloned %s", api, made, cloned)
		}
		debug := runAnonymousAt(t, api, `
Account a1 = new Account(Name = 'one'); Account a2 = new Account(Name = 'two'); a1.Parent = a2; a2.Parent = a1; Account c = a1.clone(false, true);
System.debug('' + a1); System.debug('' + c); System.debug(a1 == c); System.debug(a1.hashCode() == c.hashCode());
`)
		if len(debug) != 4 || debug[0] != debug[1] {
			t.Errorf("API %s: %q", api, debug)
		}
	}
}

// A record of a ring holds a list, a set and a map, and the list and the map
// hold the record. The clone has collections of its own that hold the clone.
func TestADeepCloneOfARingHasItsOwnCollections(t *testing.T) {
	record, other := Object("Account"), Object("Account")
	list, set, entries := List(record, Int(1)), Set(String("a")), Map()
	entries.Coll.GetMap()["string:k"] = record
	entries.SetMapKeys(map[string]Value{"string:k": String("k")})
	entries.SetMapOrder([]string{"string:k"})
	record.Fields["list"], record.Fields["set"], record.Fields["map"], record.Fields["Parent"] = list, set, entries, other
	other.Fields["Parent"] = record

	cloned := deepCloneRecords(record)
	if cloned.Ref == record.Ref || cloned.Ref == 0 {
		t.Fatalf("the clone has the identity %d, the original %d", cloned.Ref, record.Ref)
	}
	for name, held := range map[string]Value{
		"list":   cloned.Fields["list"].Coll.GetList()[0],
		"map":    cloned.Fields["map"].Coll.GetMap()["string:k"],
		"parent": cloned.Fields["Parent"].Fields["Parent"],
	} {
		if held.Ref != cloned.Ref || !sameMapIdentity(held.Fields, cloned.Fields) {
			t.Errorf("the %s of the clone does not hold the clone", name)
		}
	}
	for _, name := range []string{"list", "set", "map", "Parent"} {
		if copied := cloned.Fields[name]; copied.Ref == 0 || copied.Ref == record.Fields[name].Ref {
			t.Errorf("%s: the clone holds %d, the original %d", name, copied.Ref, record.Fields[name].Ref)
		}
	}
	cloned.Fields["list"].Coll.GetList()[1] = Int(2)
	cloned.Fields["set"].Coll.GetSet()[0] = String("b")
	cloned.Fields["map"].Coll.GetMap()["string:k"] = Null
	delete(cloned.Fields["map"].Coll.GetMapKeys(), "string:k")
	cloned.Fields["map"].Coll.GetMapOrder()[0] = "string:other"
	if list.Coll.GetList()[1].Int != 1 || set.Coll.GetSet()[0].Text != "a" || entries.Coll.GetMap()["string:k"].Ref != record.Ref || len(entries.Coll.GetMapKeys()) != 1 || entries.Coll.GetMapOrder()[0] != "string:k" {
		t.Errorf("a change of the clone's collections reached the original: %v %v %v", list.Coll.GetList()[1], set.Coll.GetSet()[0], entries.Coll.GetMapOrder())
	}
}
