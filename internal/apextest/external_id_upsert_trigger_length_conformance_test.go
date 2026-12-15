package apextest

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestExternalIDUpsertTriggerLengthNativeConformance(t *testing.T) {
	const fixture = "testdata/conformance/external_id_upsert_length/neighbor-g5-21"
	rows := readReleaseGateTSV(t, filepath.Join(fixture, "org.tsv"), "id,api,route,compiled,success,outcome,class_api,trigger_api,residue")
	if len(rows) != 19 {
		t.Fatalf("expected 19 native observations, got %d", len(rows))
	}
	source, err := os.ReadFile(filepath.Join(fixture, "probe.apex"))
	if err != nil {
		t.Fatal(err)
	}
	source = append(source, "\nSystem.debug('G5=residue:' + [SELECT COUNT() FROM JuniperRow__c]);\n"...)
	for _, row := range rows {
		api, triggerAPI := row[1], row[7]
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":%q}`, api))
			metadata := filepath.Join(root, "force-app", "main", "default")
			for _, name := range []string{
				"objects/JuniperRow__c/JuniperRow__c.object-meta.xml",
				"objects/JuniperRow__c/fields/Key__c.field-meta.xml",
				"permissionsets/JuniperRowAccess.permissionset-meta.xml",
				"triggers/JuniperAdmission.trigger",
			} {
				body, err := os.ReadFile(filepath.Join(fixture, filepath.Base(name)))
				if err != nil {
					t.Fatal(err)
				}
				writeFile(t, filepath.Join(metadata, name), string(body))
			}
			writeFile(t, filepath.Join(metadata, "triggers", "JuniperAdmission.trigger-meta.xml"), fmt.Sprintf(`<ApexTrigger xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>%s</apiVersion><status>Active</status></ApexTrigger>`, triggerAPI))

			index := loadTestIndex(t, root)
			org := orgFromIndex(index)
			org.APIVersion = api
			assignCapturedPermissionSets(t, &org, "JuniperRowAccess")
			runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
			triggers, failures := compileProjectTriggers(index)
			if len(failures) != 0 {
				t.Fatal(failures)
			}
			for _, trigger := range triggers {
				if err := runner.base.RegisterTrigger(trigger); err != nil {
					t.Fatal(err)
				}
			}
			result, err := runAnonymousObservation(t, runner, index, string(source), api)
			if err != nil {
				t.Fatal(err)
			}
			var observations []string
			for _, line := range result.Debug {
				if value, ok := strings.CutPrefix(line, "G5="); ok {
					observations = append(observations, value)
				}
			}
			if got, want := strings.Join(observations, "; "), row[5]+"; residue:"+row[8]; got != want {
				t.Fatalf("native=%q; Glade=%q", want, got)
			}
		})
	}
}
