package apextest

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
)

func TestCustomMetadataGetterSourceVersionNativeConformance(t *testing.T) {
	const fixture = "testdata/conformance/metadata_language_describe/project/force-app/main/default"
	// Native saved tests observe a catchable TypeException at 50.0. From 51.0,
	// both getters succeed, and ordinary SOQL works on both sides of the gate.
	for _, tc := range []struct {
		projectAPI  string
		classAPI    string
		unsupported bool
	}{
		{projectAPI: "50.0", classAPI: "50.0", unsupported: true},
		{projectAPI: "50.0", classAPI: "50.00", unsupported: true},
		{projectAPI: "51.0", classAPI: "51.0"},
		{projectAPI: "62.0", classAPI: "62.0"},
		{projectAPI: "67.0", classAPI: "67.0"},
		{projectAPI: "68.0", classAPI: "68.0"},
	} {
		t.Run(tc.classAPI, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":%q}`, tc.projectAPI))
			base := filepath.Join(root, "force-app/main/default")
			for _, name := range []string{
				"customMetadata/LocaleRule.Alpha.md-meta.xml",
				"objects/LocaleRule__mdt/LocaleRule__mdt.object-meta.xml",
			} {
				raw, err := os.ReadFile(filepath.Join(fixture, name))
				if err != nil {
					t.Fatal(err)
				}
				writeFile(t, filepath.Join(base, name), string(raw))
			}
			path := filepath.Join(base, "classes/MetadataGetterProbe.cls")
			writeFile(t, path, `
@IsTest private class MetadataGetterProbe {
    @IsTest static void scopedQuery() {
        System.assertEquals('en_US', [SELECT Language FROM LocaleRule__mdt LIMIT 1].Language);
    }
    @IsTest static void namedRecord() {
        System.assertEquals('en_US', LocaleRule__mdt.getInstance('Alpha').Language);
    }
    @IsTest static void recordById() {
        Id rowId = [SELECT Id FROM LocaleRule__mdt LIMIT 1].Id;
        System.assertEquals('en_US', LocaleRule__mdt.getInstance(rowId).Language);
    }
    @IsTest static void allRecords() {
        System.assertEquals('en_US', LocaleRule__mdt.getAll().get('Alpha').Language);
    }
}
`)
			writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+tc.classAPI+"</apiVersion><status>Active</status></ApexClass>")
			run := Run(loadTestIndex(t, root), Options{SelectedClasses: []string{"MetadataGetterProbe"}, NoDiskCache: true, Parallelism: 1})
			if run.Summary().Total != 4 {
				t.Fatalf("expected four test methods, got %+v", run.Summary())
			}
			for _, suite := range run.Suites {
				for _, row := range suite.Cases {
					if tc.unsupported && row.MethodName != "scopedQuery" {
						if row.Status != testreport.StatusFail || row.Problem == nil || row.Problem.Type != "System.TypeException" ||
							row.Problem.Message != "Unsupported sobject type and/or version" {
							t.Errorf("%s: status %s, problem %+v", row.MethodName, row.Status, row.Problem)
						}
					} else if row.Status != testreport.StatusPass {
						t.Errorf("%s: status %s, problem %+v", row.MethodName, row.Status, row.Problem)
					}
				}
			}
		})
	}
}
