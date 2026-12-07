package apextest

import (
	"fmt"
	"path/filepath"
	"testing"
)

func TestGridInt6UserDynamicFieldNativeConformance(t *testing.T) {
	// Grid int6 chunk 05: anonfixture-bea58423aebb4518dad4ae6c at
	// API 50–68 records System.SObjectException from a named helper.
	const helper = `public class ExperienceDynamicFieldUse {
		public static String observe() {
			try {
				new User().get('IsPortalEnabled');
				return 'available';
			} catch (Exception e) {
				return e.getTypeName();
			}
		}
	}`
	const test = `@IsTest private class GridUserFieldTest {
		@IsTest static void observe() {
			System.assertEquals('System.SObjectException', ExperienceDynamicFieldUse.observe());
		}
	}`
	for major := 50; major <= 68; major++ {
		api := fmt.Sprintf("%d.0", major)
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(
				`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api))
			writeFile(t, filepath.Join(root, "config", "project-scratch-def.json"), `{"edition":"Developer"}`)
			classes := filepath.Join(root, "force-app", "main", "default", "classes")
			for name, body := range map[string]string{"ExperienceDynamicFieldUse": helper, "GridUserFieldTest": test} {
				path := filepath.Join(classes, name+".cls")
				writeFile(t, path, body)
				writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion></ApexClass>")
			}
			run := Run(loadTestIndex(t, root), Options{
				SelectedClasses: []string{"GridUserFieldTest"}, NoDiskCache: true, Parallelism: 1,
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
