package automation

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
)

// A part that the loader leaves out is named in flow_dropped.go, so that Index.Dropped
// lists it.
func TestEveryDroppedPartSaysItsEffect(t *testing.T) {
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	set := token.NewFileSet()
	for _, name := range files {
		if strings.HasSuffix(name, "_test.go") || name == "flow_dropped.go" {
			continue
		}
		source, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		file, err := parser.ParseFile(set, name, source, 0)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(file, func(node ast.Node) bool {
			switch node := node.(type) {
			case *ast.CallExpr:
				if function, ok := node.Fun.(*ast.Ident); ok && function.Name == "flowUnsupported" {
					t.Errorf("%s: call flowDropped, not flowUnsupported", set.Position(node.Pos()))
				}
			case *ast.CompositeLit:
				kind, ok := node.Type.(*ast.SelectorExpr)
				if !ok || kind.Sel.Name != "Diagnostic" {
					return true
				}
				for _, element := range node.Elts {
					pair, ok := element.(*ast.KeyValueExpr)
					if !ok {
						continue
					}
					key, _ := pair.Key.(*ast.Ident)
					literal, _ := pair.Value.(*ast.BasicLit)
					constant, _ := pair.Value.(*ast.Ident)
					if key != nil && key.Name == "Code" && (literal != nil && literal.Value == `"GLADEAUTO002"` || constant != nil && constant.Name == "flowDroppedCode") {
						t.Errorf("%s: make this diagnostic with flowDropped", set.Position(node.Pos()))
					}
				}
			}
			return true
		})
	}
}

func TestDroppedNamesElementAndEffect(t *testing.T) {
	const start = `<Flow xmlns="http://soap.sforce.com/2006/04/metadata"><processType>AutoLaunchedFlow</processType><status>Active</status>
<start><object>Widget__c</object><triggerType>RecordAfterSave</triggerType><recordTriggerType>Create</recordTriggerType><connector><targetReference>`
	const mark = `<assignments><name>Mark</name><assignmentItems><assignToReference>$Record.Name</assignToReference><operator>Assign</operator><value><stringValue>marked</stringValue></value></assignmentItems></assignments>`
	const condition = `<conditions><leftValueReference>$Record.Name</leftValueReference><operator>EqualTo</operator><rightValue><stringValue>a</stringValue></rightValue></conditions>`
	for _, tc := range []struct {
		name, first, body, element string
		effect                     DropEffect
	}{
		{"action", "Post", `<actionCalls><name>Post</name><actionName>Widget_Post</actionName><actionType>externalService</actionType></actionCalls>`, "Post", DropElement},
		{"update", "Close", `<recordUpdates><name>Close</name><object>Gadget__c</object><filterLogic>1 AND NOT 2</filterLogic>
<filters><field>Name</field><operator>EqualTo</operator><value><stringValue>a</stringValue></value></filters>
<filters><field>Name</field><operator>EqualTo</operator><value><stringValue>b</stringValue></value></filters>
<inputAssignments><field>Name</field><value><stringValue>closed</stringValue></value></inputAssignments></recordUpdates>`, "Close", DropElement},
		{"logic", "Route", `<decisions><name>Route</name><defaultConnector><targetReference>Mark</targetReference></defaultConnector>
<rules><name>Odd</name><conditionLogic>1 XOR 2</conditionLogic>` + condition + condition + `<connector><targetReference>Mark</targetReference></connector></rules></decisions>` + mark, "Route", DropPath},
		{"unknown", "Route", `<decisions><name>Route</name><rules><name>Match</name><conditionLogic>and</conditionLogic>` + condition +
			`<connector><targetReference>Undo</targetReference></connector></rules></decisions>`, "Undo", DropRest},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "Widget_Flow.flow-meta.xml")
			writeWorkflowTestFile(t, path, start+tc.first+`</targetReference></connector></start>`+tc.body+`</Flow>`)
			idx, err := LoadProject(project.Project{FlowFiles: []string{path}})
			if err != nil {
				t.Fatal(err)
			}
			for _, part := range idx.Dropped() {
				if part.Flow == "Widget_Flow" && part.Element == tc.element && part.Effect == tc.effect {
					return
				}
			}
			t.Fatalf("no %s of %q: %#v", tc.effect, tc.element, idx.Dropped())
		})
	}
}

// What the engine keeps and does not carry out is named when the flow is loaded.
func TestDroppedNamesWhatTheEnginePassesOver(t *testing.T) {
	const head = `<Flow xmlns="http://soap.sforce.com/2006/04/metadata"><processType>AutoLaunchedFlow</processType><status>Active</status>`
	const start = `<start><object>Widget__c</object><triggerType>RecordAfterSave</triggerType><recordTriggerType>Create</recordTriggerType>`
	const mark = `<recordCreates><name>Log</name><object>Gadget__c</object><inputAssignments><field>Name</field><value><stringValue>a</stringValue></value></inputAssignments></recordCreates>`
	dir := t.TempDir()
	var files []string
	for name, body := range map[string]string{
		"Notifies": head + start + `<connector><targetReference>Tell</targetReference></connector></start>
<actionCalls><name>Tell</name><actionName>Gadget__c.New_Gadget</actionName><actionType>quickAction</actionType></actionCalls></Flow>`,
		"Later": head + start + `<scheduledPaths><name>In_three_days</name><offsetNumber>3</offsetNumber><offsetUnit>Days</offsetUnit><timeSource>RecordTriggerEvent</timeSource><connector><targetReference>Log</targetReference></connector></scheduledPaths></start>` + mark + `</Flow>`,
		"Calls": head + start + `<connector><targetReference>Call</targetReference></connector></start><subflows><name>Call</name><flowName>Older</flowName></subflows></Flow>`,
		"Older": head + `<startElementReference>Log</startElementReference>` + mark + `</Flow>`,
	} {
		path := filepath.Join(dir, name+".flow-meta.xml")
		writeWorkflowTestFile(t, path, body)
		files = append(files, path)
	}
	idx, err := LoadProject(project.Project{FlowFiles: files})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []Dropped{{Flow: "Notifies", Element: "Tell", Effect: DropElement}, {Flow: "Later", Element: "In_three_days", Effect: DropRest}} {
		found := false
		for _, part := range idx.Dropped() {
			found = found || part.Flow == want.Flow && part.Element == want.Element && part.Effect == want.Effect
		}
		if !found {
			t.Errorf("no %s of %s in %s: %#v", want.Effect, want.Element, want.Flow, idx.Dropped())
		}
	}
	for _, part := range idx.Dropped() {
		if part.Flow == "Calls" || part.Flow == "Older" { // A flow without a start element runs (flow_old_start/org.tsv).
			t.Errorf("%#v", part)
		}
	}
}

// An outcome with a condition that no record can answer is left out and named. An outcome
// that release 0.5.5 tested and failed at keeps its place, and a process its own readers.
func TestDroppedNamesOutcomesThatNoRecordCanTake(t *testing.T) {
	const yes = `<rightValue><booleanValue>true</booleanValue></rightValue>`
	condition := func(left, operator string) string {
		return `<conditions><leftValueReference>` + left + `</leftValueReference><operator>` + operator + `</operator>` + yes + `</conditions>`
	}
	flow := func(logic, conditions string) string {
		return `<Flow xmlns="http://soap.sforce.com/2006/04/metadata"><processType>AutoLaunchedFlow</processType><status>Active</status>
<start><object>Widget__c</object><triggerType>RecordBeforeSave</triggerType><recordTriggerType>CreateAndUpdate</recordTriggerType><connector><targetReference>First</targetReference></connector></start>
<formulas><name>Fresh</name><dataType>Boolean</dataType><expression>ISNEW()</expression></formulas>
<assignments><name>First</name><assignmentItems><assignToReference>$Record.Name</assignToReference><operator>Assign</operator><value><stringValue>a</stringValue></value></assignmentItems><connector><targetReference>Choose</targetReference></connector></assignments>
<decisions><name>Choose</name><rules><name>Fits</name><conditionLogic>` + logic + `</conditionLogic>` + conditions + `<connector><targetReference>Mark</targetReference></connector></rules></decisions>
<assignments><name>Mark</name><assignmentItems><assignToReference>$Record.Name</assignToReference><operator>Assign</operator><value><stringValue>b</stringValue></value></assignmentItems></assignments></Flow>`
	}
	dir := t.TempDir()
	var files []string
	for name, body := range map[string]string{
		"Parent":  flow("and", condition("Fresh", "EqualTo")+condition("$Record.Owner__r.Id", "IsChanged")),
		"Global":  flow("1 AND NOT(2)", condition("$Record.Name", "IsNull")+condition("$Organization.Name", "IsNull")),
		"Tested":  flow("and", condition("$Record.Owner__r.Id", "IsChanged")),
		"Answers": flow("1 AND NOT(2)", condition("Fresh", "EqualTo")+condition("$Record.Name", "IsChanged")),
	} {
		path := filepath.Join(dir, name+".flow-meta.xml")
		writeWorkflowTestFile(t, path, body)
		files = append(files, path)
	}
	idx, err := LoadProject(project.Project{FlowFiles: files})
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, part := range idx.Dropped() {
		if part.Element == "Choose" && part.Effect == DropPath {
			got[part.Flow] += part.Reason
		}
	}
	if len(got) != 2 || !strings.Contains(got["Parent"], `whether "$Record.Owner__r.Id" has changed is not known`) || !strings.Contains(got["Global"], `"$Organization.Name" cannot be read`) {
		t.Errorf("%v", got)
	}
}

func TestPassedOverBindings(t *testing.T) {
	const head = `<Flow xmlns="http://soap.sforce.com/2006/04/metadata"><processType>AutoLaunchedFlow</processType><status>Active</status><start><connector><targetReference>Call</targetReference></connector></start>`
	for _, tc := range []struct{ body, want string }{
		{`<subflows><name>Call</name><flowName>Child</flowName><inputAssignments><value><stringValue>x</stringValue></value></inputAssignments></subflows>`, "Call"},
		{`<subflows><name>Call</name><flowName>Child</flowName><outputAssignments><name>value</name></outputAssignments></subflows>`, "Call"},
		{`<actionCalls><name>Call</name><actionName>Read</actionName><actionType>apex</actionType><outputParameters><name>value</name></outputParameters></actionCalls>`, "Call"},
		{`<subflows><name>Call</name><flowName>Child</flowName><inputAssignments><name>key</name><value><stringValue></stringValue></value></inputAssignments></subflows>`, ""},
	} {
		flow, _, err := compileFlowSource("Binding.flow-meta.xml", []byte(head+tc.body+"</Flow>"), "", "62.0", nil)
		if err != nil || len(flow.Rules) != 1 || flow.Rules[0].PassedOver != tc.want {
			t.Errorf("%s: want %q, got %+v, %v", tc.body, tc.want, flow.Rules, err)
		}
	}
}

func TestPassedOverDefaultCollectionProcessor(t *testing.T) {
	const head = `<Flow xmlns="http://soap.sforce.com/2006/04/metadata"><processType>AutoLaunchedFlow</processType><status>Active</status>
<start><connector><targetReference>Choose</targetReference></connector></start>
<variables><name>rows</name><dataType>SObject</dataType><objectType>Account</objectType><isCollection>true</isCollection></variables>
<variables><name>item</name><dataType>SObject</dataType><objectType>Account</objectType></variables>
<decisions><name>Choose</name><defaultConnector><targetReference>Process</targetReference></defaultConnector>
<rules><name>Done</name><conditionLogic>and</conditionLogic><conditions><leftValueReference>item.Name</leftValueReference><operator>EqualTo</operator><rightValue><stringValue>done</stringValue></rightValue></conditions></rules></decisions>
<collectionProcessors><name>Process</name><collectionReference>rows</collectionReference>`
	for _, body := range []string{
		`<collectionProcessorType>SortCollectionProcessor</collectionProcessorType><sortOptions><sortField>Name</sortField></sortOptions>`,
		`<collectionProcessorType>FilterCollectionProcessor</collectionProcessorType><assignNextValueToReference>item</assignNextValueToReference><conditionLogic>and</conditionLogic><conditions><leftValueReference>item.Name</leftValueReference><operator>EqualTo</operator><rightValue><stringValue>wanted</stringValue></rightValue></conditions>`,
	} {
		flow, diagnostics, err := compileFlowSource("ProcessRows.flow-meta.xml", []byte(head+body+"</collectionProcessors></Flow>"), "", "62.0", nil)
		if err != nil || len(flow.Rules) != 1 || flow.Rules[0].PassedOver != "" {
			t.Errorf("processor %s: %v, %v", body, diagnostics, err)
		}
	}
}
