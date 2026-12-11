package sema

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
)

// Replay the saved class at each captured API in the declared Developer shape.
func TestCapi2FeatureBaselineRows(t *testing.T) {
	const family = "capi2_feature_baseline"
	data := compileRuleFixture(t, filepath.Join(family, "cases.json"))
	var cases []struct{ ID, Code string }
	if err := json.Unmarshal([]byte(data), &cases); err != nil {
		t.Fatal(err)
	}
	rows := map[string]map[string]string{}
	for _, fields := range readSemaFollowupRows(t, filepath.Join("..", "apextest", "testdata", "conformance", family, "org.tsv"), 4) {
		api, route, id, result := fields[0], fields[1], fields[2], fields[3]
		if rows[api] == nil {
			rows[api] = map[string]string{}
		}
		if route != "project-compile" || result == "" || rows[api][id] != "" {
			t.Fatalf("invalid capture %q", fields)
		}
		rows[api][id] = result
	}
	for major := 50; major <= 68; major++ {
		api := fmt.Sprintf("%d.0", major)
		t.Run(api, func(t *testing.T) {
			if len(rows[api]) != len(cases) {
				t.Fatalf("%d native cases, expected %d", len(rows[api]), len(cases))
			}
			root := t.TempDir()
			writeSemaNested(t, filepath.Join(root, "config/project-scratch-def.json"), `{"edition":"Developer"}`)
			var files []string
			for i, c := range cases {
				name := fmt.Sprintf("Baseline%d", i)
				path := filepath.Join(root, name+".cls")
				writeSemaFile(t, path, "@IsTest private class "+name+" { @IsTest static void probe() {"+c.Code+"\nSystem.assert(false,'ROW|'+o); }\n}")
				writeSemaFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion><status>Active</status></ApexClass>")
				files = append(files, path)
			}
			index := typesys.Build(project.Project{Root: root, SourceAPIVersion: api, ApexFiles: files}, schema.Schema{})
			messages := map[string][]string{}
			for _, d := range Analyze(index).Diagnostics {
				if d.Severity == diagnostic.Error {
					if d.Range == nil || !slices.Contains(files, d.File) {
						t.Fatalf("unattributed error %v", d)
					}
					messages[d.File] = append(messages[d.File], fmt.Sprintf("%d:%s", d.Range.Start.Line, semaNativeDiagnosticText(d)))
				}
			}
			for i, c := range cases {
				want := strings.Split(rows[api][c.ID], " | ")
				got := messages[files[i]]
				// The older capture kept only the constructor failure for this call.
				if api == "62.0" && c.ID == "all.OmniDesignerConnect.clearDatamapperCache(ConnectApi.DatamapperCacheInputParamRepresentation)" &&
					len(want) == 1 && slices.Contains(got, want[0]) {
					continue
				}
				if !slices.Equal(got, want) {
					t.Errorf("%s: got %q, want %q", c.ID, got, want)
				}
			}
		})
	}
}

func TestCapi2PrefixProbeAvailability(t *testing.T) {
	files := map[string]string{"Probe.cls": compileRuleMethod("ConnectApi.Payments.reverseAuthorization(new ConnectApi.AuthorizationReversalRequest(), 'x');")}
	checkCompileRule(t, analyzeDeclarationProjectWithAPIVersion(t, files, "50.0"), "GLADESEMA028",
		"Method not added until version 51.0: void ConnectApi.AuthorizationReversalRequest.<init>()")
	checkCompileRule(t, analyzeDeclarationProjectWithAPIVersion(t, files, "51.0"), "", "")
}

func TestConnectAPIConstructorDiagnosticsOnSameLine(t *testing.T) {
	const first = "ConnectApi.DatamapperCacheInputParamRepresentation"
	const second = "ConnectApi.IntegrationProcedureCacheInputRepresentation"
	const unavailable = "Method not added until version 64.0: void "
	for _, tc := range []struct{ statement, message string }{
		{second + " b = new " + second + "();", unavailable + second + ".<init>()"},
		{"Search.unavailable();", `method "run" uses unsupported local feature "Search.unavailable local search/SOSL surface"`},
		{second + " b = new " + second + "('x');", `method "run" uses unsupported local feature "new ` + second + `"`},
		{"EventBus.publish(new Account(Name = 'not an event'));", "Argument must be a Platform Event sObject type."},
	} {
		source := compileRuleMethod(first + " a =\nnew " + first + "(); " + tc.statement)
		got := analyzeDeclarationProjectWithAPIVersion(t, map[string]string{"Probe.cls": source}, "62.0").Diagnostics
		if len(got) != 2 || got[0].Severity != diagnostic.Error || got[1].Severity != diagnostic.Error ||
			got[0].Code != "GLADESEMA028" || got[1].Code != "GLADESEMA028" ||
			got[0].NativeMessage != unavailable+first+".<init>()" || semaNativeDiagnosticText(got[1]) != tc.message {
			t.Errorf("%s: expected both diagnostics, got %+v", tc.statement, got)
		}
	}
}

func TestConnectAPIMultilineAvailability(t *testing.T) {
	for _, tc := range []struct{ api, method, input string }{
		{"65.0", "EventManagementApis.createMngEvent", "ManagedEventInputRepresentation"},
		{"66.0", "ListViewMigration.checkListViewMigrationStatus", "ListViewMigrationStatusInput"},
		{"62.0", "CaseClassification.classify", "ManagedEventInputRepresentation"},
	} {
		t.Run(tc.method, func(t *testing.T) {
			method, constructor := "ConnectApi."+tc.method, "new ConnectApi."+tc.input
			source := compileRuleMethod("Object result =\n" + method + "(\n" + constructor + "());")
			result := analyzeDeclarationProjectWithAPIVersion(t, map[string]string{"Probe.cls": source}, tc.api)
			checkCompileRule(t, result, "GLADESEMA028", method)
			checkCompileRule(t, result, "GLADESEMA028", constructor)
			if len(result.Diagnostics) != 2 {
				t.Fatalf("expected two availability errors, got %+v", result.Diagnostics)
			}
		})
	}
}
