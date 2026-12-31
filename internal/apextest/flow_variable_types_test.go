package apextest

import (
	"fmt"
	"strings"
	"testing"
)

// flowVariableType is a field of the record that starts the flow and the variable that
// takes its value.
type flowVariableType struct {
	name, field, body, kind, apex, value string
}

var flowVariableTypes = []flowVariableType{
	{"Text", "Txt__c", `<length>80</length><type>Text</type>`, "String", "String", "'abc'"},
	{"Number", "Num__c", `<precision>9</precision><scale>2</scale><type>Number</type>`, "Number", "Decimal", "7.5"},
	{"Currency", "Cur__c", `<precision>9</precision><scale>2</scale><type>Currency</type>`, "Currency", "Decimal", "12.25"},
	{"Date", "Day__c", `<type>Date</type>`, "Date", "Date", "Date.newInstance(2026, 2, 3)"},
	{"DateTime", "At__c", `<type>DateTime</type>`, "DateTime", "Datetime", "Datetime.newInstanceGmt(2026, 2, 3, 4, 5, 6)"},
	{"Boolean", "Chk__c", `<defaultValue>false</defaultValue><type>Checkbox</type>`, "Boolean", "Boolean", "true"},
	{"Picklist", "Pick__c", `<type>Picklist</type><valueSet><valueSetDefinition><sorted>false</sorted><value><fullName>Aa</fullName><default>false</default><label>Aa</label></value></valueSetDefinition></valueSet>`, "String", "String", "'Aa'"},
}

// flowVariableCase is a flow on Vt__c. saved is the record after the save, o the Vo__c that
// a flow after the save writes. An empty want leaves the answer open.
type flowVariableCase struct {
	name, moment, on, first, body, source, arrived, want string
}

// A flow that a save starts takes a value of its record into a variable of each type and
// uses it. The last element writes ran, so a flow that did not run at all shows. Up to
// 0.5.5 a flow that assigned to a Date, DateTime or Boolean variable or to a collection was
// left out at load, without an error. Uncaptured: the right answer is the value of the
// field itself. Values that change their type are open.
func TestFlowVariablesOfEveryType(t *testing.T) {
	const same = "ran, same value"
	var cases []flowVariableCase
	for _, v := range flowVariableTypes {
		variable, set := flowVariable("V", v.kind, "", false), flowVariableAssign("Set", "Use", "V", "Assign", "$Record."+v.field)
		for _, on := range []string{"Create", "Update"} {
			decide := func(yes string) string {
				return `<decisions><name>Use</name><label>Use</label>` + flowAt + `<defaultConnectorLabel>no</defaultConnectorLabel><rules><name>Yes</name><conditionLogic>and</conditionLogic><conditions><leftValueReference>V</leftValueReference><operator>EqualTo</operator><rightValue><elementReference>$Record.` + v.field + `</elementReference></rightValue></conditions><connector><targetReference>Ran</targetReference></connector><label>Yes</label></rules></decisions>` + yes
			}
			add := func(moment, use, body, arrived string) {
				cases = append(cases, flowVariableCase{v.name + moment + on + use, moment, on, "Set", set + body + variable, "saved." + v.field, arrived, same})
			}
			add("Before", "Own", flowVariableUpdate("Use", "Ran", true, "To"+v.field, "V")+flowVariableRan(true), "saved.To"+v.field)
			add("Before", "Decision", decide(flowVariableRan(true)), "saved."+v.field)
			add("After", "Other", flowVariableUpdate("Use", "Ran", false, "To"+v.field, "V")+flowVariableRan(false), "o.To"+v.field)
			add("After", "Decision", decide(flowVariableRan(false)), "saved."+v.field)
			add("After", "Subflow", `<subflows><name>Use</name><label>Use</label>`+flowAt+`<connector><targetReference>Ran</targetReference></connector><flowName>Child`+v.name+`</flowName><inputAssignments><name>key</name><value><elementReference>V</elementReference></value></inputAssignments></subflows>`+flowVariableRan(false), "o.To"+v.field)
			add("After", "Action", `<actionCalls><name>Use</name><label>Use</label>`+flowAt+`<actionName>Va`+v.name+`</actionName><actionType>apex</actionType><connector><targetReference>Ran</targetReference></connector><flowTransactionModel>CurrentTransaction</flowTransactionModel><inputParameters><name>x</name><value><elementReference>V</elementReference></value></inputParameters><nameSegment>Va`+v.name+`</nameSegment></actionCalls>`+flowVariableRan(false), "Va"+v.name+".seen")
		}
	}
	write := func(field string) string {
		return flowVariableUpdate("Use", "Ran", false, field, "V") + flowVariableRan(false)
	}
	for _, i := range []int{0, 1, 3} { // Text, Number and Date
		v := flowVariableTypes[i]
		set := flowVariableAssign("Set", "Again", "All", "Add", "$Record."+v.field) + flowVariableAssign("Again", "Each", "All", "Add", "$Record."+v.field)
		loop := `<loops><name>Each</name><label>Each</label>` + flowAt + `<assignNextValueToReference>V</assignNextValueToReference><collectionReference>All</collectionReference><iterationOrder>Asc</iterationOrder><nextValueConnector><targetReference>Make</targetReference></nextValueConnector><noMoreValuesConnector><targetReference>Ran</targetReference></noMoreValuesConnector></loops><recordCreates><name>Make</name><label>Make</label>` + flowAt + `<connector><targetReference>Each</targetReference></connector><inputAssignments><field>Name</field><value><stringValue>item</stringValue></value></inputAssignments><inputAssignments><field>To` + v.field + `</field><value><elementReference>V</elementReference></value></inputAssignments><object>Vo__c</object></recordCreates>`
		cases = append(cases, flowVariableCase{v.name + "Collection", "After", "Create", "Set", set + loop + flowVariableRan(false) + flowVariable("All", v.kind, "", true) + flowVariable("V", v.kind, "", false),
			"new List<Object>{ saved." + v.field + ", saved." + v.field + " }", "items('To" + v.field + "')", same})
	}
	formula := func(kind, expression string) string {
		return `<formulas><name>fx</name><dataType>` + kind + `</dataType><expression>` + strings.ReplaceAll(expression, ">", "&gt;") + `</expression></formulas>` + flowVariableAssign("Set", "Use", "V", "Assign", "fx") + flowVariable("V", kind, "", false)
	}
	cases = append(cases,
		flowVariableCase{"AddToNumber", "After", "Create", "Set", flowVariableAssign("Set", "Use", "V", "Add", "$Record.Num__c") + write("ToNum__c") + flowVariable("V", "Number", `<value><numberValue>1</numberValue></value>`, false), "saved.Num__c + 1", "o.ToNum__c", same},
		flowVariableCase{"FormulaDate", "After", "Create", "Set", formula("Date", "{!$Record.Day__c} + 1") + write("ToDay__c"), "saved.Day__c.addDays(1)", "o.ToDay__c", same},
		flowVariableCase{"FormulaBoolean", "After", "Create", "Set", formula("Boolean", "{!$Record.Num__c} > 5") + write("ToChk__c"), "true", "o.ToChk__c", same},
	)
	// A value of another type in a Text variable: which text? A number that nothing has set
	// before it is added to: null or the number?
	for _, field := range []string{"Num__c", "Cur__c", "Day__c", "At__c", "Chk__c"} {
		cases = append(cases, flowVariableCase{"Text" + strings.TrimSuffix(field, "__c"), "After", "Create", "Set", flowVariableAssign("Set", "Use", "V", "Assign", "$Record."+field) + write("ToTxt__c") + flowVariable("V", "String", "", false), "null", "o.ToTxt__c", ""})
	}
	cases = append(cases, flowVariableCase{"AddToNothing", "After", "Create", "Set", flowVariableAssign("Set", "Use", "V", "Add", "$Record.Num__c") + write("ToNum__c") + flowVariable("V", "Number", "", false), "null", "o.ToNum__c", ""})

	answers := flowVariableAnswers(t, cases)
	for _, c := range cases {
		answer := answers[c.name]
		if c.want == "" && answer != "" && !flowVariableProbe {
			t.Logf("open: %s: %s", c.name, answer)
			continue
		}
		if answer != c.want {
			t.Errorf("ANSWER %s | %s", c.name, answer)
		}
	}
}

// flowVariableProbe makes the test tell the open answers as errors.
const flowVariableProbe = false

func flowVariableAnswers(t *testing.T, cases []flowVariableCase) map[string]string {
	t.Helper()
	files := map[string]string{"config/project-scratch-def.json": `{"edition":"Developer"}`}
	for _, object := range []string{"Vt__c", "Vo__c"} {
		files[summaryRoot+"objects/"+object+"/"+object+".object-meta.xml"] = `<CustomObject` + summaryNS + `<deploymentStatus>Deployed</deploymentStatus><label>` + object + `</label><nameField><label>Name</label><type>Text</type></nameField><pluralLabel>` + object + `</pluralLabel><sharingModel>ReadWrite</sharingModel></CustomObject>`
		for _, name := range []string{"Mode__c", "Ran__c"} {
			summaryField(files, object, name, `<length>80</length><type>Text</type>`)
		}
		for _, v := range flowVariableTypes {
			summaryField(files, object, v.field, v.body)
			summaryField(files, object, "To"+v.field, v.body)
		}
	}
	fill := ""
	for _, v := range flowVariableTypes {
		fill += ", " + v.field + "=" + v.value
		files[summaryRoot+"flows/Child"+v.name+".flow-meta.xml"] = `<Flow` + summaryNS + `<apiVersion>62.0</apiVersion><label>Child` + v.name + `</label><processType>AutoLaunchedFlow</processType>` + flowVariableUpdate("Use", "", false, "To"+v.field, "key") + strings.Replace(flowVariable("key", v.kind, "", false), "<isInput>false", "<isInput>true", 1) + `<start>` + flowAt + `<connector><targetReference>Use</targetReference></connector></start><status>Active</status></Flow>`
		saveRepairSource(files, "classes/Va"+v.name+".cls", "ApexClass", `public class Va`+v.name+` {
    public class Given { @InvocableVariable public `+v.apex+` x; }
    public static `+v.apex+` seen;
    @InvocableMethod public static void go(List<Given> all) { seen = all[0].x; }
}`)
	}
	methods := ""
	for _, c := range cases {
		files[summaryRoot+"flows/V"+c.name+".flow-meta.xml"] = `<Flow` + summaryNS + `<apiVersion>62.0</apiVersion><label>V` + c.name + `</label><processType>AutoLaunchedFlow</processType>` + c.body + `<start>` + flowAt + `<connector><targetReference>` + c.first + `</targetReference></connector><filterLogic>and</filterLogic><filters><field>Mode__c</field><operator>EqualTo</operator><value><stringValue>` + c.name + `</stringValue></value></filters><object>Vt__c</object><recordTriggerType>` + c.on + `</recordTriggerType><triggerType>Record` + c.moment + `Save</triggerType></start><status>Active</status></Flow>`
		save := "insert t;"
		if c.on == "Update" {
			save = "t.Mode__c = 'none'; insert t; t.Mode__c = '" + c.name + "'; update t;"
		}
		ran := map[string]string{"Before": "saved.Ran__c", "After": "o.Ran__c"}[c.moment]
		methods += fmt.Sprintf(`    @IsTest static void %s() {
        insert new Vo__c(Name='o'); Vt__c t = new Vt__c(Name='t', Mode__c='%s'%s); %s
        Vt__c saved = one(); Vo__c o = other(); tell(%s, %s, %s);
    }
`, c.name, c.name, fill, save, ran, c.source, c.arrived)
	}
	fields := "Ran__c"
	for _, v := range flowVariableTypes {
		fields += ", " + v.field + ", To" + v.field
	}
	saveRepairSource(files, "classes/VtTest.cls", "ApexClass", `@IsTest private class VtTest {
    static Vt__c one() { return [SELECT `+fields+` FROM Vt__c]; }
    static Vo__c other() { return [SELECT `+fields+` FROM Vo__c WHERE Name = 'o']; }
    static List<Object> items(String field) { List<Object> all = new List<Object>(); for (SObject r : Database.query('SELECT ' + field + ' FROM Vo__c WHERE Name = \'item\' ORDER BY Id')) all.add(r.get(field)); return all; }
    static void tell(String ran, Object sent, Object arrived) { System.assert(false, 'OBS ' + (ran == null ? 'did not run' : ran) + ', ' + (sent != null && sent == arrived ? 'same value' : 'value ' + String.valueOf(arrived))); }
`+methods+`}`)
	answers := map[string]string{}
	for _, suite := range Run(newConformanceProjectCache(t).index(t, "62.0", files), Options{NoDiskCache: true}).Suites {
		for _, result := range suite.Cases {
			if result.Problem == nil {
				continue
			}
			answers[result.MethodName] = result.Problem.Message
			if _, observed, ok := strings.Cut(result.Problem.Message, "OBS "); ok {
				answers[result.MethodName] = observed
			}
		}
	}
	return answers
}

func flowVariable(name, kind, value string, collection bool) string {
	scale := ""
	if kind == "Number" || kind == "Currency" {
		scale = `<scale>2</scale>`
	}
	return fmt.Sprintf(`<variables><name>%s</name><dataType>%s</dataType><isCollection>%t</isCollection><isInput>false</isInput><isOutput>false</isOutput>%s%s</variables>`, name, kind, collection, scale, value)
}

func flowVariableAssign(name, next, target, operator, source string) string {
	return `<assignments><name>` + name + `</name><label>` + name + `</label>` + flowAt + `<assignmentItems><assignToReference>` + target + `</assignToReference><operator>` + operator + `</operator><value><elementReference>` + source + `</elementReference></value></assignmentItems><connector><targetReference>` + next + `</targetReference></connector></assignments>`
}

// flowVariableUpdate writes a reference into the record of the flow or into the Vo__c o.
func flowVariableUpdate(name, next string, own bool, field, source string) string {
	return flowVariableWrite(name, next, own, field, `<elementReference>`+source+`</elementReference>`)
}

func flowVariableRan(own bool) string {
	return flowVariableWrite("Ran", "", own, "Ran__c", `<stringValue>ran</stringValue>`)
}

func flowVariableWrite(name, next string, own bool, field, value string) string {
	if next != "" {
		next = `<connector><targetReference>` + next + `</targetReference></connector>`
	}
	target, filter := `<inputReference>$Record</inputReference>`, ""
	if !own {
		target, filter = `<object>Vo__c</object>`, `<filterLogic>and</filterLogic><filters><field>Name</field><operator>EqualTo</operator><value><stringValue>o</stringValue></value></filters>`
	}
	return `<recordUpdates><name>` + name + `</name><label>` + name + `</label>` + flowAt + next + filter + `<inputAssignments><field>` + field + `</field><value>` + value + `</value></inputAssignments>` + target + `</recordUpdates>`
}
