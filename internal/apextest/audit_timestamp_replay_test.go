package apextest

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestBackdatePreservesDeletionWindow(t *testing.T) {
	root := reProject(t, "re_timestamps", "67.0")
	classes := filepath.Join(root, "force-app", "main", "default", "classes")
	writeFile(t, filepath.Join(classes, "DeletionWindowTest.cls"), `
@IsTest
private class DeletionWindowTest {
    @IsTest static void backdateDeletedRecord() {
        Account a = new Account(Name = 'Deleted');
        insert a;
        delete a;
        Datetime start = System.now().addMinutes(-1), finish = System.now().addMinutes(1);
        List<Database.DeletedRecord> before = Database.getDeleted('Account', start, finish).getDeletedRecords();
        System.assertEquals(1, before.size());
        System.assertEquals(a.Id, before[0].getId());
        Datetime deletion = before[0].getDeletedDate();
        System.assertEquals(0, Database.getDeleted('Account', start, deletion).getDeletedRecords().size());
        while (System.now().getTime() < deletion.getTime() + 1500) {}
        String exceptionType;
        try {
            Test.setCreatedDate(a.Id, start.addDays(-1));
        } catch (Exception ex) {
            exceptionType = ex.getTypeName();
        }
        System.assertEquals('System.NoDataFoundException', exceptionType);
        List<Database.DeletedRecord> afterRows = Database.getDeleted('Account', start, finish).getDeletedRecords();
        System.assertEquals(1, afterRows.size());
        System.assertEquals(a.Id, afterRows[0].getId());
        List<Database.DeletedRecord> original = Database.getDeleted('Account', start, deletion).getDeletedRecords();
        System.assertEquals(before[0].getDeletedDate(), afterRows[0].getDeletedDate());
        System.assertEquals(0, original.size());
    }
}`)
	writeFile(t, filepath.Join(classes, "DeletionWindowTest.cls-meta.xml"), gapClassMeta("67.0"))
	run := Run(loadTestIndex(t, root), Options{SelectedClasses: []string{"DeletionWindowTest"}, NoDiskCache: true})
	if got := run.Summary(); got.Total != 1 || got.Passed != 1 {
		for _, suite := range run.Suites {
			for _, test := range suite.Cases {
				t.Logf("%+v", test.Problem)
			}
		}
		t.Fatalf("deletion window: %+v", got)
	}
}

func TestBackdateUsesTestSetupClock(t *testing.T) {
	root := reProject(t, "re_timestamps", "67.0")
	writeFile(t, filepath.Join(root, "glade.yml"), "test:\n  clock:\n    start: '2026-08-01T07:03:43Z'\n")
	classes := filepath.Join(root, "force-app", "main", "default", "classes")
	writeFile(t, filepath.Join(classes, "SetupClockTest.cls"), `
@IsTest
private class SetupClockTest {
    @TestSetup static void seed() {
        Long until = System.now().getTime() + 2000;
        while (System.now().getTime() < until) {}
        insert new Account(Name = 'Seed');
    }

    @IsTest static void aBackdateAndAdvance() {
        Account seed = verifyBackdate();
        Datetime later = seed.SystemModstamp.addSeconds(1);
        while (System.now().getTime() < later.getTime() + 500) {}
        Datetime endWindow = later.addMinutes(1);
        System.assert(!Database.getUpdated('Account', later, endWindow).getIds().contains(seed.Id));
        Long callTime = System.now().getTime();
        Test.setCreatedDate(seed.Id, seed.CreatedDate.addDays(-1));
        Account refreshed = [SELECT SystemModstamp FROM Account WHERE Id = :seed.Id];
        System.assertEquals(callTime - Math.mod(callTime, 1000), refreshed.SystemModstamp.getTime());
        System.assert(Database.getUpdated('Account', later, endWindow).getIds().contains(seed.Id));
    }

    @IsTest static void bBackdateInSibling() {
        verifyBackdate();
    }

    private static Account verifyBackdate() {
        System.assertEquals(Datetime.newInstanceGmt(2026, 8, 1, 7, 3, 43), System.now());
        Account before = [SELECT Id, CreatedDate, LastModifiedDate, SystemModstamp FROM Account WHERE Name = 'Seed'];
        Datetime start = before.SystemModstamp.addSeconds(-1);
        Datetime finish = before.SystemModstamp.addSeconds(1);
        System.assert(Database.getUpdated('Account', start, finish).getIds().contains(before.Id));
        Datetime backdated = before.CreatedDate.addDays(-1);
        Test.setCreatedDate(before.Id, backdated);
        Account after = [SELECT CreatedDate, LastModifiedDate, SystemModstamp FROM Account WHERE Id = :before.Id];
        Boolean stillUpdated = Database.getUpdated('Account', start, finish).getIds().contains(before.Id);
        System.assertEquals(backdated, after.CreatedDate);
        System.assertEquals(before.LastModifiedDate, after.LastModifiedDate);
        System.assertEquals(before.SystemModstamp, after.SystemModstamp, 'still in update window: ' + stillUpdated);
        System.assert(stillUpdated);
        return before;
    }
}`)
	writeFile(t, filepath.Join(classes, "SetupClockTest.cls-meta.xml"), gapClassMeta("67.0"))

	index := loadTestIndex(t, root)
	for _, mode := range []struct {
		name            string
		parallelMethods bool
	}{
		{name: "class journal"},
		{name: "method worker", parallelMethods: true},
	} {
		t.Run(mode.name, func(t *testing.T) {
			run := Run(index, Options{
				SelectedClasses: []string{"SetupClockTest"},
				NoDiskCache:     true,
				Parallelism:     1,
				ParallelMethods: mode.parallelMethods,
			})
			if got := run.Summary(); got.Total != 2 || got.Passed != 2 {
				for _, suite := range run.Suites {
					for _, test := range suite.Cases {
						t.Logf("%s: %+v", test.MethodName, test.Problem)
					}
				}
				t.Fatalf("setup clock: %+v", got)
			}
		})
	}
}

// Replay the named Apex assertions at the wall-clock seconds of the captured
// writes. The expected messages include every epoch, row name and remainder.
func TestAuditTimestampClockReplay(t *testing.T) {
	rows := readReleaseGateTSV(t, filepath.Join("testdata", "conformance", "re_timestamps", "clock_replay", "org.tsv"), "method,api,clock_start,advance_before,message")
	byCase := make(map[string][]string, len(rows))
	for _, row := range rows {
		byCase[row[1]+"/"+row[0]] = row
	}
	methods := []string{"oneBatch", "updateSameTransaction", "twoStatements", "setCreatedDate", "delayedSetCreatedDate"}
	if len(rows) != 19*len(methods) {
		t.Fatalf("unexpected number of native observations: %d", len(rows))
	}
	for major := 50; major <= 68; major++ {
		api := fmt.Sprintf("%d.0", major)
		for _, method := range methods {
			key := api + "/" + method
			t.Run(key, func(t *testing.T) {
				row, ok := byCase[key]
				if !ok {
					t.Fatal("missing native observation")
				}
				root := reProject(t, "re_timestamps", api)
				writeFile(t, filepath.Join(root, "glade.yml"), fmt.Sprintf("test:\n  clock:\n    start: '%s'\n", row[2]))
				if row[3] != "" {
					waitBeforeTimestampWrite(t, root, method, row[2], row[3])
				}
				run := Run(loadTestIndex(t, root), Options{SelectedClasses: []string{"TsProbe"}, SelectedMethod: method, NoDiskCache: true, Parallelism: 1})
				if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
					t.Fatalf("expected one test method: %+v", run.Summary())
				}
				problem := run.Suites[0].Cases[0].Problem
				if problem == nil || problem.Type != "System.AssertException" || problem.Message != row[4] {
					t.Fatalf("got %+v, want System.AssertException %q", problem, row[4])
				}
			})
		}
	}
}

// Reproduce a second boundary between two writes in the selected test method.
func waitBeforeTimestampWrite(t *testing.T, root, method, clock, statement string) {
	t.Helper()
	start, err := time.Parse(time.RFC3339Nano, clock)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, "force-app", "main", "default", "classes", "TsProbe.cls")
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	declaration := "static void " + method + "() {"
	head, body, found := strings.Cut(string(raw), declaration)
	if !found {
		t.Fatalf("missing fixture method %s", method)
	}
	target := "\n        " + statement + "\n"
	before, after, found := strings.Cut(body, target)
	if !found || strings.Contains(before, "@IsTest") {
		t.Fatalf("missing statement %q in %s", statement, method)
	}
	wait := fmt.Sprintf("\n        while (System.now().getTime() < %dL) {}", start.Add(time.Second).UnixMilli())
	writeFile(t, path, head+declaration+before+wait+target+after)
}
