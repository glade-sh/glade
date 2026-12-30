package vm

import (
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/soql"
	"github.com/glade-sh/glade/internal/storage"
)

// Only a query that returns fields of a parent which sharing can hide from its
// reader gets a check for each row.
func TestParentCheckOnlyWhereSharingHides(t *testing.T) {
	path := []string{"Name", "Parent__r.Amount__c"}
	for name, tc := range map[string]struct {
		change func(*VM, *querySharing)
		fields []string
		want   bool
	}{
		"private parent":           {func(*VM, *querySharing) {}, path, true},
		"no parent field":          {func(*VM, *querySharing) {}, []string{"Name", "Parent__c"}, false},
		"without sharing":          {func(_ *VM, scope *querySharing) { scope.enforce, scope.userMode = false, false }, path, false},
		"test without runAs":       {func(_ *VM, scope *querySharing) { scope.exempt = true }, path, false},
		"code saved before API 50": {func(machine *VM, _ *querySharing) { machine.currentMethod.APIVersion = "49.0" }, path, false},
		"public parent": {func(machine *VM, _ *querySharing) {
			state := machine.Org.Objects["Widget__c"]
			state.Definition.SharingModel = "ReadWrite"
			machine.Org.Objects["Widget__c"] = state
		}, path, false},
		"administrator": {func(machine *VM, _ *querySharing) {
			machine.Org.Objects["Profile"].Records["00e000000000002"].Fields["Name"] = storage.StringValue("System Administrator")
		}, path, false},
	} {
		t.Run(name, func(t *testing.T) {
			machine := hierarchyRecordVisibilityMachine(t)
			machine.currentMethod.APIVersion = "62.0"
			scope := querySharing{reader: machine.currentUserID(), enforce: true, userMode: true}
			tc.change(machine, &scope)
			visible := scope.parents(machine, machine.Org, soql.Query{Object: "Widget__c", Fields: tc.fields}, &contentDocumentLinkLookup{}, func(string) {})
			if (visible != nil) != tc.want {
				t.Errorf("checks parents: %t, want %t", visible != nil, tc.want)
			}
		})
	}
}

// hidden_parent_access/org.tsv q1b_selflookup: the name of the parent shows.
func TestSystemModeSelfLookupShowsTheName(t *testing.T) {
	machine := hierarchyRecordVisibilityMachine(t)
	hierarchyReadShare(machine, "a00000000000003", 1)
	program, err := CompileAnonymousWithOptions("return [SELECT Parent__r.Name FROM Widget__c WHERE Id = 'a00000000000003' WITH SYSTEM_MODE];", CompileOptions{APIVersion: "62.0"})
	if err != nil {
		t.Fatal(err)
	}
	rows, err := machine.callMethod(Method{Name: "Reader.read", ClassName: "Reader", IsStatic: true, APIVersion: "62.0", SourceContextBound: true, SharingMode: "with sharing", Program: program}, nil, &Result{})
	if err != nil || len(rows.Coll.GetList()) != 1 {
		t.Fatalf("rows %d, %v", len(rows.Coll.GetList()), err)
	}
	if _, parent, _ := objectFieldValue(rows.Coll.GetList()[0], "Parent__r"); stringField(parent, "Name") != "Node 2" {
		t.Errorf("parent %s %q, want its name", parent.Kind, stringField(parent, "Name"))
	}
}

// case174_overload_controls/org.tsv std-object/named/cold: the first user-mode query
// answers false. The page of a locator keeps the answer of its query.
func TestOrderPagesKeepTheOpeningAnswer(t *testing.T) {
	for _, open := range []string{
		"Database.getQueryLocator(q + ' WITH USER_MODE').iterator().next()",
		"Database.getQueryLocator(q, AccessLevel.USER_MODE).iterator().next()",
		"Database.getCursor(q, AccessLevel.USER_MODE).fetch(0, 1)[0]",
	} {
		for _, api := range []string{"62.0", "68.0"} {
			machine := case174ControlVM(t, api, "std-object", "named")
			program, err := CompileAnonymousWithOptions(`String q = 'SELECT UserRecordAccess.HasAllAccess FROM Order';
				SObject row = `+open+`;
				System.assertEquals(false, row.getSObject('UserRecordAccess').get('HasAllAccess'));`, CompileOptions{APIVersion: api})
			if err != nil {
				t.Fatal(err)
			}
			if _, err := machine.ExecuteInClass(program, "Case174Context"); err != nil {
				t.Errorf("%s %s: %v", api, open, err)
			}
		}
	}
}

// Every value of sharingModel in the Metadata API, and whether Glade can know
// that a record of another owner is hidden. "yes" asks the record, "public"
// shows every one, "unknown" shows them as Glade 0.5.5 did.
func TestSharingModelsThatHideAParent(t *testing.T) {
	const objects = "Widget__c Account Contact Case Opportunity Lead Campaign Asset Order Quote"
	for model, row := range map[string]string{
		"Private":                   "yes yes yes yes yes yes yes yes yes yes",
		"Read":                      "public public public public public public public public public public",
		"ReadSelect":                "public public public public public public public public public public",
		"ReadWrite":                 "public public public public public public public public public public",
		"ReadWriteTransfer":         "public public public public public public public public public public",
		"FullAccess":                "public public public public public public public public public public",
		"ControlledByParent":        "yes unknown yes unknown unknown unknown unknown unknown unknown unknown",
		"ControlledByCampaign":      "yes unknown unknown unknown unknown unknown unknown unknown unknown unknown",
		"ControlledByLeadOrContact": "yes unknown unknown unknown unknown unknown unknown unknown unknown unknown",
	} {
		answers := strings.Fields(row)
		for i, object := range strings.Fields(objects) {
			machine := recordSharingControlMachine(t, model)
			if object != "Widget__c" {
				storage.EnsureStandardObject(machine.Org, object)
				state := machine.Org.Objects[object]
				state.Definition = state.Definition.Clone()
				state.Definition.SharingModel = model
				machine.Org.Objects[object] = state
				machine.SetOrg(machine.Org)
			}
			reader := machine.currentUserID()
			got := "unknown"
			if machine.userModeUnrestrictedObject(object, reader) {
				got = "public"
			} else if machine.sharingHidesParents(object, reader) {
				got = "yes"
			}
			if got != answers[i] {
				t.Errorf("%s %s: %s, want %s", object, model, got, answers[i])
			}
		}
	}
}

// case174_overload_controls/org.tsv: the answer for an Order depends on the code
// that asks. The page keeps it for the Orders of a child query too.
func TestChildOrderPagesKeepTheOpeningAnswer(t *testing.T) {
	for _, api := range []string{"62.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			machine := case174ControlVM(t, api, "std-object", "runas-named")
			actor := storage.ID(machine.currentUserID())
			storage.EnsureStandardObject(machine.Org, "Account")
			accounts := machine.Org.Objects["Account"]
			accounts.Records = map[storage.ID]storage.Record{"001000000000001": {ID: "001000000000001", Object: "Account", System: storage.SystemFields{OwnerID: actor}, Fields: map[string]storage.Value{"Name": storage.StringValue("proof")}}}
			machine.Org.Objects["Account"] = accounts
			orders := machine.Org.Objects["Order"]
			for id, order := range orders.Records {
				order.Fields["AccountId"] = storage.IDValue("001000000000001")
				orders.Records[id] = order
			}
			machine.Org.Objects["Order"] = orders
			storage.RebuildObjectIndexes(machine.Org, "Order")
			program, err := CompileAnonymousWithOptions(`
String q = 'SELECT Id,(SELECT UserRecordAccess.HasAllAccess FROM Orders) FROM Account';
Object opened;
Database.QueryLocator locator;
System.runAs(new User(Id=UserInfo.getUserId())) {
	opened = Database.query(q)[0].getSObjects('Orders')[0].getSObject('UserRecordAccess').get('HasAllAccess');
	locator = Database.getQueryLocator(q);
}
System.assertNotEquals(opened, Database.query(q)[0].getSObjects('Orders')[0].getSObject('UserRecordAccess').get('HasAllAccess'), 'the answers differ outside the block');
System.assertEquals(opened, locator.iterator().next().getSObjects('Orders')[0].getSObject('UserRecordAccess').get('HasAllAccess'));`, CompileOptions{APIVersion: api})
			if err != nil {
				t.Fatal(err)
			}
			if _, err := machine.ExecuteInClass(program, "Case174Context"); err != nil {
				t.Error(err)
			}
		})
	}
}

// Who sees a private User is not known: Glade does not follow the roles above
// that user. Such a parent shows, as in Glade 0.5.5.
func TestPrivateUserHidesNoParent(t *testing.T) {
	machine := recordSharingControlMachine(t, "Private")
	users := machine.Org.Objects["User"]
	users.Definition.SharingModel = "Private"
	machine.Org.Objects["User"] = users
	if reader := machine.currentUserID(); machine.userModeUnrestrictedObject("User", reader) || machine.sharingHidesParents("User", reader) {
		t.Error("a private User hides a parent")
	}
}
