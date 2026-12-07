package apextest_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/apextest"
)

func TestGridInt6ChildProjectionNativeConformance(t *testing.T) {
	// Int6 native rows at API 50–68: remaining-43262b7e5f4d7531913e194f
	// (chunk 00), remaining-e7cc1565d644048c75fde6a7 (chunk 07), and
	// remaining-849ec07414442bf5978cd689 (chunk 10).
	const method = "childProjection"
	const capture = "Q3.childProjection"
	const message = "Invalid conversion from runtime type List<DootSecQ3ChildB1031__c> to SObject"
	for _, fixture := range []string{"62", "67"} {
		class := "C11Q3A" + fixture + "C1"
		marker := "c11.Q3.admin.api" + fixture + "|" + capture
		project := filepath.Join("testdata", "conformance", "c11_q345", "project", "c11-q3-fresh-api"+fixture+"-restricted-admin-c1")
		for _, api := range []string{"50.0", fixture + ".0", "68.0"} {
			t.Run(fmt.Sprintf("%s/%s", fixture, api), func(t *testing.T) {
				root := t.TempDir()
				if err := os.CopyFS(root, os.DirFS(project)); err != nil {
					t.Fatal(err)
				}
				for _, rel := range []string{"sfdx-project.json", filepath.Join("packet", "classes", class+".cls-meta.xml")} {
					path := filepath.Join(root, rel)
					body := strings.ReplaceAll(string(c12Read(t, path)), fixture+".0", api)
					if err := os.WriteFile(path, []byte(body), 0600); err != nil {
						t.Fatal(err)
					}
				}
				index := c12LoadIndex(t, root)
				run := apextest.Run(index, apextest.Options{
					SelectedClasses: []string{class}, SelectedMethod: method, NoDiskCache: true, Parallelism: 1,
				})
				if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
					t.Fatal("selected Apex test did not run")
				}
				payload, err := c12CapturePayload(run.Suites[0].Cases[0], class, method, marker)
				if err != nil {
					t.Fatal("selected Apex test did not capture an outcome")
				}
				observation, err := c12JSONObject(payload)
				if err != nil {
					t.Fatal("selected Apex test captured an invalid outcome")
				}
				exception, _ := observation["exception"].(map[string]any)
				if observation["status"] != "operation_exception" || exception["stage"] != "query" ||
					exception["type"] != "System.TypeException" || exception["message"] != message {
					t.Fatalf("expected native query TypeException, got status %v", observation["status"])
				}
			})
		}
	}
}
