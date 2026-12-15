package apextest

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

// The paired Salesforce controls at f3de5a19b4b3f2705e44b43bafb89f3971428215,
// re_timestamps/clock_replay/org.tsv:2 and re_timestamps/eligibility/org.tsv:2,
// distinguish backdating one live test row from denied writes. This clock is
// chosen independently of the archived observations.
func TestBackdatingRefreshesOnlyTheTargetSystemModstamp(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"68.0"}`)
	writeFile(t, filepath.Join(root, "glade.yml"), "test:\n  clock:\n    start: '2027-02-03T04:05:06.500Z'\n")
	classes := filepath.Join(root, "force-app/main/default/classes")
	for major := 50; major <= 68; major++ {
		name := fmt.Sprintf("BackdateAudit%d", major)
		writeFile(t, filepath.Join(classes, name+".cls-meta.xml"), gapClassMeta(fmt.Sprintf("%d.0", major)))
		writeFile(t, filepath.Join(classes, name+".cls"), strings.ReplaceAll(`
@IsTest private class BackdateAudit {
    @TestSetup static void setup() {
        insert new List<Account>{new Account(Name='Changed'), new Account(Name='Untouched')};
    }
    @IsTest static void backdate() {
        Account target = [SELECT Id FROM Account WHERE Name='Changed'];
        while (System.now().getTime() < 1801627508100L) {}
        Test.setCreatedDate(target.Id, Datetime.newInstance(1577934245678L));
        List<Account> rows = [SELECT CreatedDate, LastModifiedDate, SystemModstamp FROM Account ORDER BY Name];
        System.assertEquals(2, rows.size());
        System.assertEquals(1577934245000L, rows[0].CreatedDate.getTime());
        System.assertEquals(1801627506000L, rows[0].LastModifiedDate.getTime());
        System.assertEquals(1801627508000L, rows[0].SystemModstamp.getTime());
        System.assertEquals(1801627506000L, rows[1].CreatedDate.getTime());
        System.assertEquals(1801627506000L, rows[1].LastModifiedDate.getTime());
        System.assertEquals(1801627506000L, rows[1].SystemModstamp.getTime());

        delete target;
        Account removed = [SELECT CreatedDate, SystemModstamp FROM Account WHERE Id=:target.Id ALL ROWS];
        while (System.now().getTime() < 1801627509500L) {}
        try {
            Test.setCreatedDate(target.Id, Datetime.newInstance(1623053350321L));
            System.assert(false, 'deleted row accepted');
        } catch (System.NoDataFoundException ex) {}
        Account retained = [SELECT CreatedDate, SystemModstamp FROM Account WHERE Id=:target.Id ALL ROWS];
        System.assertEquals(removed.CreatedDate, retained.CreatedDate);
        System.assertEquals(removed.SystemModstamp, retained.SystemModstamp);
        try {
            Test.setCreatedDate(UserInfo.getUserId(), Datetime.newInstance(1577934245678L));
            System.assert(false, 'existing user accepted');
        } catch (System.NoDataFoundException ex) {}
    }
}`, "class BackdateAudit", "class "+name))

		name = fmt.Sprintf("BackdateEligibility%d", major)
		writeFile(t, filepath.Join(classes, name+".cls-meta.xml"), gapClassMeta(fmt.Sprintf("%d.0", major)))
		writeFile(t, filepath.Join(classes, name+".cls"), strings.ReplaceAll(`
@IsTest private class BackdateEligibility {
    private static String deniedBackdate(Id recordId) {
        Long start = System.now().getTime();
        while (System.now().getTime() - start < 1500) {}
        try {
            Test.setCreatedDate(recordId, Datetime.newInstanceGmt(2020, 1, 2, 3, 4, 5));
            return 'allowed';
        } catch (Exception ex) {
            return ex.getTypeName() + '|' + ex.getMessage();
        }
    }

    private static String missingTestRecord(Id recordId) {
        return 'System.NoDataFoundException|The sObject with the ID ' + String.valueOf(recordId)
            + ' isn’t part of this transaction. Provide the ID of an sObject that this test method created.';
    }

    @IsTest static void deletedAccount() {
        Account a = new Account(Name='Deleted');
        insert a;
        delete a;
        Account initial = [SELECT CreatedDate, SystemModstamp FROM Account WHERE Id = :a.Id ALL ROWS];
        System.assertEquals(missingTestRecord(a.Id), deniedBackdate(a.Id));
        Account finalRow = [SELECT CreatedDate, SystemModstamp FROM Account WHERE Id = :a.Id ALL ROWS];
        System.assertEquals(initial.CreatedDate, finalRow.CreatedDate);
        System.assertEquals(initial.SystemModstamp, finalRow.SystemModstamp);
    }

    @IsTest(SeeAllData=true) static void allDataAccount() {
        Account a = new Account(Name='Visible');
        insert a;
        Account initial = [SELECT CreatedDate, SystemModstamp FROM Account WHERE Id = :a.Id];
        System.assertEquals('System.NoAccessException|Test methods with seeAllData=true don’t support Test.setCreatedDate().', deniedBackdate(a.Id));
        Account finalRow = [SELECT CreatedDate, SystemModstamp FROM Account WHERE Id = :a.Id];
        System.assertEquals(initial.CreatedDate, finalRow.CreatedDate);
        System.assertEquals(initial.SystemModstamp, finalRow.SystemModstamp);
    }

    @IsTest static void existingUser() {
        Id actor = UserInfo.getUserId();
        User initial = [SELECT CreatedDate, SystemModstamp FROM User WHERE Id = :actor];
        System.assertEquals(missingTestRecord(actor), deniedBackdate(actor));
        User finalRow = [SELECT CreatedDate, SystemModstamp FROM User WHERE Id = :actor];
        System.assertEquals(initial.CreatedDate, finalRow.CreatedDate);
        System.assertEquals(initial.SystemModstamp, finalRow.SystemModstamp);
    }
}`, "class BackdateEligibility", "class "+name))
	}
	run := Run(loadTestIndex(t, root), Options{Parallelism: 1})
	if got := run.Summary(); got.Total != 4*19 || got.Passed != 4*19 {
		for _, suite := range run.Suites {
			for _, c := range suite.Cases {
				if c.Problem != nil {
					t.Errorf("%s: %s", c.Name, c.Problem.Message)
				}
			}
		}
		t.Fatalf("backdating observations: %+v", got)
	}
}

// Each test method starts with a fresh clock, but the setup records keep their
// audit timestamps. Backdating must preserve the target in its update window.
func TestBackdatingPreservesNewerSetupSystemModstamp(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"68.0"}`)
	writeFile(t, filepath.Join(root, "glade.yml"), "test:\n  clock:\n    start: '2027-02-03T04:05:06.500Z'\n")
	classes := filepath.Join(root, "force-app/main/default/classes")
	for _, major := range []int{50, 68} {
		name := fmt.Sprintf("BackdateSetup%d", major)
		writeFile(t, filepath.Join(classes, name+".cls-meta.xml"), gapClassMeta(fmt.Sprintf("%d.0", major)))
		writeFile(t, filepath.Join(classes, name+".cls"), strings.ReplaceAll(`
@IsTest private class BackdateSetup {
    @TestSetup static void setup() {
        Long start = System.now().getTime();
        while (System.now().getTime() - start < 3000) {}
        insert new Account(Name='Backdate setup');
    }

    @IsTest static void preserveUpdateWindow() {
        Account initial = [SELECT Id, LastModifiedDate, SystemModstamp FROM Account];
        Datetime startTime = initial.SystemModstamp;
        Datetime endTime = startTime.addSeconds(1);
        System.assertEquals(1801627509000L, startTime.getTime());
        System.assert(Database.getUpdated('Account', startTime, endTime).getIds().contains(initial.Id));

        Datetime backdate = Datetime.newInstanceGmt(2020, 1, 2, 3, 4, 5);
        Test.setCreatedDate(initial.Id, backdate);

        Account updated = [SELECT CreatedDate, LastModifiedDate, SystemModstamp FROM Account];
        System.assertEquals(backdate, updated.CreatedDate);
        System.assertEquals(initial.LastModifiedDate, updated.LastModifiedDate);
        Boolean inWindow = Database.getUpdated('Account', startTime, endTime).getIds().contains(initial.Id);
        System.assert(updated.SystemModstamp >= startTime && inWindow,
            'SystemModstamp before=' + startTime + ', after=' + updated.SystemModstamp + ', in window=' + inWindow);

        Datetime later = startTime.addSeconds(2);
        while (System.now().getTime() < later.getTime() + 100) {}
        Test.setCreatedDate(initial.Id, backdate.addDays(1));
        Account advanced = [SELECT SystemModstamp FROM Account WHERE Id = :initial.Id];
        System.assertEquals(later, advanced.SystemModstamp);
        System.assert(Database.getUpdated('Account', later, later.addSeconds(1)).getIds().contains(initial.Id));
    }
}`, "class BackdateSetup", "class "+name))
	}
	run := Run(loadTestIndex(t, root), Options{Parallelism: 1})
	if summary := run.Summary(); summary.Total != 2 || summary.Passed != 2 {
		for _, suite := range run.Suites {
			for _, c := range suite.Cases {
				if c.Problem != nil {
					t.Errorf("%s: %s", c.Name, c.Problem.Message)
				}
			}
		}
		t.Fatalf("backdating setup records: %+v", summary)
	}
}
