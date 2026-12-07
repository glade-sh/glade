package apextest

import (
	"fmt"
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
)

func TestProductTransferRecordModeSourceVersionNativeConformance(t *testing.T) {
	for _, api := range []string{"50.0", "51.0", "52.0", "62.0", "67.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":%q}`, api))
			path := filepath.Join(root, "force-app/main/default/classes/ProductDefaultsProbe.cls")
			writeFile(t, path, `
@IsTest private class ProductDefaultsProbe {
    @IsTest static void productDefaults() {
        SObject blank = Product2.SObjectType.newSObject(null, false);
        System.assertEquals(null, blank.get('TransferRecordMode'));
        SObject loaded = Product2.SObjectType.newSObject(null, true);
        System.assertEquals('SendAndReceive', loaded.get('TransferRecordMode'));
    }
}
`)
			writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion><status>Active</status></ApexClass>")
			run := Run(loadTestIndex(t, root), Options{SelectedClasses: []string{"ProductDefaultsProbe"}, NoDiskCache: true, Parallelism: 1})
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
				t.Fatalf("expected one test method, got %+v", run.Summary())
			}
			row := run.Suites[0].Cases[0]
			if api == "50.0" || api == "51.0" {
				if row.Status != testreport.StatusFail || row.Problem == nil || row.Problem.Type != "System.SObjectException" ||
					row.Problem.Message != "Invalid field TransferRecordMode for Product2" {
					t.Fatalf("status %s, problem %+v", row.Status, row.Problem)
				}
			} else if row.Status != testreport.StatusPass {
				t.Fatalf("status %s, problem %+v", row.Status, row.Problem)
			}
		})
	}
}
