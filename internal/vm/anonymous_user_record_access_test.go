package vm

import (
	"reflect"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// R5G3-48 captures validation precedence for the dynamic SOQL clause and
// the Database.query overload in anonymous Apex.
func TestAnonymousUserRecordAccessSystemMode(t *testing.T) {
	const source = `
Id actor = UserInfo.getUserId();
String direct = 'SELECT RecordId, HasReadAccess FROM UserRecordAccess WHERE UserId = :actor';
String byRecord = direct + ' AND RecordId = :actor';
List<String> queries = new List<String>{
    direct + ' AND RecordId = :missingRecord WITH SYSTEM_MODE',
    'SELECT RecordId FROM UserRecordAccess WHERE UserId = :missingUser AND RecordId = :actor WITH SYSTEM_MODE',
    byRecord + ' AND HasReadAccess = TRUE WITH SYSTEM_MODE',
    direct + ' WITH SYSTEM_MODE',
    byRecord + ' WITH SYSTEM_MODE',
    direct + ' AND RecordId = :missingRecord',
    'SELECT RecordId, HasReadAccess FROM UserRecordAccess WHERE RecordId = :actor',
    byRecord + ' AND HasReadAccess = TRUE'
};
for (Integer i = 0; i < queries.size(); i++) {
    try {
        List<SObject> rows;
        if (i < 5) {
            rows = Database.query(queries[i]);
        } else {
            rows = Database.query(queries[i], AccessLevel.SYSTEM_MODE);
        }
        System.debug('rows=' + rows.size());
    } catch (Exception failure) {
        System.debug(failure.getTypeName() + '|' + failure.getMessage());
    }
}
`
	const security = "System.SecurityException|Cannot use SYSTEM_MODE access level in anonymous execution of Apex."
	want := []string{
		"System.QueryException|Variable does not exist: missingRecord",
		"System.QueryException|Variable does not exist: missingUser",
		"System.QueryException|Cannot filter on a Has*Access field when selecting a result field in addition to RecordId",
		"System.QueryException|Where clause must contain either RecordId = [single ID] or RecordId IN [list of IDs]",
		security,
		security,
		security,
		security,
	}
	for _, version := range []string{"62.0", "63.0", "64.0", "65.0", "66.0", "67.0", "68.0"} {
		t.Run(version, func(t *testing.T) {
			program, err := CompileAnonymousWithOptions(source, CompileOptions{APIVersion: version})
			if err != nil {
				t.Fatal(err)
			}
			org := testDataOrg()
			storage.EnsureDeterministicPlatformData(&org)
			storage.EnsureStandardObject(&org, "UserRecordAccess")
			org.APIVersion = version
			machine := New(nil)
			machine.SetOrg(&org)
			result, err := machine.Execute(program)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(result.Debug, want) {
				t.Errorf("debug = %q, want %q", result.Debug, want)
			}
		})
	}
}
