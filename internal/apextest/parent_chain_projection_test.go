package apextest

import (
	"strings"
	"testing"
)

// NATIVE testdata/conformance/queried_parent_projection/org.tsv:2-5 nested and nullParent
// NATIVE testdata/conformance/shared_parent_records/org.tsv:114-117 grandParent
func TestLookupAlongSelectedParentChain(t *testing.T) {
	files := map[string]string{
		"force-app/main/default/objects/Account/fields/Up__c.field-meta.xml": `<CustomField><fullName>Up__c</fullName><label>Up</label><type>Lookup</type><referenceTo>Account</referenceTo><relationshipName>Down</relationshipName></CustomField>`,
	}
	const seed = `
		Account root = new Account(Name='a'); insert root;
		Account b = new Account(Name='b', ParentId=root.Id); insert b;
		Account c = new Account(Name='c', ParentId=b.Id); insert c;
		Account d = new Account(Name='d', ParentId=c.Id); insert d;
		Account e = new Account(Name='e', ParentId=d.Id); insert e;
		Account f = new Account(Name='f', ParentId=e.Id);
		Account g = new Account(Name='g', ParentId=e.Id);
		insert new List<Account>{f,g};
	`
	const walk = `
		Set<Id> ids = new Set<Id>{root.Id,b.Id,c.Id,d.Id};
		List<Account> rows = [SELECT Name, Parent.Name, Parent.Parent.Name, Parent.Parent.Parent.Name, Parent.Parent.Parent.ParentId FROM Account WHERE Id IN :ids ORDER BY Name];
		System.assertEquals(4, rows.size());
		Account lastHop = [SELECT Parent.Parent.Parent.ParentId FROM Account WHERE Id=:e.Id];
		Account third = lastHop.Parent.Parent.Parent;
		System.assertEquals(root.Id, third.ParentId);
		// NATIVE write_through_missing_parent/org.tsv:74-77. An Id alone
		// does not select the record at the other end of the lookup.
		try {
			Account missing = third.Parent;
			System.assert(false, 'unselected record was readable');
		} catch (SObjectException ex) {
			System.assert(ex.getMessage().endsWith('Account.Parent'), ex.getMessage());
		}
		Integer depth = 0;
		for (Account a : rows) {
			Account cur = a;
			Integer steps = 0;
			for (Integer i = 0; i < 4; i++) {
				if (cur.ParentId == null) { break; }
				cur = cur.Parent;
				steps++;
			}
			System.assertEquals(depth, steps, a.Name);
			System.assertEquals(root.Id, cur.Id);
			depth++;
		}
	`
	const deep = `
		Account one = [SELECT Parent.Parent.Parent.Parent.Parent.Name FROM Account WHERE Id=:f.Id];
		System.assertEquals(root.Id, one.Parent.Parent.Parent.Parent.ParentId);
		System.assertEquals('a', one.Parent.Parent.Parent.Parent.Parent.Name);
		List<Account> rows = [SELECT Parent.Parent.Parent.Parent.Parent.Name FROM Account ORDER BY Name DESC];
		System.assertEquals(7, rows.size());
		List<Integer> lengths = new List<Integer>{5,5,4,3,2,1,0};
		for (Integer j=0; j<rows.size(); j++) {
			Account cur = rows[j];
			Integer steps = 0;
			while (steps < 5 && cur.ParentId != null) {
				System.assertEquals(cur.get('ParentId'), cur.Parent.Id);
				cur = cur.Parent;
				steps++;
			}
			System.assertEquals(lengths[j], steps, 'row ' + j);
			System.assertEquals(root.Id, cur.Id);
		}
		// The root at four hops has no Name selected.
		System.assert(!rows[2].Parent.Parent.Parent.Parent.getPopulatedFieldsAsMap().containsKey('Name'));
		rows[0].Parent.Parent.Parent.Parent.Parent.Name = 'shared';
		System.assertEquals('shared', rows[1].Parent.Parent.Parent.Parent.Parent.Name);
		System.assert(!rows[2].Parent.Parent.Parent.Parent.getPopulatedFieldsAsMap().containsKey('Name'));
		System.assertEquals('a', one.Parent.Parent.Parent.Parent.Parent.Name);
	`
	for _, lookup := range []string{"standard", "custom"} {
		for name, body := range map[string]string{"walk": walk, "deep": deep} {
			t.Run(lookup+"/"+name, func(t *testing.T) {
				source := seed + body
				if lookup == "custom" {
					source = strings.NewReplacer("ParentId", "Up__c", "Parent", "Up__r").Replace(source)
				}
				checkApexStatements(t, "62.0", map[string]string{}, files, source)
			})
		}
	}
}
