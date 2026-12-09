package apextest

import (
	"fmt"
	"slices"
	"testing"

	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/vm"
)

func TestDefaultAuthProviderInsertNativeConformance(t *testing.T) {
	const path = "testdata/conformance/g5fix_auth_provider/org.tsv"
	const constructor = "new AuthProvider(ExecutionUserId = UserInfo.getUserId())"
	const class = "AuthProviderInsertProbe"
	rows := tier2NativeRows(t, path)
	if len(rows) != 38 {
		t.Fatalf("expected named and anonymous rows for APIs 50–68, got %d", len(rows))
	}
	for i, row := range rows {
		api := fmt.Sprintf("%d.0", 50+i/2)
		route := []string{"anonymous", "isTest"}[i%2]
		if len(row) != 7 || row[0] != api || row[1] != route {
			t.Fatalf("%s:%d: unexpected native row %q", path, i+2, row)
		}
		t.Run(api+"/"+route, func(t *testing.T) {
			typed := "AuthProvider record = " + constructor + "; insert record;"
			generic := fmt.Sprintf(`
				Schema.DescribeSObjectResult describe = AuthProvider.SObjectType.getDescribe();
				System.assertEquals(%s, describe.isAccessible());
				System.assertEquals(%s, describe.isCreateable());
				SObject record = %s;
				String outcome;
				try {
					insert record;
					outcome = record.Id == null ? 'missing Id' : 'inserted';
				} catch (Exception e) {
					outcome = e.getTypeName() + ': ' + e.getMessage().trim();
				}
				System.assertEquals('%s', outcome);
			`, row[2], row[3], constructor, row[4])
			if route == "anonymous" {
				index := standardObjectShapeProject(t, api, []string{}, nil)
				if got := subscriberErrors(sema.AnalyzeAnonymous(index, typed, api).Diagnostics); !slices.Equal(got, row[5:6]) {
					t.Errorf("typed insert compile errors = %q, native %q", got, row[5:6])
				}
				if got := subscriberErrors(sema.AnalyzeAnonymous(index, generic, api).Diagnostics); len(got) != 0 {
					t.Fatalf("generic insert should compile: %q", got)
				}
				program, err := vm.CompileAnonymousWithOptions(generic, vm.CompileOptions{APIVersion: api})
				if err != nil {
					t.Fatal(err)
				}
				org := orgFromIndex(index)
				org.APIVersion = api
				runner := newConformanceRunner(t, index, conformanceRunnerOptions{Org: &org})
				if _, err := runner.execute(program); err != nil {
					t.Fatal(err)
				}
				return
			}

			typedClass := "@IsTest private class " + class + " {" +
				"@IsTest static void variable() {" + typed + "}" +
				"@IsTest static void inlineConstructor() { insert " + constructor + "; }}"
			index := standardObjectShapeProject(t, api, []string{}, map[string]string{class: typedClass})
			if got := subscriberErrors(sema.Analyze(index).Diagnostics); !slices.Equal(got, row[5:]) {
				t.Errorf("typed insert compile errors = %q, native %q", got, row[5:])
			}
			genericClass := "@IsTest private class " + class + " {@IsTest static void probe() {" + generic + "}}"
			index = standardObjectShapeProject(t, api, []string{}, map[string]string{class: genericClass})
			run := Run(index, Options{SelectedClasses: []string{class}, RuntimeRESTAPIVersion: "65.0", Parallelism: 1, NoDiskCache: true})
			if summary := run.Summary(); summary.Total != 1 || summary.Passed != 1 {
				t.Fatalf("generic insert replay: %+v", run.Suites)
			}
		})
	}
}
