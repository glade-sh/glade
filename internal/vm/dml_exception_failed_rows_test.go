package vm

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestUserAppInfoDMLExceptionCountsFailedRows(t *testing.T) {
	for _, api := range []string{"62.0", "67.0"} {
		t.Run(api, func(t *testing.T) {
			org := storage.NewOrgState()
			org.APIVersion = api
			storage.EnsureStandardObject(&org, "UserAppInfo")
			storage.EnsureDeterministicPlatformData(&org)
			machine := New(nil)
			machine.SetOrg(&org)
			program, err := CompileAnonymousWithOptions(`
UserAppInfo app = new UserAppInfo(UserId = UserInfo.getUserId(), FormFactor = 'Large');
Database.SaveResult partial = Database.insert(app, false);
List<Database.Error> errors = partial.getErrors();
System.assertEquals(false, partial.isSuccess());
System.assertEquals(2, errors.size());
System.assertEquals(StatusCode.MISSING_ARGUMENT, errors[0].getStatusCode());
System.assertEquals(StatusCode.INVALID_ARGUMENT_TYPE, errors[1].getStatusCode());

Boolean caught = false;
try {
    insert app;
} catch (DmlException ex) {
    caught = true;
    System.assertEquals(1, ex.getNumDml());
    System.assertEquals(0, ex.getDmlIndex(0));
    System.assertEquals(StatusCode.MISSING_ARGUMENT, ex.getDmlType(0));
    System.assertEquals(errors[0].getMessage(), ex.getDmlMessage(0));
    System.assertEquals(errors[0].getFields(), ex.getDmlFieldNames(0));
}
System.assert(caught);
`, CompileOptions{APIVersion: api})
			if err != nil {
				t.Fatal(err)
			}
			if _, err := machine.Execute(program); err != nil {
				t.Fatal(err)
			}
		})
	}
}
