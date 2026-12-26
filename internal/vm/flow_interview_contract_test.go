package vm

import (
	"strconv"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func scalarInterviewRule(name string) storage.FlowRule {
	return storage.FlowRule{
		Name: name, Active: true, ProcessType: "AutoLaunchedFlow",
		Variables: []storage.FlowVariable{
			{Name: "seed", DataType: "String", IsInput: true},
			{Name: "result", DataType: "String", IsOutput: true},
		},
		Steps: []storage.FlowStep{{Kind: "assignment", Assignment: storage.FlowAssignment{
			Name: "Echo", Target: "result", Operator: "Assign", SourceField: "seed",
		}}},
	}
}

// The Interview reference requires start() to run the named Flow and expose
// its resulting variables through getVariableValue. automation.json R126/R128
// supplies the owned native String-input conversion controls at API 62/67/68.
// https://resources.docs.salesforce.com/latest/latest/en-us/sfdc/pdf/salesforce_apex_reference_guide.pdf
func TestFlowInterviewStartsRequestedFlow(t *testing.T) {
	for _, tc := range []struct{ name, code string }{
		{"dynamic", `Flow.Interview i = Flow.Interview.createInterview('SproutScalar', new Map<String,Object>{'seed'=>'leaf'}); i.start(); System.assertEquals('leaf', i.getVariableValue('result')); System.assertEquals(null, i.getVariableValue('absent'));`},
		{"namespaced_dynamic", `Flow.Interview i = Flow.Interview.createInterview('sprig', 'SproutScalar', new Map<String,Object>{'seed'=>'leaf'}); i.start(); System.assertEquals('namespace-leaf', i.getVariableValue('result'));`},
		{"subclass", `Flow.Interview i = new Flow.Interview.SproutScalar(new Map<String,Object>{'seed'=>42}); i.start(); System.assertEquals('42', i.getVariableValue('result'));`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			program, err := CompileAnonymous(tc.code)
			if err != nil {
				t.Fatal(err)
			}
			machine := New(nil)
			org := storage.NewOrgState()
			namespaced := scalarInterviewRule("sprig.SproutScalar")
			namespaced.Steps[0].Assignment.SourceField = ""
			namespaced.Steps[0].Assignment.LiteralValue = "namespace-leaf"
			org.Metadata.Flows = []storage.FlowRule{scalarInterviewRule("SproutScalar"), namespaced}
			machine.SetOrg(&org)
			for _, class := range []Class{{Name: "Flow.Interview"}, {Name: "Flow.Interview.SproutScalar", SuperClass: "Flow.Interview"}} {
				if err := machine.RegisterClass(class); err != nil {
					t.Fatal(err)
				}
			}
			if _, err := machine.Execute(program); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestFlowInterviewCannotExposeUndeclaredVariable(t *testing.T) {
	machine := New(nil)
	org := storage.NewOrgState()
	org.Metadata.Flows = []storage.FlowRule{scalarInterviewRule("SproutScalar")}
	machine.SetOrg(&org)
	interview := Object("Flow.Interview")
	interview.Fields["flowName"] = String("SproutScalar")
	interview.Fields["started"] = Bool(true)
	// An extra frame/input value is not a variable in the executed Flow. The
	// documented absent-variable result is null, independent of stored extras.
	extras := Map()
	extras.Coll.GetMap()[mapKey(String("absent"))] = Int(42)
	extras.Coll.GetMapKeys()[mapKey(String("absent"))] = String("absent")
	for _, field := range []string{"variables", "outputs"} {
		interview.Fields[field] = extras
	}
	value, _, _, handled, err := machine.callPlatformObjectMember(interview, "getVariableValue", []Value{String("absent")}, &Result{})
	if err != nil || !handled || value.Kind != ValueNull {
		t.Fatalf("absent variable = %#v, handled=%v, err=%v; want null", value, handled, err)
	}
}

func TestFlowInterviewNumberOutputPreservesLargeInteger(t *testing.T) {
	for _, want := range []int64{
		20000000000000010, // Rounded by binary64.
		20000000000000008, // Exact in binary64, but rounded by Double's JSON spelling.
	} {
		text := strconv.FormatInt(want, 10)
		t.Run(text, func(t *testing.T) {
			org := storage.NewOrgState()
			org.Metadata.Flows = []storage.FlowRule{{
				Name: "ExactNumber", Active: true, ProcessType: "AutoLaunchedFlow",
				Variables: []storage.FlowVariable{
					{Name: "Result", DataType: "Number", IsOutput: true},
				},
				Steps: []storage.FlowStep{{Kind: "assignment", Assignment: storage.FlowAssignment{
					Name: "SetResult", Target: "Result", Operator: "Assign", Formula: text,
				}}},
			}}
			machine := New(nil)
			machine.SetOrg(&org)
			program, err := CompileAnonymous(`
				Flow.Interview interview = Flow.Interview.createInterview('ExactNumber', new Map<String, Object>());
				interview.start();
				Object output = interview.getVariableValue('Result');
				String encoded = JSON.serialize(output);
			`)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := machine.Execute(program); err != nil {
				t.Fatal(err)
			}
			if got := machine.Globals["encoded"]; got.Kind != ValueString || got.Text != text {
				t.Errorf("JSON.serialize(output) = %q; want %q", got.Text, text)
			}
			output := machine.Globals["output"]
			got, _, _, handled, err := machine.callStdlibMember(output, "longValue", nil, false)
			if err != nil || !handled || got.Kind != ValueInt || got.Int != want {
				t.Fatalf("output.longValue() = %v, handled = %v, error = %v; want %d", got, handled, err, want)
			}
		})
	}
}

func TestFlowInterviewNumberDefaultsNativeTypes(t *testing.T) {
	zero := storage.IntegerValue(0)
	scaled := storage.DecimalValue("1.50")
	org := storage.NewOrgState()
	org.Metadata.Flows = []storage.FlowRule{{
		Name: "NumberDefaults", Active: true, ProcessType: "AutoLaunchedFlow",
		Variables: []storage.FlowVariable{
			{Name: "Zero", DataType: "Number", IsOutput: true, DefaultValue: &zero},
			{Name: "Scaled", DataType: "Number", IsOutput: true, DefaultValue: &scaled},
		},
	}}
	for _, api := range []string{"62.0", "67.0"} {
		t.Run(api, func(t *testing.T) {
			machine := New(nil)
			machine.SetOrg(&org)
			program, err := CompileAnonymousWithOptions(`
				Flow.Interview interview = Flow.Interview.createInterview('NumberDefaults', new Map<String, Object>());
				interview.start();

				Object zero = interview.getVariableValue('Zero');
				System.assertEquals('0.0', JSON.serialize(zero));
				Boolean castFailed = false;
				try {
					Integer integerZero = (Integer)zero;
				} catch (TypeException e) {
					castFailed = true;
				}
				System.assert(castFailed);

				Object scaled = interview.getVariableValue('Scaled');
				System.assertEquals('1.5', JSON.serialize(scaled));
				System.assertEquals(1, ((Decimal)scaled).scale());
			`, CompileOptions{APIVersion: api})
			if err != nil {
				t.Fatal(err)
			}
			if _, err := machine.Execute(program); err != nil {
				t.Fatal(err)
			}
		})
	}
}
