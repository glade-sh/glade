package apextest

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/testreport"
)

func TestSOQLFieldsVersionNativeConformance(t *testing.T) {
	t.Cleanup(InvalidateRuntimeCaches)
	rows := readReleaseGateTSV(t, filepath.Join("testdata", "conformance", "api50_51_gates", "org.tsv"), "id,api,route,compiled,success,outcome,class_api,trigger_api,residue")
	rows = slices.DeleteFunc(rows, func(row []string) bool {
		return row[0] != "fields_all" && row[0] != "fields_custom" && row[0] != "fields_std"
	})
	if want := 3 * len(conformanceAPIs50Through68()); len(rows) != want {
		t.Fatalf("want %d rows, got %d", want, len(rows))
	}
	for _, row := range rows {
		id, api, route, compiled, outcome := row[0], row[1], row[2], row[3], row[5]
		if route != "istest" || api != row[6] {
			t.Fatalf("unexpected native row %q", row)
		}
		t.Run(id+"@"+api, func(t *testing.T) {
			const source = `@IsTest private class %s {
    @IsTest static void probe() {
        List<Account> rows = [SELECT FIELDS(%s) FROM Account LIMIT %d];
        System.assert(false, 'FIELDS_OBS|%s|ROWS=' + rows.size());
    }
}
`
			var class, fields string
			limit := 5
			switch id {
			case "fields_all":
				class, fields, limit = "FieldsAll", "ALL", 200
			case "fields_custom":
				class, fields = "FieldsCustom", "CUSTOM"
			case "fields_std":
				class, fields = "FieldsStd", "STANDARD"
			default:
				t.Fatalf("unexpected native case %q", id)
			}
			root := t.TempDir()
			file := filepath.Join(root, "force-app", "main", "default", "classes", class+".cls")
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"68.0","packageDirectories":[{"path":"force-app","default":true}]}`)
			writeFile(t, file, fmt.Sprintf(source, class, fields, limit, strings.ToLower(fields)))
			writeFile(t, file+"-meta.xml", `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+api+`</apiVersion><status>Active</status></ApexClass>`)
			index := loadTestIndex(t, root)
			analysis := sema.Analyze(index)
			if compiled == "false" {
				expected := strings.ReplaceAll(strings.TrimPrefix(outcome, class+": "), `\n`, "\n")
				if len(analysis.Diagnostics) != 1 || analysis.Diagnostics[0].Message != expected {
					t.Fatalf("native rejection %q, got %v", expected, analysis.Diagnostics)
				}
				return
			}
			if analysis.HasErrors() {
				t.Fatalf("native compiled successfully, got %v", analysis.Diagnostics)
			}
			run := Run(index, Options{SelectedClasses: []string{class}, NoDiskCache: true, Parallelism: 1})
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
				t.Fatalf("expected one saved test result, got %+v", run.Summary())
			}
			result := run.Suites[0].Cases[0]
			expected := strings.TrimPrefix(outcome, "probe=Fail System.AssertException: ")
			if result.Status != testreport.StatusFail || result.Problem == nil || result.Problem.Type != "System.AssertException" || result.Problem.ResultMessage() != expected {
				t.Fatalf("native %q, got %+v", outcome, result)
			}
		})
	}
}
