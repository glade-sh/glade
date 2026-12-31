package automation

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/dml"
	"github.com/glade-sh/glade/internal/storage"
)

// Registration must not execute the child or touch an independent pause.
// No captured start observes a storage change at a known request API.
func TestBackgroundRegistrationPreservesPausedInterview(t *testing.T) {
	dir := "../apextest/testdata/conformance/nulls_order_orchestration_workitem_parent/project/force-app/main/default/flows"
	org := storage.NewOrgState()
	flow, diagnostics, err := loadFlow(filepath.Join(dir, "SyntheticFutureWait.flow-meta.xml"))
	if err != nil || len(flow.Rules) != 1 {
		t.Fatalf("load duration wait: %v, rules %d, diagnostics %v", err, len(flow.Rules), diagnostics)
	}
	independent := flow.Rules[0]
	independent.Steps[0].Target = "Independent wait"
	engine := dml.NewEngine(&org)
	if err := engine.RunAutolaunchedFlow(independent, dml.FlowInterviewInput{}); err != nil {
		t.Fatal(err)
	}
	var originalID storage.ID
	for id := range org.Objects["FlowInterview"].Records {
		originalID = id
	}
	before := storage.FixtureFromOrg(org)
	parent, _, err := loadFlow(filepath.Join(dir, "SyntheticOrchestration.flow-meta.xml"))
	if err != nil || len(parent.Rules) != 1 {
		t.Fatalf("load orchestration: %v", err)
	}
	ApplyToOrg(&org, Index{Flows: []Flow{flow, parent}})
	rows := org.Objects["FlowInterview"].Records
	if len(rows) != 1 || rows[originalID].Fields["InterviewLabel"].String != "Independent wait" {
		t.Fatal("registration changed the independently paused interview")
	}
	for _, name := range []string{"FlowOrchestrationInstance", "FlowOrchestrationStageInstance", "FlowOrchestrationStepInstance"} {
		if len(org.Objects[name].Records) != 0 {
			t.Fatalf("registration created %s rows", name)
		}
	}
	if !reflect.DeepEqual(storage.FixtureFromOrg(org), before) {
		t.Fatal("registration changed stored records or sequences")
	}
}

func TestOrchestrationRequiresUnconditionalBackgroundStep(t *testing.T) {
	path := "../apextest/testdata/conformance/nulls_order_orchestration_workitem_parent/project/force-app/main/default/flows/SyntheticOrchestration.flow-meta.xml"
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, from, to string
		wantRules      int
	}{
		{"unconditional background", "", "", 1},
		{"inactive", "<status>Active", "<status>Draft", 0},
		{"interactive", ">stepBackground<", ">stepInteractive<", 0},
		{"conditional step", "<entryConditionLogic>", "<entryConditions/><entryConditionLogic>", 0},
		{"start filters", "<start>", "<start><filters><field>Id</field><operator>EqualTo</operator></filters>", 0},
		{"start formula", "<start>", "<start><filterFormula>false</filterFormula>", 0},
		// NATIVE query_projection_orchestration/org.tsv:37 (QP_flow_graph): a parent
		// with an added decision still starts.
		{"extra graph element", "<orchestratedStages>", "<decisions><name>Alternate</name></decisions><orchestratedStages>", 1},
		{"second step", "</stageSteps>", "</stageSteps><stageSteps><name>Background2</name><label>Background 2</label><actionName>SyntheticFutureWait</actionName><actionType>stepBackground</actionType><entryConditionLogic>And</entryConditionLogic></stageSteps>", 0},
		{"record trigger", "<start>", "<start><object>Account</object><triggerType>RecordAfterSave</triggerType>", 0},
		// Every native graph connects its start straight to the stage and was
		// deployed at metadata API 62.0.
		{"start reaches a decision", "<targetReference>Stage1</targetReference></connector></start>", "<targetReference>Alternate</targetReference></connector></start><decisions><name>Alternate</name></decisions>", 0},
		{"no start connector", "<connector><targetReference>Stage1</targetReference></connector></start>", "</start>", 0},
		{"metadata API 50", "<apiVersion>62.0", "<apiVersion>50.0", 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			modified := strings.Replace(string(body), tc.from, tc.to, 1)
			if tc.from != "" && modified == string(body) {
				t.Fatal("fixture control did not change")
			}
			flow, _, err := compileFlowSource(path, []byte(modified), "", "", nil)
			if err != nil || len(flow.Rules) != tc.wantRules {
				t.Fatalf("rules %d, want %d (error %v)", len(flow.Rules), tc.wantRules, err)
			}
		})
	}
}

func TestBackgroundOrchestrationKeepsSubflowUnavailable(t *testing.T) {
	const dir = "../apextest/testdata/conformance/nulls_order_orchestration_workitem_parent/project/force-app/main/default/flows"
	org := storage.NewOrgState()
	for _, name := range []string{"SyntheticFutureWait", "SyntheticOrchestration"} {
		flow, _, err := loadFlow(filepath.Join(dir, name+".flow-meta.xml"))
		if err != nil {
			t.Fatal(err)
		}
		ApplyToOrg(&org, Index{Flows: []Flow{flow}})
	}
	rule := storage.FlowRule{Name: "Caller", Steps: []storage.FlowStep{{
		Kind:    "subflow",
		Subflow: storage.FlowSubflow{Name: "StartStage", FlowName: "SyntheticOrchestration"},
	}}}
	before := storage.FixtureFromOrg(org)
	engine := dml.NewEngine(&org)
	err := engine.RunAutolaunchedFlow(rule, dml.FlowInterviewInput{})
	if err == nil || !strings.Contains(err.Error(), "references unknown flow SyntheticOrchestration") {
		t.Fatalf("expected baseline subflow rejection, got %v", err)
	}
	if !reflect.DeepEqual(storage.FixtureFromOrg(org), before) {
		t.Fatal("failed subflow changed the stored records or sequences")
	}
}
