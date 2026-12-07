package apextest

import (
	"path/filepath"
	"testing"
)

// a standard Boolean read through SObject.get on an unpopulated
// record is null natively (new, Schema newSObject, inserted caller, clone),
// while dotted reads stay false.
func TestStandardCheckboxNewSObjectGetAnonymousIsTestNamedVMNativeConformance(t *testing.T) {
	runRuntimeShapeFixture(t, "testdata/conformance/standard_checkbox_new_sobject_get", "StdCheckboxProbe", "StdCheckboxProbeTest", 14, 0, nil)
}

// INT6 chunk 07, methodfixture-a5a66d6d100fb9cbb4b8c96d (StdCheckboxProbeTest.dot).
func TestHistoricalProductCheckboxNativeConformance(t *testing.T) {
	for _, api := range []string{"50.0", "61.0", "63.0", "66.0"} {
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			base := filepath.Join(root, "force-app/main/default/classes")
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"`+api+`"}`)
			writeFile(t, filepath.Join(base, "ProductCheckboxProbe.cls-meta.xml"), "<ApexClass><apiVersion>"+api+"</apiVersion><status>Active</status></ApexClass>")
			writeFile(t, filepath.Join(base, "ProductCheckboxProbe.cls"), `
@IsTest private class ProductCheckboxProbe {
    @IsTest static void freshRecord() {
        Product2 ordinary = new Product2();
        System.assertEquals(false, ordinary.IsActive);
        SObject row = Schema.getGlobalDescribe().get('Product2').newSObject();
        System.assertEquals(null, row.get('IsActive'));
        System.assertEquals(false, row.isSet('IsActive'));
        System.assertEquals(0, row.getPopulatedFieldsAsMap().size());
    }
}`)
			run := Run(loadTestIndex(t, root), Options{NoDiskCache: true, Parallelism: 1})
			if summary := run.Summary(); summary.Total != 1 || summary.Passed != 1 {
				t.Fatalf("expected the native checkbox observation: %s", firstRunProblem(run))
			}
		})
	}
}
