package apextest

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
)

func TestCustomMetadataGetInstanceVersionNativeConformance(t *testing.T) {
	const family = "testdata/conformance/process_builder_review_metadata"
	const settingObjects = "testdata/conformance/list_setting_runas_standard_user/project/force-app/main/default/objects"
	capture := filepath.Join(family, "getinstance-version")
	probe, err := os.ReadFile(filepath.Join(capture, "OracleMetadataInstanceIsolation.cls"))
	if err != nil {
		t.Fatal(err)
	}
	rows := readNativeTSV(t, filepath.Join(capture, "org.tsv"))
	if len(rows) != 20 {
		t.Fatalf("want the original API 50 row and 19 isolated rows, got %d", len(rows))
	}
	for _, row := range rows {
		t.Run(row["id"]+"/"+row["api"], func(t *testing.T) {
			api := row["api"]
			root := t.TempDir()
			project := filepath.Join(family, "project")
			copyTreePlain(t, project, root)
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"`+api+`"}`)
			defaultDir := filepath.Join(root, "force-app", "main", "default")
			classDir := filepath.Join(defaultDir, "classes")
			classMeta := `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>` + api + `</apiVersion><status>Active</status></ApexClass>`
			for _, name := range []string{"FernMetadata62", "FernMetadata62Test", "FernMetadata67", "FernMetadata67Test", "FernMetadataLog"} {
				writeFile(t, filepath.Join(classDir, name+".cls-meta.xml"), classMeta)
			}
			const originalTrigger = "FernMetadataTrigger.trigger-meta.xml"
			writeFile(t, filepath.Join(defaultDir, "triggers", originalTrigger), `<ApexTrigger xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+api+`</apiVersion><status>Active</status></ApexTrigger>`)

			class, method, _ := strings.Cut(row["entry"], ".")
			if class == "OracleMetadataInstanceIsolation" {
				writeFile(t, filepath.Join(classDir, class+".cls"), string(probe))
				writeFile(t, filepath.Join(classDir, class+".cls-meta.xml"), classMeta)
			}
			run := Run(loadTestIndex(t, root), Options{SelectedClasses: []string{class}, SelectedMethod: method, NoDiskCache: true, Parallelism: 1})
			var want []struct {
				Type    string `json:"exception_type"`
				Message string `json:"message"`
			}
			if err := json.Unmarshal([]byte(row["observation_json"]), &want); err != nil || len(want) != 1 {
				t.Fatalf("invalid native observation: %s", row["observation_json"])
			}
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
				t.Fatalf("want one observation, got %+v", run.Summary())
			}
			got := run.Suites[0].Cases[0]
			if got.Status != testreport.StatusFail || got.Problem == nil || got.Problem.Type != want[0].Type || got.Problem.Message != want[0].Message {
				t.Fatalf("Glade %s / %s, native %s / %s", got.Status, firstRunProblem(run), want[0].Type, want[0].Message)
			}

			if class == "OracleMetadataInstanceIsolation" && (api == "50.0" || api == "51.0") {
				const settingTestClass = "ListSettingInstanceControl"
				copyTreePlain(t, filepath.Join(settingObjects, "V35List__c"), filepath.Join(defaultDir, "objects", "V35List__c"))
				writeFile(t, filepath.Join(classDir, settingTestClass+".cls"), `@IsTest private class ListSettingInstanceControl {
 @IsTest static void observe() {
  insert new V35List__c(Name='Enabled', Val__c='control');
  System.assertEquals('control', V35List__c.getInstance('Enabled').Val__c);
 }
}`)
				writeFile(t, filepath.Join(classDir, settingTestClass+".cls-meta.xml"), classMeta)
				control := Run(loadTestIndex(t, root), Options{SelectedClasses: []string{settingTestClass}, SelectedMethod: method, NoDiskCache: true, Parallelism: 1})
				if got := control.Summary(); got.Total != 1 || got.Passed != 1 {
					t.Fatalf("list custom setting getInstance: %+v %s", got, firstRunProblem(control))
				}
			}
		})
	}
}
