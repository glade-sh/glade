package vm

import (
	"strconv"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

const privateCaseShareSetup = `
Id readerId = [SELECT Id FROM User WHERE Profile.Name = 'Standard User' LIMIT 1].Id;
User reader = new User(Id=readerId);
List<Case> tickets = new List<Case>{
    new Case(Subject='Unshared',Status='New',Origin='Phone'),
    new Case(Subject='Read',Status='New',Origin='Phone'),
    new Case(Subject='Edit',Status='New',Origin='Phone'),
    new Case(Subject='Owned',Status='New',Origin='Phone',OwnerId=readerId)
};
System.runAs(new User(Id=UserInfo.getUserId())) {
    insert tickets;
    insert new List<CaseShare>{
        new CaseShare(CaseId=tickets[1].Id,UserOrGroupId=readerId,CaseAccessLevel='Read',RowCause='Manual'),
        new CaseShare(CaseId=tickets[2].Id,UserOrGroupId=readerId,CaseAccessLevel='Edit',RowCause='Manual')
    };
}
`

// R5G3-49 captures both an administrator querying a named Standard User and
// that user querying their own access to the same private Case grants.
func TestPrivateCaseManualShareRecordAccessNative(t *testing.T) {
	const fields = "RecordId,HasReadAccess,HasEditAccess,HasDeleteAccess,HasTransferAccess,HasAllAccess,MaxAccessLevel"
	const expected = `
List<String> expected = new List<String>{
    'false/false/false/false/false/None','true/false/false/false/false/Read',
    'true/true/false/false/false/Edit','true/true/false/true/true/All'
};
`
	const collect = `
    flags.put(row.RecordId,row.HasReadAccess+'/'+row.HasEditAccess+'/'+row.HasDeleteAccess+'/'+
        row.HasTransferAccess+'/'+row.HasAllAccess+'/'+row.MaxAccessLevel);
`
	for _, api := range []string{"62.0", "67.0"} {
		t.Run(api, func(t *testing.T) {
			t.Run("named-user", func(t *testing.T) {
				runPrivateCaseShareProbe(t, api, expected+`
System.runAs(new User(Id=UserInfo.getUserId())) {
    Set<Id> ids = new Map<Id,Case>(tickets).keySet();
    Map<Id,String> flags = new Map<Id,String>();
    for (UserRecordAccess row : [SELECT `+fields+` FROM UserRecordAccess WHERE UserId=:readerId AND RecordId IN :ids]) {
`+collect+`
    }
    for (Integer i=0; i<tickets.size(); i++) {
        System.assertEquals(expected[i],flags.get(tickets[i].Id),tickets[i].Subject);
    }
}
`)
			})
			t.Run("current-user", func(t *testing.T) {
				runPrivateCaseShareProbe(t, api, expected+`
System.runAs(reader) {
    Map<Id,String> flags = new Map<Id,String>();
    for (Case ticket : tickets) {
        Id recordId = ticket.Id;
        List<UserRecordAccess> rows = [SELECT `+fields+` FROM UserRecordAccess WHERE UserId=:readerId AND RecordId=:recordId];
        System.assertEquals(1,rows.size(),ticket.Subject);
        UserRecordAccess row = rows[0];
`+collect+`
    }
    for (Integer i=0; i<tickets.size(); i++) {
        System.assertEquals(expected[i],flags.get(tickets[i].Id),tickets[i].Subject);
    }
}
`)
			})
		})
	}
}

// R5G3-50 captures write authorization and the distinct result channels for
// the statement, Database.update(false), and Database.update(true).
func TestPrivateCaseManualShareUserModeUpdateNative(t *testing.T) {
	for _, api := range []string{"62.0", "63.0", "64.0", "65.0", "66.0", "67.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			runPrivateCaseShareProbe(t, api, `
System.runAs(reader) {
    for (Integer i=0; i<3; i++) {
        Id recordId = tickets[i].Id;
        Boolean canEdit = i == 2;
        String statement = 'success';
        try {
            update as user new Case(Id=recordId,Subject='Statement update');
        } catch (DmlException failure) {
            statement = 'exception:' + failure.getDmlStatusCode(0);
        }
        System.assertEquals(canEdit ? 'success' : 'exception:INSUFFICIENT_ACCESS_ON_CROSS_REFERENCE_ENTITY',
            statement,tickets[i].Subject + ' statement');
        for (Boolean allOrNone : new List<Boolean>{false,true}) {
            String databaseUpdate;
            try {
                Database.SaveResult result = Database.update(new Case(Id=recordId,Subject='Database update'),
                    allOrNone,AccessLevel.USER_MODE);
                databaseUpdate = result.isSuccess() ? 'success' : 'row-error:' + result.getErrors()[0].getStatusCode();
            } catch (DmlException failure) {
                databaseUpdate = 'exception:' + failure.getDmlStatusCode(0);
            }
            String denied = (allOrNone ? 'exception:' : 'row-error:') + 'INSUFFICIENT_ACCESS_ON_CROSS_REFERENCE_ENTITY';
            System.assertEquals(canEdit ? 'success' : denied,databaseUpdate,tickets[i].Subject + ' Database.update ' + allOrNone);
        }
    }
}
Set<Id> ids = new Map<Id,Case>(tickets).keySet();
Map<Id,Case> stored = new Map<Id,Case>([SELECT Id,Subject FROM Case WHERE Id IN :ids]);
System.assertEquals('Unshared',stored.get(tickets[0].Id).Subject);
System.assertEquals('Read',stored.get(tickets[1].Id).Subject);
System.assertEquals('Database update',stored.get(tickets[2].Id).Subject);
`)
		})
	}
}

func TestPrivateCaseRecordAccessPrecheck(t *testing.T) {
	checkCaseRecordAccessPrecheck(t, "58.0", "Private")
}

func TestReadCaseRecordAccessPrecheck(t *testing.T) {
	checkCaseRecordAccessPrecheck(t, "62.0", "Read")
}

func checkCaseRecordAccessPrecheck(t *testing.T, api, model string) {
	t.Helper()
	machine := newPrivateCaseShareProbeVM(api, false)
	cases := machine.Org.Objects["Case"]
	cases.Definition.SharingModel = model
	machine.Org.Objects["Case"] = cases
	runPrivateCaseShareProgram(t, machine, api, `
Id readerId = [SELECT Id FROM User WHERE Profile.Name = 'Standard User' LIMIT 1].Id;
insert new List<Case>{new Case(Subject='Unshared'), new Case(Subject='Owned',OwnerId=readerId)};
`)
	machine.currentMethod = Method{APIVersion: api}
	machine.testContext.RunAsDepth = 1
	machine.testContext.CurrentUser = vmValueFromRecord(machine.Org.Objects["User"].Records["005000000000002"])
	for _, record := range machine.Org.Objects["Case"].Records {
		subject, _ := record.GetField("Subject")
		t.Run(subject.String, func(t *testing.T) {
			row := vmValueFromRecord(record)
			err := machine.enforceDMLRecordAccess("update", row, "", true, false, false)
			if subject.String == "Owned" {
				if err != nil {
					t.Fatal("owner denied by the precheck")
				}
				return
			}
			if thrown, ok := err.(*apexThrowError); !ok || thrown.value.Type != "SecurityException" {
				t.Fatal("expected the precheck to deny the unshared Case")
			}
		})
	}
}

func TestPrivateCaseShareOmittedRowCause(t *testing.T) {
	runPrivateCaseShareProbe(t, "67.0", `
Id caseId = tickets[0].Id;
CaseShare grant = new CaseShare(CaseId=caseId,UserOrGroupId=readerId,CaseAccessLevel='Read');
insert as user grant;
Id grantId = grant.Id;
CaseShare stored = [SELECT RowCause FROM CaseShare WHERE Id=:grantId];
System.assertEquals('Manual',stored.RowCause);
System.runAs(reader) {
    UserRecordAccess access = [SELECT HasReadAccess FROM UserRecordAccess
        WHERE UserId=:readerId AND RecordId=:caseId];
    System.assertEquals(true,access.HasReadAccess);
}
Id nextOwner = [SELECT Id FROM User WHERE LastName='New owner' LIMIT 1].Id;
update new Case(Id=caseId,OwnerId=nextOwner);
System.assertEquals(0,[SELECT COUNT() FROM CaseShare WHERE Id=:grantId]);
System.runAs(reader) {
    UserRecordAccess access = [SELECT HasReadAccess FROM UserRecordAccess
        WHERE UserId=:readerId AND RecordId=:caseId];
    System.assertEquals(false,access.HasReadAccess);
}
`)
}

// Before the insert default was implemented, a CaseShare created with an
// omitted RowCause was persisted without the field.
func TestPrivateCaseLegacyManualShare(t *testing.T) {
	const api = "67.0"
	machine := newPrivateCaseShareProbeVM(api, false)
	runPrivateCaseShareProgram(t, machine, api, privateCaseShareSetup)

	storage.EnsureMutableObjectRecords(machine.Org, "CaseShare")
	shares := machine.Org.Objects["CaseShare"]
	for id, share := range shares.Records {
		legacy := share.Clone()
		delete(legacy.Fields, "RowCause")
		shares.PutRecord(id, legacy)
	}
	machine.Org.Objects["CaseShare"] = shares
	storage.RebuildObjectIndexes(machine.Org, "CaseShare")

	runPrivateCaseShareProgram(t, machine, api, `
Id readerId = [SELECT Id FROM User WHERE Profile.Name = 'Standard User' LIMIT 1].Id;
Id readCaseId = [SELECT Id FROM Case WHERE Subject='Read'].Id;
Id editCaseId = [SELECT Id FROM Case WHERE Subject='Edit'].Id;
Set<Id> ticketIds = new Set<Id>{readCaseId,editCaseId};
Set<Id> shareIds = new Map<Id,CaseShare>([SELECT Id FROM CaseShare WHERE CaseId IN :ticketIds]).keySet();
System.assertEquals(2,shareIds.size(),'legacy rows exist before transfer');
System.runAs(new User(Id=readerId)) {
    System.assertEquals(2,[SELECT COUNT() FROM Case WHERE Id IN :ticketIds WITH USER_MODE],'legacy shares grant read access');
    for (Id caseId : ticketIds) {
        UserRecordAccess access = [SELECT HasReadAccess,HasEditAccess FROM UserRecordAccess
            WHERE UserId=:readerId AND RecordId=:caseId];
        System.assertEquals(true,access.HasReadAccess);
        System.assertEquals(caseId == editCaseId,access.HasEditAccess);
    }
}
Id nextOwner = [SELECT Id FROM User WHERE LastName='New owner' LIMIT 1].Id;
update new List<Case>{new Case(Id=readCaseId,OwnerId=nextOwner),new Case(Id=editCaseId,OwnerId=nextOwner)};
System.assertEquals(0,[SELECT COUNT() FROM CaseShare WHERE Id IN :shareIds],'owner transfer revokes legacy shares');
System.runAs(new User(Id=readerId)) {
    System.assertEquals(0,[SELECT COUNT() FROM Case WHERE Id IN :ticketIds WITH USER_MODE]);
}
`)
}

func TestPrivateCaseManualShareOwnerTransfer(t *testing.T) {
	for _, api := range []string{"62.0", "67.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			for _, tc := range []struct {
				name string
				keep bool
			}{{"remove", false}, {"keep", true}} {
				t.Run(tc.name, func(t *testing.T) {
					runPrivateCaseShareProbeWithTransferSetting(t, api, tc.keep, `
Set<Id> transferred = new Set<Id>{tickets[1].Id,tickets[2].Id};
Id nextOwner = [SELECT Id FROM User WHERE LastName='New owner' LIMIT 1].Id;
update new List<Case>{
    new Case(Id=tickets[1].Id,OwnerId=nextOwner),
    new Case(Id=tickets[2].Id,OwnerId=nextOwner)
};
Boolean keep = `+strconv.FormatBool(tc.keep)+`;
System.assertEquals(keep ? 2 : 0,
    [SELECT COUNT() FROM CaseShare WHERE CaseId IN :transferred AND RowCause='Manual']);
System.runAs(reader) {
    Id editId = tickets[2].Id;
    for (Id caseId : transferred) {
        UserRecordAccess flags = [SELECT HasReadAccess,HasEditAccess FROM UserRecordAccess
            WHERE UserId=:readerId AND RecordId=:caseId];
        System.assertEquals(keep,flags.HasReadAccess);
        System.assertEquals(keep && caseId == editId,flags.HasEditAccess);
    }
    Database.SaveResult result = Database.update(
        new Case(Id=editId,Subject='After transfer'),false,AccessLevel.USER_MODE);
    System.assertEquals(keep,result.isSuccess());
}
`)
				})
			}
		})
	}
}

func runPrivateCaseShareProbe(t *testing.T, api, body string) {
	t.Helper()
	runPrivateCaseShareProbeWithTransferSetting(t, api, false, body)
}

func runPrivateCaseShareProbeWithTransferSetting(t *testing.T, api string, keep bool, body string) {
	t.Helper()
	runPrivateCaseShareProgram(t, newPrivateCaseShareProbeVM(api, keep), api, privateCaseShareSetup+body)
}

func runPrivateCaseShareProgram(t *testing.T, machine *VM, api, source string) {
	t.Helper()
	const className = "PrivateCaseShareTest"
	if machine.testContext == nil {
		machine.EnableTestContext()
		if err := machine.RegisterClass(Class{Name: className, APIVersion: api, Modifiers: []string{"isTest"}}); err != nil {
			t.Fatal(err)
		}
	}
	program, err := CompileAnonymousWithOptions(source, CompileOptions{APIVersion: api})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := machine.ExecuteTestInClass(program, className); err != nil {
		t.Fatal(err)
	}
}

func newPrivateCaseShareProbeVM(api string, keep bool) *VM {
	org := storage.NewOrgState()
	org.APIVersion = api
	org.Metadata.KeepManualSharesOnTransfer = keep
	for _, name := range []string{"Case", "CaseShare", "Profile", "User", "UserRecordAccess"} {
		storage.EnsureStandardObject(&org, name)
	}
	cases := org.Objects["Case"]
	cases.Definition.SharingModel = "Private"
	cases.Definition.ExternalSharingModel = "Private"
	org.Objects["Case"] = cases

	profiles := org.Objects["Profile"]
	const adminProfile, readerProfile = "00e000000000001", "00e000000000002"
	profiles.PutRecord(adminProfile, storage.Record{ID: adminProfile, Object: "Profile", Fields: map[string]storage.Value{"Name": storage.StringValue("System Administrator")}})
	profiles.PutRecord(readerProfile, storage.Record{ID: readerProfile, Object: "Profile", Fields: map[string]storage.Value{"Name": storage.StringValue("Standard User")}})
	org.Objects["Profile"] = profiles

	users := org.Objects["User"]
	const admin, reader = "005000000000001", "005000000000002"
	users.PutRecord(admin, storage.Record{ID: admin, Object: "User", Fields: map[string]storage.Value{"ProfileId": storage.IDValue(adminProfile)}})
	users.PutRecord(reader, storage.Record{ID: reader, Object: "User", Fields: map[string]storage.Value{"ProfileId": storage.IDValue(readerProfile)}})
	const nextOwner = "005000000000003"
	users.PutRecord(nextOwner, storage.Record{ID: nextOwner, Object: "User", Fields: map[string]storage.Value{
		"ProfileId": storage.IDValue(readerProfile), "LastName": storage.StringValue("New owner"),
	}})
	org.Objects["User"] = users

	machine := New(nil)
	machine.SetOrg(&org)
	machine.SetCurrentUser(users.Records[admin])
	return machine
}
