package apextest

import (
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/vm"
)

const defaultPermissionFixture = "../vm/testdata/default_object_permissions"

func TestDefaultObjectPermissionsNativeDMLRoutes(t *testing.T) {
	var fixture struct {
		SourceAPIs             []string          `json:"sourceAPIs"`
		Files                  map[string]string `json:"files"`
		NativeObservationCount int               `json:"nativeObservationCount"`
	}
	raw, err := os.ReadFile(filepath.Join(defaultPermissionFixture, "cases.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	const apiCount = 68 - 50 + 1
	const casesPerAPI = 13
	if len(fixture.SourceAPIs) != apiCount || fixture.NativeObservationCount != apiCount*casesPerAPI || len(fixture.Files) != 13 {
		t.Fatal("incomplete native permission sources")
	}
	readSource := func(name string) string {
		t.Helper()
		source, ok := fixture.Files[name]
		if !ok {
			t.Fatalf("missing native source %s", name)
		}
		return source
	}

	f, err := os.Open(filepath.Join(defaultPermissionFixture, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	reader := csv.NewReader(f)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1+fixture.NativeObservationCount || strings.Join(rows[0], "|") != "source_api|configuration|route|actor|observation" {
		t.Fatal("incomplete native permission matrix")
	}
	wants := map[string]map[string]any{}
	for _, row := range rows[1:] {
		key := strings.Join(row[:4], "/")
		if _, exists := wants[key]; exists {
			t.Fatalf("duplicate native cell %s", key)
		}
		var value map[string]any
		if err := json.Unmarshal([]byte(row[4]), &value); err != nil {
			t.Fatal(err)
		}
		if row[3] != "runAs-rejection" {
			for _, field := range []string{"userFieldInsert", "inlineUserFieldInsert", "userFieldUpdate", "inlineUserFieldUpdate"} {
				if _, ok := value[field]; !ok {
					t.Fatalf("missing native DML field %s in %s", field, key)
				}
			}
		}
		wants[key] = value
	}
	for i, api := range fixture.SourceAPIs {
		if api != fmt.Sprintf("%d.0", 50+i) {
			t.Fatalf("unexpected source API at position %d: %s", i, api)
		}
		for _, configuration := range []string{"baseline", "granted", "object-granted"} {
			t.Run(api+"/"+configuration, func(t *testing.T) {
				root := t.TempDir()
				permissionName, permissionDir := "AccessSlipAccess", "grant"
				if configuration == "object-granted" {
					permissionName, permissionDir = "AccessSlipObjectAccess", "object_grant"
				}
				for name, source := range fixture.Files {
					if relative, ok := strings.CutPrefix(name, "project/"); ok {
						writeFile(t, filepath.Join(root, relative), strings.ReplaceAll(source, "62.0", api))
					}
				}
				for _, dir := range []string{"profiles", "permissionsets"} {
					if _, err := os.Stat(filepath.Join(root, "force-app/main/default", dir)); !os.IsNotExist(err) {
						t.Fatalf("baseline contains %s metadata", dir)
					}
				}
				if configuration != "baseline" {
					source := readSource(permissionDir + "/permissionsets/" + permissionName + ".permissionset-meta.xml")
					writeFile(t, filepath.Join(root, "force-app/main/default/permissionsets", permissionName+".permissionset-meta.xml"), string(source))
				}
				classPath := filepath.Join(root, "force-app/main/default/classes/DefaultPermissionRouteTest.cls")
				source, err := os.ReadFile(classPath)
				if err != nil {
					t.Fatal(err)
				}
				class := string(source)
				if configuration != "baseline" {
					class = strings.Replace(class, "insert actor;", "insert actor; insert new PermissionSetAssignment(AssigneeId=actor.Id,PermissionSetId=[SELECT Id FROM PermissionSet WHERE Name='"+permissionName+"'].Id);", 1)
				}
				writeFile(t, classPath, class)
				if configuration != "baseline" {
					writeFile(t, filepath.Join(root, "glade.yml"), "test:\n  permissionSets: ["+permissionName+"]\n")
				}
				index := loadTestIndex(t, root)
				if index.HasErrors() {
					t.Fatalf("index: %v", index.Diagnostics)
				}
				compare := func(t *testing.T, route, payload string) {
					t.Helper()
					key := api + "/" + configuration + "/" + route
					want, ok := wants[key]
					if !ok {
						t.Fatalf("missing native cell %s", key)
					}
					var got map[string]any
					if err := json.Unmarshal([]byte(payload), &got); err != nil {
						t.Fatalf("%s: invalid observed payload %q: %v", key, payload, err)
					}
					if len(got) != len(want) {
						t.Errorf("%s: got %d fields, native %d", key, len(got), len(want))
					}
					for field, expected := range want {
						if actual, ok := got[field]; !ok || !reflect.DeepEqual(actual, expected) {
							t.Errorf("%s/%s: got %v, native %v", key, field, actual, expected)
						}
					}
				}
				t.Run("named-istest-runner-admin-and-runAs-twins", func(t *testing.T) {
					// The native probe emits each payload through a deliberate assertion failure.
					run := Run(index, Options{SelectedClasses: []string{"DefaultPermissionRouteTest"}, NoDiskCache: true, Parallelism: 1})
					if summary := run.Summary(); len(run.Suites) != 1 || summary.Total != 3 || summary.Failed != 3 || summary.ExcludedClasses != 0 {
						t.Fatalf("unexpected permission test run: %+v", summary)
					}
					actors := map[string]bool{"admin": true, "adminRunAs": true, "standardRunAs": true}
					for _, result := range run.Suites[0].Cases {
						actor := result.MethodName
						if !actors[actor] || result.Problem == nil || strings.TrimPrefix(result.Problem.Type, "System.") != "AssertException" {
							t.Fatalf("unexpected observation for %s: %+v", actor, result.Problem)
						}
						delete(actors, actor)
						payload, ok := strings.CutPrefix(result.Problem.ResultMessage(), "Assertion Failed: OBSERVED|")
						if !ok {
							t.Fatalf("%s: missing assertion payload: %s", actor, result.Problem.Message)
						}
						compare(t, "istest/"+actor, payload)
					}
				})
				t.Run("anonymous-named-helper", func(t *testing.T) {
					org := orgFromIndex(index)
					org.APIVersion = api
					p, err := project.Load(root)
					if err != nil {
						t.Fatal(err)
					}
					if err := applyConfiguredTestPermissions(&org, p); err != nil {
						t.Fatal(err)
					}
					runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
					body := readSource("anonymous.apex")
					program, err := vm.CompileAnonymousWithOptions(string(body), vm.CompileOptions{APIVersion: api})
					if err != nil {
						t.Fatal(err)
					}
					result, err := runner.execute(program)
					if err != nil {
						t.Fatal(err)
					}
					var payloads []string
					for _, line := range result.Debug {
						if payload, ok := strings.CutPrefix(line, "OBSERVED|"); ok {
							payloads = append(payloads, payload)
						}
					}
					if len(payloads) != 1 {
						t.Fatalf("got %d anonymous observations, want 1", len(payloads))
					}
					compare(t, "anonymous/admin", payloads[0])
				})
				if configuration == "baseline" {
					t.Run("anonymous-runAs-rejection", func(t *testing.T) {
						want := wants[api+"/baseline/anonymous/runAs-rejection"]
						if want["compiled"] != true || want["success"] != false {
							t.Fatal("missing native rejection")
						}
						body := readSource("runas_rejection.apex")
						program, err := vm.CompileAnonymousWithOptions(string(body), vm.CompileOptions{APIVersion: api})
						if err != nil {
							t.Fatal(err)
						}
						org := storage.NewOrgState()
						machine := vm.New(nil)
						machine.SetOrg(&org)
						_, err = machine.Execute(program)
						var runtimeErr *vm.RuntimeError
						if !errors.As(err, &runtimeErr) || strings.TrimPrefix(runtimeErr.Type, "System.") != "TypeException" {
							t.Fatalf("native rejects runAs: %v", err)
						}
						if message := "System.TypeException: " + runtimeErr.ExceptionMessage(); message != want["message"] {
							t.Fatalf("runAs rejection %q, native %q", message, want["message"])
						}
					})
				}
			})
		}
	}
}
