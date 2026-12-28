package apextest

import (
	"slices"
	"testing"
)

// NATIVE collection_edits/org.tsv:86-97 istest and anonymous 50,62,67,68 NATIVE internal/apextest/testdata/conformance/release_review_rows/org.tsv RvwC1*, RvwC2*, RvwC3* istest 50.0, 62.0, 67.0, 68.0
func TestEveryWriteThroughAWiderTypeIsChecked(t *testing.T) {
	root := writeApexProject(t, "67.0", map[string]string{"WiderWriteTest": `@IsTest private class WiderWriteTest {
	class Plain {}
	static void refused(String form, Exception e, Integer size) {
		System.debug(form + ' ' + e.getTypeName() + ' ' + e.getMessage().startsWith('Collection store exception') + ' ' + size);
	}
	@IsTest static void lists() {
		List<Account> a = new List<Account>{ new Account(Name = 'x') };
		List<SObject> b = a;
		try { b.addAll(new List<Contact>{ new Contact() }); System.debug('stored'); } catch (Exception e) { refused('addAll', e, a.size()); }
		try { b.set(0, new Contact()); System.debug('stored'); } catch (Exception e) { refused('set', e, a.size()); }
		System.debug(a[0].Name);
		b[0] = new Account(Name = 'y');
		System.debug(a[0].Name);
		b[0] = null;
		System.debug(a[0] == null);
	}
	@IsTest static void queries() {
		insert new Account(Name = 'a');
		List<SObject> w = new List<Account>();
		w.add(Database.query('SELECT Name FROM Account LIMIT 1'));
		w[0] = Database.query('SELECT Name FROM Account LIMIT 1');
		w.set(0, Database.query('SELECT Name FROM Account LIMIT 1'));
		System.debug(w.size() + ' ' + w[0].get('Name'));
		Map<Id, SObject> m = new Map<Id, Account>();
		m.put('001000000000001AAA', Database.query('SELECT Name FROM Account LIMIT 1'));
		System.debug(m.values()[0].get('Name'));
		try { w[0] = Database.query('SELECT Id FROM Contact'); } catch (Exception e) { System.debug(e.getTypeName()); }
		List<Account> a = new List<Account>{ null };
		try { a[0] = [SELECT Id FROM Account WHERE Id = null]; } catch (Exception e) { System.debug(e.getTypeName()); }
		insert new Account(Name = 'b');
		try { a[0] = [SELECT Id FROM Account]; } catch (Exception e) { System.debug(e.getTypeName()); }
		List<Id> ids = new List<Id>{ null };
		try { ids.set(0, 'bad'); } catch (Exception e) { System.debug(e.getTypeName()); }
		System.debug(a[0] == null && ids[0] == null);
	}
	@IsTest static void maps() {
		Object o = new Map<String, Account>();
		Map<String, Object> w = (Map<String, Object>) o;
		for (Object value : new List<Object>{ 'text', 5, Date.newInstance(2026, 1, 1), new Plain(), new Contact() }) {
			try { w.put('x', value); System.debug('stored'); } catch (Exception e) { refused('put', e, w.size()); }
			try { w.putAll(new Map<String, Object>{ 'x' => value }); System.debug('stored'); } catch (Exception e) { refused('putAll', e, w.size()); }
		}
		try { w.putAll(new Map<String, Object>{ 'a' => new Account(Name = 'z'), 'b' => null }); } catch (Exception e) { refused('putAll', e, w.size()); }
		w.putAll(new Map<String, Account>{ 'a' => new Account(Name = 'z'), 'b' => null });
		System.debug(w.size());
		Map<Id, SObject> r = new Map<Id, Account>();
		try { r.putAll(new List<SObject>{ new Contact(Id = '003000000000001AAA') }); System.debug('stored'); } catch (Exception e) { refused('rows', e, r.size()); }
		r.putAll(new List<SObject>{ new Account(Id = '001000000000001AAA') });
		r.putAll(new Map<Id, Account>{ '001000000000002AAA' => new Account() });
		System.debug(r.size());
		Object n = new Map<String, Integer>();
		Map<String, Object> numbers = (Map<String, Object>) n;
		try { numbers.putAll(new Map<String, Object>{ 'x' => 'text' }); System.debug('stored'); } catch (Exception e) { refused('numbers', e, numbers.size()); }
	}
}`})
	want := map[string][]string{
		"lists":   {"addAll System.TypeException true 1", "set System.TypeException true 1", "x", "y", "true", "ends pass"},
		"queries": {"1 a", "a", "System.QueryException", "System.QueryException", "System.QueryException", "System.StringException", "true", "ends pass"},
	}
	for range 5 {
		want["maps"] = append(want["maps"], "put System.TypeException true 0", "putAll System.TypeException true 0")
	}
	want["maps"] = append(want["maps"], "putAll System.TypeException true 0", "2", "rows System.TypeException true 0", "2", "numbers System.TypeException true 0", "ends pass")
	for tier, bound := range map[string]bool{"interpreter": false, "bound": true} {
		t.Run(tier, func(t *testing.T) {
			said := runProgram(t, root, bound, bound)
			for method, want := range want {
				if got := said["WiderWriteTest."+method]; !slices.Equal(got, want) {
					t.Errorf("%s\ngot  %q\nwant %q", method, got, want)
				}
			}
		})
	}
}
