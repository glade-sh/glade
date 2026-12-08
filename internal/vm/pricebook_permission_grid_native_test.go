package vm

import (
	"fmt"
	"testing"
)

// Grid int6 chunk 11, loose-6f74e0c67033ef815e25969c, APIs 50 and 57–68.
func TestPricebookObjectPermissionPartialInsertNativeConformance(t *testing.T) {
	const source = `
PermissionSet grantSet = new PermissionSet(Name='GrantProbe', Label='Grant probe');
insert grantSet;
List<ObjectPermissions> grants = new List<ObjectPermissions>();
for (String name : new List<String>{'Account','Opportunity','Asset','Contract','Order'}) {
    grants.add(new ObjectPermissions(ParentId=grantSet.Id, SObjectType=name,
        PermissionsRead=true, PermissionsCreate=true, PermissionsEdit=true, PermissionsDelete=false));
}
grants.add(new ObjectPermissions(ParentId=grantSet.Id, SObjectType='Pricebook2', PermissionsRead=true));
List<Database.SaveResult> results = Database.insert(grants, false);
System.assertEquals(6, results.size());
for (Integer i=0; i<5; i++) System.assertEquals(true, results[i].isSuccess());
System.assertEquals(false, results[5].isSuccess());
System.assertEquals(StatusCode.FIELD_INTEGRITY_EXCEPTION, results[5].getErrors()[0].getStatusCode());
`
	for _, api := range []int{50, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68} {
		version := fmt.Sprintf("%d.0", api)
		t.Run(version, func(t *testing.T) {
			if err := executeDefaultDeveloperGridProbe(t, version, source); err != nil {
				t.Fatal(err)
			}
		})
	}
}
