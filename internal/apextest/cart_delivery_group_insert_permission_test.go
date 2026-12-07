package apextest

import (
	"path/filepath"
	"testing"
)

// Native chunk-02 rows 18 and 19 run the commerce custom-field helper with the
// permission set deployed but unassigned. The assigned control is covered by
// TestCommerceCalculatorCartShapesNativeConformance using the same project.
func TestCartDeliveryGroupInsertWithoutFieldGrant(t *testing.T) {
	const fixture = "testdata/conformance/commerce_cart_custom_fields"
	const source = `@IsTest private class CartFieldProbe {
		@IsTest static void probe() { System.debug('R5|cf|' + R5Cf.run()); }
	}`
	const message = "R5|cf|mk=System.DmlException|Operation failed due to fields being inaccessible on Sobject CartDeliveryGroup, check errors on Exception or Result! "
	scratch := vmCoreNeighborSource(t, fixture, "project-scratch-def.json")
	metadata := filepath.Join(fixture, "project/force-app/main/default")
	for _, api := range []string{"67.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			want := vmCoreNativeObservation{Method: "probe", Status: "pass", Debug: []string{message}}
			runVMCoreSavedTestWithProject(t, "CartFieldProbe.cls", []byte(source), scratch, api, want, func(root string) {
				writeVMCoreNeighborClass(t, root, filepath.Join(metadata, "classes"), "R5Cf.cls", api)
				for _, dir := range []string{"objects", "permissionsets"} {
					copyTreePlain(t, filepath.Join(metadata, dir), filepath.Join(root, "force-app/main/default", dir))
				}
			})
		})
	}
}
