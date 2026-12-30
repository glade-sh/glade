package apextest

import (
	"fmt"
	"strings"
	"testing"
)

// The ways by which an empty value of an element that Glade passes over reaches a filter,
// beside those of TestPassedOverElementLeavesNoEmptyFilter: the automatic output of the
// element, a second subflow call into the same variable, a formula, a text template and a
// field of a record variable. The element fails and changes nothing. A value that is empty
// in Salesforce too is used as it is. Uncaptured, as there.
func TestPassedOverAutomaticOutputLeavesNoEmptyFilter(t *testing.T) {
	files := unreadFilterFiles()
	const head = `<apiVersion>62.0</apiVersion><processType>AutoLaunchedFlow</processType><status>Active</status>`
	const automatic = `<storeOutputAutomatically>true</storeOutputAutomatically>`
	to := func(name string) string {
		if name == "" {
			return ""
		}
		return `<connector><targetReference>` + name + `</targetReference></connector>`
	}
	ref := func(name string) string { return `<elementReference>` + name + `</elementReference>` }
	str := func(text string) string { return `<stringValue>` + text + `</stringValue>` }
	external := func(target, next string) string {
		output := automatic
		if target != "" {
			output = `<outputParameters><assignToReference>` + target + `</assignToReference><name>name</name></outputParameters>`
		}
		return `<actionCalls><name>First</name><label>First</label>` + flowAt + `<actionName>Keeper.names</actionName><actionType>externalService</actionType>` + to(next) + output + `</actionCalls>`
	}
	assign := func(name, target, operator, value, next string) string {
		return `<assignments><name>` + name + `</name><label>` + name + `</label>` + flowAt + `<assignmentItems><assignToReference>` + target + `</assignToReference><operator>` + operator + `</operator><value>` + value + `</value></assignmentItems>` + to(next) + `</assignments>`
	}
	call := func(name, flow, input, target, next string) string {
		if input != "" {
			input = `<inputAssignments><name>given</name><value>` + ref(input) + `</value></inputAssignments>`
		}
		output := automatic
		if target != "" {
			output = `<outputAssignments><assignToReference>` + target + `</assignToReference><name>names</name></outputAssignments>`
		}
		return `<subflows><name>` + name + `</name><label>` + name + `</label>` + flowAt + to(next) + `<flowName>` + flow + `</flowName>` + input + output + `</subflows>`
	}
	get := func(value, next string) string {
		return `<recordLookups><name>Find</name><label>Find</label>` + flowAt + to(next) + `<filterLogic>and</filterLogic><filters><field>Note__c</field><operator>EqualTo</operator><value>` + value + `</value></filters><getFirstRecordOnly>true</getFirstRecordOnly><object>Rp__c</object>` + automatic + `</recordLookups>`
	}
	variable := func(name, form string) string {
		return `<variables><name>` + name + `</name>` + form + `<isInput>true</isInput><isOutput>true</isOutput></variables>`
	}
	const texts, text = `<dataType>String</dataType><isCollection>true</isCollection>`, `<dataType>String</dataType><isCollection>false</isCollection>`
	tell := `<recordCreates><name>Tell</name><label>Tell</label>` + flowAt + `<inputAssignments><field>Name</field><value>` + str("fault") + `</value></inputAssignments><inputAssignments><field>Text__c</field><value>` + ref("$Flow.FaultMessage") + `</value></inputAssignments><object>Rg__c</object></recordCreates>`
	subflow := func(name, first, body string) {
		start := ""
		if first != "" {
			start = `<start>` + flowAt + to(first) + `</start>`
		}
		files[summaryRoot+"flows/"+name+".flow-meta.xml"] = `<Flow` + summaryNS + head + `<label>` + name + `</label>` + start + body + `</Flow>`
	}
	// The order of the elements of Unordered is not known, so a caller gets nothing of it.
	subflow("Unordered", "", assign("Fill", "names", "Add", str("x"), "Log")+strings.Replace(strings.ReplaceAll(tell, "Tell", "Log"), ref("$Flow.FaultMessage"), str("log"), 1)+variable("names", texts))
	subflow("Good", "Fill", assign("Fill", "names", "Add", str("x"), "")+variable("names", texts))
	subflow("Lacks", "First", external("one", "Copy")+assign("Copy", "names", "Add", str("x"), "")+variable("names", texts)+variable("one", text)+variable("free", text))
	inner := func(op, value string) string {
		return `<recordDeletes><name>Inner</name><label>Inner</label>` + flowAt + `<faultConnector><targetReference>Tell</targetReference></faultConnector><filterLogic>and</filterLogic><filters><field>Note__c</field><operator>` + op + `</operator><value>` + ref(value) + `</value></filters><object>Rp__c</object></recordDeletes>` + tell
	}
	subflow("WithinList", "Inner", inner("NotIn", "given")+variable("given", texts))
	subflow("WithinText", "Inner", inner("NotEqualTo", "given")+variable("given", text))
	twice := func(first, second string) string {
		return `<decisions><name>Which</name><label>Which</label>` + flowAt + `<defaultConnector><targetReference>Other</targetReference></defaultConnector><defaultConnectorLabel>No</defaultConnectorLabel><rules><name>Yes</name><conditionLogic>and</conditionLogic><conditions><leftValueReference>$Record.Name</leftValueReference><operator>EqualTo</operator><rightValue>` + str("x") + `</rightValue></conditions><connector><targetReference>First</targetReference></connector><label>Yes</label></rules></decisions>` +
			call("First", first, "", "keep", "Do") + call("Other", second, "", "keep", "Do")
	}
	resource := func(tag, name, inside string) string {
		return `<` + tag + `><name>` + name + `</name>` + inside + `</` + tag + `>`
	}
	formula := func(name, expression string) string {
		return resource("formulas", name, `<dataType>String</dataType><expression>`+expression+`</expression>`)
	}
	record := variable("rec", `<dataType>SObject</dataType><isCollection>false</isCollection><objectType>Rp__c</objectType>`)
	body := ""
	for _, c := range []struct{ name, op, value, first, more string }{
		{"Direct", "NotEqualTo", "First.name", "First", external("", "Do")},
		{"DirectList", "NotIn", "First.names", "First", external("", "Do")},
		{"Subflow", "NotIn", "First.names", "First", call("First", "Unordered", "", "", "Do")},
		{"SubflowPart", "NotEqualTo", "Next.one", "Next", call("Next", "Lacks", "", "", "Do")},
		{"Lookup", "NotEqualTo", "Find.Note__c", "First", external("one", "Find") + get(ref("one"), "Do")},
		{"Twice", "NotIn", "keep", "Which", twice("Unordered", "Good")},
		{"Formula", "NotEqualTo", "F", "First", external("one", "Do") + formula("F", "{!one}")},
		{"Nested", "NotEqualTo", "F", "First", external("one", "Do") + formula("F", "TRIM({!G})") + formula("G", "{!one}")},
		{"Joined", "NotEqualTo", "F", "First", external("one", "Do") + formula("F", "{!one} &amp; &quot;q&quot;")},
		{"FormulaOutput", "NotEqualTo", "F", "First", external("", "Do") + formula("F", "{!First.name}")},
		{"Template", "NotEqualTo", "T", "First", external("one", "Do") + resource("textTemplates", "T", `<isViewedAsPlainText>true</isViewedAsPlainText><text>{!one}</text>`)},
		{"Field", "NotEqualTo", "rec.Note__c", "First", external("one", "Copy") + assign("Copy", "rec.Note__c", "Assign", ref("one"), "Do") + record},
	} {
		calls := ""
		for _, kind := range []string{"Delete", "Update", "Get"} {
			passedOverFlow(files, c.name+kind, kind, c.op, c.value, c.first, c.more)
			calls += fmt.Sprintf("refused('%s'); ", c.name+kind)
		}
		body += "    @IsTest static void p" + c.name + "() { " + calls + "}\n"
	}
	// An element of a subflow gets the empty output of its caller.
	for _, c := range [][3]string{
		{"WithinList", "First.names", external("", "Next")}, {"WithinText", "First.name", external("", "Next")},
		{"WithinText", "F", external("one", "Next") + formula("F", "{!one}")},
	} {
		mode := c[0] + strings.ReplaceAll(c[1], ".", "")
		passedOverFlow(files, mode, "Delete", "EqualTo", "$Record.Name", "First", c[2]+call("Next", c[0], c[1], "", ""))
		body += "    @IsTest static void p" + mode + "() { refused('" + mode + "'); }\n"
	}
	// Really empty, or filled by an element that runs.
	for _, c := range []struct{ name, op, value, first, more, left string }{
		{"Found", "NotEqualTo", "Find.Note__c", "Find", get(str("nothing"), "Do"), "c"},
		{"Other", "NotEqualTo", "rec.Name", "First", external("one", "Copy") + assign("Copy", "rec.Note__c", "Assign", ref("one"), "Do") + record, "c"},
		{"Free", "NotEqualTo", "F", "First", external("one", "Do") + formula("F", "{!none}"), "c"},
		{"Given", "NotEqualTo", "F", "First", external("one", "Fill") + assign("Fill", "one", "Assign", str("x"), "Do") + formula("F", "{!one}"), "ax"},
		{"Runs", "NotIn", "keep", "Which", twice("Good", "Unordered"), "ax"},
		{"Equal", "EqualTo", "F", "First", external("one", "Do") + formula("F", "{!one}"), "ax by"},
	} {
		passedOverFlow(files, c.name, "Delete", c.op, c.value, c.first, c.more)
		body += fmt.Sprintf("    @IsTest static void c%s() { String left = save('%s'); System.assertEquals('%s', left, '' + fault); System.assertEquals(null, fault); }\n", c.name, c.name, c.left)
	}
	saveRepairSource(files, "classes/RpTest.cls", "ApexClass", `@IsTest private class RpTest {
    static String fault;
    static String save(String mode) {
        Savepoint p = Database.setSavepoint(); insert new List<Rp__c>{ new Rp__c(Name='a', Note__c='x'), new Rp__c(Name='b', Note__c='y'), new Rp__c(Name='c') };
        insert new Rb__c(Name='x', Mode__c=mode); List<String> left = new List<String>(); fault = null;
        for (Rp__c r : [SELECT Name, Note__c FROM Rp__c ORDER BY Name]) left.add(r.Name + (r.Note__c == null ? '' : r.Note__c));
        for (Rg__c l : [SELECT Name, Text__c FROM Rg__c]) fault = l.Text__c; Database.rollback(p); return String.join(left, ' ');
    }
    static void refused(String mode) {
        System.assertEquals('ax by c', save(mode), mode + ' ' + fault);
        System.assert(fault != null && fault.contains('Glade does not run First') && fault.contains(', which fills '), mode + ' ' + fault);
    }
`+body+`}`)
	checkSummaryCases(t, files, 21)
}
