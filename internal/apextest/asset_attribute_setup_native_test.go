package apextest

import (
	"fmt"
	"os"
	"testing"
)

func TestAssetAttributeSetupNativeRoutes(t *testing.T) {
	const fixture = "testdata/conformance/nulls_order_asset_attribute"
	classes := readVersionOracleClasses(t, fixture+"/project/force-app/main/default/classes", "NullCore62")
	setup, err := os.ReadFile(fixture + "/create.apex")
	if err != nil {
		t.Fatal(err)
	}
	t.Run("anonymous/62.0", func(t *testing.T) {
		index := loadTestIndex(t, fixture+"/project")
		org := orgFromIndex(index)
		runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
		if _, err := runAnonymousObservation(t, runner, index, string(setup), "62.0"); err != nil {
			t.Fatal(err)
		}
	})
	classes["AssetAttributeSetupTest"] = "@IsTest private class AssetAttributeSetupTest { @IsTest static void probe() {" + string(setup) + "} }"

	// The same setup succeeds when run anonymously at 62.0. In a saved test
	// the helper catches the DML error and the original assertion fails.
	const native = `[{"method":"probe","status":"fail","exception_type":"System.AssertException","message":"Assertion Failed: setup rejected"}]`
	for major := 57; major <= 68; major++ {
		api := fmt.Sprintf("%d.0", major)
		runConformanceSubtestParallel(t, api, func(t *testing.T) {
			requireVersionOracleSavedObservation(t, api, "AssetAttributeSetupTest.probe", native, classes)
		})
	}
}

func TestAssetAttributeSetupFailureReason(t *testing.T) {
	const fixture = "testdata/conformance/nulls_order_asset_attribute/project/force-app/main/default/classes"
	classes := readVersionOracleClasses(t, fixture, "NullCore62")
	classes["AssetAttributeSetupReason"] = `@IsTest private class AssetAttributeSetupReason {
		@IsTest static void probe() {
			Map<String,Object> field = NullCore62.probeField('AssetAttribute','AttributePicklistValueId');
			System.assert(false, String.valueOf(field.get('parentMode')) + '|' + field.get('skip') + '|' + field.get('parentError'));
		}
	}`
	// probeField records at most 160 characters of the child DML message.
	const children = "created|EXC System.DmlException: Insert failed. First exception on row 0; first error: ALL_OR_NONE_OPERATION_ROLLED_BACK, We can’t access the Attribute Value Store object in the database. Ask y|null"
	const inactive = "created|EXC System.DmlException: Insert failed. First exception on row 0; first error: INVALID_INPUT, You can’t insert this attribute definition because the associated picklist is not active.: |null"
	const parents = "null|no two parents|System.DmlException: Insert failed. First exception on row 0; first error: INVALID_INPUT, Looks like you don’t have access to the data type field of the selected picklist. Ask your Salesforce admin for help.: []"
	for _, tc := range []struct{ api, reason string }{{"58.0", children}, {"62.0", children}, {"65.0", inactive}, {"68.0", parents}} {
		t.Run(tc.api, func(t *testing.T) {
			native := `[{"method":"probe","status":"fail","exception_type":"System.AssertException","message":"Assertion Failed: ` + tc.reason + `"}]`
			requireVersionOracleSavedObservation(t, tc.api, "AssetAttributeSetupReason.probe", native, classes)
		})
	}
}
