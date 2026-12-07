package apextest

import (
	"fmt"
	"path/filepath"
	"testing"
)

func TestGridInt6CampaignInfluenceTypeLookupNativeConformance(t *testing.T) {
	// Grid int6 chunk 10, anonfixture-a6c31ec8246f50d34750ecce.
	// In a default Developer org, all five reflection forms return null
	// at API 50–59. The two control lookups retain their results.
	const testClass = "GridCampaignInfluenceTypeLookupTest"
	const testSource = `
@IsTest private class GridCampaignInfluenceTypeLookupTest {
    @IsTest static void probe() {
        System.assertEquals(null, Type.forName('Schema.CampaignInfluence'));
        System.assertEquals(null, Type.forName('CampaignInfluence'));
        System.assertEquals(null, Type.forName(null, 'Schema.CampaignInfluence'));
        System.assertEquals(null, Type.forName('', 'Schema.CampaignInfluence'));
        System.assertEquals(null, Type.forName('Schema', 'CampaignInfluence'));
        System.assertNotEquals(null, Type.forName('Schema.Account'));
        System.assertEquals(null, Type.forName('Schema.AbsentObject__c'));
    }
}`
	for version := 50; version <= 59; version++ {
		api := fmt.Sprintf("%d.0", version)
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api))
			writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), `{"edition":"Developer"}`)
			path := filepath.Join(root, "force-app/main/default/classes", testClass+".cls")
			writeFile(t, path, testSource)
			writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion></ApexClass>")
			run := Run(loadTestIndex(t, root), Options{SelectedClasses: []string{testClass}, NoDiskCache: true, Parallelism: 1})
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
				t.Fatalf("expected one test, got %+v", run.Summary())
			}
			if result := run.Suites[0].Cases[0]; result.Problem != nil {
				t.Fatalf("unexpected type lookup result: %+v", result)
			}
		})
	}
}
