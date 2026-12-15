package apextest

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

// Replay the anonymous and saved-test captures in dataweave_identity/org.tsv.
func TestDataWeaveCollectionIdentityNativeConformance(t *testing.T) {
	useNativeDataWeaveToolchain(t)
	dir := filepath.Join("testdata", "conformance", "dataweave_identity")
	read := func(name string) string {
		t.Helper()
		data, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	body := read("collectionTypes.apex")
	script := read("identity.dwl")
	for version := 50; version <= 68; version++ {
		api := fmt.Sprintf("%d.0", version)
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api))
			dir := filepath.Join(root, "force-app/main/default")
			scriptPath := filepath.Join(dir, "dw/identity.dwl")
			writeFile(t, scriptPath, script)
			writeFile(t, scriptPath+"-meta.xml", fmt.Sprintf(`<DataWeaveResource xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>%s</apiVersion><isGlobal>false</isGlobal></DataWeaveResource>`, api))
			classPath := filepath.Join(dir, "classes/IdentityTest.cls")
			writeFile(t, classPath, "@IsTest private class IdentityTest { @IsTest static void observe() {\n"+body+"\n} }")
			writeFile(t, classPath+"-meta.xml", fmt.Sprintf(`<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>%s</apiVersion><status>Active</status></ApexClass>`, api))

			index := loadTestIndex(t, root)
			org := orgFromIndex(index)
			runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
			if _, err := runAnonymousObservation(t, runner, index, body, api); err != nil {
				t.Fatal(err)
			}
			run := Run(index, Options{})
			if got := run.Summary(); got.Total != 1 || got.Passed != 1 {
				t.Fatalf("collection identity: %+v", run.Suites)
			}
		})
	}
}
