package vm_test

import (
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

// System.runAs inserts an unsaved User and writes the new Id into the caller's
// record. A static can hold that record, so the strict heap check must not
// keep pricing the static graph from before the write.
func TestStrictHeapRunAsUnsavedUserHeldByStatic(t *testing.T) {
	defer vm.SetHeapFullWalkVerification(true, false)()
	report := runGuestFLSProject(t, map[string]string{"HeapRunAsStaticTest.cls": `@IsTest
private class HeapRunAsStaticTest {
    static User held;
    static List<User> heldList = new List<User>();

    static User fresh(String tag) {
        Profile p = [SELECT Id FROM Profile WHERE Name = 'Standard User' LIMIT 1];
        return new User(Alias = 'jdoe', Email = 'owned@example.invalid', EmailEncodingKey = 'UTF-8',
            LanguageLocaleKey = 'en_US', LastName = 'Doe', LocaleSidKey = 'en_US', ProfileId = p.Id,
            TimeZoneSidKey = 'America/Los_Angeles', Username = 'heaprunas.' + tag + '@example.invalid');
    }

    @IsTest static void staticField() {
        held = fresh('field');
        Integer n = 0;
        n++;
        System.runAs(held) {
            n++;
        }
        n++;
        System.assertNotEquals(null, held.Id);
        System.assertEquals(3, n);
    }

    @IsTest static void staticList() {
        heldList.add(fresh('l0'));
        heldList.add(fresh('l1'));
        Integer n = 0;
        n++;
        System.runAs(heldList[1]) {
            n++;
        }
        n++;
        System.assertNotEquals(null, heldList[1].Id);
        System.assertEquals(3, n);
    }
}
`})
	if got := report.Summary(); got.Total != 2 || got.Passed != 2 || got.Errors != 0 {
		logGuestFLSProblems(t, report)
		t.Fatalf("runAs on a User held by a static: %+v", got)
	}
}
