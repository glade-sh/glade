package vm

import (
	"strconv"
	"testing"
	"time"
)

// The native controls in re_timestamps/set_created_date_audit read both rows
// before and after a clock boundary. Advance the VM clock between those reads.
func TestSetCreatedDateAuditFieldsAcrossClockBoundary(t *testing.T) {
	for version := 50; version <= 68; version++ {
		api := strconv.Itoa(version) + ".0"
		t.Run(api, func(t *testing.T) {
			machine, run := createdDateTestMachine(t, api)
			run(`
insert new List<Account>{new Account(Name='A'), new Account(Name='B')};
List<Account> initial = [SELECT Id, CreatedDate, LastModifiedDate, SystemModstamp FROM Account ORDER BY Name];
`)
			machine.AdvanceDeterministicTime(2250 * time.Millisecond)
			run(`
Datetime backdated = Datetime.newInstanceGmt(2000, 1, 1, 0, 0, 0);
Datetime checkpoint = System.now();
Test.setCreatedDate(initial[0].Id, backdated);
List<Account> observed = [SELECT Id, CreatedDate, LastModifiedDate, SystemModstamp FROM Account ORDER BY Name];
System.assertEquals(backdated, observed[0].CreatedDate);
System.assertEquals(initial[0].LastModifiedDate, observed[0].LastModifiedDate);
System.assert(observed[0].SystemModstamp > initial[0].SystemModstamp, 'touched SystemModstamp must advance');
System.assertEquals(checkpoint.getTime() / 1000, observed[0].SystemModstamp.getTime() / 1000);
System.assertEquals(0L, Math.mod(observed[0].SystemModstamp.getTime(), 1000L));
System.assertEquals(initial[1].CreatedDate, observed[1].CreatedDate);
System.assertEquals(initial[1].LastModifiedDate, observed[1].LastModifiedDate);
System.assertEquals(initial[1].SystemModstamp, observed[1].SystemModstamp);
`)
			machine.AdvanceDeterministicTime(2 * time.Second)
			run(`
Datetime sameDateCheckpoint = System.now();
Test.setCreatedDate(observed[1].Id, observed[1].CreatedDate);
List<Account> sameDate = [SELECT Id, CreatedDate, LastModifiedDate, SystemModstamp FROM Account ORDER BY Name];
System.assertEquals(observed[1].CreatedDate, sameDate[1].CreatedDate);
System.assertEquals(observed[1].LastModifiedDate, sameDate[1].LastModifiedDate);
System.assert(sameDate[1].SystemModstamp > observed[1].SystemModstamp, 'setting the existing date must advance SystemModstamp');
System.assertEquals((sameDateCheckpoint.getTime() / 1000) * 1000, sameDate[1].SystemModstamp.getTime());
System.assertEquals(observed[0].SystemModstamp, sameDate[0].SystemModstamp);
`)
		})
	}
}

func TestSetCreatedDatePreservesReplicationDeletionTime(t *testing.T) {
	machine, run := createdDateTestMachine(t, "62.0")
	run(`
insert new Account(Name='Replication date control');
Account account = [SELECT Id, SystemModstamp FROM Account];
`)
	machine.AdvanceDeterministicTime(2 * time.Second)
	run(`
Test.setCreatedDate(account.Id, Datetime.newInstanceGmt(2001, 1, 1, 0, 0, 0));
Account live = [SELECT CreatedDate, SystemModstamp FROM Account WHERE Id = :account.Id];
System.assert(live.SystemModstamp > account.SystemModstamp);
delete account;
Account deleted = [SELECT CreatedDate, SystemModstamp FROM Account WHERE Id = :account.Id ALL ROWS];
Datetime startTime = System.now().addSeconds(-1);
Datetime endTime = System.now().addSeconds(1);
Database.GetDeletedResult original = Database.getDeleted('Account', startTime, endTime);
System.assertEquals(1, original.getDeletedRecords().size());
System.assertEquals(account.Id, original.getDeletedRecords()[0].getId());
`)
	machine.AdvanceDeterministicTime(5 * time.Second)
	run(`
Datetime backdated = Datetime.newInstanceGmt(2000, 1, 1, 0, 0, 0);
// The native deletedAccount capture denies the override and preserves both stamps.
String failureType;
try {
    Test.setCreatedDate(account.Id, backdated);
} catch (System.NoDataFoundException e) {
    failureType = e.getTypeName();
    System.assertEquals('The sObject with the ID ' + account.Id + ' isn’t part of this transaction. Provide the ID of an sObject that this test method created.', e.getMessage());
}
System.assertEquals('System.NoDataFoundException', failureType);
Account unchanged = [SELECT CreatedDate, SystemModstamp FROM Account WHERE Id = :account.Id ALL ROWS];
System.assertEquals(live.CreatedDate, unchanged.CreatedDate);
System.assertEquals(deleted.CreatedDate, unchanged.CreatedDate);
System.assertEquals(deleted.SystemModstamp, unchanged.SystemModstamp);
Database.GetDeletedResult observed = Database.getDeleted('Account', startTime, endTime);
System.assertEquals(1, observed.getDeletedRecords().size());
System.assertEquals(account.Id, observed.getDeletedRecords()[0].getId());
System.assertEquals(original.getDeletedRecords()[0].getDeletedDate(), observed.getDeletedRecords()[0].getDeletedDate());
System.assertEquals(original.getEarliestDateAvailable(), observed.getEarliestDateAvailable());
Database.GetDeletedResult recent = Database.getDeleted('Account', System.now().addSeconds(-1), System.now().addSeconds(1));
System.assertEquals(0, recent.getDeletedRecords().size());
`)
}

func createdDateTestMachine(t *testing.T, api string) (*VM, func(string)) {
	machine := New(nil)
	org := testDataOrg()
	machine.SetOrg(&org)
	machine.EnableTestContext()

	return machine, func(source string) {
		t.Helper()
		program, err := CompileAnonymousWithOptions(source, CompileOptions{APIVersion: api})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := machine.Execute(program); err != nil {
			t.Fatal(err)
		}
	}
}
