package apextest

import (
	"slices"
	"testing"
)

// The comparison of lists that hold themselves, also through a map or a set,
// ends with an answer. A query that binds such a list fails and says why.
func TestListThatHoldsItselfEndsInAnAnswer(t *testing.T) {
	root := writeApexProject(t, "67.0", map[string]string{"SelfHoldTest": `@IsTest private class SelfHoldTest {
	static List<Object> endless(Integer last) {
		List<Object> made = new List<Object>{ null, last };
		made[0] = made;
		return made;
	}
	@IsTest static void lists() {
		System.debug(endless(1) == endless(2));
		System.debug(endless(1) != endless(2));
		System.debug(endless(1) == endless(1));
		List<Object> a = new List<Object>{ endless(1), 1 };
		List<Object> b = new List<Object>{ endless(1), 2 };
		System.debug(a == b);
	}
	@IsTest static void maps() {
		Map<String, Object> m = new Map<String, Object>{ 'x' => 1 };
		Map<String, Object> n = new Map<String, Object>{ 'x' => 2 };
		m.put('self', new List<Object>{ m });
		n.put('self', new List<Object>{ n });
		System.debug(m == n);
	}
	@IsTest static void sets() {
		List<Object> x = new List<Object>{ null, 1 };
		List<Object> y = new List<Object>{ null, 2 };
		Set<Object> s = new Set<Object>{ x };
		Set<Object> t = new Set<Object>{ y };
		x[0] = s;
		y[0] = t;
		System.debug(x == y);
		System.debug(s == t);
	}
	@IsTest static void keys() {
		List<Object> x = endless(1);
		Set<Object> s = new Set<Object>{ x };
		Map<Object, Integer> byKey = new Map<Object, Integer>();
		byKey.put(s, 1);
		byKey.put(new Set<Object>{ endless(2) }, 2);
		System.debug(byKey.get(s) + ' ' + byKey.size());
		byKey.put(new Map<String, Object>{ 'x' => x }, 3);
		System.debug(byKey.size());
	}
	@IsTest static void writes() {
		List<Object> x = endless(1);
		Object o = new List<Account>{ null };
		List<Object> w = (List<Object>) o;
		try { w[0] = x; System.debug('stored'); } catch (System.TypeException e) { System.debug(w[0] == null); }
		try { w.add(x); System.debug('stored'); } catch (System.TypeException e) { System.debug(w.size()); }
	}
	@IsTest static void binds() {
		List<Object> x = endless(1);
		for (String field : new List<String>{ 'Id', 'Name', 'NumberOfEmployees' }) {
			try { Database.query('SELECT Id FROM Account WHERE ' + field + ' IN :x'); System.debug('no exception'); }
			catch (QueryException e) { System.debug(field + ' ' + e.getMessage()); }
		}
		try { Database.queryWithBinds('SELECT Id FROM Account WHERE Id IN :x', new Map<String, Object>{ 'x' => x }, AccessLevel.USER_MODE); System.debug('no exception'); }
		catch (QueryException e) { System.debug(e.getMessage()); }
	}
}`})
	want := map[string][]string{
		"lists":  {"false", "true", "true", "false", "ends pass"},
		"maps":   {"false", "ends pass"},
		"sets":   {"false", "false", "ends pass"},
		"keys":   {"1 2", "3", "ends pass"},
		"writes": {"true", "1", "ends pass"},
		"binds": {
			"Id Invalid bind expression: the list holds itself",
			"Name Invalid bind expression type of ANY for column of type String",
			"NumberOfEmployees Invalid bind expression: the list holds itself",
			"Invalid bind expression: the list holds itself",
			"ends pass",
		},
	}
	for tier, bound := range map[string]bool{"interpreter": false, "bound": true} {
		t.Run(tier, func(t *testing.T) {
			said := runProgram(t, root, bound, bound)
			for method, want := range want {
				if got := said["SelfHoldTest."+method]; !slices.Equal(got, want) {
					t.Errorf("%s\ngot  %q\nwant %q", method, got, want)
				}
			}
		})
	}
}
