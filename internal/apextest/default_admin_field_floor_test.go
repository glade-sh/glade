package apextest

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// API 59 unassigned isTest describe follows admin_field_describe/org.tsv:28,31.
// APIs 62, 67 and 68 follow replay_describe/assignments/ordinary_controls/org.tsv:39,59,79.
func TestDefaultAdminFieldAPIFloor(t *testing.T) {
	for _, tc := range []struct {
		api  string
		want string
	}{{"59.0", "false"}, {"62.0", "false"}, {"67.0", "false"}, {"68.0", "false"}} {
		t.Run(tc.api, func(t *testing.T) {
			root := t.TempDir()
			src := "testdata/conformance/default_permissions_v035/project"
			if err := filepath.WalkDir(src, func(path string, entry fs.DirEntry, err error) error {
				if err != nil || entry.IsDir() {
					return err
				}
				body, err := os.ReadFile(path)
				if err != nil {
					return err
				}
				name, err := filepath.Rel(src, path)
				if err != nil {
					return err
				}
				if strings.Contains(name, "classes/") {
					return nil
				}
				writeFile(t, filepath.Join(root, name), strings.ReplaceAll(string(body), "62.0", tc.api))
				return nil
			}); err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(root, "force-app/main/default/classes/AdminFieldFloor.cls")
			writeFile(t, path, `@IsTest private class AdminFieldFloor {
				@IsTest static void observe() {
					Schema.DescribeFieldResult field = AccessNote__c.Detail__c.getDescribe();
					System.assertEquals(`+tc.want+`, field.isAccessible());
					System.assertEquals(`+tc.want+`, field.isCreateable());
					System.assertEquals(`+tc.want+`, field.isUpdateable());
				}
			}`)
			writeFile(t, path+"-meta.xml", `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+tc.api+`</apiVersion><status>Active</status></ApexClass>`)
			index := loadTestIndex(t, root)
			run := Run(index, Options{SelectedClasses: []string{"AdminFieldFloor"}, NoDiskCache: true, Parallelism: 1})
			if summary := run.Summary(); summary.Total != 1 || summary.Passed != 1 {
				t.Fatalf("API %s: %+v %+v", tc.api, summary, run.Suites)
			}
		})
	}
}
