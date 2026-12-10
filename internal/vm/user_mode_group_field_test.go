package vm

import (
	"fmt"
	"testing"

	"github.com/glade-sh/glade/internal/soql"
)

// The hiddenGroup fixture groups on a field absent from the select list.
func TestUserModeUnprojectedGroupField(t *testing.T) {
	const query = "SELECT COUNT(Id) n FROM PermissionProbe__c WITH USER_MODE GROUP BY Summary__c"
	for major := 50; major <= 68; major++ {
		api := fmt.Sprintf("%d.0", major)
		t.Run(api, func(t *testing.T) {
			message := soql.MissingColumnMessage("Summary__c", "PermissionProbe__c")
			reject := `try {
				Database.query('` + query + `');
				System.assert(false, 'grouped on an unreadable field');
			} catch (QueryException e) {
				System.assertEquals(` + apexStringLiteral(message) + `, e.getMessage());
				System.assertEquals(new Map<String,Set<String>>{
					'PermissionProbe__c' => new Set<String>{'Summary__c'}
				}, e.getInaccessibleFields());
			}`
			for _, tc := range []struct{ principal, source string }{
				{"granted", "Database.query('" + query + "');"},
				{"readOnly", reject},
			} {
				machine := permissionTransportVM(api, tc.principal)
				program, err := CompileAnonymousWithOptions(tc.source, CompileOptions{APIVersion: api})
				if err != nil {
					t.Fatal(err)
				}
				if _, err := machine.Execute(program); err != nil {
					t.Errorf("%s: %v", tc.principal, err)
				}
			}
		})
	}
}
