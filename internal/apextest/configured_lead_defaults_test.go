package apextest

import (
	"path/filepath"
	"testing"
)

func TestConfiguredLeadConstructorDefault(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"67.0","packageDirectories":[{"path":"force-app","default":true}]}`)
	writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), `{"edition":"Developer"}`)
	base := filepath.Join(root, "force-app/main/default")
	writeFile(t, filepath.Join(base, "objects/Lead/fields/DoNotCall.field-meta.xml"),
		`<CustomField xmlns="http://soap.sforce.com/2006/04/metadata"><fullName>DoNotCall</fullName><type>Checkbox</type><defaultValue>true</defaultValue></CustomField>`)
	path := filepath.Join(base, "classes/ConfiguredLead.cls")
	writeFile(t, path, `@IsTest private class ConfiguredLead {
		@IsTest static void defaults() {
			System.assertEquals(true, Lead.DoNotCall.getDescribe().getDefaultValue());
			SObject row = Lead.SObjectType.newSObject(null, true);
			System.assertEquals(true, row.get('DoNotCall'));
			System.assertEquals(false, row.get('HasOptedOutOfEmail'));
		}
	}`)
	writeFile(t, path+"-meta.xml", gapClassMeta("67.0"))
	run := Run(loadTestIndex(t, root), Options{NoDiskCache: true, Parallelism: 1})
	if run.Summary().Passed != 1 {
		t.Fatalf("configured Lead defaults: %+v", run.Suites)
	}
}
