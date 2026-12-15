package vm

import (
	"fmt"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestAnonymousPermissionSetMixedInsertNative(t *testing.T) {
	// g2p_setup_insert/org.tsv, anonymous B005, B006 and B010.
	const permissionSet = "new PermissionSet(Name='SetupProbe', Label='Setup probe')"
	const hours = "new BusinessHours(Name='Setup probe')"
	const account = "new Account(Name='SetupProbeAfter')"
	const conflict = "MIXED_DML_OPERATION/DML operation on setup object is not permitted after you have updated a non-setup object (or vice versa): PermissionSet, original object: Account//id=false"
	const denied = "CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY/DML not allowed on BusinessHours//id=false"
	for major := 50; major <= 68; major++ {
		api := fmt.Sprintf("%d.0", major)
		for _, tc := range []struct{ name, rows, want string }{
			{"B005", hours + ", " + permissionSet + ", " + account, denied + "|" + conflict + "|OK/id=true/accounts=1"},
			{"B006", permissionSet + ", " + hours, conflict + "|" + denied + "/accounts=0"},
			{"B010", permissionSet, conflict + "/accounts=0"},
		} {
			t.Run(api+"/"+tc.name, func(t *testing.T) {
				org := storage.NewOrgState()
				org.APIVersion = api
				for _, object := range []string{"Account", "PermissionSet", "BusinessHours"} {
					storage.EnsureStandardObject(&org, object)
				}
				machine := New(nil)
				machine.SetOrg(&org)
				source := `
insert new Account(Name='SetupProbeBefore');
List<Database.SaveResult> results = Database.insert(new List<SObject>{` + tc.rows + `}, false);
List<String> observations = new List<String>();
for (Database.SaveResult row : results) {
    String detail = 'OK';
    if (!row.isSuccess()) {
        System.assertEquals(1, row.getErrors().size());
        Database.Error error = row.getErrors()[0];
        detail = String.valueOf(error.getStatusCode()) + '/' + error.getMessage() + '/' + String.join(error.getFields(), ',');
    }
    observations.add(detail + '/id=' + String.valueOf(row.getId() != null));
}
String observed = String.join(observations, '|') + '/accounts=' + [SELECT COUNT() FROM Account WHERE Name='SetupProbeAfter'];
System.assertEquals(` + apexStringLiteral(tc.want) + `, observed);
`
				program, err := CompileAnonymousWithOptions(source, CompileOptions{APIVersion: api})
				if err != nil {
					t.Fatal(err)
				}
				if _, err := machine.Execute(program); err != nil {
					t.Fatal(err)
				}
			})
		}
	}
}
