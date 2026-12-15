package apextest

import (
	"slices"
	"strconv"
	"strings"
	"testing"
)

func auditMillis(t *testing.T, field string) int64 {
	t.Helper()
	n, err := strconv.ParseInt(field, 10, 64)
	if err != nil || strconv.FormatInt(n, 10) != field || n <= 0 || n%1000 != 0 {
		t.Fatalf("invalid whole-second audit timestamp %q", field)
	}
	return n
}

func TestCreatedDateOverridesNativeTimestamps(t *testing.T) {
	t.Run("clock boundary", func(t *testing.T) {
		runVMCoreSavedTest(t, "OverrideClock.cls", []byte(`@IsTest private class OverrideClock {
			@IsTest static void checkStamp() {
				insert new Account(Name='Clock');
				Account original = [SELECT Id, LastModifiedDate FROM Account];
				Long second = original.LastModifiedDate.getTime() / 1000;
				while (System.currentTimeMillis() / 1000 == second) {}
				Long checkpoint = System.currentTimeMillis() / 1000;
				Test.setCreatedDate(original.Id, Datetime.newInstanceGmt(2000, 1, 1, 0, 0, 0));
				Account observed = [SELECT LastModifiedDate, SystemModstamp FROM Account WHERE Id = :original.Id];
				System.assertEquals(original.LastModifiedDate, observed.LastModifiedDate);
				System.assertEquals(checkpoint * 1000, observed.SystemModstamp.getTime());
			}
		}`), nil, "62.0", vmCoreNativeObservation{Method: "checkStamp", Status: "pass"})
	})
	// Translate only the generated LastModifiedDate and SystemModstamp.
	// Preserve every explicit creation date and all millisecond remainders.
	offsets := func(t *testing.T, message string) (int64, string) {
		t.Helper()
		payload, ok := strings.CutPrefix(message, "Assertion Failed: T4|TEST2|")
		records := strings.Split(payload, ";")
		if !ok || len(records) != 3 {
			t.Fatal("invalid setCreatedDate observation", message)
		}
		var start int64
		for i, record := range records {
			fields := strings.Split(record, ":")
			if len(fields) != 6 {
				t.Fatal("invalid audit record", record)
			}
			created := auditMillis(t, fields[0])
			for field := 1; field <= 2; field++ {
				value := auditMillis(t, fields[field])
				if value < created {
					t.Fatal("audit clock precedes the assigned creation date")
				}
				if i == 0 && field == 1 {
					start = value
				}
				fields[field] = strconv.FormatInt(value-start, 10)
			}
			records[i] = strings.Join(fields, ":")
		}
		return start, strings.Join(records, ";")
	}
	checkRepeatedSavedAssertions(t, "U0209", "re_timestamps/project/force-app/main/default/classes", 50, 68, []string{"TsProbe.setCreatedDate"}, func(t *testing.T, got string, native []string) {
		var starts []int64
		var observed []string
		for _, row := range native {
			start, values := offsets(t, row)
			starts = append(starts, start)
			observed = append(observed, values)
		}
		start, actual := offsets(t, got)
		checkNativeConstant(t, "transaction start", start, starts)
		if !slices.Contains(observed, actual) {
			t.Fatalf("dated fields and audit offsets %s, native %v", actual, observed)
		}
	})
}

func TestSetCreatedDatePreservesSetupReplicationWindow(t *testing.T) {
	runVMCoreSavedTest(t, "SetupClock.cls", []byte(`@IsTest private class SetupClock {
		@TestSetup static void setup() {
			Long second = System.currentTimeMillis() / 1000;
			while (System.currentTimeMillis() / 1000 == second) {}
			insert new Account(Name='Clock');
		}
		@IsTest static void checkWindow() {
			Account original = [SELECT Id, SystemModstamp FROM Account];
			Datetime stamp = original.SystemModstamp;
			System.assert(System.now() < stamp);
			System.assertEquals(new List<Id>{original.Id}, Database.getUpdated('Account', stamp, stamp).getIds(), 'before override');
			Test.setCreatedDate(original.Id, Datetime.newInstanceGmt(2000, 1, 1, 0, 0, 0));
			System.assertEquals(new List<Id>{original.Id}, Database.getUpdated('Account', stamp, stamp).getIds(), 'after override');
			System.assertEquals(stamp, [SELECT SystemModstamp FROM Account].SystemModstamp);
			Datetime later = stamp.addSeconds(1);
			Long target = later.getTime();
			while (System.currentTimeMillis() < target) {}
			Test.setCreatedDate(original.Id, Datetime.newInstanceGmt(2001, 1, 1, 0, 0, 0));
			System.assertEquals(later, [SELECT SystemModstamp FROM Account].SystemModstamp);
			System.assertEquals(new List<Id>{original.Id}, Database.getUpdated('Account', later, later).getIds());
		}
	}`), nil, "62.0", vmCoreNativeObservation{Method: "checkWindow", Status: "pass"})
}
