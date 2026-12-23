package apextest

import "testing"

// NATIVE a_when a_whenfor s_when s_whenfor internal/apextest/testdata/conformance/soql_bind_operands/org.tsv anonymous and saved 50.0, 62.0, 67.0, 68.0
func TestSOQLBindOfSwitchBranchVariable(t *testing.T) {
	for _, api := range []string{"50.0", "62.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			runBindClasses(t, api, map[string]string{
				"WhenBind.trigger": `trigger WhenBind on Account (after insert) {
	for (SObject o : Trigger.new) {
		switch on o {
			when Account acc { WhenBindTest.seen = [SELECT Name FROM Account WHERE Id = :acc.Id].Name; }
		}
	}
}`,
				"WhenBindTest.cls": `@IsTest private class WhenBindTest {
	public static String seen;
	class Nested {
		Integer count(SObject o) {
			switch on o {
				when Account acc { if (acc != null) { return [SELECT COUNT() FROM Contact WHERE AccountId = :acc.Id]; } }
				when Contact con {
					Integer n = 0;
					for (Account a : [SELECT Id FROM Account WHERE Id = :con.AccountId]) { n += 10; }
					return n;
				}
				when else { return -1; }
			}
			return -2;
		}
	}
	@IsTest static void run() {
		Account a = new Account(Name = 'one');
		insert a;
		System.assertEquals('one', seen);
		Contact c = new Contact(LastName = 'x', AccountId = a.Id);
		insert c;
		System.assertEquals(1, new Nested().count(a));
		System.assertEquals(10, new Nested().count(c));
		System.assertEquals(-1, new Nested().count(new Lead()));
	}
}`,
			})
		})
	}
}
