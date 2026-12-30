package vm

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/resource"
	"github.com/glade-sh/glade/internal/storage"
)

const sharedReportReader = "005000000000002"

// sharedReportMachine runs as a user who owns one of two private Accounts and
// can open every report. The Account of the user has a Contact of the user, one
// of another user and one that is shared with the user. The other Account and
// its Contact belong to the other user: a Contact of the reader would open the
// Account for that user, as it does for the roles above the owner of a Contact
// (sharing_grants/org.tsv JgTAccounts conLow).
func sharedReportMachine(t *testing.T, contactModel string, viewAll bool, change ...func(org *storage.OrgState)) *VM {
	t.Helper()
	const reader, other = sharedReportReader, "005000000000003"
	const username = "synthetic.user@example.invalid"
	root := t.TempDir()
	writeVMTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}]}`)
	base := filepath.Join(root, "force-app/main/default/reports")
	writeVMTestFile(t, filepath.Join(base, "Shared.reportFolder-meta.xml"), `<ReportFolder><name>Shared</name><folderShares><accessLevel>View</accessLevel><sharedTo>`+username+`</sharedTo><sharedToType>User</sharedToType></folderShares></ReportFolder>`)
	for _, report := range []struct{ name, kind, scope, column string }{
		{"Contacts", "ContactList", "organization", "LAST_NAME"},
		{"My_Contacts", "ContactList", "user", "LAST_NAME"},
		{"Accounts", "AccountList", "organization", "ACCOUNT.NAME</field></columns><columns><field>ACCOUNT_NUMBER"},
		{"Opportunities", "Opportunity", "organization", "OPPORTUNITY_NAME</field></columns><columns><field>AMOUNT"},
	} {
		writeVMTestFile(t, filepath.Join(base, "Shared", report.name+".report-meta.xml"), `<Report><name>`+report.name+`</name><format>Tabular</format><reportType>`+report.kind+`</reportType><scope>`+report.scope+`</scope><columns><field>`+report.column+`</field></columns></Report>`)
	}
	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	org := testDataOrg()
	for _, name := range []string{"User", "UserRole", "Contact", "ContactShare", "Opportunity"} {
		storage.EnsureStandardObject(&org, name)
	}
	if err = resource.ApplyProject(&org, p); err != nil {
		t.Fatal(err)
	}
	put := func(object, id, owner string, fields map[string]storage.Value) {
		state := org.Objects[object]
		state.PutRecord(storage.ID(id), storage.Record{ID: storage.ID(id), Object: object, System: storage.SystemFields{OwnerID: storage.ID(owner)}, Fields: fields})
		org.Objects[object] = state
	}
	model := func(object, model string) {
		state := org.Objects[object]
		state.Definition.SharingModel = model
		org.Objects[object] = state
	}
	model("Account", "Private")
	model("Opportunity", "Private")
	model("Contact", contactModel)
	// The owner of an Account without a role sees each of its Contacts.
	put("UserRole", "00E000000000001", "", map[string]storage.Value{"DeveloperName": storage.StringValue("Alone"), "ContactAccessForAccountOwner": storage.StringValue("None")})
	put("User", reader, "", map[string]storage.Value{"UserRoleId": storage.IDValue("00E000000000001"), "Username": storage.StringValue(username), "PermissionsViewAllData": storage.BooleanValue(viewAll)})
	put("User", other, "", map[string]storage.Value{"Username": storage.StringValue("synthetic.other@example.invalid")})
	const mine, theirs = "001000000000001", "001000000000002"
	put("Account", mine, reader, map[string]storage.Value{"Name": storage.StringValue("Mine"), "AccountNumber": storage.StringValue("A-1")})
	put("Account", theirs, other, map[string]storage.Value{"Name": storage.StringValue("Theirs")})
	contact := func(id, owner, account, name string) {
		put("Contact", id, owner, map[string]storage.Value{"LastName": storage.StringValue(name), "AccountId": storage.IDValue(storage.ID(account))})
	}
	contact("003000000000001", reader, mine, "Own")
	contact("003000000000002", other, mine, "Private")
	contact("003000000000003", other, mine, "Shared")
	contact("003000000000004", other, theirs, "Elsewhere")
	put("ContactShare", "03s000000000001", "", map[string]storage.Value{
		"ContactId": storage.IDValue("003000000000003"), "UserOrGroupId": storage.IDValue(reader),
		"ContactAccessLevel": storage.StringValue("Read"), "RowCause": storage.StringValue("Manual"),
	})
	put("Opportunity", "006000000000001", reader, map[string]storage.Value{"Name": storage.StringValue("Mine"), "Amount": storage.DecimalValue("5"), "CloseDate": storage.DateValue("2026-11-03")})
	put("Opportunity", "006000000000002", other, map[string]storage.Value{"Name": storage.StringValue("Theirs"), "CloseDate": storage.DateValue("2026-11-03")})
	for _, change := range change {
		change(&org)
	}
	machine := New(nil)
	machine.SetOrg(&org)
	machine.fakeNow = time.Date(2026, 11, 3, 12, 0, 0, 0, time.UTC)
	machine.SetCurrentUser(org.Objects["User"].Records[reader])
	machine.EnableTestContext()
	machine.SetTestSeeAllData(true)
	return machine
}

// A report shows and counts the Contacts that the user can open, whichever way
// it runs. A Contact controlled by its parent follows the Account
// (report_rows_capture/org.tsv restricted-contacts-hidden,
// restricted-contacts-visible-parent). No row has a private Contact.
func TestReportListsOnlyRecordsTheUserSees(t *testing.T) {
	const all, seen = "Own,Private,Shared", "Own,Shared"
	const accounts = "Mine"
	for _, tc := range []struct {
		name, model, saved              string
		viewAll                         bool
		contacts, accounts, opportunity string
	}{
		{"private", "Private", "", false, seen, accounts, "Mine"},
		{"private, saved at 50", "Private", "50.0", false, seen, accounts, "Mine"},
		// Without a row below API 50 the answer of 0.5.4 stays.
		{"private, saved at 49", "Private", "49.0", false, all, accounts, "Mine"},
		{"controlled by parent", "ControlledByParent", "", false, all, accounts, "Mine"},
		{"default model", "", "", false, all, accounts, "Mine"},
		{"public read", "Read", "", false, all, accounts, "Mine"},
		{"public read and write", "ReadWrite", "", false, all, accounts, "Mine"},
		{"private, all data", "Private", "", true, "Elsewhere," + all, "Mine,Theirs", "Mine,Theirs"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			mine := tc.contacts
			if tc.viewAll {
				mine = all // The scope takes the owner of the Account.
			}
			machine := sharedReportMachine(t, tc.model, tc.viewAll)
			machine.currentMethod.SavedAPIVersion = tc.saved
			code := `
Map<String, String> want = new Map<String, String>{
	'Contacts' => '` + tc.contacts + `', 'My_Contacts' => '` + mine + `', 'Accounts' => '` + tc.accounts + `', 'Opportunities' => '` + tc.opportunity + `'
};
// A query of the user finds the same records. A report leaves out a Contact
// whose Account is hidden, also if the Contact itself is public: no row shows it.
Map<String, String> queried = new Map<String, String>();
List<String> found = new List<String>();
Set<Id> accountIds = new Set<Id>();
for (Account a : [SELECT Name FROM Account WITH USER_MODE]) {
	found.add(a.Name);
	accountIds.add(a.Id);
}
found.sort();
queried.put('Accounts', String.join(found, ','));
found.clear();
for (Contact c : [SELECT LastName FROM Contact WHERE AccountId IN :accountIds WITH USER_MODE]) found.add(c.LastName);
found.sort();
queried.put('Contacts', String.join(found, ','));
found.clear();
for (Opportunity o : [SELECT Name FROM Opportunity WITH USER_MODE]) found.add(o.Name);
found.sort();
queried.put('Opportunities', String.join(found, ','));
for (String name : queried.keySet()) if (name != 'Contacts' || '` + tc.saved + `' != '49.0') System.assertEquals(want.get(name), queried.get(name), 'query ' + name);
Map<String, Id> instances = new Map<String, Id>();
List<Report> saved = [SELECT Id, DeveloperName FROM Report];
System.assertEquals(4, saved.size());
Test.startTest();
// Glade 0.5.4 refused each asynchronous report, which stays below API 50.
Boolean earlier = '` + tc.saved + `' == '49.0';
for (Report r : saved) {
	String refusal = '';
	try {
		instances.put(r.DeveloperName, Reports.ReportManager.runAsyncReport(r.Id, true).getId());
	} catch (UnsupportedOperationException e) {
		refusal = e.getMessage();
	}
	System.assertEquals(earlier ? 'reports.ReportManager.runAsyncReport requires the hosted Reports service' : '', refusal);
}
Test.stopTest();
for (Report r : saved) {
	Map<String, Reports.ReportResults> runs = new Map<String, Reports.ReportResults>{
		'now' => Reports.ReportManager.runReport(r.Id, true)
	};
	if (!earlier) runs.put('later', Reports.ReportManager.getReportInstance(instances.get(r.DeveloperName)).getReportResults());
	for (String run : runs.keySet()) {
		Reports.ReportFactWithDetails fact = (Reports.ReportFactWithDetails) runs.get(run).getFactMap().get('T!T');
		List<String> names = new List<String>();
		for (Reports.ReportDetailRow row : fact.getRows()) names.add(row.getDataCells()[0].getLabel());
		names.sort();
		System.assertEquals(want.get(r.DeveloperName), String.join(names, ','), run + ' ' + r.DeveloperName);
		System.assertEquals(names.size(), (Decimal) fact.getAggregates()[0].getValue(), run + ' ' + r.DeveloperName);
	}
	Reports.ReportResults summary = Reports.ReportManager.runReport(r.Id, false);
	System.assertEquals(want.get(r.DeveloperName).split(',').size(), (Decimal) summary.getFactMap().get('T!T').getAggregates()[0].getValue(), r.DeveloperName);
}`
			program, err := CompileAnonymousWithOptions(code, CompileOptions{APIVersion: "62.0"})
			if err != nil {
				t.Fatal(err)
			}
			if _, err = machine.Execute(program); err != nil {
				t.Fatal(err)
			}
		})
	}
}

// runReportCode runs anonymous Apex as code saved at a version.
func runReportCode(t *testing.T, machine *VM, saved, source string) string {
	t.Helper()
	program, err := CompileAnonymousWithOptions(source, CompileOptions{APIVersion: "62.0"})
	if err != nil {
		t.Fatal(err)
	}
	machine.currentMethod.SavedAPIVersion = saved
	result, err := machine.Execute(program)
	if err != nil {
		t.Fatal(err)
	}
	return strings.Join(result.Debug, "|")
}

// The results of an asynchronous report follow the version that submitted it,
// also for a reader saved before API 50, who cannot ask for the instance.
func TestAsyncReportKeepsTheVersionOfItsSubmission(t *testing.T) {
	machine := sharedReportMachine(t, "Private", false)
	id := runReportCode(t, machine, "", `
Test.startTest();
Id id = Reports.ReportManager.runAsyncReport([SELECT Id FROM Report WHERE DeveloperName = 'Contacts'].Id, true).getId();
Test.stopTest();
System.debug(id);`)
	for saved, want := range map[string]string{"": "Success", "62.0": "Success", "49.0": "reports.ReportManager.getReportInstance requires the hosted Reports service"} {
		if got := runReportCode(t, machine, saved, `try { System.debug(Reports.ReportManager.getReportInstance('`+id+`').getStatus()); } catch (UnsupportedOperationException e) { System.debug(e.getMessage()); }`); got != want {
			t.Errorf("getReportInstance in code saved at %q: %q", saved, got)
		}
	}
	request, ok := machine.localReportRequest(String(id))
	if !ok {
		t.Fatal("no request")
	}
	defer machine.BeginReportTransaction()() // The records that a report reads.
	for _, saved := range []string{"", "49.0", "62.0"} {
		machine.currentMethod = Method{APIVersion: "62.0", SavedAPIVersion: saved}
		results, ok, err := machine.reportInstanceMember(machine.reportInstanceSnapshot(request), "getReportResults")
		if !ok || err != nil {
			t.Fatal(ok, err)
		}
		fact := results.Fields["factMap"].Coll.GetMap()[mapKey(String("T!T"))]
		if got := fact.Fields["aggregates"].Coll.GetList()[0].Fields["label"].Text; got != "2" {
			t.Errorf("read by code saved at %q: %q", saved, got)
		}
		if machine.currentMethod.SavedAPIVersion != saved {
			t.Errorf("the reader saved at %q now runs as %q", saved, machine.currentMethod.SavedAPIVersion)
		}
	}
}

const reportNames = `
Reports.ReportFactWithDetails fact = (Reports.ReportFactWithDetails) Reports.ReportManager.runReport([SELECT Id FROM Report WHERE DeveloperName = '%s'].Id, true).getFactMap().get('T!T');
List<String> names = new List<String>();
for (Reports.ReportDetailRow row : fact.getRows()) names.add(row.getDataCells()[0].getLabel());
names.sort();
System.debug(String.join(names, ','));`

// ownedFixture has an Account with a Contact of the same name.
func ownedFixture(id, name string, owner storage.ID) storage.Fixture {
	account := storage.ID("001" + id)
	return storage.Fixture{Version: storage.FixtureVersion, Objects: []storage.FixtureObject{
		{Name: "Account", Records: []storage.FixtureRecord{{ID: account, Fields: map[string]storage.Value{"Name": storage.StringValue(name), "OwnerId": storage.IDValue(owner)}}}},
		{Name: "Contact", Records: []storage.FixtureRecord{{ID: storage.ID("003" + id), Fields: map[string]storage.Value{"LastName": storage.StringValue(name), "AccountId": storage.IDValue(account)}}}},
	}}
}

// Below API 50 a record of a fixture stays without an owner in a report, as in
// 0.5.4. A saved record had its owner there too.
func TestReportOfFixtureRecordBelowTheFloor(t *testing.T) {
	machine := sharedReportMachine(t, "ControlledByParent", false, func(org *storage.OrgState) {
		if err := storage.ApplyFixture(org, ownedFixture("000000000701", "Loaded", "005000000000003")); err != nil {
			t.Fatal(err)
		}
	})
	for saved, want := range map[string]string{"": "Mine", "50.0": "Mine", "49.0": "Loaded,Mine"} {
		if got := runReportCode(t, machine, saved, fmt.Sprintf(reportNames, "Accounts")); got != want {
			t.Errorf("saved at %q: %q, want %q", saved, got, want)
		}
	}
}

// A "My" report follows the present owner after a transfer, also after an export
// and a load.
func TestMyReportFollowsATransfer(t *testing.T) {
	const reader, other = storage.ID(sharedReportReader), storage.ID("005000000000003")
	public := func(org *storage.OrgState) {
		accounts := org.Objects["Account"]
		accounts.Definition.SharingModel = "ReadWrite"
		org.Objects["Account"] = accounts
	}
	machine := sharedReportMachine(t, "ControlledByParent", false, public, func(org *storage.OrgState) {
		for _, move := range []struct {
			id, name string
			from, to storage.ID
		}{{"000000000701", "Received", other, reader}, {"000000000702", "Given", reader, other}} {
			if err := storage.ApplyFixture(org, ownedFixture(move.id, move.name, move.from)); err != nil {
				t.Fatal(err)
			}
			// A save changes only the owner of the record.
			accounts := org.Objects["Account"]
			account := accounts.Records[storage.ID("001"+move.id)]
			account.System.OwnerID = move.to
			accounts.PutRecord(account.ID, account)
			org.Objects["Account"] = accounts
		}
	}, public)
	exported := storage.FixtureFromOrg(*machine.Org)
	exported.Objects = slices.DeleteFunc(exported.Objects, func(object storage.FixtureObject) bool { return object.Name != "Account" && object.Name != "Contact" })
	loaded := sharedReportMachine(t, "ControlledByParent", false, func(org *storage.OrgState) {
		if err := storage.ApplyFixture(org, exported); err != nil {
			t.Fatal(err)
		}
	}, public)
	code := fmt.Sprintf(reportNames, "My_Contacts")
	for name, tc := range map[string]struct {
		machine     *VM
		saved, want string
	}{
		"after the transfer": {machine, "", "Own,Private,Received,Shared"},
		"after a load":       {loaded, "", "Own,Private,Received,Shared"},
		// Without a row below API 50 the answer of 0.5.4 stays.
		"saved at 49": {machine, "49.0", "Given,Own,Private,Shared"},
	} {
		if got := runReportCode(t, tc.machine, tc.saved, code); got != tc.want {
			t.Errorf("%s: %q, want %q", name, got, tc.want)
		}
	}
}

// A fixture names the owner of a record as a field.
func TestFixtureContactFollowsItsOwner(t *testing.T) {
	machine := sharedReportMachine(t, "Private", false)
	contact := func(id, owner string) storage.FixtureRecord {
		return storage.FixtureRecord{ID: storage.ID(id), Fields: map[string]storage.Value{
			"LastName": storage.StringValue("Loaded"), "AccountId": storage.IDValue("001000000000001"), "OwnerId": storage.IDValue(storage.ID(owner)),
		}}
	}
	err := storage.ApplyFixture(machine.Org, storage.Fixture{Version: storage.FixtureVersion, Objects: []storage.FixtureObject{{Name: "Contact", Records: []storage.FixtureRecord{
		contact("003000000000005", "005000000000003"), contact("003000000000006", sharedReportReader),
	}}}})
	if err != nil {
		t.Fatal(err)
	}
	for id, want := range map[storage.ID]bool{"003000000000005": false, "003000000000006": true} {
		if got := machine.userModeRecordVisible("Contact", machine.Org.Objects["Contact"].Records[id], sharedReportReader); got != want {
			t.Errorf("%s: visible %v", id, got)
		}
	}
}

// The check of each Contact runs only if it can hide one.
func TestContactReportSkipsTheCheckThatHidesNothing(t *testing.T) {
	for _, tc := range []struct {
		model   string
		viewAll bool
		user    string
		want    bool
	}{
		{"Private", false, "", true}, {"Private", true, "", false}, {"ControlledByParent", false, "", false},
		{"", false, "", false}, {"Read", false, "", false}, {"ReadWrite", false, "", false},
		// No row has a report of an external user.
		{"Private", false, "PowerCustomerSuccess", true}, {"ControlledByParent", false, "PowerCustomerSuccess", false}, {"", false, "PowerCustomerSuccess", false},
	} {
		machine := sharedReportMachine(t, tc.model, tc.viewAll, func(org *storage.OrgState) {
			if tc.user != "" {
				org.Objects["User"].Records[sharedReportReader].Fields["UserType"] = storage.StringValue(tc.user)
			}
		})
		if got := machine.contactReportChecksContact(); got != tc.want {
			t.Errorf("model %q, all data %v, user %q: %v", tc.model, tc.viewAll, tc.user, got)
		}
	}
}

// A report reads the shares of the view that it reads the records of. A share
// that the running transaction adds or deletes counts after the commit.
func TestReportReadsCommittedShares(t *testing.T) {
	const theirs, shared = storage.ID("003000000000002"), storage.ID("03s000000000001")
	code := fmt.Sprintf(reportNames, "Contacts")
	for name, tc := range map[string]struct {
		change func(*storage.ObjectState)
		after  string
	}{
		"deleted": {func(shares *storage.ObjectState) { shares.DeleteRecord(shared) }, "Own"},
		"added": {func(shares *storage.ObjectState) {
			share := shares.Records[shared].Clone()
			share.ID = "03s000000000002"
			share.Fields["ContactId"] = storage.IDValue(theirs)
			shares.PutRecord(share.ID, share)
		}, "Own,Private,Shared"},
	} {
		t.Run(name, func(t *testing.T) {
			machine := sharedReportMachine(t, "Private", false)
			end := machine.BeginReportTransaction()
			shares, _ := storage.EnsureMutableObjectRecords(machine.Org, "ContactShare")
			tc.change(shares)
			machine.Org.Objects["ContactShare"] = *shares
			if got := runReportCode(t, machine, "", code); got != "Own,Shared" {
				t.Errorf("before the commit: %q", got)
			}
			if len(machine.Org.Objects["ContactShare"].Records) == 1 {
				t.Error("the report kept its own view of the shares")
			}
			end()
			if got := runReportCode(t, machine, "", code); got != tc.after {
				t.Errorf("after the commit: %q, want %q", got, tc.after)
			}
		})
	}
}
