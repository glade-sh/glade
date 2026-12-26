package vm

import "testing"

// NATIVE internal/apextest/testdata/conformance/save_of_a_record_ring/org.tsv:378-381 anonymous 50.0, 62.0, 67.0, 68.0
func TestAnonymousInsertKeepsTheClonedParentInMemory(t *testing.T) {
	for _, api := range []string{"50.0", "62.0", "66.0", "67.0", "68.0"} {
		for _, deep := range []string{"true", "false"} {
			t.Run(api+"/deep="+deep, func(t *testing.T) {
				runAnonymousAt(t, api, `
Account first = new Account(Name='first'), second = new Account(Name='second');
insert first;
insert second;
first.Parent = second;
second.Parent = first;
Account copy = first.clone(false, `+deep+`);
insert copy;
System.assertNotEquals(null, copy.Id);
System.assertEquals('second', copy.Parent.Name);
System.assertEquals(null, copy.ParentId);
Account stored = [SELECT ParentId FROM Account WHERE Id = :copy.Id];
System.assertEquals(null, stored.ParentId);`)
			})
		}
	}
}

func TestInsertOfACloneWithAQueriedParent(t *testing.T) {
	for _, api := range []string{"66.0", "67.0", "68.0"} {
		for _, deep := range []string{"true", "false"} {
			t.Run(api+"/deep="+deep, func(t *testing.T) {
				runAnonymousAt(t, api, `
Account parent = new Account(Name='parent');
insert parent;
insert new Account(Name='child', ParentId=parent.Id);
Account child = [SELECT Name, ParentId, Parent.Name FROM Account WHERE Name='child'];
Account copy = child.clone(false, `+deep+`);
insert copy;
System.assertEquals('parent', copy.Parent.Name);
Account stored = [SELECT ParentId FROM Account WHERE Id = :copy.Id];
System.assertEquals(parent.Id, stored.ParentId);`)
			})
		}
	}
}

func TestCloneParentAssignmentIsCheckedOnInsert(t *testing.T) {
	for _, api := range []string{"67.0", "68.0"} {
		for _, assign := range []string{"copy.Parent = p;", "copy.putSObject('Parent', p);"} {
			t.Run(api+"/"+assign, func(t *testing.T) {
				runAnonymousAt(t, api, `
Account p = new Account(Name='parent');
insert p;
Account a = new Account(Name='child');
insert a;
a.Parent = p;
Account copy = a.clone(false, true);
`+assign+`
try {
	insert copy;
	System.assert(false, 'accepted a newly assigned parent');
} catch (DmlException ex) {
	System.assertEquals('INVALID_FIELD', String.valueOf(ex.getDmlStatusCode(0)));
}`)
			})
		}
	}
}

// A query alone does not supply a second input to the insert. A parent
// assigned on the original is still checked in explicit user mode.
func TestInsertClonedParentInUserMode(t *testing.T) {
	for _, api := range []string{"67.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			runAnonymousAt(t, api, `
Account p = new Account(Name='parent');
insert p;
insert new Account(Name='child', ParentId=p.Id);
Account child = [SELECT Name, Parent.Name FROM Account WHERE Name='child'];
List<Account> copies = new List<Account>{child, child}.deepClone();
insert as user copies;
Set<Id> ids = new Set<Id>{copies[0].Id, copies[1].Id};
System.assertEquals(2, [SELECT count() FROM Account WHERE Id IN :ids AND ParentId = :p.Id]);
child.Parent = p;
Account copy = child.clone(false, true);
try {
	insert as user copy;
	System.assert(false, 'accepted an explicitly assigned parent');
} catch (DmlException ex) {
	System.assertEquals('INVALID_FIELD', String.valueOf(ex.getDmlStatusCode(0)));
}`)
		})
	}
}
