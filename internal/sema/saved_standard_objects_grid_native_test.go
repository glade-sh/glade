package sema

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
)

const (
	gridPublicSectorDefinition = `{"edition":"Developer","features":["PublicSectorAccess"]}`
	gridStoreDefinition        = `{"edition":"Enterprise","features":["B2BCommerce","Communities"],"settings":{"commerceSettings":{"commerceEnabled":true},"communitiesSettings":{"enableNetworksEnabled":true}}}`
	gridCartDefinition         = `{"edition":"Developer","features":["B2BCommerce","Communities","MultiCurrency","OrderManagement","OrderSaveBehaviorBoth"],"settings":{"commerceSettings":{"commerceEnabled":true},"communitiesSettings":{"enableNetworksEnabled":true},"orderManagementSettings":{"enableOrderManagement":true},"orderSettings":{"enableEnhancedCommerceOrders":true,"enableOrders":true}}}`
	gridFlowDefinition         = `{"edition":"Developer","features":[]}`
)

func TestSavedStandardObjectGatesRespectProjectTypes(t *testing.T) {
	cases := []struct {
		name       string
		api        string
		definition string
		member     string
		body       string
	}{
		{"AttributePicklistValue", "50.0", gridFlowDefinition, "public Id PicklistId;", "AttributePicklistValue pv = new AttributePicklistValue(); Id id = pv.PicklistId;"},
		{"RegulatoryTrxnFee", "50.0", gridPublicSectorDefinition, "", "RegulatoryTrxnFee fee; fee = new RegulatoryTrxnFee();"},
		{"WebCartAdjustmentBasis", "50.0", gridCartDefinition, "", "WebCartAdjustmentBasis basis; basis = new WebCartAdjustmentBasis();"},
		{"PermissionSetAssignment", "50.0", gridFlowDefinition, "public Boolean IsRevoked; public Date ExpirationDate;", `PermissionSetAssignment a = new PermissionSetAssignment(); a.IsRevoked = true; a.ExpirationDate = Date.today(); Boolean revoked = a.IsRevoked;`},
		{"FlowInterview", "50.0", gridFlowDefinition, "public String InterviewStatus;", `FlowInterview interview = new FlowInterview();
			String status = interview.InterviewStatus;
			List<FlowInterview> interviews = new List<FlowInterview>{interview};
			status = interviews[0].InterviewStatus;`},
		{"WebStore", "56.0", `{"edition":"Developer","features":["B2BCommerce","Communities"],"settings":{"commerceSettings":{"commerceEnabled":true},"communitiesSettings":{"enableNetworksEnabled":true}}}`,
			"public Boolean OptionsSplitShipmentEnabled;",
			"WebStore store = new WebStore(); store.OptionsSplitShipmentEnabled = false; Boolean split = store.OptionsSplitShipmentEnabled;"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			probe := filepath.Join(root, "Probe.cls")
			class := filepath.Join(root, tc.name+".cls")
			writeSemaFile(t, probe, "public class Probe { public static void run() { "+tc.body+" } }")
			writeSemaFile(t, class, "public class "+tc.name+" { "+tc.member+" }")
			config := filepath.Join(root, "config")
			if err := os.Mkdir(config, 0o755); err != nil {
				t.Fatal(err)
			}
			writeSemaFile(t, filepath.Join(config, "project-scratch-def.json"), tc.definition)
			index := typesys.Build(project.Project{Root: root, SourceAPIVersion: tc.api, ApexFiles: []string{class, probe}}, schema.Schema{})
			if result := Analyze(index); len(result.Diagnostics) != 0 {
				t.Fatalf("project type %s: unexpected diagnostics %+v", tc.name, result.Diagnostics)
			}
		})
	}
}

func TestSavedStandardObjectsGridNativeConformance(t *testing.T) {
	cases := []struct {
		name        string
		versions    []int
		definition  string
		body        string
		diagnostics []string
		exact       bool
	}{
		// Grid int6 chunk 00, anonfixture-5f4306945de0d9d5d2740e71.
		{"AccountChildren", []int{50, 51, 52, 53, 54, 55, 56, 57, 58}, gridPublicSectorDefinition,
			`List<Account> forms = [SELECT Id, (SELECT Id FROM ApplicationForms) FROM Account];
			  List<Account> applicants = [SELECT Id, (SELECT Id FROM AccountApplicants) FROM Account];`,
			[]string{"Didn't understand relationship 'ApplicationForms'", "Didn't understand relationship 'AccountApplicants'"}, false},
		{"RegulatoryFee", []int{50}, gridPublicSectorDefinition,
			`RegulatoryTrxnFee fee = new RegulatoryTrxnFee();
			  List<Account> accounts = [SELECT Id, (SELECT Id FROM RegulatoryTrxnFees) FROM Account];`,
			[]string{"Invalid type: RegulatoryTrxnFee", "Didn't understand relationship 'RegulatoryTrxnFees'"}, false},
		{"RegulatoryFeeInlineDML", []int{50}, gridPublicSectorDefinition,
			`Id accountId = null;
			  insert new RegulatoryTrxnFee(AccountId = accountId, Status = 'DRAFT');`,
			[]string{"Invalid type: RegulatoryTrxnFee"}, true},
		// Grid int6 chunks 02, 03, and 07, loose-2ab77eed65d6b30ce16320fe,
		// loose-3682df7ab37675f624b147bd, and loose-c6198eee4b8e2371336f5dad.
		{"WebStore", []int{56, 57, 58}, gridStoreDefinition,
			`WebStore store = new WebStore(Name='Store', OptionsCartCalculateEnabled=true);`,
			[]string{"Field does not exist: OptionsCartCalculateEnabled on WebStore"}, false},
		// Grid int6 chunk 03, methodfixture-a34cbd9dd5bbc15bf272e4d4.
		{"CartAdjustmentBasis", []int{50, 51, 52, 53}, gridCartDefinition,
			`WebCartAdjustmentBasis basis = new WebCartAdjustmentBasis(); insert basis;`,
			[]string{"Invalid type: WebCartAdjustmentBasis", "DML requires SObject or SObject list type: WebCartAdjustmentBasis"}, true},
		// Grid int6 chunks 09 and 10, fixture-97c1e94e0c2e254a0f36
		// and fixture-9ab61cc3559a3877ca74.
		{"FlowInterview", []int{50}, gridFlowDefinition,
			`FlowInterview paused = [SELECT Id, InterviewStatus FROM FlowInterview LIMIT 1];
			  String status = paused.InterviewStatus;`,
			[]string{"No such column 'InterviewStatus' on entity 'FlowInterview'", "Variable does not exist: InterviewStatus"}, false},
		{"FlowInterviewIndexed", []int{50}, gridFlowDefinition,
			`List<FlowInterview> paused = new List<FlowInterview>();
			  String status = paused[0].InterviewStatus;`,
			[]string{"Variable does not exist: InterviewStatus"}, true},
		{"FlowInterviewIndexedQuery", []int{50}, gridFlowDefinition,
			`List<FlowInterview> paused = [SELECT Id, InterviewStatus FROM FlowInterview LIMIT 1];
			  String status = paused[0].InterviewStatus;`,
			[]string{"No such column 'InterviewStatus' on entity 'FlowInterview'", "Variable does not exist: InterviewStatus"}, true},
	}
	for _, tc := range cases {
		for _, api := range tc.versions {
			t.Run(fmt.Sprintf("%s/%d", tc.name, api), func(t *testing.T) {
				root := t.TempDir()
				class := filepath.Join(root, "Probe.cls")
				source := "public class Probe { public static void run() {\n" + tc.body + "\n} }"
				writeSemaFile(t, class, source)
				config := filepath.Join(root, "config")
				if err := os.Mkdir(config, 0o755); err != nil {
					t.Fatal(err)
				}
				writeSemaFile(t, filepath.Join(config, "project-scratch-def.json"), tc.definition)
				index := typesys.Build(project.Project{Root: root, SourceAPIVersion: fmt.Sprintf("%d.0", api), ApexFiles: []string{class}}, schema.Schema{})
				result := Analyze(index)
				if tc.name == "AccountChildren" && (api == 51 || api == 52) {
					if len(result.Diagnostics) != 2 {
						t.Fatalf("expected exactly two relationship diagnostics, got %+v", result.Diagnostics)
					}
					const explanation = " in FROM part of query call. If you are attempting to use a custom relationship, be sure to append the '__r' after the custom relationship name. Please reference your WSDL or the describe call for the appropriate names."
					lines := strings.Split(source, "\n")
					for i, relationship := range []string{"ApplicationForms", "AccountApplicants"} {
						line := i + 2
						column := strings.IndexByte(lines[line-1], '[') + 1
						want := fmt.Sprintf("SELECT Id, (SELECT Id FROM %s) FROM Account\n                           ^\nERROR at Row:1:Column:28\nDidn't understand relationship '%s'%s", relationship, relationship, explanation)
						item := result.Diagnostics[i]
						if item.NativePosition == nil || item.NativePosition.Line != line || item.NativePosition.Column != column || item.NativeMessage != want {
							t.Errorf("%s: want native diagnostic at %d:%d with message %q, got position %+v with message %q", relationship, line, column, want, item.NativePosition, item.NativeMessage)
						}
					}
				}
				if tc.exact && len(result.Diagnostics) != len(tc.diagnostics) {
					t.Errorf("expected %d diagnostics, got %+v", len(tc.diagnostics), result.Diagnostics)
				}
				for _, want := range tc.diagnostics {
					found := false
					for _, item := range result.Diagnostics {
						if strings.Contains(item.Message, want) || strings.Contains(item.NativeMessage, want) {
							found = true
							break
						}
					}
					if !found {
						t.Errorf("missing diagnostic %q in %+v", want, result.Diagnostics)
					}
				}
			})
		}
	}
}

func TestSavedFieldDeploymentLocations(t *testing.T) {
	const body = "public class Probe { static void read(AuthProvider provider) { Id copy=provider.FlowDefaultAccountId; provider.FlowDefaultProfileId=null; } }"
	result := analyzeDeclarationProjectWithAPIVersion(t, map[string]string{"Probe.cls": body}, "63.0")
	if len(result.Diagnostics) != 2 {
		t.Fatalf("unexpected diagnostics: %+v", result.Diagnostics)
	}
	for _, field := range []string{"FlowDefaultAccountId", "FlowDefaultProfileId"} {
		found := false
		for _, d := range result.Diagnostics {
			if d.NativeMessage == "Variable does not exist: "+field && d.Range != nil &&
				d.Range.Start.Line == 1 && d.Range.Start.Column == strings.Index(body, field)+1 {
				found = true
			}
		}
		if !found {
			t.Errorf("missing field diagnostic at %s: %+v", field, result.Diagnostics)
		}
	}
}

// Grid int6 chunk 06 rows 267–285 deploy a saved typed query and a field read.
func TestSavedAttributePicklistValueBoundary(t *testing.T) {
	const source = `public class Probe {
    static void read(SObject target) {
        AttributePicklistValue option = [SELECT PicklistId FROM AttributePicklistValue LIMIT 1];
        target.put('PicklistId', option.PicklistId);
    }
}`
	root := t.TempDir()
	class := filepath.Join(root, "Probe.cls")
	writeSemaFile(t, class, source)
	config := filepath.Join(root, "config")
	if err := os.Mkdir(config, 0o755); err != nil {
		t.Fatal(err)
	}
	writeSemaFile(t, filepath.Join(config, "project-scratch-def.json"), gridFlowDefinition)
	for api := 50; api <= 68; api++ {
		t.Run(fmt.Sprint(api), func(t *testing.T) {
			index := typesys.Build(project.Project{Root: root, SourceAPIVersion: fmt.Sprintf("%d.0", api), ApexFiles: []string{class}}, schema.Schema{})
			result := Analyze(index)
			if api >= 57 {
				if len(result.Diagnostics) != 0 {
					t.Fatalf("unexpected diagnostics: %+v", result.Diagnostics)
				}
				return
			}
			lines := strings.Split(source, "\n")
			want := []struct {
				message      string
				line, column int
			}{
				{"Invalid type: AttributePicklistValue", 3, strings.Index(lines[2], "AttributePicklistValue") + 1},
				{"Variable does not exist: option", 4, strings.Index(lines[3], "option.PicklistId") + 1},
			}
			if len(result.Diagnostics) != len(want) {
				t.Fatalf("expected %d diagnostics, got %+v", len(want), result.Diagnostics)
			}
			for i, expected := range want {
				got := result.Diagnostics[i]
				if got.NativeMessage != expected.message || !got.HasNativeTokenRange || got.Range == nil ||
					got.Range.Start.Line != expected.line || got.Range.Start.Column != expected.column {
					t.Errorf("want %q at %d:%d, got %+v", expected.message, expected.line, expected.column, got)
				}
			}
		})
	}
}

func TestUnrelatedHiddenFieldLocations(t *testing.T) {
	for stmt, wantTokenRange := range map[string]bool{
		"Id parent = plan /* padding */ . ParentRecordId;": false,
		"plan /* padding */ . ParentRecordId = null;":      true,
	} {
		source := "public class Probe { static void probe(WorkPlan plan) { " + stmt + " } }"
		result := analyzeDeclarationProjectWithAPIVersion(t, map[string]string{"Probe.cls": source}, "50.0")
		if len(result.Diagnostics) != 1 {
			t.Fatalf("%s: got %+v", stmt, result.Diagnostics)
		}
		d := result.Diagnostics[0]
		if d.Range == nil || d.Range.Start.Column != strings.Index(source, "ParentRecordId")+1 || d.NativePosition != nil || d.HasNativeTokenRange != wantTokenRange {
			t.Errorf("%s: expected physical field range with HasNativeTokenRange=%t, got %+v", stmt, wantTokenRange, d)
		}
	}
}
