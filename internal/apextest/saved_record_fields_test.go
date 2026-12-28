package apextest

import (
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

// NATIVE parents_and_totals_rows/org.tsv TprReadCaseT.defaultOwner, TprMixT.savedVariable
// Exercise the same save through a list, including a supplied owner and a query.
func TestSaveKeepsDefaultOwnerOnTriggerRows(t *testing.T) {
	root := t.TempDir()
	writeTriggerMethodsSource(t, root, "CheckOwner.trigger", `trigger CheckOwner on Contact (before insert, after insert) {
		for (Contact c : Trigger.new) System.assertEquals(UserInfo.getUserId(), c.OwnerId);
	}`, "67.0")
	writeTriggerMethodsSource(t, root, "SaveTest.cls", `@IsTest private class SaveTest {
		@IsTest static void save() {
			Contact a = new Contact(LastName='A');
			Contact b = new Contact(LastName='B', OwnerId=UserInfo.getUserId());
			List<Contact> rows = new List<Contact>{ a, b };
			Database.insert(rows);
			System.assertEquals(null, a.OwnerId);
			System.assertEquals(UserInfo.getUserId(), b.OwnerId);
			System.assertEquals('Contact:{LastName=A, Id=' + a.Id + '}', String.valueOf(a));
			Contact saved = [SELECT Id, LastName, OwnerId FROM Contact WHERE Id = :a.Id];
			System.assertEquals(UserInfo.getUserId(), saved.OwnerId);
			System.assert(String.valueOf(saved).startsWith('Contact:{Id='));
			update rows;
			System.assertEquals(null, a.OwnerId);
			System.assertEquals(UserInfo.getUserId(), b.OwnerId);
		}
	}`, "67.0")
	for _, bound := range []bool{false, true} {
		restore := vm.SetBoundTier(bound)
		run := Run(loadTestIndex(t, root), Options{NoDiskCache: true})
		restore()
		if !run.Summary().OK() || run.Summary().Total != 1 {
			t.Errorf("bound=%t: %s", bound, firstRunProblem(run))
		}
	}
}
