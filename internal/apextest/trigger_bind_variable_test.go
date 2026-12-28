package apextest

import "testing"

// NATIVE qualifiedBind trigger_variable_access/org.tsv:2-9 istest 50.0, 62.0, 67.0, 68.0
func TestTriggerBindsItsVariableThroughThis(t *testing.T) {
	inBothTiers(t, func(t *testing.T) {
		for _, operand := range []string{"pattern", "this.pattern", "ThIs.pattern"} {
			t.Run(operand, func(t *testing.T) {
				root := t.TempDir()
				writeTriggerMethodsSource(t, root, "OwnBind.trigger", `trigger OwnBind on Account (before insert) {
					String pattern = Trigger.new[0].Name;
					if (pattern != null) {
						List<Account> hits = [SELECT Id FROM Account WHERE Name = :`+operand+`];
						for (Account a : Trigger.new) a.Description = String.valueOf(hits.size());
					}
				}`, "67.0")
				writeTriggerMethodsSource(t, root, "OwnBindTest.cls", `@IsTest private class OwnBindTest {
					@IsTest static void read() {
						Account first = new Account(Name = 'bind');
						insert first;
						Account second = new Account(Name = 'bind');
						insert second;
						System.assertEquals('0', [SELECT Description FROM Account WHERE Id = :first.Id].Description);
						System.assertEquals('1', [SELECT Description FROM Account WHERE Id = :second.Id].Description);
					}
				}`, "67.0")
				if operand == "pattern" {
					checkSingleMethodRun(t, root)
					return
				}
				checkTriggerPlatformFault(t, root, "493850942")
			})
		}
	})
}
