package apextest

import (
	"strings"
	"testing"
)

// One reader gives every element of a flow its values: what the interview holds is read,
// what nothing has set is empty, and what Glade cannot read fails where it is used.
// Up to 0.5.5 a formula field, the last modifier and the owner of $Record were written as
// empty, and a variable of a type other than text that nothing had set failed. Each value
// stands beside a control: the same value that Apex reads, or a record that must stay.
//
// NATIVE flow-filter-operators ANSWERS.md, null or empty value, istest 50.0 62.0 67.0 68.0:
// Equal To finds the records whose field is empty, in Get, Update and Delete Records.
func TestFlowsWriteAndCompareTheValuesTheyHold(t *testing.T) {
	inBothTiers(t, func(t *testing.T) {
		for _, api := range []string{"62.0", "50.0"} {
			t.Run(api, func(t *testing.T) {
				t.Run("written", func(t *testing.T) { checkFlowValueCases(t, api, flowWrittenValueCases()) })
				t.Run("never set", func(t *testing.T) { checkFlowValueCases(t, api, flowNeverSetCases()) })
				t.Run("empty", func(t *testing.T) { checkFlowValueCases(t, api, flowEmptyDeleteCases()) })
				t.Run("unread", func(t *testing.T) { checkFlowValueCases(t, api, flowUnreadMarkCases()) })
			})
		}
	})
}

// flowValueCase is one flow that starts when an Rb__c with its name in Mode__c is stored,
// and the Apex that saves that record. The flow of the moment "Apex" is started by START.
// want holds parts of the error, or nothing.
type flowValueCase struct {
	name, moment, first, body, apex string
	want                            []string
}

const flowValueSecondUser = `[SELECT Id FROM User WHERE LastName = 'Second'].Id`

func checkFlowValueCases(t *testing.T, api string, cases []flowValueCase) {
	t.Helper()
	files := unreadFilterFiles()
	for _, object := range []string{"Rb__c", "Rp__c"} {
		summaryField(files, object, "Who__c", `<deleteConstraint>SetNull</deleteConstraint><referenceTo>User</referenceTo><relationshipLabel>`+object[:2]+`</relationshipLabel><relationshipName>`+object[:2]+`</relationshipName><type>Lookup</type>`)
		summaryField(files, object, "Size__c", `<precision>8</precision><scale>1</scale><type>Number</type>`)
	}
	summaryField(files, "Rb__c", "Calc__c", `<formula>Size__c * 2</formula><precision>8</precision><scale>1</scale><type>Number</type>`)
	summaryField(files, "Rb__c", "Mine__c", `<length>80</length><type>Text</type>`)
	summaryField(files, "Rp__c", "Day__c", `<type>Date</type>`)
	summaryField(files, "Rp__c", "At__c", `<type>DateTime</type>`)
	for kind, field := range map[string]string{"Number": "Size__c", "Date": "Day__c", "DateTime": "At__c"} {
		files[summaryRoot+"flows/Child"+kind+".flow-meta.xml"] = flowValueChild("Child"+kind, "Do", flowValueUpdate("Do", "", flowValueFilter("Name", "EqualTo", `<stringValue>a</stringValue>`), field, flowValueOf("key"))+flowValueVariable("key", kind, true, ""))
	}
	files[summaryRoot+"flows/ChildLog.flow-meta.xml"] = flowValueChild("ChildLog", "Do", `<recordCreates><name>Do</name><label>Do</label>`+flowAt+`<inputAssignments><field>Name</field><value><stringValue>log</stringValue></value></inputAssignments><inputAssignments><field>Text__c</field><value>`+flowValueOf("key")+`</value></inputAssignments><object>Rg__c</object></recordCreates>`+flowValueVariable("key", "String", true, ""))
	methods, want := "", map[string][]string{}
	for _, c := range cases {
		moment := c.moment
		if moment == "" {
			moment = "RecordAfterSave"
		}
		path := summaryRoot + "flows/F" + c.name + ".flow-meta.xml"
		if moment == "Apex" {
			files[path] = flowValueChild("F"+c.name, c.first, c.body)
		} else {
			orderedFlow(files, "F"+c.name, "Rb__c", moment, c.first, c.body, 1)
		}
		files[path] = strings.Replace(files[path], `<recordTriggerType></recordTriggerType>`, `<recordTriggerType>Create</recordTriggerType>`, 1)
		files[path] = strings.Replace(files[path], `<object>Rb__c</object><recordTriggerType>`, flowValueFilter("Mode__c", "EqualTo", `<stringValue>`+c.name+`</stringValue>`)+`<object>Rb__c</object><recordTriggerType>`, 1)
		apex := strings.NewReplacer("MODE", "Mode__c='"+c.name+"'", "START;", "Flow.Interview.createInterview('F"+c.name+"', new Map<String, Object>()).start();").Replace(c.apex)
		methods += "    @IsTest static void " + c.name + "() { rows(); " + apex + " }\n"
		want[c.name] = c.want
	}
	for path, text := range files {
		if strings.Contains(path, "/flows/") {
			files[path] = strings.Replace(text, "<apiVersion>62.0<", "<apiVersion>"+api+"<", 1)
		}
	}
	// a, b and c differ in each field, and c has none of them.
	saveRepairSource(files, "classes/RpTest.cls", "ApexClass", `@IsTest private class RpTest {
    @TestSetup static void users() { insert new User(LastName='Second', Alias='second', Email='second@example.com', Username='second@example.com.flowvalue', ProfileId=UserInfo.getProfileId(), TimeZoneSidKey='GMT', LocaleSidKey='en_US', EmailEncodingKey='UTF-8', LanguageLocaleKey='en_US'); }
    static void rows() {
        Id other = `+flowValueSecondUser+`; Datetime at = Datetime.newInstanceGmt(2020, 1, 2, 3, 4, 5);
        insert new List<Rp__c>{ new Rp__c(Name='a', Note__c='x', Size__c=5, Day__c=at.dateGmt(), At__c=at, Who__c=other), new Rp__c(Name='b', Note__c='y', Size__c=6, Day__c=at.dateGmt() + 1, At__c=at.addHours(1), Who__c=other), new Rp__c(Name='c') };
    }
    static String names() { List<String> all = new List<String>(); for (Rp__c r : [SELECT Name FROM Rp__c ORDER BY Name]) all.add(r.Name); return String.join(all, ''); }
    static String marked() { List<String> all = new List<String>(); for (Rp__c r : [SELECT Name FROM Rp__c WHERE Note__c = 'new' ORDER BY Name]) all.add(r.Name); return String.join(all, ''); }
    static Rp__c row(String name) { return [SELECT Size__c, Day__c, At__c, Who__c, Note__c FROM Rp__c WHERE Name = :name]; }
`+methods+`}`)
	meta := summaryRoot + "classes/RpTest.cls-meta.xml"
	files[meta] = strings.Replace(files[meta], "62.0", api, 1)
	seen := 0
	for _, suite := range Run(newConformanceProjectCache(t).index(t, "62.0", files), Options{NoDiskCache: true}).Suites {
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
}

// What a flow writes into another record, straight and through a variable, and the owner
// of a new record before it is stored.
func flowWrittenValueCases() []flowValueCase {
	a := flowValueFilter("Name", "EqualTo", `<stringValue>a</stringValue>`)
	through := func(kind, source, field string) string {
		return flowValueAssign("Set", "Do", "copy", source) + flowValueUpdate("Do", "", a, field, flowValueOf("copy")) + flowValueVariable("copy", kind, false, "")
	}
	calc := `Rb__c r = new Rb__c(Name='x', MODE, Size__c=4); insert r; System.assertEquals([SELECT Calc__c FROM Rb__c].Calc__c, row('a').Size__c); System.assertEquals(8, row('a').Size__c); System.assertEquals(6, row('b').Size__c);`
	who := `insert new Rb__c(Name='x', MODE); System.assertEquals(UserInfo.getUserId(), row('a').Who__c); System.assertEquals(` + flowValueSecondUser + `, row('b').Who__c);`
	return []flowValueCase{
		{name: "Formula", first: "Do", body: flowValueUpdate("Do", "", a, "Size__c", flowValueOf("$Record.Calc__c")), apex: calc},
		{name: "Modifier", first: "Do", body: flowValueUpdate("Do", "", a, "Who__c", flowValueOf("$Record.LastModifiedById")), apex: who},
		{name: "FormulaCopy", first: "Set", body: through("Number", "$Record.Calc__c", "Size__c"), apex: calc},
		{name: "ModifierCopy", first: "Set", body: through("String", "$Record.LastModifiedById", "Who__c"), apex: who},
		{name: "NewOwner", moment: "RecordBeforeSave", first: "Do", body: `<recordUpdates><name>Do</name><label>Do</label>` + flowAt + flowValueInput("Who__c", flowValueOf("$Record.OwnerId")) + `<inputReference>$Record</inputReference></recordUpdates>`,
			apex: `insert new Rb__c(Name='x', MODE, Who__c=` + flowValueSecondUser + `); Rb__c r = [SELECT OwnerId, Who__c FROM Rb__c]; System.assertEquals(r.OwnerId, r.Who__c); System.assertEquals(UserInfo.getUserId(), r.Who__c);`},
	}
}

// A number, a date and a time without a default that nothing has set are empty.
func flowNeverSetCases() []flowValueCase {
	var cases []flowValueCase
	for kind, field := range map[string]string{"Number": "Size__c", "Date": "Day__c", "DateTime": "At__c"} {
		none, equal := flowValueVariable("none", kind, false, ""), flowValueFilter(field, "EqualTo", flowValueOf("none"))
		emptied := `insert new Rb__c(Name='x', MODE); System.assertEquals(null, row('a').` + field + `); System.assertNotEquals(null, row('b').` + field + `);`
		cases = append(cases,
			flowValueCase{name: kind + "Written", first: "Do", body: flowValueUpdate("Do", "", flowValueFilter("Name", "EqualTo", `<stringValue>a</stringValue>`), field, flowValueOf("none")) + none, apex: emptied},
			flowValueCase{name: kind + "Handed", first: "Do", body: flowValueSubflow("Do", "Child"+kind, "none") + none, apex: emptied},
			flowValueCase{name: kind + "Update", first: "Do", body: flowValueUpdate("Do", "", equal, "Note__c", `<stringValue>new</stringValue>`) + none, apex: `insert new Rb__c(Name='x', MODE); System.assertEquals('c', marked());`},
			flowValueCase{name: kind + "Delete", first: "Do", body: flowValueDelete("Do", equal) + none, apex: `insert new Rb__c(Name='x', MODE); System.assertEquals('ab', names());`},
			flowValueCase{name: kind + "Get", first: "Do", body: `<recordLookups><name>Do</name><label>Do</label>` + flowAt + `<connector><targetReference>Drop</targetReference></connector>` + equal + `<getFirstRecordOnly>false</getFirstRecordOnly><object>Rp__c</object><storeOutputAutomatically>true</storeOutputAutomatically></recordLookups><recordDeletes><name>Drop</name><label>Drop</label>` + flowAt + `<inputReference>Do</inputReference></recordDeletes>` + none, apex: `insert new Rb__c(Name='x', MODE); System.assertEquals('ab', names());`})
	}
	return cases
}

// Delete Records finds the records whose field is empty by a value that is empty, and no
// other. The control has a value and finds its own record.
func flowEmptyDeleteCases() []flowValueCase {
	drop := func(source string) string {
		return flowValueDelete("Do", flowValueFilter("Note__c", "EqualTo", flowValueOf(source)))
	}
	get := `<recordLookups><name>Got</name><label>Got</label>` + flowAt + `<assignNullValuesIfNoRecordsFound>true</assignNullValuesIfNoRecordsFound><connector><targetReference>Do</targetReference></connector>` + flowValueFilter("Name", "EqualTo", flowValueOf("$Record.Name")) + `<getFirstRecordOnly>true</getFirstRecordOnly><object>Rp__c</object><storeOutputAutomatically>true</storeOutputAutomatically></recordLookups>`
	set := flowValueAssign("Set", "Do", "copy", "$Record.Mine__c") + drop("copy") + flowValueVariable("copy", "String", false, "")
	return []flowValueCase{
		{name: "EmptyCopy", first: "Set", body: set, apex: `insert new Rb__c(Name='x', MODE); System.assertEquals('ab', names());`},
		{name: "FilledCopy", first: "Set", body: set, apex: `insert new Rb__c(Name='x', MODE, Mine__c='y'); System.assertEquals('ac', names());`},
		{name: "NoFault", first: "Do", body: drop("$Flow.FaultMessage"), apex: `insert new Rb__c(Name='x', MODE); System.assertEquals('ab', names());`},
		{name: "GotNothing", first: "Got", body: get + drop("Got.Note__c"), apex: `insert new Rb__c(Name='x', MODE); System.assertEquals('ab', names());`},
		{name: "GotOne", first: "Got", body: get + drop("Got.Note__c"), apex: `insert new Rb__c(Name='b', MODE); System.assertEquals('ac', names());`},
	}
}

// A default that Glade cannot read fails under its own name. A flow that a save starts
// refuses the copy of it. A flow that Apex starts carries it along and fails where it is
// used: up to 0.5.5 it held a null there and went on. Any value that follows ends it, also
// an empty one.
func flowUnreadMarkCases() []flowValueCase {
	first := flowValueVariable("first", "String", false, `<value>`+flowValueOf("$Setup.Conf__c.Text__c")+`</value>`)
	texts := flowValueVariable("key", "String", false, "") + flowValueVariable("key2", "String", false, "")
	drop := flowValueDelete("Do", flowValueFilter("Note__c", "Contains", flowValueOf("key2")))
	copies := func(next string) string {
		return flowValueAssign("Set", "Again", "key", "first") + flowValueAssign("Again", next, "key2", "key") + first + texts
	}
	label := []string{"$Setup.Conf__c.Text__c (the default of first), which Glade cannot read"}
	log := func(source string) string {
		return `<recordCreates><name>Log</name><label>Log</label>` + flowAt + flowValueInput("Name", `<stringValue>log</stringValue>`) + flowValueInput("Text__c", flowValueOf(source)) + `<object>Rg__c</object></recordCreates>`
	}
	value := flowValueText("word", "y")
	return []flowValueCase{
		{name: "MarkFails", first: "Set", body: copies("Do") + drop,
			apex: `insert new Rb__c(Name='x', MODE);`, want: append([]string{"Assignment element Set of flow FMarkFails"}, label...)},
		{name: "StartedFails", moment: "Apex", first: "Set", body: copies("Do") + drop,
			apex: `START;`, want: append([]string{"Delete Records element Do of flow FStartedFails"}, label...)},
		// The fault path tells the error, and nothing is deleted.
		{name: "StartedKeeps", moment: "Apex", first: "Set", body: copies("Do") + strings.Replace(drop, flowAt, flowAt+`<faultConnector><targetReference>Log</targetReference></faultConnector>`, 1) + log("$Flow.FaultMessage"),
			apex: `START; System.assertEquals('abc', names()); String fault = [SELECT Text__c FROM Rg__c WHERE Name = 'log'].Text__c; System.assert(fault.contains('$Setup.Conf__c.Text__c (the default of first), which Glade cannot read'), fault);`},
		{name: "StartedReplaced", moment: "Apex", first: "Set", body: copies("Then") + flowValueAssign("Then", "Do", "key2", "word") + drop + value,
			apex: `START; System.assertEquals('ac', names());`},
		// Create Records takes the value for empty (docs/KNOWN-ISSUES.md, Flow queries).
		{name: "StartedCreates", moment: "Apex", first: "Set", body: copies("Log") + log("key2"),
			apex: `START; System.assertEquals(null, [SELECT Text__c FROM Rg__c WHERE Name = 'log'].Text__c);`},
		{name: "Handed", first: "Do", body: flowValueSubflow("Do", "ChildLog", "first") + first,
			apex: `insert new Rb__c(Name='x', MODE);`, want: append([]string{"Subflow element Do of flow FHanded"}, label...)},
		{name: "HandedValue", first: "Do", body: flowValueSubflow("Do", "ChildLog", "$Record.Name") + first,
			apex: `insert new Rb__c(Name='x', MODE); System.assertEquals('x', [SELECT Text__c FROM Rg__c].Text__c);`},
		{name: "Cleared", first: "Get", body: `<recordLookups><name>Get</name><label>Get</label>` + flowAt + `<assignNullValuesIfNoRecordsFound>true</assignNullValuesIfNoRecordsFound><connector><targetReference>Do</targetReference></connector>` + flowValueFilter("Name", "EqualTo", `<stringValue>nobody</stringValue>`) + `<object>Rp__c</object><outputAssignments><assignToReference>first</assignToReference><field>Note__c</field></outputAssignments></recordLookups>` +
			flowValueUpdate("Do", "", flowValueFilter("Note__c", "EqualTo", flowValueOf("first")), "Note__c", `<stringValue>new</stringValue>`) + first,
			apex: `insert new Rb__c(Name='x', MODE); System.assertEquals('c', marked()); System.assertEquals('x', row('a').Note__c);`},
	}
}

func flowValueText(name, text string) string {
	return `<constants><name>` + name + `</name><dataType>String</dataType><value><stringValue>` + text + `</stringValue></value></constants>`
}

func flowValueOf(reference string) string {
	return `<elementReference>` + reference + `</elementReference>`
}

func flowValueFilter(field, op, value string) string {
	return `<filterLogic>and</filterLogic><filters><field>` + field + `</field><operator>` + op + `</operator><value>` + value + `</value></filters>`
}

func flowValueInput(field, value string) string {
	return `<inputAssignments><field>` + field + `</field><value>` + value + `</value></inputAssignments>`
}

func flowValueNext(next string) string {
	if next == "" {
		return ""
	}
	return `<connector><targetReference>` + next + `</targetReference></connector>`
}

func flowValueUpdate(name, next, filter, field, value string) string {
	return `<recordUpdates><name>` + name + `</name><label>` + name + `</label>` + flowAt + flowValueNext(next) + filter + flowValueInput(field, value) + `<object>Rp__c</object></recordUpdates>`
}

func flowValueDelete(name, filter string) string {
	return `<recordDeletes><name>` + name + `</name><label>` + name + `</label>` + flowAt + filter + `<object>Rp__c</object></recordDeletes>`
}

func flowValueAssign(name, next, target, source string) string {
	return `<assignments><name>` + name + `</name><label>` + name + `</label>` + flowAt + `<assignmentItems><assignToReference>` + target + `</assignToReference><operator>Assign</operator><value>` + flowValueOf(source) + `</value></assignmentItems>` + flowValueNext(next) + `</assignments>`
}

func flowValueSubflow(name, flow, source string) string {
	return `<subflows><name>` + name + `</name><label>` + name + `</label>` + flowAt + `<flowName>` + flow + `</flowName><inputAssignments><name>key</name><value>` + flowValueOf(source) + `</value></inputAssignments></subflows>`
}

func flowValueVariable(name, kind string, input bool, value string) string {
	scale := ""
	if kind == "Number" {
		scale = `<scale>1</scale>`
	}
	return `<variables><name>` + name + `</name><dataType>` + kind + `</dataType><isCollection>false</isCollection><isInput>` + map[bool]string{true: "true", false: "false"}[input] + `</isInput><isOutput>false</isOutput>` + scale + value + `</variables>`
}

func flowValueChild(name, first, body string) string {
	return `<Flow` + summaryNS + `<apiVersion>62.0</apiVersion><label>` + name + `</label><processType>AutoLaunchedFlow</processType>` + body + `<start>` + flowAt + `<connector><targetReference>` + first + `</targetReference></connector></start><status>Active</status></Flow>`
}
