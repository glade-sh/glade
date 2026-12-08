package apextest

import (
	"path/filepath"
	"testing"
)

// The managed_set_options native rows at 67.0 and 68.0 seed these two
// package-owned objects without a subscriber field grant before querying them.
func TestManagedPackageSeedInsertNativeConformance(t *testing.T) {
	t.Cleanup(InvalidateRuntimeCaches)
	base := t.TempDir()
	dependency := filepath.Join(base, "dep")
	writeFile(t, filepath.Join(dependency, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"namespace":"gladens004","sourceApiVersion":"62.0"}`)
	for _, tc := range []struct{ object, field string }{
		{"Collision", "Collide"},
		{"Solo", "Only"},
	} {
		object := tc.object + "__c"
		field := tc.field + "__c"
		dir := filepath.Join(dependency, "force-app/main/default/objects", object)
		writeFile(t, filepath.Join(dir, object+".object-meta.xml"), `<CustomObject xmlns="http://soap.sforce.com/2006/04/metadata"><label>`+tc.object+`</label><visibility>Public</visibility><nameField><label>Name</label><type>Text</type></nameField><sharingModel>ReadWrite</sharingModel></CustomObject>`)
		writeFile(t, filepath.Join(dir, "fields", field+".field-meta.xml"), `<CustomField xmlns="http://soap.sforce.com/2006/04/metadata"><fullName>`+field+`</fullName><label>`+tc.field+`</label><type>Text</type><length>64</length></CustomField>`)
	}
	for _, api := range []string{"67.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			root := filepath.Join(base, api)
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"62.0"}`)
			writeFile(t, filepath.Join(root, "glade.yml"), "project:\n  managedPackageDependencies: [\"gladens004:../dep\"]\n")
			const class = "ManagedSeedTest"
			path := filepath.Join(root, "force-app/main/default/classes", class+".cls")
			writeFile(t, path, `@IsTest private class ManagedSeedTest {
    @IsTest static void collision() {
        insert new gladens004__Collision__c(gladens004__Collide__c = 'pkg');
    }
    @IsTest static void solo() {
        insert new gladens004__Solo__c(gladens004__Only__c = 'pkg');
    }
}`)
			writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion></ApexClass>")
			run := Run(loadTestIndex(t, root), Options{SelectedClasses: []string{class}, NoDiskCache: true, Parallelism: 1})
			for _, suite := range run.Suites {
				for _, result := range suite.Cases {
					if result.Problem != nil {
						t.Errorf("%s: %s: %s", result.MethodName, result.Problem.Type, result.Problem.ResultMessage())
					}
				}
			}
			if summary := run.Summary(); summary.Total != 2 || summary.Passed != 2 {
				t.Fatalf("expected two successful packaged seed inserts, got %+v", summary)
			}
		})
	}
}
