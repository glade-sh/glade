package apextest

import (
	"strings"
	"testing"
)

// An element reads its values after the records of the elements before it are saved, also
// when a save holds them back to create them together: the trigger of a created record has
// changed the parent that a later filter names.
func TestFlowReadsAParentThatAnEarlierCreateChanged(t *testing.T) {
	create := `<recordCreates><name>Make</name><label>Make</label>` + flowAt + flowValueNext("Do") + flowValueInput("Name", flowValueOf("$Record.Name")) + `<object>Rg__c</object></recordCreates>`
	mark := func(field, source string) string {
		return `<recordUpdates><name>%</name><label>%</label>` + flowAt + flowValueFilter(field, "EqualTo", flowValueOf(source)) + flowValueInput("Note__c", `<stringValue>new</stringValue>`) + `<object>Rt__c</object></recordUpdates>`
	}
	get := `<recordLookups><name>Do</name><label>Do</label>` + flowAt + flowValueNext("Use") + flowValueFilter("Code__c", "EqualTo", flowValueOf("$Record.Parent__r.Code__c")) + `<getFirstRecordOnly>true</getFirstRecordOnly><object>Rt__c</object><storeOutputAutomatically>true</storeOutputAutomatically></recordLookups>`
	save := `Rp__c p = [SELECT Id FROM Rp__c WHERE Name = 'a']; p.Code__c = 'old'; update p; insert new List<Rt__c>{ new Rt__c(Name='before', Code__c='old'), new Rt__c(Name='after', Code__c='new') };
        insert new List<Rb__c>{ new Rb__c(Name='1', MODE, Parent__c=p.Id), new Rb__c(Name='2', MODE, Parent__c=p.Id), new Rb__c(Name='3', MODE, Parent__c=p.Id) };
        System.assertEquals('new', [SELECT Code__c FROM Rp__c WHERE Name = 'a'].Code__c); System.assertEquals(3, [SELECT COUNT() FROM Rg__c]);
        List<Rt__c> marked = [SELECT Name FROM Rt__c WHERE Note__c = 'new']; System.assertEquals(1, marked.size()); System.assertEquals('after', marked[0].Name);`
	checkFlowReviewCases(t, []flowValueCase{
		{name: "UpdateByParent", first: "Make", body: create + strings.ReplaceAll(mark("Code__c", "$Record.Parent__r.Code__c"), "%", "Do"), apex: save},
		{name: "GetByParent", first: "Make", body: create + get + strings.ReplaceAll(mark("Name", "Do.Name"), "%", "Use"), apex: save},
	})
}

// The result of an action can hold itself. A flow that does not use it goes on.
func TestFlowTakesAnActionResultThatHoldsItself(t *testing.T) {
	var cases []flowValueCase
	for name, given := range map[string]string{"HoldsItsList": "list", "HoldsItself": "itself"} {
		cases = append(cases, flowValueCase{name: name, first: "Act", body: flowReviewAction("RvLoop", `<stringValue>`+given+`</stringValue>`, "") + flowValueUpdate("Do", "", flowValueFilter("Name", "EqualTo", `<stringValue>a</stringValue>`), "Note__c", `<stringValue>new</stringValue>`),
			apex: `insert new Rb__c(Name='x', MODE); System.assertEquals('a', marked());`})
	}
	cases = append(cases, flowValueCase{name: "HandsAListOn", first: "Act", body: flowReviewAction("RvLoop", `<stringValue>itself</stringValue>`, "") + strings.Replace(flowValueSubflow("Do", "ChildList", "Act.many"), "<name>key<", "<name>keys<", 1),
		apex: `insert new Rb__c(Name='x', MODE); System.assertEquals(1, [SELECT COUNT() FROM Rg__c WHERE Name = 'log']);`})
	checkFlowReviewCases(t, cases)
}

// Update Records on the whole $Record stores what the flow has assigned, and no value of
// an element whose filter does not fit. The control without that element stores nothing.
// NATIVE flow_record_update_filter/org.tsv ac_eq_asmiss istest 62.0.
func TestFlowStoresTheRecordBesideAFilteredUpdate(t *testing.T) {
	set := func(next string) string {
		return `<assignments><name>Set</name><label>Set</label>` + flowAt + `<assignmentItems><assignToReference>$Record.Mine__c</assignToReference><operator>Assign</operator><value><stringValue>x</stringValue></value></assignmentItems>` + flowValueNext(next) + `</assignments>`
	}
	save := func(next string) string {
		return `<recordUpdates><name>Save</name><label>Save</label>` + flowAt + flowValueNext(next) + `<inputReference>$Record</inputReference></recordUpdates>`
	}
	mark := func(next string) string {
		return `<recordUpdates><name>Mark</name><label>Mark</label>` + flowAt + flowValueNext(next) + flowValueFilter("Status__c", "EqualTo", `<stringValue>Closed</stringValue>`) + flowValueInput("Other__c", `<stringValue>y</stringValue>`) + `<inputReference>$Record</inputReference></recordUpdates>`
	}
	seen := `<recordLookups><name>Got</name><label>Got</label>` + flowAt + flowValueNext("Copy") + flowValueFilter("Id", "EqualTo", flowValueOf("$Record.Id")) + `<getFirstRecordOnly>true</getFirstRecordOnly><object>Rb__c</object><storeOutputAutomatically>true</storeOutputAutomatically></recordLookups><recordCreates><name>Copy</name><label>Copy</label>` + flowAt + flowValueNext("Mark") + flowValueInput("Name", `<stringValue>log</stringValue>`) + flowValueInput("Text__c", flowValueOf("Got.Mine__c")) + `<object>Rg__c</object></recordCreates>`
	const read = ` System.assertEquals('x', [SELECT Text__c FROM Rg__c WHERE Name = 'log'].Text__c);`
	stored := func(status, mine, other string) string {
		return `insert new Rb__c(Name='x', MODE, Status__c='` + status + `'); Rb__c r = [SELECT Mine__c, Other__c FROM Rb__c]; System.assertEquals(` + mine + `, r.Mine__c); System.assertEquals(` + other + `, r.Other__c);`
	}
	checkFlowReviewCases(t, []flowValueCase{
		{name: "SaveThenMark", first: "Set", body: set("Save") + save("Mark") + mark(""), apex: stored("Open", "'x'", "null")},
		{name: "MarkThenSave", first: "Mark", body: mark("Set") + set("Save") + save(""), apex: stored("Open", "'x'", "null")},
		{name: "FilterFits", first: "Set", body: set("Save") + save("Mark") + mark(""), apex: stored("Closed", "'x'", "'y'")},
		{name: "NoSave", first: "Set", body: set("Mark") + mark(""), apex: stored("Open", "null", "null")},
		// An element after the update finds what it has stored.
		{name: "SeenThenMarked", first: "Set", body: set("Save") + save("Got") + seen + mark(""), apex: stored("Closed", "'x'", "'y'") + read},
		{name: "SeenNotMarked", first: "Set", body: set("Save") + save("Got") + seen + mark(""), apex: stored("Open", "'x'", "null") + read},
	})
}

// Each Update of $Record whose filter holds is a statement of its own with its own trigger
// run, also one that changes nothing. One whose filter does not hold does nothing and
// neither stores nor drops what the flow has assigned. An element after it sees what is
// stored. NATIVE flow_record_saves/org.tsv istest 62.0, flow_record_saves_50/org.tsv
// istest 50.0.
func TestFlowRecordSavesNativeConformance(t *testing.T) {
	for _, name := range []string{"flow_record_saves", "flow_record_saves_50"} {
		t.Run(name, func(t *testing.T) { compareCapturedAnswers(t, name, "62.0") })
	}
}

// A formula without an answer hands an empty text to a subflow, as up to 0.5.5. The
// difference to an empty date has no value, and its text is empty (flow_variable_values/
// org.tsv textFunction v5, 62.0). A formula knows the text of a label.
func TestSubflowInputOfAFormulaWithoutAnAnswer(t *testing.T) {
	flow := func(expression string) string {
		return flowValueSubflow("Do", "ChildLog", "fx") + `<formulas><name>fx</name><dataType>String</dataType><expression>` + strings.ReplaceAll(expression, "&", "&amp;") + `</expression></formulas>`
	}
	empty := `insert new Rb__c(Name='x', MODE, Size__c=4, Zero__c=0); System.assertEquals(null, [SELECT Text__c FROM Rg__c WHERE Name = 'log'].Text__c);`
	checkFlowReviewCases(t, []flowValueCase{
		{name: "DateLess", first: "Do", body: flow(`"Due in " & TEXT({!$Record.Due__c} - TODAY()) & " days"`), apex: strings.Replace(empty, "assertEquals(null", "assertEquals('Due in  days'", 1)},
		{name: "YearOfNoDate", first: "Do", body: flow(`TEXT(YEAR({!$Record.Due__c}))`), apex: empty},
		{name: "ByZero", first: "Do", body: flow(`TEXT({!$Record.Size__c} / {!$Record.Zero__c} * 100)`), apex: empty},
		{name: "Answer", first: "Do", body: flow(`"Size " & TEXT({!$Record.Size__c})`), apex: `insert new Rb__c(Name='x', MODE, Size__c=4); System.assertEquals('Size 4', [SELECT Text__c FROM Rg__c WHERE Name = 'log'].Text__c);`},
		{name: "LabelInFormula", first: "Do", body: flow(`"It is " & {!$Label.Here}`), apex: `insert new Rb__c(Name='x', MODE); System.assertEquals('It is q', [SELECT Text__c FROM Rg__c WHERE Name = 'log'].Text__c);`},
	})
}

// The output of an action that threw is not empty: Salesforce ends the flow with a fault
// where an element uses it. The same holds when its method returned a null instead of a
// result. An output that the action assigns to a variable leaves the variable null, and a
// result with an empty field is empty.
// NATIVE captures/save-ends/action-null run1, run2 (62.0, @IsTest) and run1b, run2b (REST):
// b_* (threw) and n_* (a null entry) delEq, delNe, getEq, getNe and writeOther refuse the
// save and change nothing; bv_delEq and c_delEq delete the empty record. The text of the
// error is Glade's own.
func TestFlowUsesTheOutputOfAnActionThatThrew(t *testing.T) {
	log := `<recordCreates><name>Log</name><label>Log</label>` + flowAt + flowValueInput("Name", `<stringValue>log</stringValue>`) + flowValueInput("Text__c", flowValueOf("$Flow.FaultMessage")) + `<object>Rg__c</object></recordCreates>`
	get := `<recordLookups><name>Do</name><label>Do</label>` + flowAt + flowValueNext("Drop") + flowValueFilter("Note__c", "EqualTo", flowValueOf("Act.out")) + `<getFirstRecordOnly>false</getFirstRecordOnly><object>Rp__c</object><storeOutputAutomatically>true</storeOutputAutomatically></recordLookups><recordDeletes><name>Drop</name><label>Drop</label>` + flowAt + `<inputReference>Do</inputReference></recordDeletes>`
	var cases []flowValueCase
	elements := map[string]string{
		"Delete": flowValueDelete("Do", flowValueFilter("Note__c", "EqualTo", flowValueOf("Act.out"))),
		"Update": flowValueUpdate("Do", "", flowValueFilter("Note__c", "NotEqualTo", flowValueOf("Act.out")), "Note__c", `<stringValue>new</stringValue>`),
		"Get":    get,
		"Write":  flowValueUpdate("Do", "", flowValueFilter("Name", "EqualTo", `<stringValue>a</stringValue>`), "Note__c", flowValueOf("Act.out")),
	}
	for given, why := range map[string]string{"throw": "its action failed", "none": "its action returned no result"} {
		act := flowReviewAction("RvThrow", `<stringValue>`+given+`</stringValue>`, "")
		for name, element := range elements {
			name = strings.ToUpper(given[:1]) + given[1:] + name
			caught := strings.Replace(element, flowAt, flowAt+`<faultConnector><targetReference>Log</targetReference></faultConnector>`, 1)
			cases = append(cases,
				flowValueCase{name: name + "Fails", first: "Act", body: act + element, apex: `insert new Rb__c(Name='x', MODE);`, want: []string{"Act.out", why}},
				// The fault path of the element tells the same, and nothing is changed.
				flowValueCase{name: name + "Keeps", first: "Act", body: act + caught + log, apex: `insert new Rb__c(Name='x', MODE); System.assertEquals('ax by c', notes()); String fault = [SELECT Text__c FROM Rg__c WHERE Name = 'log'].Text__c; System.assert(fault.contains('Act.out') && fault.contains('` + why + `'), fault);`})
		}
	}
	// An empty output, and a variable that the failed action was to fill, are empty values.
	cases = append(cases, flowValueCase{name: "EmptyField", first: "Act", body: flowReviewAction("RvThrow", `<stringValue>empty</stringValue>`, "") + elements["Delete"],
		apex: `insert new Rb__c(Name='x', MODE); System.assertEquals('ax by', notes());`})
	cases = append(cases, flowValueCase{name: "ToAVariable", first: "Act",
		body: flowReviewAction("RvThrow", `<stringValue>throw</stringValue>`, "got") + flowValueDelete("Do", flowValueFilter("Note__c", "EqualTo", flowValueOf("got"))) + flowValueVariable("got", "String", false, ""),
		apex: `insert new Rb__c(Name='x', MODE); System.assertEquals('ax by', notes());`})
	checkFlowReviewCases(t, cases)
}

// flowReviewAction is the element Act. It goes on with Do, also after an error. Its output
// goes into the named variable, or is stored automatically.
func flowReviewAction(class, given, variable string) string {
	output := `<storeOutputAutomatically>true</storeOutputAutomatically>`
	if variable != "" {
		output = `<outputParameters><assignToReference>` + variable + `</assignToReference><name>out</name></outputParameters>`
	}
	return `<actionCalls><name>Act</name><label>Act</label>` + flowAt + `<actionName>` + class + `</actionName><actionType>apex</actionType>` + flowValueNext("Do") + `<faultConnector><targetReference>Do</targetReference></faultConnector><flowTransactionModel>CurrentTransaction</flowTransactionModel><inputParameters><name>x</name><value>` + given + `</value></inputParameters><nameSegment>` + class + `</nameSegment>` + output + `</actionCalls>`
}

// flowReviewFiles is the project of these cases without their flows.
func flowReviewFiles() map[string]string {
	files := unreadFilterFiles()
	files[summaryRoot+"objects/Rt__c/Rt__c.object-meta.xml"] = strings.ReplaceAll(files[summaryRoot+"objects/Rb__c/Rb__c.object-meta.xml"], "Rb__c", "Rt__c")
	text := `<length>80</length><type>Text</type>`
	for _, field := range [][2]string{{"Rt__c", "Code__c"}, {"Rt__c", "Note__c"}, {"Rp__c", "Code__c"}, {"Rb__c", "Mine__c"}, {"Rb__c", "Other__c"}, {"Rb__c", "Status__c"}} {
		summaryField(files, field[0], field[1], text)
	}
	summaryField(files, "Rb__c", "Due__c", `<type>Date</type>`)
	for _, name := range []string{"Size__c", "Zero__c"} {
		summaryField(files, "Rb__c", name, `<precision>8</precision><scale>0</scale><type>Number</type>`)
	}
	files[summaryRoot+"flows/ChildLog.flow-meta.xml"] = flowValueChild("ChildLog", "Do", `<recordCreates><name>Do</name><label>Do</label>`+flowAt+flowValueInput("Name", `<stringValue>log</stringValue>`)+flowValueInput("Text__c", flowValueOf("key"))+`<object>Rg__c</object></recordCreates>`+flowValueVariable("key", "String", true, ""))
	files[summaryRoot+"flows/ChildList.flow-meta.xml"] = flowValueChild("ChildList", "Do", `<recordCreates><name>Do</name><label>Do</label>`+flowAt+flowValueInput("Name", `<stringValue>log</stringValue>`)+`<object>Rg__c</object></recordCreates>`+strings.Replace(flowValueVariable("keys", "String", true, ""), "<isCollection>false", "<isCollection>true", 1))
	saveRepairSource(files, "triggers/RgCode.trigger", "ApexTrigger", `trigger RgCode on Rg__c (after insert) { List<Rp__c> old = [SELECT Id FROM Rp__c WHERE Code__c = 'old']; for (Rp__c p : old) p.Code__c = 'new'; update old; }`)
	saveRepairSource(files, "classes/RvThrow.cls", "ApexClass", `public class RvThrow {
    public class Res { @InvocableVariable public String out; }
    @InvocableMethod public static List<Res> go(List<String> x) { if (x[0] == 'none') return new List<Res>{ null }; if (x[0] == 'empty') return new List<Res>{ new Res() }; throw new IllegalArgumentException('no'); }
}`)
	saveRepairSource(files, "classes/RvLoop.cls", "ApexClass", `public class RvLoop {
    public class Res { @InvocableVariable public String out; @InvocableVariable public List<String> many; public List<Object> all = new List<Object>(); }
    @InvocableMethod public static List<Res> go(List<String> x) { List<Res> made = new List<Res>(); for (String s : x) { Res r = new Res(); r.out = s; r.many = new List<String>{ s, 'b' }; if (s == 'list') r.all.add(r.all); else r.all.add(r); made.add(r); } return made; }
}`)
	return files
}

// checkFlowReviewCases runs each case as one test method after the insert of an Rb__c, in
// both tiers, with Apex and flows of 62.0 and 50.0.
func checkFlowReviewCases(t *testing.T, cases []flowValueCase) {
	t.Helper()
	files := flowReviewFiles()
	methods, want := "", map[string][]string{}
	for _, c := range cases {
		orderedFlow(files, "F"+c.name, "Rb__c", "RecordAfterSave", c.first, c.body, 1)
		path := summaryRoot + "flows/F" + c.name + ".flow-meta.xml"
		files[path] = strings.Replace(files[path], `<object>Rb__c</object><recordTriggerType>`, flowValueFilter("Mode__c", "EqualTo", `<stringValue>`+c.name+`</stringValue>`)+`<object>Rb__c</object><recordTriggerType>`, 1)
		methods += "    @IsTest static void " + c.name + "() { rows(); " + strings.ReplaceAll(c.apex, "MODE", "Mode__c='"+c.name+"'") + " }\n"
		want[c.name] = c.want
	}
	saveRepairSource(files, "classes/RpTest.cls", "ApexClass", `@IsTest private class RpTest {
    static void rows() { insert new List<Rp__c>{ new Rp__c(Name='a', Note__c='x'), new Rp__c(Name='b', Note__c='y'), new Rp__c(Name='c') }; }
    static String notes() { List<String> all = new List<String>(); for (Rp__c r : [SELECT Name, Note__c FROM Rp__c ORDER BY Name]) all.add(r.Name + (r.Note__c == null ? '' : r.Note__c)); return String.join(all, ' '); }
    static String marked() { List<String> all = new List<String>(); for (Rp__c r : [SELECT Name FROM Rp__c WHERE Note__c = 'new' ORDER BY Name]) all.add(r.Name); return String.join(all, ''); }
`+methods+`}`)
	inBothTiers(t, func(t *testing.T) {
		for _, api := range []string{"62.0", "50.0"} {
			t.Run(api, func(t *testing.T) {
				saved := make(map[string]string, len(files))
				for path, text := range files {
					saved[path] = strings.Replace(text, "<apiVersion>62.0<", "<apiVersion>"+api+"<", 1)
				}
				seen := 0
				for _, suite := range Run(newConformanceProjectCache(t).index(t, "62.0", saved), Options{NoDiskCache: true}).Suites {
					for _, result := range suite.Cases {
						seen++
						text := ""
						if result.Problem != nil {
							text = result.Problem.Message
						}
						parts := want[result.MethodName]
						if len(parts) == 0 && text != "" {
							t.Errorf("%s: %q", result.MethodName, text)
						}
						for _, part := range parts {
							if !strings.Contains(text, part) {
								t.Errorf("%s: %q, want %q in it", result.MethodName, text, part)
							}
						}
					}
				}
				if seen != len(cases) {
					t.Errorf("%d cases of %d", seen, len(cases))
				}
			})
		}
	})
}
