package vm

import (
	"fmt"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/dml"
	"github.com/glade-sh/glade/internal/storage"
)

// Each start runs the same element. A trigger records the actual batches,
// independently of the limits charged to the caller.
func TestFlowSaveMatrix(t *testing.T) {
	for _, bound := range []bool{true, false} {
		t.Run(map[bool]string{true: "bound", false: "interpreter"}[bound], func(t *testing.T) {
			t.Cleanup(SetBoundTier(bound))
			for _, operation := range []string{"insert", "update", "delete"} {
				for _, start := range []string{"factory", "typed", "action", "subflow", "record", "event", "async", "process", "beforeDelete"} {
					for _, source := range []string{"fields", "variable", "collection", "lookup"} {
						if operation == "insert" && source == "lookup" {
							continue
						}
						n := 1
						if source == "collection" || source == "fields" && operation != "insert" {
							n = 2
						}
						t.Run(start+"/"+operation+"/"+source, func(t *testing.T) { checkFlowSave(t, start, operation, source, n) })
					}
				}
				for _, size := range []int{151, 200, 201, 401} {
					for _, source := range []string{"fields", "collection"} {
						if source == "fields" && operation == "insert" {
							continue
						}
						t.Run(fmt.Sprintf("%s/%s/%d", operation, source, size), func(t *testing.T) { checkFlowSave(t, "factory", operation, source, size) })
					}
				}
			}
			t.Run("record/insert/collection/401", func(t *testing.T) { checkFlowSave(t, "record", "insert", "collection", 401) })
			t.Run("process/update/collection/201", func(t *testing.T) { checkFlowSave(t, "process", "update", "collection", 201) })
		})
	}
}

func checkFlowSave(t *testing.T, start, operation, source string, n int) {
	t.Helper()
	org := testDataOrg()
	seed := make([]storage.Record, n)
	for i := range seed {
		seed[i] = storage.Record{Object: "Account", Fields: map[string]storage.Value{"Name": storage.StringValue("seed")}}
	}
	setup := dml.NewEngine(&org)
	for _, r := range setup.Insert(seed) {
		if !r.Success {
			t.Fatal(r.Error)
		}
	}
	criteria := []storage.WorkflowCriteriaItem{{Field: "Name", Operation: "equals", Value: "seed"}}
	rule := storage.FlowRule{Name: "SaveRows", Active: true, APIVersion: "67.0", ProcessType: "AutoLaunchedFlow", Variables: []storage.FlowVariable{{Name: "chosen", DataType: "SObject", ObjectType: "Account"}}}
	var ref string
	var inputs []storage.WorkflowFieldUpdate
	if source == "fields" {
		if operation == "insert" {
			inputs = []storage.WorkflowFieldUpdate{{Field: "Name", LiteralValue: "made"}}
		}
		if operation == "update" {
			inputs = []storage.WorkflowFieldUpdate{{Field: "Description", LiteralValue: "edited"}}
		}
	} else {
		ref = "found"
		rule.Steps = append(rule.Steps, storage.FlowStep{Kind: "recordLookup", RecordLookup: storage.FlowRecordLookup{Name: ref, ObjectName: "Account", StoreOutputAutomatically: true, GetFirstRecordOnly: source != "collection", Criteria: criteria}})
		criteria = nil
		if source == "variable" {
			rule.Steps = append(rule.Steps, storage.FlowStep{Kind: "assignment", Assignment: storage.FlowAssignment{Name: "Choose", Target: "chosen", Operator: "Assign", SourceField: ref}})
			ref = "chosen"
		}
	}
	var step storage.FlowStep
	switch operation {
	case "insert":
		step = storage.FlowStep{Kind: "recordCreate", RecordCreate: storage.FlowRecordCreate{Name: "Write", ObjectName: "Account", InputReference: ref, InputAssignments: inputs}}
	case "update":
		step = storage.FlowStep{Kind: "recordUpdate", RecordUpdate: storage.FlowRecordUpdate{Name: "Write", ObjectName: "Account", InputReference: ref, Criteria: criteria, InputAssignments: inputs}}
	case "delete":
		step = storage.FlowStep{Kind: "recordDelete", RecordDelete: storage.FlowRecordDelete{Name: "Write", ObjectName: "Account", InputReference: ref, Criteria: criteria}}
	}
	rule.Steps = append(rule.Steps, step)
	org.Metadata.Flows = []storage.FlowRule{rule}
	request := storage.ObjectDefinition{APIName: "Request__c", KeyPrefix: "a10", Fields: map[string]storage.Field{"Name": {APIName: "Name", Type: storage.FieldString}}}
	if start == "record" {
		rule.TriggerType = "RecordAfterSave"
		rule.RecordTriggerType = "Create"
		request.FlowRules = []storage.FlowRule{rule}
	}
	if start == "beforeDelete" {
		request.FlowRules = []storage.FlowRule{{
			Name: "BeforeDelete", Active: true, ProcessType: "AutoLaunchedFlow", TriggerType: "RecordBeforeDelete", RecordTriggerType: "Delete",
			Steps: []storage.FlowStep{{Kind: "subflow", Subflow: storage.FlowSubflow{Name: "Child", FlowName: rule.Name}}},
		}}
	}
	if start == "process" {
		request.FlowRules = []storage.FlowRule{{
			Name: "Process", Active: true, ProcessType: "Workflow", TriggerType: "RecordAfterSave", RecordTriggerType: "Create",
			Steps: []storage.FlowStep{{Kind: "action", Action: storage.FlowAction{Name: "Run", ActionType: "flow", ActionName: rule.Name}}},
		}}
	}
	org.Objects[request.APIName] = storage.ObjectState{Definition: request, Records: make(map[storage.ID]storage.Record)}
	if start == "event" {
		rule.TriggerType = "PlatformEvent"
		org.Objects["Requested__e"] = storage.ObjectState{Definition: storage.ObjectDefinition{APIName: "Requested__e", Metadata: map[string]string{"publishBehavior": "PublishImmediately"}, FlowRules: []storage.FlowRule{rule}}}
	}
	if start == "subflow" {
		org.Metadata.Flows = append(org.Metadata.Flows, storage.FlowRule{Name: "Relay", Active: true, ProcessType: "AutoLaunchedFlow", Steps: []storage.FlowStep{{Kind: "subflow", Subflow: storage.FlowSubflow{Name: "Child", FlowName: rule.Name}}}})
	}
	machine := New(nil)
	machine.SetOrg(&org)
	machine.SetLimitMode(LimitModeStrict)
	for _, class := range []Class{{Name: "Flow.Interview"}, {Name: "Flow.Interview.SaveRows", SuperClass: "Flow.Interview"}, {Name: "SaveLog", StaticFields: map[string]Field{"sizes": {Name: "sizes", Static: true, Type: "String", Access: "public", Value: String("")}}}} {
		if err := machine.RegisterClass(class); err != nil {
			t.Fatal(err)
		}
	}
	program, err := CompileAnonymous("SaveLog.sizes += '/' + Trigger.size;")
	if err != nil {
		t.Fatal(err)
	}
	if err := machine.RegisterTrigger(Trigger{Name: "Observe", Object: "Account", Timing: triggerTimingBefore, Operation: operation, Program: program}); err != nil {
		t.Fatal(err)
	}
	statements, rows := 0, n
	sizes := ""
	for left := n; left > 0; left -= 200 {
		statements++
		sizes += fmt.Sprintf("/%d", min(200, left))
	}
	engine := machine.newDeferredAutomationDMLEngine(&Result{})
	switch start {
	case "factory", "subflow":
		name := "SaveRows"
		if start == "subflow" {
			name = "Relay"
		}
		runFlowCreateInput(t, machine, "Flow.Interview.createInterview('"+name+"',new Map<String,Object>()).start();")
	case "typed":
		runFlowCreateInput(t, machine, "Flow.Interview i = new Flow.Interview.SaveRows(new Map<String,Object>()); i.start();")
	case "action":
		runFlowCreateInput(t, machine, "Invocable.Action a=Invocable.Action.createCustomAction('flow','SaveRows'); System.assert(a.invoke()[0].isSuccess());")
	case "record", "process":
		runFlowCreateInput(t, machine, "insert new Request__c(Name='run');")
		statements++
		rows++
	case "beforeDelete":
		runFlowCreateInput(t, machine, "Request__c request = new Request__c(Name='run'); insert request; delete request;")
		statements += 2
		rows += 2
	case "event":
		err = engine.ApplyPlatformEventFlows([]storage.Record{{Object: "Requested__e"}})
	case "async":
		r := setup.Insert([]storage.Record{{Object: request.APIName, Fields: map[string]storage.Value{"Name": storage.StringValue("run")}}})[0]
		if !r.Success {
			t.Fatal(r.Error)
		}
		err = engine.RunFlowPath(request.APIName, rule, storage.FlowPath{Kind: "async", Steps: rule.Steps}, r.ID)
	}
	if err != nil {
		t.Fatal(err)
	}
	if machine.limits.DMLStatements != statements || machine.limits.DMLRows != rows {
		t.Errorf("charged %d/%d, want %d/%d", machine.limits.DMLStatements, machine.limits.DMLRows, statements, rows)
	}
	runFlowCreateInput(t, machine, "System.assertEquals('"+sizes+"', SaveLog.sizes);")
	left := 0
	for _, row := range org.Objects["Account"].Records {
		if !row.System.IsDeleted {
			left++
		}
		if operation == "update" && source == "fields" && !strings.EqualFold(row.Fields["Description"].String, "edited") {
			t.Fatal("missing edit")
		}
	}
	if want := map[string]int{"insert": 2 * n, "update": n, "delete": 0}[operation]; left != want {
		t.Errorf("remaining %d, want %d", left, want)
	}
}
