package apextest

import (
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/testreport"
	"github.com/glade-sh/glade/internal/vm"
)

const combinedIndustriesScratchDefinition = `{"edition":"Enterprise","features":["PublicSectorAccess","OrderManagement","B2BCommerce","Communities","ContactsToMultipleAccounts"],"settings":{"orderManagementSettings":{"enableOrderManagement":true},"communitiesSettings":{"enableNetworksEnabled":true},"commerceSettings":{"commerceEnabled":true},"nameSettings":{"enableMiddleName":true}}}`

func TestStandardIndustriesSchemaNativeRoutes(t *testing.T) {
	f, err := os.Open("testdata/conformance/standard_industries_schema/org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	r := csv.NewReader(f)
	r.Comma = '\t'
	rows, err := r.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	count := 0
	for _, row := range rows[1:] {
		if row[0] != "combined" {
			continue
		}
		api, route, field := row[1], row[2], row[3]
		parts := strings.Split(field, ".")
		values := strings.Split(row[4], "|")
		if len(parts) != 2 || (len(values) != 3 && row[4] != "field_absent") {
			t.Fatalf("invalid capture: %q", row)
		}
		count++
		t.Run(api+"/"+route+"/"+field, func(t *testing.T) {
			fields := fmt.Sprintf("Schema.getGlobalDescribe().get('%s').getDescribe().fields.getMap()", parts[0])
			body := fmt.Sprintf("System.assertEquals(false, %s.containsKey('%s'));", fields, parts[1])
			if row[4] != "field_absent" {
				body = fmt.Sprintf(`Schema.DescribeFieldResult d = %s.get('%s').getDescribe();
System.assertEquals('%s', String.valueOf(d.getType()).toUpperCase());
System.assertEquals(%s, d.isNillable());
System.assertEquals(%s, d.isDefaultedOnCreate());`, fields, parts[1], values[0], values[1], values[2])
			}
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":%q}`, api))
			writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), combinedIndustriesScratchDefinition)
			source := "@IsTest private class IndustriesSchemaTest { @IsTest static void checkFields() {\n" + body + "\n} }"
			if route == "named" {
				source = "public class IndustriesSchemaTest { public static void checkFields() {\n" + body + "\n} }"
			}
			writeFile(t, filepath.Join(root, "force-app/main/default/classes/IndustriesSchemaTest.cls"), source)
			writeFile(t, filepath.Join(root, "force-app/main/default/classes/IndustriesSchemaTest.cls-meta.xml"), fmt.Sprintf(`<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>%s</apiVersion><status>Active</status></ApexClass>`, api))
			index := loadTestIndex(t, root)
			if a := sema.Analyze(index); index.HasErrors() || a.HasErrors() {
				t.Fatalf("diagnostics: %v %v", index.Diagnostics, a.Diagnostics)
			}
			if route == "test-runner" {
				run := Run(index, Options{SelectedClasses: []string{"IndustriesSchemaTest"}, SelectedMethod: "checkFields", NoDiskCache: true, Parallelism: 1})
				if run.Summary().Total != 1 || len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 || run.Suites[0].Cases[0].Problem != nil {
					t.Fatalf("named: %+v", run)
				}
				return
			}
			org := orgFromIndex(index)
			org.APIVersion = api
			runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
			if route == "named" {
				body = "IndustriesSchemaTest.checkFields();"
			}
			program, err := vm.CompileAnonymousWithOptions(body, vm.CompileOptions{APIVersion: api})
			if err != nil {
				t.Fatal(err)
			}
			if _, err = runner.newMachine().Execute(program); err != nil {
				t.Fatalf("anonymous: %v", err)
			}
		})
	}
	if count != 19*3*6 {
		t.Fatalf("captured rows = %d, want 342", count)
	}
}

// The original SchemaNativeTest.observe passed from API 55 onward. At APIs
// 50–54 the absent ProductSellingModelId raised a null dereference, as recorded
// in standard_industries_schema/RUN-FACTS.txt.
func TestStandardIndustriesSchemaNativeTestOutcome(t *testing.T) {
	source := readTestFile(t, "testdata/conformance/standard_industries_schema/SchemaNativeTest.cls")
	for major := 50; major <= 68; major++ {
		api := fmt.Sprintf("%d.0", major)
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":%q}`, api))
			writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), combinedIndustriesScratchDefinition)
			path := filepath.Join(root, "force-app/main/default/classes/SchemaNativeTest.cls")
			writeFile(t, path, source)
			writeFile(t, path+"-meta.xml", fmt.Sprintf(`<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>%s</apiVersion><status>Active</status></ApexClass>`, api))

			index := loadTestIndex(t, root)
			run := Run(index, Options{SelectedClasses: []string{"SchemaNativeTest"}, SelectedMethod: "observe", NoDiskCache: true, Parallelism: 1})
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
				t.Fatalf("expected one executed test; Glade %+v", run.Summary())
			}
			result := run.Suites[0].Cases[0]
			if major < 55 {
				if result.Status != testreport.StatusFail || result.EntryNotRun || result.Problem == nil ||
					result.Problem.Type != "System.NullPointerException" ||
					result.Problem.ResultMessage() != "Attempt to de-reference a null object" {
					t.Fatalf("native null dereference; Glade status %s, problem %+v", result.Status, result.Problem)
				}
				return
			}
			if result.Status != testreport.StatusPass || result.EntryNotRun || result.Problem != nil {
				t.Fatalf("native pass; Glade status %s, problem %+v", result.Status, result.Problem)
			}
		})
	}
}

func TestStandardIndustriesSchemaNativeBehaviors(t *testing.T) {
	cases := []struct{ name, body string }{
		{"VisitDatetime", `Visit v = new Visit(PlannedVisitStartTime = Datetime.newInstance(2025,1,2,3,4,5)); System.assertNotEquals(null, v.PlannedVisitStartTime);`},
		{"RolesIncludes", `List<SObject> found = Database.query('SELECT Id FROM AccountContactRelation WHERE Roles INCLUDES (\'x\')'); System.assertEquals(0, found.size());`},
		{"AssessmentTaskMissing", `Database.SaveResult r = Database.insert(new AssessmentTask(), false); System.assertEquals(false, r.isSuccess()); System.assertEquals(StatusCode.REQUIRED_FIELD_MISSING, r.getErrors()[0].getStatusCode()); System.assert(r.getErrors()[0].getFields().contains('TaskType'));`},
		{"BusinessLicenseApplicationMissing", `Database.SaveResult r = Database.insert(new BusinessLicenseApplication(), false); System.assertEquals(false, r.isSuccess()); System.assertEquals(StatusCode.REQUIRED_FIELD_MISSING, r.getErrors()[0].getStatusCode()); System.assert(r.getErrors()[0].getFields().contains('Category'));`},
	}
	for _, api := range []string{"62.0", "67.0"} {
		for _, route := range []string{"anonymous", "named", "test-runner"} {
			for _, c := range cases {
				t.Run(api+"/"+route+"/"+c.name, func(t *testing.T) {
					root := t.TempDir()
					writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":%q}`, api))
					writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), combinedIndustriesScratchDefinition)
					source := "@IsTest private class IndustriesBehaviorTest { @IsTest static void observe() {\n" + c.body + "\n} }"
					if route == "named" {
						source = "public class IndustriesBehaviorTest { public static void observe() {\n" + c.body + "\n} }"
					}
					writeFile(t, filepath.Join(root, "force-app/main/default/classes/IndustriesBehaviorTest.cls"), source)
					writeFile(t, filepath.Join(root, "force-app/main/default/classes/IndustriesBehaviorTest.cls-meta.xml"), fmt.Sprintf(`<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>%s</apiVersion><status>Active</status></ApexClass>`, api))
					index := loadTestIndex(t, root)
					if a := sema.Analyze(index); index.HasErrors() || a.HasErrors() {
						t.Fatalf("diagnostics: %v %v", index.Diagnostics, a.Diagnostics)
					}
					if route == "test-runner" {
						run := Run(index, Options{SelectedClasses: []string{"IndustriesBehaviorTest"}, SelectedMethod: "observe", NoDiskCache: true, Parallelism: 1})
						if run.Summary().Total != 1 || len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 || run.Suites[0].Cases[0].Problem != nil {
							t.Fatalf("named: %+v", run)
						}
						return
					}
					org := orgFromIndex(index)
					org.APIVersion = api
					runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
					body := c.body
					if route == "named" {
						body = "IndustriesBehaviorTest.observe();"
					}
					program, err := vm.CompileAnonymousWithOptions(body, vm.CompileOptions{APIVersion: api})
					if err != nil {
						t.Fatal(err)
					}
					if _, err = runner.newMachine().Execute(program); err != nil {
						t.Fatalf("anonymous: %v", err)
					}
				})
			}
		}
	}
}

// Isolated profiles independently exercise the feature and setting controls.
func TestStandardIndustriesSchemaIsolatedRoutes(t *testing.T) {
	defs := map[string]string{
		"isolated-contacts":   `{"edition":"Enterprise","features":["ContactsToMultipleAccounts"]}`,
		"isolated-name":       `{"edition":"Enterprise","settings":{"nameSettings":{"enableMiddleName":true}}}`,
		"isolated-commerce":   `{"edition":"Enterprise","features":["B2BCommerce","Communities"],"settings":{"communitiesSettings":{"enableNetworksEnabled":true},"commerceSettings":{"commerceEnabled":true}}}`,
		"isolated-industries": `{"edition":"Enterprise","features":["PublicSectorAccess"]}`,
		"isolated-license":    `{"edition":"Enterprise","features":["B2BCommerce","Communities"],"settings":{"communitiesSettings":{"enableNetworksEnabled":true}}}`,
	}
	f, err := os.Open("testdata/conformance/standard_industries_schema/org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	r := csv.NewReader(f)
	r.Comma = '\t'
	rows, err := r.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	for profile, definition := range defs {
		for major := 50; major <= 68; major++ {
			if profile != "isolated-license" && profile != "isolated-commerce" && major != 62 && major != 67 {
				continue
			}
			api := fmt.Sprintf("%d.0", major)
			t.Run(api+"/"+profile, func(t *testing.T) {
				body := "Map<String,Schema.SObjectType> allTypes = Schema.getGlobalDescribe();\n"
				count := 0
				for _, row := range rows[1:] {
					if row[0] != profile || row[1] != api || row[2] != "anonymous" {
						continue
					}
					parts := strings.Split(row[3], ".")
					if len(parts) != 2 {
						t.Fatalf("bad row %q", row)
					}
					switch row[4] {
					case "object_absent":
						body += fmt.Sprintf("System.assertEquals(false, allTypes.containsKey('%s'));\n", parts[0])
					case "field_absent":
						body += fmt.Sprintf("System.assertEquals(false, allTypes.get('%s').getDescribe().fields.getMap().containsKey('%s'));\n", parts[0], parts[1])
					default:
						facets := strings.Split(row[4], "|")
						if len(facets) != 3 {
							t.Fatalf("invalid native field facets %q", row)
						}
						body += fmt.Sprintf(`{
Schema.DescribeFieldResult field = allTypes.get('%s').getDescribe().fields.getMap().get('%s').getDescribe();
System.assertEquals('%s', String.valueOf(field.getType()).toUpperCase());
System.assertEquals(%s, field.isNillable());
System.assertEquals(%s, field.isDefaultedOnCreate());
}
`, parts[0], parts[1], facets[0], facets[1], facets[2])
					}
					count++
				}
				if count != 3 {
					t.Fatalf("captured rows=%d", count)
				}
				root := t.TempDir()
				writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":%q}`, api))
				writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), definition)
				index := loadTestIndex(t, root)
				if a := sema.Analyze(index); index.HasErrors() || a.HasErrors() {
					t.Fatalf("diagnostics %v %v", index.Diagnostics, a.Diagnostics)
				}
				org := orgFromIndex(index)
				org.APIVersion = api
				runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
				program, err := vm.CompileAnonymousWithOptions(body, vm.CompileOptions{APIVersion: api})
				if err != nil {
					t.Fatal(err)
				}
				if _, err = runner.newMachine().Execute(program); err != nil {
					t.Fatalf("native profile %s: %v", profile, err)
				}
			})
		}
	}
}
