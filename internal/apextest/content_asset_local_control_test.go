package apextest

import (
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/storage"
)

// These are local diagnostics, not native observations. They distinguish the
// asset creation path from filtering an already seeded ContentAsset.
func TestContentAssetLocalControls(t *testing.T) {
	controls := []struct {
		name string
		body string
		seed bool
	}{
		{"unfiltered_creation", `Integer beforeCount = [SELECT count() FROM ContentAsset];
ContentVersion c = new ContentVersion(Title='Synthetic Icon', PathOnClient='synthetic.png', VersionData=EncodingUtil.base64Decode('iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mNk+A8AAQUBAScY42YAAAAASUVORK5CYII='), IsAssetEnabled=true);
insert c;
Integer afterCount = [SELECT count() FROM ContentAsset];
System.assertEquals(beforeCount + 1, afterCount);`, false},
		{"seeded_filter", `Id doc = '069000000000001';
List<ContentAsset> allAssets = [SELECT Id FROM ContentAsset];
List<ContentAsset> matches = [SELECT Id, DeveloperName FROM ContentAsset WHERE ContentDocumentId = :doc];
System.assertEquals(1, allAssets.size());
System.assertEquals(1, matches.size());
System.assertEquals('Seeded_Asset', matches[0].DeveloperName);`, true},
	}
	for _, control := range controls {
		t.Run(control.name, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"68.0","packageDirectories":[{"path":"force-app","default":true}]}`)
			path := filepath.Join(root, "force-app", "main", "default", "classes", "ContentAssetLocalControl.cls")
			writeFile(t, path, "@IsTest private class ContentAssetLocalControl { @IsTest static void probe() {\n"+control.body+"\n} }")
			writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>68.0</apiVersion></ApexClass>")
			index := loadTestIndex(t, root)
			if index.HasErrors() {
				t.Fatalf("index: %v", index.Diagnostics)
			}
			if analysis := sema.Analyze(index); analysis.HasErrors() {
				t.Fatalf("semantics: %v", analysis.Diagnostics)
			}
			tests := Discover(index, Options{SelectedClasses: []string{"ContentAssetLocalControl"}, SelectedMethod: "probe"})
			if len(tests) != 1 {
				t.Fatalf("discovered %d tests", len(tests))
			}
			methods, methodErrors := compileTestMethods(tests)
			programs, programErrors := compileTestInvokePrograms(tests)
			key := testCaseKey(tests[0])
			if methodErrors[key] != nil || programErrors[key] != nil {
				t.Fatalf("compile: %v %v", methodErrors[key], programErrors[key])
			}
			org := orgFromIndex(index)
			org.APIVersion = "68.0"
			if control.seed {
				storage.EnsureStandardObject(&org, "ContentAsset")
				object := org.Objects["ContentAsset"]
				id := storage.ID("03S000000000001")
				object.PutRecord(id, storage.Record{Object: "ContentAsset", ID: id, Fields: map[string]storage.Value{
					"ContentDocumentId": storage.IDValue(storage.ID("069000000000001")),
					"DeveloperName":     storage.StringValue("Seeded_Asset"),
				}})
				org.Objects["ContentAsset"] = object
			}
			runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
			machine := runner.newMachine()
			machine.EnableTestContext()
			if err := machine.RegisterMethod(methods[key]); err != nil {
				t.Fatal(err)
			}
			if _, err := machine.ExecuteInClass(programs[key], tests[0].ClassName); err != nil {
				t.Fatal(err)
			}
		})
	}
}
