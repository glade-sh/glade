package apextest

import (
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

func TestCustomChildDescribeTokensNativeConformance(t *testing.T) {
	const fixture = "testdata/conformance/custom_child_describe_tokens"
	const matrixObjects = "testdata/conformance/native_behavior_matrix/project/force-app/main/default/objects"
	const class = "CustomChildDescribeTokensProbe"
	read := func(name string) string {
		t.Helper()
		data, err := os.ReadFile(filepath.Join(fixture, name))
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	reader := csv.NewReader(strings.NewReader(read("org.tsv")))
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil || len(rows) != 13 {
		t.Fatalf("native token matrix: %d lines, %v", len(rows), err)
	}
	assertion := func(api, route string) string {
		t.Helper()
		var expected []string
		for _, row := range rows[1:] {
			if row[0] == api && row[1] == route {
				expected = append(expected, conformanceApexString(row[2]+"|"+row[3]))
			}
		}
		if len(expected) != 3 {
			t.Fatalf("missing native observations for %s %s", api, route)
		}
		return read("observe.apex") + "\nSystem.assertEquals(new List<String>{" + strings.Join(expected, ",") + "}, captured);"
	}
	for _, api := range []string{"62.0", "67.0"} {
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(
				`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api))
			writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), `{"edition":"Developer"}`)
			base := filepath.Join(root, "force-app/main/default")
			objects := filepath.Join(base, "objects")
			if err := os.CopyFS(objects, os.DirFS(matrixObjects)); err != nil {
				t.Fatal(err)
			}
			for _, object := range []string{"LinkProbe__c", "RankParent__c"} {
				writeFile(t, filepath.Join(objects, object, object+".object-meta.xml"), fmt.Sprintf(
					`<CustomObject><label>%s</label><pluralLabel>%s</pluralLabel><nameField><label>Name</label><type>Text</type></nameField><deploymentStatus>Deployed</deploymentStatus><sharingModel>ReadWrite</sharingModel></CustomObject>`, object, object))
			}
			path := filepath.Join(base, "classes", class+".cls")
			writeFile(t, path, "@IsTest private class "+class+" { @IsTest static void observe() {\n"+assertion(api, "istest")+"\n} }")
			writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion><status>Active</status></ApexClass>")
			index := loadTestIndex(t, root)
			t.Run("anonymous", func(t *testing.T) {
				program, err := vm.CompileAnonymousWithOptions(assertion(api, "anonymous"), vm.CompileOptions{APIVersion: api})
				if err != nil {
					t.Fatal(err)
				}
				org := capturedFixtureOrg(t, index, api)
				runner := newConformanceRunner(t, index, conformanceRunnerOptions{Org: &org, LinkProject: true})
				if _, err := runner.execute(program); err != nil {
					t.Fatal(err)
				}
			})
			t.Run("istest", func(t *testing.T) {
				run := Run(index, Options{SelectedClasses: []string{class}, NoDiskCache: true, Parallelism: 1})
				if summary := run.Summary(); summary.Total != 1 || summary.Passed != 1 {
					t.Fatalf("saved native route: %+v, %s", summary, firstRunProblem(run))
				}
			})
		})
	}
}
