package apextest

import (
	"fmt"
	"strings"
	"testing"
)

// passedOverFlow adds a flow after the insert of an Rb__c with this Mode__c. Its element Do
// has one filter on Note__c, and a fault path that stores the error. first is the name of
// its first element, and more the elements before Do.
func passedOverFlow(files map[string]string, mode, kind, op, variable, first, more string) {
	unreadFilterFlow(files, mode, kind, "Note__c", op, `<elementReference>`+variable+`</elementReference>`)
	path := summaryRoot + "flows/F" + mode + ".flow-meta.xml"
	list := func(name, form string) string {
		return `<variables><name>` + name + `</name>` + form + `<isInput>false</isInput><isOutput>false</isOutput></variables>`
	}
	const text = `<dataType>String</dataType><isCollection>true</isCollection>`
	more += list("keep", text) + list("other", text) + list("one", `<dataType>String</dataType><isCollection>false</isCollection>`)
	files[path] = strings.Replace(strings.Replace(files[path], `<constants>`, more+`<constants>`, 1), `<connector><targetReference>Set</targetReference></connector><filterLogic>`, `<connector><targetReference>`+first+`</targetReference></connector><filterLogic>`, 1)
	if !strings.Contains(files[path], `<targetReference>`+first+`</targetReference>`) || !strings.Contains(files[path], `<name>keep</name>`) {
		panic("the flow of " + mode + " has not changed")
	}
}

// A variable that is empty only because Glade passed over the element that fills it does
// not make a filter find every record: Get, Update and Delete Records fail and change
// nothing. A variable that is empty in Salesforce too, or that another element has filled,
// is used as it is. Uncaptured: Salesforce runs the elements that Glade passes over.
func TestPassedOverElementLeavesNoEmptyFilter(t *testing.T) {
	files := unreadFilterFiles()
	const end = `<connector><targetReference>Do</targetReference></connector>`
	external := func(output, target, next string) string {
		return `<actionCalls><name>First</name><label>First</label>` + flowAt + `<actionName>Keeper.names</actionName><actionType>externalService</actionType><connector><targetReference>` + next + `</targetReference></connector><outputParameters><assignToReference>` + target + `</assignToReference><name>` + output + `</name></outputParameters></actionCalls>`
	}
	assign := func(name, target, operator, value, next string) string {
		return `<assignments><name>` + name + `</name><label>` + name + `</label>` + flowAt + `<assignmentItems><assignToReference>` + target + `</assignToReference><operator>` + operator + `</operator><value>` + value + `</value></assignmentItems><connector><targetReference>` + next + `</targetReference></connector></assignments>`
	}
	ref := func(name string) string { return `<elementReference>` + name + `</elementReference>` }
	call := func(name, flow, input, output, target string) string {
		if input != "" {
			input = `<inputAssignments><name>given</name><value>` + ref(input) + `</value></inputAssignments>`
		}
		return `<subflows><name>` + name + `</name><label>` + name + `</label>` + flowAt + end + `<flowName>` + flow + `</flowName>` + input + `<outputAssignments><assignToReference>` + target + `</assignToReference><name>` + output + `</name></outputAssignments></subflows>`
	}
	// The order of the elements of Unordered is not known, so a caller gets nothing of it.
	list := func(name string) string {
		return `<variables><name>` + name + `</name><dataType>String</dataType><isCollection>true</isCollection><isInput>true</isInput><isOutput>true</isOutput></variables>`
	}
	const head = `<apiVersion>62.0</apiVersion><processType>AutoLaunchedFlow</processType><status>Active</status>`
	files[summaryRoot+"flows/Unordered.flow-meta.xml"] = `<Flow` + summaryNS + head + `<label>Unordered</label>` + assign("Fill", "names", "Add", `<stringValue>x</stringValue>`, "Log") +
		`<recordCreates><name>Log</name><label>Log</label>` + flowAt + `<inputAssignments><field>Name</field><value><stringValue>log</stringValue></value></inputAssignments><object>Rg__c</object></recordCreates>` + list("names") + `</Flow>`
	files[summaryRoot+"flows/Passes.flow-meta.xml"] = `<Flow` + summaryNS + head + `<label>Passes</label><start>` + flowAt + `<connector><targetReference>Copy</targetReference></connector></start>` +
		strings.Replace(assign("Copy", "names", "Assign", ref("given"), "x"), `<connector><targetReference>x</targetReference></connector>`, "", 1) + list("given") + list("names") + `</Flow>`
	files[summaryRoot+"flows/Within.flow-meta.xml"] = `<Flow` + summaryNS + head + `<label>Within</label><start>` + flowAt + `<connector><targetReference>Copy</targetReference></connector></start>` +
		assign("Copy", "names", "Assign", ref("given"), "Inner") + `<recordDeletes><name>Inner</name><label>Inner</label>` + flowAt + `<faultConnector><targetReference>Tell</targetReference></faultConnector><filterLogic>and</filterLogic><filters><field>Note__c</field><operator>NotIn</operator><value>` + ref("names") + `</value></filters><object>Rp__c</object></recordDeletes><recordCreates><name>Tell</name><label>Tell</label>` + flowAt + `<inputAssignments><field>Name</field><value><stringValue>fault</stringValue></value></inputAssignments><inputAssignments><field>Text__c</field><value><elementReference>$Flow.FaultMessage</elementReference></value></inputAssignments><object>Rg__c</object></recordCreates>` + list("given") + list("names") + `</Flow>`
	loop := `<loops><name>Each</name><label>Each</label>` + flowAt + `<collectionReference>keep</collectionReference><iterationOrder>Asc</iterationOrder><nextValueConnector><targetReference>Take</targetReference></nextValueConnector><noMoreValuesConnector><targetReference>Do</targetReference></noMoreValuesConnector></loops>`
	body := ""
	for _, c := range []struct{ name, op, variable, first, more, passed string }{
		{"Action", "NotIn", "keep", "First", external("names", "keep", "Do"), "First"},
		{"Assignment", "NotIn", "keep", "First", assign("First", "keep", "Unite", `<stringValue>x</stringValue>`, "Do"), "First"},
		{"Subflow", "NotIn", "keep", "First", call("First", "Unordered", "", "names", "keep"), "First"},
		{"Loop", "NotIn", "other", "First", external("names", "keep", "Each") + loop + assign("Take", "other", "Add", ref("Each"), "Each"), "First"},
		{"Copy", "NotIn", "other", "First", external("names", "keep", "Copy") + assign("Copy", "other", "Assign", ref("keep"), "Do"), "First"},
		{"Through", "NotIn", "other", "First", external("names", "keep", "Next") + call("Next", "Passes", "keep", "names", "other"), "First"},
		{"Text", "NotEqualTo", "one", "First", external("name", "one", "Do"), "First"},
	} {
		calls := ""
		for _, kind := range []string{"Delete", "Update", "Get"} {
			passedOverFlow(files, c.name+kind, kind, c.op, c.variable, c.first, c.more)
			calls += fmt.Sprintf("refused('%s', '%s', '%s'); ", c.name+kind, c.variable, c.passed)
		}
		body += "    @IsTest static void p" + c.name + "() { " + calls + "}\n"
	}
	// The element of a subflow gets the empty collection of its caller.
	passedOverFlow(files, "Within", "Delete", "EqualTo", "$Record.Name", "First", external("names", "keep", "Next")+strings.Replace(call("Next", "Within", "keep", "names", "other"), end, "", 1))
	body += "    @IsTest static void pWithin() { System.assertEquals('ax by c', save('Within'), '' + fault); System.assert(fault != null && fault.contains('element Inner of flow Within filters by names (Glade does not run First'), '' + fault); }\n"
	// Really empty, and filled by an element that runs.
	calls := ""
	for _, c := range [][3]string{{"Delete", "", "ax"}, {"Update", "anew bnew cnew", "ax bnew cnew"}} {
		passedOverFlow(files, "Empty"+c[0], c[0], "NotIn", "keep", "Set", "")
		passedOverFlow(files, "Filled"+c[0], c[0], "NotIn", "keep", "First", external("names", "keep", "Add")+assign("Add", "keep", "Add", `<stringValue>x</stringValue>`, "Do"))
		calls += fmt.Sprintf("System.assertEquals('%s', save('Empty%s'), '' + fault); System.assertEquals('%s', save('Filled%s'), '' + fault); ", c[1], c[0], c[2], c[0])
	}
	body += "    @IsTest static void controls() { " + calls + "}\n"
	saveRepairSource(files, "classes/RpTest.cls", "ApexClass", `@IsTest private class RpTest {
    static String fault;
    static String save(String mode) {
        Savepoint p = Database.setSavepoint(); insert new List<Rp__c>{ new Rp__c(Name='a', Note__c='x'), new Rp__c(Name='b', Note__c='y'), new Rp__c(Name='c') };
        insert new Rb__c(Name='x', Mode__c=mode); List<String> left = new List<String>(); fault = null;
        for (Rp__c r : [SELECT Name, Note__c FROM Rp__c ORDER BY Name]) left.add(r.Name + (r.Note__c == null ? '' : r.Note__c));
        for (Rg__c l : [SELECT Name, Text__c FROM Rg__c]) fault = l.Text__c; Database.rollback(p); return String.join(left, ' ');
    }
    static void refused(String mode, String variable, String passed) {
        System.assertEquals('ax by c', save(mode), mode + ' ' + fault);
        System.assert(fault != null && fault.contains('F' + mode) && fault.contains('element Do ') && fault.contains('filters by ' + variable + ' (Glade does not run ' + passed + ', which fills it)'), mode + ' ' + fault);
    }
`+body+`}`)
	checkSummaryCases(t, files, 9)
}
