package apextest

import (
	"path/filepath"
	"testing"
)

// The API 62 native controls cover an empty singleton in list_query_visibility/org.tsv
// and a lookup of a deployed template by DeveloperName in email_activity/org.tsv
// (isTest, template). This synthetic fixture exercises both preconditions.
func newNamedEmailTemplateProject(t *testing.T) salesforceSurfaceProject {
	t.Helper()
	project := newSalesforceSurfaceProject(t, `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"62.0"}`)
	project.writeClass("NamedTemplateTest", `@IsTest(SeeAllData=true)
private class NamedTemplateTest {
    private static EmailTemplate lookup(String requestedName) {
        return [SELECT Id FROM EmailTemplate WHERE DeveloperName = :requestedName];
    }

    private static void assertMissing(String requestedName) {
        List<EmailTemplate> found = [SELECT Id FROM EmailTemplate WHERE DeveloperName = :requestedName];
        System.assertEquals(0, found.size());
        try {
            lookup(requestedName);
            System.assert(false, 'Expected the singleton lookup to throw for ' + requestedName);
        } catch (QueryException e) {
            System.assertEquals('List has no rows for assignment to SObject', e.getMessage());
        }
    }

    @IsTest static void beforeSeed() {
        assertMissing('Probe_Template');
    }

    @IsTest static void afterSeed() {
        List<EmailTemplate> found = [SELECT Id FROM EmailTemplate WHERE DeveloperName = 'Probe_Template'];
        System.assertEquals(1, found.size(), 'The test requires a seeded template');
        System.assertNotEquals(null, found[0].Id);
        System.assertEquals(found[0].Id, lookup('Probe_Template').Id);
        assertMissing('Missing_Template');
    }
}`)
	return project
}

func runNamedTemplateMethod(t *testing.T, project salesforceSurfaceProject, method string) {
	t.Helper()
	run := Run(loadTestIndex(t, project.root), Options{
		SelectedClasses: []string{"NamedTemplateTest"},
		SelectedMethod:  method,
		NoDiskCache:     true,
	})
	if got := run.Summary(); got.Total != 1 || got.Passed != 1 {
		t.Fatalf("%s: summary=%+v problem=%s", method, got, firstRunProblem(run))
	}
}

func seedNamedEmailTemplate(t *testing.T, project salesforceSurfaceProject) {
	t.Helper()
	template := filepath.Join(project.root, "force-app/main/default/email/unfiled$public/Probe_Template.email")
	writeFile(t, template, "Synthetic message")
	writeFile(t, template+"-meta.xml", `<EmailTemplate xmlns="http://soap.sforce.com/2006/04/metadata">
    <available>true</available><encodingKey>UTF-8</encodingKey><name>Probe template</name>
    <style>none</style><subject>Probe subject</subject><type>text</type>
</EmailTemplate>`)
}

func TestNamedEmailTemplateFixture(t *testing.T) {
	runNamedTemplateMethod(t, newNamedEmailTemplateProject(t), "beforeSeed")
	seeded := newNamedEmailTemplateProject(t)
	seedNamedEmailTemplate(t, seeded)
	runNamedTemplateMethod(t, seeded, "afterSeed")
}
