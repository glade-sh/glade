package apextest

import (
	"fmt"
	"path/filepath"
	"testing"
)

// enableFeeds gives a custom object its feed type. On Account, Contact and
// Opportunity it leaves the captured report type catalog in place.
func TestEnableFeedsKeepsReportCatalog(t *testing.T) {
	for _, api := range []string{"62.0", "67.0"} {
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api))
			base := filepath.Join(root, "force-app/main/default")
			writeFile(t, filepath.Join(base, "reports/B6_Reports.reportFolder-meta.xml"), `<ReportFolder><name>B6 Reports</name></ReportFolder>`)
			writeFile(t, filepath.Join(base, "reports/B6_Reports/B6_Account.report-meta.xml"), `<Report><name>B6 Account</name><format>Tabular</format><reportType>AccountList</reportType><scope>organization</scope><columns><field>ACCOUNT.NAME</field></columns></Report>`)
			for _, name := range []string{"Account", "Contact", "Opportunity"} {
				writeFile(t, filepath.Join(base, "objects", name, name+".object-meta.xml"), `<CustomObject xmlns="http://soap.sforce.com/2006/04/metadata"><enableFeeds>true</enableFeeds></CustomObject>`)
			}
			for name, enabled := range map[string]string{"Sfy__c": "true", "Sfn__c": "false"} {
				writeFile(t, filepath.Join(base, "objects", name, name+".object-meta.xml"), `<CustomObject xmlns="http://soap.sforce.com/2006/04/metadata"><label>`+name+`</label><pluralLabel>`+name+`</pluralLabel><nameField><label>N</label><type>Text</type></nameField><deploymentStatus>Deployed</deploymentStatus><sharingModel>ReadWrite</sharingModel><enableFeeds>`+enabled+`</enableFeeds></CustomObject>`)
			}
			writeFile(t, filepath.Join(base, "classes/B6Feeds.cls"), `@IsTest(SeeAllData=true) private class B6Feeds { @IsTest static void observed(){Report r=[SELECT Id FROM Report WHERE DeveloperName='B6_Account' LIMIT 1];System.assertEquals(3,Reports.ReportManager.describeReport(r.Id).getReportTypeMetadata().getCategories().size());System.assertEquals(true,Sfy__c.SObjectType.getDescribe().isFeedEnabled());System.assertEquals(false,Sfn__c.SObjectType.getDescribe().isFeedEnabled());System.assertEquals(true,Schema.getGlobalDescribe().containsKey('Sfy__Feed'));System.assertEquals(false,Schema.getGlobalDescribe().containsKey('Sfn__Feed'));System.assertEquals(0,[SELECT Id FROM Sfy__Feed].size());} }`)
			writeFile(t, filepath.Join(base, "classes/B6Feeds.cls-meta.xml"), `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+api+`</apiVersion><status>Active</status></ApexClass>`)
			index := loadTestIndex(t, root)
			InvalidateRuntimeCaches()
			run := Run(index, Options{Parallelism: 1, SelectedClasses: []string{"B6Feeds"}})
			if summary := run.Summary(); summary.Total != 1 || summary.Passed != 1 || summary.Errors != 0 {
				t.Fatalf("%+v; %v", summary, firstRunProblem(run))
			}
		})
	}
}
