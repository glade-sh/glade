package apextest

import (
	"fmt"
	"path/filepath"
	"testing"
)

// A plain Developer org has the record types the project declares. Apex that
// names another one does not create it.
//
// NATIVE plain_developer_record_types internal/apextest/testdata/conformance/plain_developer_record_types/org.tsv istest 50.0-68.0
func TestPlainDeveloperRecordTypesNativeConformance(t *testing.T) {
	expressions := map[string]string{
		"query_undeclared":            `String.valueOf([SELECT Id FROM RecordType WHERE SObjectType = 'Account' AND DeveloperName = 'Synthetic_Client'].size())`,
		"describe_undeclared_is_null": `String.valueOf(Schema.SObjectType.Account.getRecordTypeInfosByDeveloperName().get('Synthetic_Client') == null)`,
	}
	for _, row := range readNativeTSV(t, "testdata/conformance/plain_developer_record_types/org.tsv") {
		api := row["api"]
		t.Run(api+"/"+row["case"], func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(
				`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api))
			writeFile(t, filepath.Join(root, "config", "project-scratch-def.json"), `{"orgName":"plain","edition":"Developer"}`)
			path := filepath.Join(root, "force-app", "main", "default", "classes", "RecordTypeProbe.cls")
			writeFile(t, path, "@IsTest private class RecordTypeProbe { @IsTest static void observe() { System.assertEquals('"+row["observation"]+"', "+expressions[row["case"]]+"); } }")
			writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion></ApexClass>")
			run := Run(loadTestIndex(t, root), Options{SelectedClasses: []string{"RecordTypeProbe"}, NoDiskCache: true, Parallelism: 1})
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
				t.Fatalf("expected one saved Apex test: %+v", run.Summary())
			}
			if failure := run.Suites[0].Cases[0].Problem; failure != nil {
				t.Fatal(failure.Message)
			}
		})
	}
}
