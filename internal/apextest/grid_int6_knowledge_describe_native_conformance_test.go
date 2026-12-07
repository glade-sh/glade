package apextest

import (
	"fmt"
	"path/filepath"
	"testing"
)

// Int6 chunk 09 sweep-760724c810001728 records a null global lookup in
// a saved test at APIs 50–68. storage/testdata/knowledge_entity_picklists/org.tsv
// independently records NO_OBJECT for the same lookup on a Knowledge-enabled
// Developer org. knowledge_saved_class/org.tsv records the static API 58
// field and inline SOQL as available on that shape.
func TestGridInt6KnowledgeGlobalDescribeNativeConformance(t *testing.T) {
	for _, api := range []string{"50.0", "58.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(
				`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api))
			writeFile(t, filepath.Join(root, "config", "project-scratch-def.json"),
				`{"edition":"Developer","features":["Knowledge"],"settings":{"knowledgeSettings":{"enableKnowledge":true}}}`)
			static := ""
			if api == "58.0" {
				static = `
        System.assert(Schema.SObjectType.KnowledgeArticleVersion.fields.getMap().containsKey('NextReviewDate'));
        List<KnowledgeArticleVersion> rows = [SELECT NextReviewDate FROM KnowledgeArticleVersion LIMIT 1];
        System.assertEquals(0, rows.size());`
			}
			class := filepath.Join(root, "force-app", "main", "default", "classes", "GridKnowledgeDescribeProbe.cls")
			writeFile(t, class, `@IsTest private class GridKnowledgeDescribeProbe {
    @IsTest static void observe() {
        Map<String, Schema.SObjectType> catalog = Schema.getGlobalDescribe();
        System.assertEquals(false, catalog.containsKey('KnowledgeArticleVersion'));
        System.assertEquals(null, catalog.get('KnowledgeArticleVersion'));`+static+`
    }
}`)
			writeFile(t, class+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion></ApexClass>")
			run := Run(loadTestIndex(t, root), Options{
				SelectedClasses: []string{"GridKnowledgeDescribeProbe"}, NoDiskCache: true, Parallelism: 1,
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
