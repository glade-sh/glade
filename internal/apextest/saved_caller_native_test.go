package apextest

import "testing"

// An error that a trigger adds to a record of the caller's list stays on that
// record and refuses nothing. Its Id comes when the whole statement ends.
func TestSaveLeavesErrorsOnTheCallersRecords(t *testing.T) {
	inBothTiers(t, func(t *testing.T) { compareSaveAnswers(t, "errors_on_the_callers_records") })
}

// A statement reads the property that holds its records once and never sets it.
func TestSaveReadsAPropertyOnce(t *testing.T) {
	compareSaveAnswers(t, "property_as_the_saved_variable")
}

// Each statement returns its own Id, even when a trigger saves the same
// instance. Only Trigger.new has the outer Id while the trigger runs.
func TestNestedSaveReturnsItsOwnID(t *testing.T) {
	const trigger = "force-app/main/default/triggers/SaveAgain.trigger"
	const api = "68.0"
	inBothTiers(t, func(t *testing.T) {
		index := flowRefsIndex(t, api, map[string]string{
			"SaveAgainState": `public class SaveAgainState {
    public static Account caller;
    public static Id outerId, innerId;
}`,
			"SaveAgainTest": `@IsTest private class SaveAgainTest {
    @IsTest static void repeatedAcrossBatches() {
        Account a = new Account(Name = 'first and last');
        List<Account> rows = new List<Account>{a};
        for (Integer i = 1; i < 200; i++) { rows.add(new Account(Name = 'row ' + i)); }
        rows.add(a);
        try {
            Database.insert(rows, false);
            System.assert(false, 'repeated instance accepted');
        } catch (ListException e) {
            System.assertEquals(null, SaveAgainState.outerId);
            System.assertEquals(null, a.Id);
            System.assertEquals(0, [SELECT COUNT() FROM Account]);
        }
    }
    @IsTest static void save() {
        Account a = new Account(Name = 'twice');
        SaveAgainState.caller = a;
        insert a;
        System.assertEquals(SaveAgainState.outerId, a.Id);
        System.assertNotEquals(null, SaveAgainState.innerId);
        System.assertNotEquals(a.Id, SaveAgainState.innerId);
        System.assertEquals(2, [SELECT COUNT() FROM Account WHERE Name = 'twice']);
        System.assertEquals(null, [SELECT AccountId FROM Contact WHERE LastName = 'child'].AccountId);
    }
}`,
		}, map[string]string{
			trigger: `trigger SaveAgain on Account (after insert) {
    if (SaveAgainState.outerId == null) {
        SaveAgainState.outerId = Trigger.new[0].Id;
        Account held = SaveAgainState.caller;
        insert new Contact(LastName = 'child', AccountId = held.Id);
        insert held;
        SaveAgainState.innerId = held.Id;
    }
}`,
			trigger + "-meta.xml": "<ApexTrigger><apiVersion>" + api + "</apiVersion></ApexTrigger>",
		})
		ran := 0
		for _, suite := range Run(index, Options{SelectedClasses: []string{"SaveAgainTest"}, NoDiskCache: true}).Suites {
			for _, c := range suite.Cases {
				ran++
				if c.Problem != nil {
					t.Error(c.Problem.Message)
				}
			}
		}
		if ran != 2 {
			t.Fatalf("ran %d methods, want 2", ran)
		}
	})
}
