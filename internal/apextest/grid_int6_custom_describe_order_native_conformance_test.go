package apextest

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestGridInt6CustomDescribeOrderNativeConformance(t *testing.T) {
	// Grid int6 chunk 08: remaining-e2da88c6ac5174a1ad00f3b5.
	// The named native probes visit these custom field keys in the same
	// order at every captured API, 50–68.
	const class = "GridCustomDescribeOrderTest"
	const source = `@IsTest private class GridCustomDescribeOrderTest {
		@IsTest static void observe() {
			Schema.DescribeSObjectResult child = Schema.getGlobalDescribe().get('AlphaBranch__c').getDescribe();
			List<String> names = new List<String>();
			for (String name : child.fields.getMap().keySet()) {
				if (name.endsWith('__c')) names.add(name);
			}
			System.assertEquals(new List<String>{'ab_orchard__c', 'aa_orchard__c', 'visitdate__c', 'ac_orchard__c'}, names);
		}
	}`
	const metadata = "testdata/conformance/native_behavior_matrix/project/force-app/main/default/objects"
	for major := 50; major <= 68; major++ {
		api := fmt.Sprintf("%d.0", major)
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(
				`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api))
			writeFile(t, filepath.Join(root, "config", "project-scratch-def.json"), `{"edition":"Developer"}`)
			base := filepath.Join(root, "force-app/main/default")
			if err := os.CopyFS(filepath.Join(base, "objects"), os.DirFS(metadata)); err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(base, "classes", class+".cls")
			writeFile(t, path, source)
			writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion></ApexClass>")
			run := Run(loadTestIndex(t, root), Options{
				SelectedClasses: []string{class}, NoDiskCache: true, Parallelism: 1,
			})
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
				t.Fatalf("expected one saved Apex test: %+v", run.Summary())
			}
			if failure := run.Suites[0].Cases[0].Problem; failure != nil {
				t.Fatal(failure.Message)
			}
		})
	}
}
