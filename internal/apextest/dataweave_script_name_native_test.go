package apextest

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"testing"
)

func TestRunDataWeaveScriptHandleDisplaysResourceName(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"68.0","packageDirectories":[{"path":"force-app","default":true}]}`)
	const layout = "force-app/main/default"
	const resource = "gladeDwScriptHandleName"
	dw := filepath.Join(root, layout, "dw", resource+".dwl")
	writeFile(t, dw, "%dw 2.0\noutput text/plain\n---\n\"owned\"\n")
	writeFile(t, dw+"-meta.xml", `<DataWeaveResource xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>68.0</apiVersion><isGlobal>false</isGlobal></DataWeaveResource>`)
	for api := 50; api <= 68; api++ {
		name := fmt.Sprintf("ScriptHandleDisplayAt%dTest", api)
		cls := filepath.Join(root, layout, "classes", name+".cls")
		writeFile(t, cls, fmt.Sprintf(`@IsTest private class %s {
			@IsTest static void handleDisplaysResourceName() {
				DataWeave.Script dynamicScript = DataWeave.Script.createScript('%s');
				DataWeave.Script generatedScript = new DataWeaveScriptResource.%s();
				System.assertEquals('%s', dynamicScript.toString());
				System.assertEquals('%s', generatedScript.toString());
				System.assertEquals('%s', String.valueOf(dynamicScript));
				System.assertEquals('%s', String.valueOf(generatedScript));
			}
		}`, name, resource, resource, resource, resource, resource, resource))
		writeFile(t, cls+"-meta.xml", fmt.Sprintf(`<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>%d.0</apiVersion><status>Active</status></ApexClass>`, api))
	}
	run := Run(loadTestIndex(t, root), Options{})
	if summary := run.Summary(); summary.Total != 19 || summary.Passed != 19 {
		payload, _ := json.Marshal(run)
		t.Fatalf("DataWeave handle display: %s", payload)
	}
}
