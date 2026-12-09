package vm

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestUserRecordAccessQueryHandleIdentity(t *testing.T) {
	for _, tc := range []struct{ name, body string }{
		{"locator", `
			Iterator<SObject> rows = Database.getQueryLocator(query).iterator();
			System.assert(rows.hasNext(), 'locator lost its access row');
			UserRecordAccess row = (UserRecordAccess) rows.next();
			System.assertEquals(false, rows.hasNext());
		`},
		{"cursor", `
			Database.Cursor cursor = Database.getCursor(query);
			System.assertEquals(1, cursor.getNumRecords());
			List<SObject> page = cursor.fetch(0, 1);
			System.assertEquals(1, page.size(), 'cursor lost its access row');
			UserRecordAccess row = (UserRecordAccess) page[0];
		`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			runUserRecordAccessIdentityProbe(t, `
				Account target = new Account(Name = 'Access target');
				insert target;
				Id targetId = target.Id;
				Id actorId = UserInfo.getUserId();
				String query = 'SELECT RecordId, UserId, HasReadAccess FROM UserRecordAccess WHERE UserId = :actorId AND RecordId = :targetId';
			`+tc.body+`
				System.assertEquals(targetId, row.Id);
				System.assertEquals(targetId, row.RecordId);
				System.assertEquals(actorId, row.UserId);
				System.assertEquals(true, row.HasReadAccess);
			`)
		})
	}
}

func TestUserRecordAccessRecentlyViewedIdentity(t *testing.T) {
	for _, clause := range []string{"FOR REFERENCE", "FOR VIEW"} {
		t.Run(clause, func(t *testing.T) {
			runUserRecordAccessIdentityProbe(t, `
				Account target = new Account(Name = 'Viewed account');
				insert target;
				Id targetId = target.Id;
				Id actorId = UserInfo.getUserId();
				Account viewed = [SELECT Id, Name FROM Account WHERE Id = :targetId FOR VIEW];
				UserRecordAccess access = [SELECT RecordId FROM UserRecordAccess WHERE UserId = :actorId AND RecordId = :targetId `+clause+`];
				RecentlyViewed row = [SELECT Id, Name, Type FROM RecentlyViewed WHERE Id = :targetId];
				System.assertEquals('Account', row.Type);
				System.assertEquals(target.Name, row.Name);
				System.assertEquals(targetId, access.Id);
			`)
		})
	}
}

func TestUserRecordAccessProjectedIdAndFilter(t *testing.T) {
	runUserRecordAccessIdentityProbe(t, `
		Account target = new Account(Name = 'Access target');
		insert target;
		Id actorId = UserInfo.getUserId();
		UserRecordAccess original = [SELECT RecordId FROM UserRecordAccess WHERE UserId = :actorId AND RecordId = :target.Id];
		Id projectedId = original.Id;
		System.assertEquals(target.Id, projectedId);
		System.assertEquals(target.Id, original.RecordId);
		System.assert(JSON.serialize(original).contains('/sobjects/UserRecordAccess/' + target.Id + '"'));
		UserRecordAccess selected = [SELECT Id, RecordId FROM UserRecordAccess WHERE UserId = :actorId AND RecordId = :target.Id];
		System.assertEquals(target.Id, selected.Id);
		System.assertEquals(target.Id, selected.RecordId);
		List<UserRecordAccess> matches = [SELECT Id, RecordId FROM UserRecordAccess WHERE UserId = :actorId AND Id = :projectedId];
		System.assertEquals(0, matches.size());
	`)
}

func TestUserRecordAccessSharingIdentity(t *testing.T) {
	runPrivateCaseShareProbe(t, "67.0", `
System.runAs(reader) {
    for (Case ticket : tickets) {
        Id caseId = ticket.Id;
        List<UserRecordAccess> rows = [SELECT RecordId FROM UserRecordAccess
            WHERE UserId=:readerId AND RecordId=:caseId WITH USER_MODE];
        System.assertEquals(1,rows.size(),ticket.Subject);
        System.assertEquals(caseId, rows[0].Id, ticket.Subject);
    }
}
`)
}

func runUserRecordAccessIdentityProbe(t *testing.T, source string) {
	t.Helper()
	program, err := CompileAnonymousWithOptions(source, CompileOptions{APIVersion: "67.0"})
	if err != nil {
		t.Fatal(err)
	}
	org := testDataOrg()
	storage.EnsureDeterministicPlatformData(&org)
	storage.EnsureStandardObject(&org, "RecentlyViewed")
	machine := New(nil)
	machine.SetOrg(&org)
	machine.SetCurrentUser(org.Objects["User"].Records[storage.DefaultUserID])
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}
