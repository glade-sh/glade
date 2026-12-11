package vm

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestSObjectColumnsKeepStandardSpreadLazy(t *testing.T) {
	org := storage.NewOrgState()
	org.EnableStandardSpreadSource()
	storage.EnsureStandardObject(&org, "Account")
	machine := New(nil)
	machine.SetRuntimeTemplateOrg(&org)
	aliasSObjectPruneExecute(t, machine, `
Account row = new Account(Name = 'Bulk');
System.assertEquals('Bulk', row.Name);
row.put('name', 'Renamed');
System.assertEquals('Renamed', row.Name);
row.Name = null;
System.assertEquals(null, row.Name);
`)
	if !org.LazyStandardSpreadEnabled() {
		t.Fatal("accessing a declared field completed the standard schema")
	}
}

func TestSObjectPutPreservesChildListWithColumnName(t *testing.T) {
	org := storage.NewOrgState()
	storage.EnsureDeterministicPlatformData(&org)
	storage.EnsureStandardObject(&org, "SecuritiesHolding")
	storage.EnsureStandardObject(&org, "SecuritiesHoldingShare")
	aliasSObjectPruneExecute(t, candidatePlanMachine(&org), `
SecuritiesHolding holding = new SecuritiesHolding(Name='Holding', Shares=10);
insert holding;
insert new SecuritiesHoldingShare(ParentId=holding.Id, UserOrGroupId=UserInfo.getUserId(), AccessLevel='Read');
SecuritiesHolding queried = [SELECT Shares, (SELECT Id, AccessLevel FROM shares) FROM SecuritiesHolding LIMIT 1];
SecuritiesHolding decoded = (SecuritiesHolding)JSON.deserialize('{"Shares":{"totalSize":1,"done":true,"records":[{"AccessLevel":"Read"}]}}', SecuritiesHolding.class);
for (SecuritiesHolding row : new List<SecuritiesHolding>{decoded, queried}) {
    row.getSObjects('Shares')[0].put('AccessLevel', 'Edit');
    for (Boolean token : new List<Boolean>{false, true}) {
        String message;
        try {
            if (token) row.put(SecuritiesHolding.Shares, 15);
            else row.put('Shares', 15);
        } catch (SObjectException e) { message = e.getMessage(); }
        System.assertEquals('Invalid field Shares for SecuritiesHolding', message);
        System.assertEquals('Edit', row.getSObjects('Shares')[0].get('AccessLevel'));
    }
    System.assert(JSON.serialize(row).contains('"AccessLevel":"Edit"'));
}
update queried.getSObjects('Shares')[0];
System.assertEquals('Edit', [SELECT AccessLevel FROM SecuritiesHoldingShare LIMIT 1].AccessLevel);
`)
}

// BenchmarkBulkApexTestDML measures one test transaction with 3,000 DML rows
// on the lazy standard schema used by the Apex test runner.
func BenchmarkBulkApexTestDML(b *testing.B) {
	const api = "67.0"
	program, err := CompileAnonymousWithOptions(`
List<Account> rows = new List<Account>();
for (Integer i = 0; i < 1000; i++) {
	rows.add(new Account(Name = 'Bulk ' + i));
}
insert rows;
for (Account row : rows) {
	row.put('name', 'Updated ' + row.Name);
}
update rows;
System.assertEquals(1000, [SELECT COUNT() FROM Account WHERE Name LIKE 'Updated Bulk %']);
delete rows;
System.assertEquals(0, [SELECT COUNT() FROM Account]);
`, CompileOptions{APIVersion: api})
	if err != nil {
		b.Fatal(err)
	}
	base := storage.NewOrgState()
	base.OrgID = storage.DefaultOrgID
	base.APIVersion = api
	base.EnableStandardSpreadSource()
	storage.EnsureStandardObject(&base, "Account")

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		b.StopTimer()
		org := storage.SnapshotRuntimeOrg(&base)
		machine := New(nil)
		machine.SetRuntimeTemplateOrg(&org)
		journal := storage.NewIsolationJournal(&org)
		mark := journal.Mark()
		machine.SetIsolationJournal(journal)
		machine.EnableTestContext()
		machine.SetTestSeeAllData(false)
		b.StartTimer()
		if _, err := machine.ExecuteTestInClass(program, "BulkApexTest"); err != nil {
			b.Fatal(err)
		}
		if err := journal.Rollback(mark); err != nil {
			b.Fatal(err)
		}
	}
}
