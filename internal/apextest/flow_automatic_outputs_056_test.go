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
	// Nested calls return an empty output through two frames. Another child
	// returns a field of a record argument. Neither caller skips an element.
	subflow("Deep", "First", external("names", "Finish")+assign("Finish", "done", "Assign", str("x"), "")+variable("names", text)+variable("done", text))
	subflow("Relay", "Child", call("Child", "Deep", "", "names", "")+variable("names", text))
	subflow("Note", "Copy", assign("Copy", "names", "Assign", ref("given.Note__c"), "")+strings.Replace(record, "rec", "given", 1)+variable("names", text))
	template := func(name, value string) string {
		return resource("textTemplates", name, "<isViewedAsPlainText>true</isViewedAsPlainText><text>"+value+"</text>")
	}
	body := ""
	for _, c := range []struct{ name, op, value, first, more string }{
		{"Relay", "NotEqualTo", "one", "Next", call("Next", "Relay", "", "one", "Do")},
		{"Argument", "NotEqualTo", "otherText", "First", external("one", "Copy") + assign("Copy", "rec.Note__c", "Assign", ref("one"), "Next") + record + variable("otherText", text) + call("Next", "Note", "rec", "otherText", "Do")},
		{"Equal", "EqualTo", "F", "First", external("one", "Do") + formula("F", "{!one}")},
		{"JoinedEqual", "EqualTo", "F", "First", external("one", "Do") + formula("F", "{!one} &amp; &quot;q&quot;")},
		{"NestedText", "NotEqualTo", "Outer", "First", external("one", "Do") + template("Inner", "K{!one}") + template("Outer", "{!Inner}")},
		{"Other", "NotEqualTo", "rec.Name", "First", external("one", "Copy") + assign("Copy", "rec.Note__c", "Assign", ref("one"), "Do") + record},
		{"Free", "NotEqualTo", "F", "First", external("one", "Do") + formula("F", "{!none}")},
		{"Direct", "NotEqualTo", "First.name", "First", external("", "Do")},
		{"DirectList", "NotIn", "First.names", "First", external("", "Do")},
		{"Subflow", "NotIn", "First.names", "First", call("First", "Unordered", "", "", "Do")},
		{"SubflowPart", "NotEqualTo", "Next.one", "Next", call("Next", "Lacks", "", "", "Do")},
		{"Lookup", "NotEqualTo", "Find.Note__c", "First", external("one", "Find") + strings.Replace(get(ref("one"), "Do"), "<filterLogic>", "<faultConnector><targetReference>Tell</targetReference></faultConnector><filterLogic>", 1)},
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
			// The read-only twin keeps its original query error. In the
			// version with a Delete, the empty filter fails first.
			if kind == "Get" {
				fault := map[string]string{
					"DirectList":    "dml: flow record lookup Do has unsupported criteria for Rp__c.Note__c",
					"Subflow":       "dml: the Get Records element Do of flow FSubflowGet filters by First.names, which Glade cannot read",
					"SubflowPart":   "dml: the Get Records element Do of flow FSubflowPartGet filters by Next.one, which Glade cannot read",
					"FormulaOutput": "dml: the Get Records element Do of flow FFormulaOutputGet filters by the formula First.name, which Glade cannot read",
				}[c.name]
				if fault != "" {
					mode := c.name + "ReadOnly"
					passedOverFlow(files, mode, kind, c.op, c.value, c.first, c.more)
					path := summaryRoot + "flows/F" + mode + ".flow-meta.xml"
					xml := strings.Replace(files[path], to("Drop"), "", 1)
					files[path] = xml[:strings.Index(xml, "<recordDeletes>")] + xml[strings.Index(xml, "</recordDeletes>")+len("</recordDeletes>"):]
					calls += fmt.Sprintf("System.assertEquals('ax by c', save('%s')); System.assertEquals('%s', fault); ", mode, strings.Replace(fault, c.name+kind, mode, 1))
				}
			}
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
	// A lookup in a child also sees its caller's Delete Records.
	subflow("ReadRows", "Find", strings.Replace(get(ref("given"), ""), "<filterLogic>", "<faultConnector><targetReference>Tell</targetReference></faultConnector><filterLogic>", 1)+variable("given", text)+tell)
	passedOverFlow(files, "Receive", "Delete", "EqualTo", "$Record.Mode__c", "First", external("one", "Child")+call("Child", "ReadRows", "one", "", ""))
	body += "    @IsTest static void pReceive() { System.assertEquals('ax by c',save('Receive')); System.assert(fault != null && fault.contains('Get Records element Find of flow ReadRows filters by given (Glade passed over First'), ''+fault); }\n"
	// Really empty, or filled by an element that runs.
	for _, c := range []struct{ name, op, value, first, more, left string }{
		{"Found", "NotEqualTo", "Find.Note__c", "Find", get(str("nothing"), "Do"), "c"},
		{"Given", "NotEqualTo", "F", "First", external("one", "Fill") + assign("Fill", "one", "Assign", str("x"), "Do") + formula("F", "{!one}"), "ax"},
		{"Runs", "NotIn", "keep", "Which", twice("Good", "Unordered"), "ax"},
	} {
		passedOverFlow(files, c.name, "Delete", c.op, c.value, c.first, c.more)
		body += fmt.Sprintf("    @IsTest static void c%s() { String left = save('%s'); System.assertEquals('%s', left, '' + fault); System.assertEquals(null, fault); }\n", c.name, c.name, c.left)
	}
	// A skipped action makes even an unrelated blank unsafe for a write. It
	// does not stop a lookup or the Create after it. In a complete interview
	// the same blank still selects the two populated rows for Delete.
	subflow("Independent", "Find", get(str("missing"), "Copy")+assign("Copy", "names", "Assign", ref("Find.Note__c"), "")+variable("names", text)+variable("given", text))
	for _, c := range []struct{ name, first, more, value string }{
		{"Overwrite", "Fill", assign("Fill", "one", "Assign", str("absent"), "Find") + get(ref("one"), "Do"), "Find.Note__c"},
		{"Independent", "Child", call("Child", "Independent", "one", "none", "Do"), "none"},
		{"Quoted", "Copy", assign("Copy", "none", "Assign", ref("Choice"), "Do") + formula("Choice", "IF({!flag},&quot;one&quot;,&quot;&quot;)") + variable("flag", "<dataType>Boolean</dataType><isCollection>false</isCollection><value><booleanValue>false</booleanValue></value>"), "none"},
	} {
		calls := ""
		for _, kind := range []string{"Delete", "Update", "Read", "Complete"} {
			mode, first, more, op := c.name+kind, "First", external("one", c.first)+c.more, kind
			if kind == "Complete" {
				first, more, op = c.first, c.more, "Delete"
			}
			if kind == "Read" {
				op = "Get"
			}
			passedOverFlow(files, mode, op, "NotEqualTo", c.value, first, more)
			switch kind {
			case "Read":
				path := summaryRoot + "flows/F" + mode + ".flow-meta.xml"
				start, end := strings.Index(files[path], "<recordDeletes>"), strings.Index(files[path], "</recordDeletes>")+len("</recordDeletes>")
				files[path] = files[path][:start] + strings.ReplaceAll(strings.Replace(tell, ref("$Flow.FaultMessage"), str("read"), 1), "Tell", "Drop") + files[path][end:]
				calls += fmt.Sprintf("System.assertEquals('ax by c', save('%s')); System.assertEquals('read', fault); ", mode)
			case "Complete":
				calls += fmt.Sprintf("System.assertEquals('c', save('%s'), ''+fault); System.assertEquals(null, fault); ", mode)
			default:
				calls += fmt.Sprintf("refused('%s'); ", mode)
			}
		}
		body += "    @IsTest static void p" + c.name + "() { " + calls + "}\n"
	}
	// A collection contains both a record whose note was assigned from the
	// skipped action and one with an intentionally blank note.
	rows := variable("rows", "<dataType>SObject</dataType><isCollection>true</isCollection><objectType>Rp__c</objectType>")
	items := record + rows + strings.Replace(record, "rec", "clean", 1) + assign("Copy", "rec.Note__c", "Assign", ref("one"), "AddOne") + assign("AddOne", "rows", "Add", ref("rec"), "InitClean") + assign("InitClean", "clean.Name", "Assign", str("clean"), "AddTwo") + assign("AddTwo", "rows", "Add", ref("clean"), "Each")
	loop := "<loops><name>Each</name><label>Each</label>" + flowAt + "<collectionReference>rows</collectionReference><iterationOrder>Asc</iterationOrder><nextValueConnector><targetReference>Do</targetReference></nextValueConnector></loops>"
	for _, mode := range []string{"Mixed", "MixedComplete"} {
		first, more := "First", external("one", "Copy")
		if mode == "MixedComplete" {
			first, more = "Copy", ""
		}
		passedOverFlow(files, mode, "Get", "NotEqualTo", "Each.Note__c", first, more+items+loop)
		path := summaryRoot + "flows/F" + mode + ".flow-meta.xml"
		xml := files[path]
		files[path] = strings.Replace(xml[:strings.Index(xml, "<recordDeletes>")]+xml[strings.Index(xml, "</recordDeletes>")+len("</recordDeletes>"):], to("Drop"), to("Each"), 1)
		body += fmt.Sprintf("    @IsTest static void p%s() { System.assertEquals('ax by c',save('%s')); System.assertEquals(null,fault); }\n", mode, mode)
	}
	contact := variable("person", "<dataType>SObject</dataType><isCollection>false</isCollection><objectType>Contact</objectType>")
	passedOverFlow(files, "Parent", "Delete", "NotEqualTo", "person.Account.Name", "First", external("one", "Copy")+assign("Copy", "person.AccountId", "Assign", ref("one"), "Do")+contact)
	body += "    @IsTest static void pParent() { refused('Parent'); }\n"
	for _, moment := range []string{"RecordAfterSave", "RecordBeforeSave"} {
		mode := "Ordered" + moment
		summaryField(files, "Rb__c", "Key__c", "<length>80</length><type>Text</type>")
		orderedFlow(files, "Earlier"+mode, "Rb__c", moment, "First", external("one", "Copy")+variable("one", text)+assign("Copy", "$Record.Key__c", "Assign", ref("one"), ""), 1)
		path := summaryRoot + "flows/Earlier" + mode + ".flow-meta.xml"
		files[path] = strings.Replace(strings.Replace(files[path], "<recordTriggerType></recordTriggerType>", "<recordTriggerType>Create</recordTriggerType>", 1), "<object>Rb__c</object>", "<filterLogic>and</filterLogic><filters><field>Mode__c</field><operator>EqualTo</operator><value>"+str(mode)+"</value></filters><object>Rb__c</object>", 1)
		passedOverFlow(files, mode, "Delete", "NotEqualTo", "$Record.Key__c", "Set", "")
		path = summaryRoot + "flows/F" + mode + ".flow-meta.xml"
		files[path] = strings.Replace(files[path], "<triggerOrder>1", "<triggerOrder>2", 1)
		body += fmt.Sprintf("    @IsTest static void p%s() { refused('%s'); }\n", mode, mode)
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
        if (mode.startsWith('Lookup')) System.assert(fault != null && fault.contains('Get Records element Find of flow F' + mode + ' filters by one'), mode + ' ' + fault);
        else if (mode.endsWith('Get')) System.assert(fault != null && fault.contains('Get Records element Do of flow F' + mode), mode + ' ' + fault);
        System.assert(fault != null && fault.contains('Glade passed over First') && fault.contains('filters by '), mode + ' ' + fault);
    }
`+body+`}`)
	checkSummaryCases(t, files, 34)
}
