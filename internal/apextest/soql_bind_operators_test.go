package apextest

import "testing"

// NATIVE a_mul a_mulr a_div a_muland a_mullim s_mul internal/apextest/testdata/conformance/soql_bind_operands/org.tsv anonymous and saved 50.0, 62.0, 67.0, 68.0
func TestSOQLBindOperatorValues(t *testing.T) {
	for _, api := range []string{"50.0", "62.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			runBindClasses(t, api, map[string]string{
				"OperatorBind.trigger": `trigger OperatorBind on Contact (before insert) {
	Integer i = 3;
	for (Account a : [SELECT Name FROM Account WHERE NumberOfEmployees = :i * 2]) { Trigger.new[0].Title = a.Name; }
}`,
				"OperatorBindTest.cls": `@IsTest private class OperatorBindTest {
	class Nested { Integer i = 2; Integer six() { return [SELECT NumberOfEmployees FROM Account WHERE NumberOfEmployees = :i * 3].NumberOfEmployees; } }
	static String names(List<Account> rows) { String out = ''; for (Account a : rows) { out += a.Name; } return out; }
	static List<Account> typed(Integer i) { return [SELECT Name FROM Account WHERE NumberOfEmployees = :i * 100]; }
	@TestSetup static void setup() {
		List<Account> rows = new List<Account>();
		for (Integer n = 1; n <= 9; n++) { rows.add(new Account(Name = String.valueOf(n), NumberOfEmployees = n, AnnualRevenue = n)); }
		insert rows;
	}
	@IsTest static void values() {
		Integer i = 1; Integer seven = 7; Decimal d = 2.5; Account acc = new Account(NumberOfEmployees = 2); List<Integer> xs = new List<Integer>{ 1, 2 };
		System.assertEquals('2', names([SELECT Name FROM Account WHERE NumberOfEmployees = :i * 2]));
		System.assertEquals('2', names([SELECT Name FROM Account WHERE NumberOfEmployees = :2 * i]));
		System.assertEquals('2', names([SELECT Name FROM Account WHERE NumberOfEmployees = :i*2]));
		System.assertEquals('3', names([SELECT Name FROM Account WHERE NumberOfEmployees = :seven / 2]));
		System.assertEquals('5', names([SELECT Name FROM Account WHERE AnnualRevenue = :d * 2]));
		System.assertEquals('5', names([SELECT Name FROM Account WHERE AnnualRevenue = :2 * d]));
		System.assertEquals('7', names([SELECT Name FROM Account WHERE NumberOfEmployees = :i + 2 * 3]));
		System.assertEquals('5', names([SELECT Name FROM Account WHERE NumberOfEmployees = :2 * 3 - i]));
		System.assertEquals('6', names([SELECT Name FROM Account WHERE NumberOfEmployees = :acc.NumberOfEmployees * 3]));
		System.assertEquals('8', names([SELECT Name FROM Account WHERE NumberOfEmployees = :xs.size() * 4]));
		Boolean yes = true; Boolean no = false; String none = null;
		System.assertEquals('4', names([SELECT Name FROM Account WHERE NumberOfEmployees = :i + 1 << 1]));
		System.assertEquals('3', names([SELECT Name FROM Account WHERE NumberOfEmployees = :seven >> 1]));
		System.assertEquals('1', names([SELECT Name FROM Account WHERE NumberOfEmployees = :seven >>> 2 AND Name != 'x']));
		System.assertEquals('5', names([SELECT Name FROM Account WHERE NumberOfEmployees = :seven & 5 AND Name != '6']));
		System.assertEquals('4', names([SELECT Name FROM Account WHERE NumberOfEmployees = :(i + 1) * 2]));
		System.assertEquals('6', names([SELECT Name FROM Account WHERE NumberOfEmployees = :2 * (i + 2) ORDER BY Name LIMIT 1]));
		System.assertEquals('5', names([SELECT Name FROM Account WHERE NumberOfEmployees = :-i * 2 + seven]));
		System.assertEquals('8', names([SELECT Name FROM Account WHERE Name = :none ?? '8']));
		System.assertEquals('9', names([SELECT Name FROM Account WHERE Name = :seven > 6 ? '9' : '1']));
		System.assertEquals(0, [SELECT COUNT() FROM Account WHERE IsDeleted = :yes && yes]);
		System.assertEquals(9, [SELECT COUNT() FROM Account WHERE IsDeleted = :yes && no]);
		System.assertEquals(9, [SELECT COUNT() FROM Account WHERE IsDeleted = :no && no || no]);
		System.assertEquals(9, [SELECT COUNT() FROM Account WHERE IsDeleted = :seven < 3 AND Name != 'x']);
		System.assertEquals('2', names([SELECT Name FROM Account WHERE NumberOfEmployees = :i * 2 AND Name = '2']));
		System.assertEquals('', names([SELECT Name FROM Account WHERE NumberOfEmployees = :i * 2 AND Name = '3']));
		System.assertEquals('24', names([SELECT Name FROM Account WHERE NumberOfEmployees IN (:i * 2, :i * 4) ORDER BY Name]));
		System.assertEquals('29', names([SELECT Name FROM Account WHERE (NumberOfEmployees = :i * 2) OR NumberOfEmployees = 9 ORDER BY Name]));
		System.assertEquals('45', names([SELECT Name FROM Account ORDER BY Name LIMIT :i * 2 OFFSET :i * 3]));
		System.assertEquals('45', names([SELECT Name FROM Account ORDER BY Name LIMIT :seven / 3 OFFSET :3 * i]));
	}
	@IsTest static void routes() {
		Integer i = 2;
		System.assertEquals(6, new Nested().six());
		System.assertEquals(1, [SELECT Id FROM Account WHERE NumberOfEmployees = :i * 2].size());
		System.assertEquals(1, [SELECT COUNT() FROM Account WHERE NumberOfEmployees = :i * 2]);
		System.assertEquals('4', [SELECT Name FROM Account WHERE NumberOfEmployees = :i * 2].Name);
		String loopNames = '';
		for (Account a : [SELECT Name FROM Account WHERE NumberOfEmployees > :i * 4]) { loopNames += a.Name; }
		System.assertEquals('9', loopNames);
		System.assertEquals(0, typed(i).size());
		Database.QueryLocator locator = Database.getQueryLocator([SELECT Name FROM Account WHERE NumberOfEmployees = :i * 2]);
		System.assertEquals('4', String.valueOf(locator.iterator().next().get('Name')));
		Contact c = new Contact(LastName = 'x');
		insert c;
		System.assertEquals('6', [SELECT Title FROM Contact WHERE Id = :c.Id].Title);
	}
	@IsTest static void dynamicQueries() {
		Integer i = 2;
		for (String bind : new List<String>{ ':i * 2', ':i / 2' }) {
			String text = 'SELECT Name FROM Account WHERE NumberOfEmployees = ' + bind;
			String symbol = bind.contains('*') ? '*' : '/';
			String message = '';
			try { Database.query(text); } catch (QueryException e) { message = e.getMessage(); }
			System.assert(message.contains('unexpected token: \'' + symbol + '\''), bind + ' query: ' + message);
			message = '';
			try { Database.getQueryLocator(text); } catch (QueryException e) { message = e.getMessage(); }
			System.assert(message.contains('unexpected token: \'' + symbol + '\''), bind + ' locator: ' + message);
			message = '';
			try { Database.countQuery(text.replace('Name FROM', 'COUNT() FROM')); } catch (QueryException e) { message = e.getMessage(); }
			System.assert(message.contains('unexpected token: \'' + symbol + '\''), bind + ' countQuery: ' + message);
		}
	}
}`,
			})
		})
	}
}
