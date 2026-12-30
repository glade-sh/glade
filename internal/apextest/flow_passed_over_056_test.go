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
	if kind == "Get" {
		// Give both elements a fault path so the test can identify which one failed.
		files[path] = strings.Replace(files[path], "<inputReference>Do", "<faultConnector><targetReference>Tell</targetReference></faultConnector><inputReference>Do", 1)
	}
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

// Local safety rule. An incomplete interview refuses an empty filter before
// Get, Delete or Update scans a row in a flow that can update or delete.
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
	// Get must fail before its output can be copied, edited, filtered or
	// passed across a call. A write in either flow is enough.
	const rows = `<variables><name>rows</name><dataType>SObject</dataType><isCollection>true</isCollection><objectType>Rp__c</objectType><isInput>true</isInput><isOutput>true</isOutput></variables>`
	const drop = `<recordDeletes><name>Drop</name><inputReference>rows</inputReference></recordDeletes>`
	const child = `<subflows><name>Child</name><flowName>RemoveRows</flowName><inputAssignments><name>rows</name><value><elementReference>Do</elementReference></value></inputAssignments></subflows>`
	files[summaryRoot+"flows/RemoveRows.flow-meta.xml"] = `<Flow` + summaryNS + head + `<start><connector><targetReference>Drop</targetReference></connector></start>` + drop + rows + `</Flow>`
	for _, tc := range []struct{ mode, next, tail string }{
		{"Single", "Drop", strings.Replace(drop, "rows", "Do", 1)},
		{"CopyRows", "Copy", assign("Copy", "rows", "Assign", ref("Do"), "Drop") + drop + rows},
		{"ChangeRows", "Each", strings.Replace(strings.Replace(loop, "keep", "Do", 1), "<targetReference>Do", "<targetReference>Change", 1) + assign("Take", "rows", "Add", ref("Each"), "Each") + `<recordUpdates><name>Change</name><inputReference>rows</inputReference></recordUpdates>` + rows},
		{"Send", "Child", child},
		{"Filtered", "Drop", `<recordDeletes><name>Drop</name><inputReference>Do</inputReference><filters><field>Name</field><operator>EqualTo</operator><value><stringValue>a</stringValue></value></filters></recordDeletes>`},
		{"Replace", "Clean", `<recordLookups><name>Clean</name><connector><targetReference>Clear</targetReference></connector><filters><field>Name</field><operator>EqualTo</operator><value><stringValue>c</stringValue></value></filters><object>Rp__c</object><getFirstRecordOnly>true</getFirstRecordOnly><storeOutputAutomatically>true</storeOutputAutomatically></recordLookups>` +
			assign("Clear", "rows", "RemoveAll", ref("Clean"), "Add") + assign("Add", "rows", "Add", ref("Clean"), "Drop") + drop + rows},
	} {
		passedOverFlow(files, tc.mode, "Get", "NotEqualTo", "one", "First", external("name", "one", "Do"))
		path := summaryRoot + "flows/F" + tc.mode + ".flow-meta.xml"
		xml := files[path]
		xml = strings.Replace(xml[:strings.Index(xml, "<recordDeletes>")], "<targetReference>Drop", "<targetReference>"+tc.next, 1) + tc.tail + xml[strings.Index(xml, "</recordDeletes>")+len("</recordDeletes>"):]
		if tc.mode == "Single" {
			xml = strings.Replace(xml, "<getFirstRecordOnly>false", "<getFirstRecordOnly>true", 1)
		}
		if tc.mode == "Replace" {
			xml = strings.Replace(xml, "<storeOutputAutomatically>true</storeOutputAutomatically>", "<outputReference>rows</outputReference>", 1)
		}
		files[path] = xml
		body += fmt.Sprintf("    @IsTest static void p%s() { refused('%s', 'one', 'First'); }\n", tc.mode, tc.mode)
	}
	// The element of a subflow gets the empty collection of its caller.
	passedOverFlow(files, "Within", "Delete", "EqualTo", "$Record.Name", "First", external("names", "keep", "Next")+strings.Replace(call("Next", "Within", "keep", "names", "other"), end, "", 1))
	body += "    @IsTest static void pWithin() { System.assertEquals('ax by c', save('Within'), '' + fault); System.assert(fault != null && fault.contains('element Inner of flow Within filters by names (Glade passed over First'), '' + fault); }\n"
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
        System.assert(fault != null && fault.contains('F' + mode) && fault.contains('element Do ') && fault.contains('filters by ' + variable + ' (Glade passed over ' + passed), mode + ' ' + fault);
    }
`+body+`}`)
	checkSummaryCases(t, files, 15)
}

func TestPassedOverScheduledAndEmptyFlows(t *testing.T) {
	files := unreadFilterFiles()
	for _, mode := range []string{"Scheduled", "Earlier", "Other"} {
		passedOverFlow(files, mode, "Delete", "NotEqualTo", "none", "Set", "")
		path := summaryRoot + "flows/F" + mode + ".flow-meta.xml"
		files[path] = strings.Replace(files[path], "<triggerOrder>1", "<triggerOrder>2", 1)
		if mode == "Scheduled" {
			files[path] = strings.Replace(files[path], "</start>", `<scheduledPaths><name>Later</name><offsetNumber>1</offsetNumber><offsetUnit>Hours</offsetUnit><timeSource>RecordTriggerEvent</timeSource></scheduledPaths></start>`, 1)
		}
	}
	orderedFlow(files, "Integration", "Rb__c", "RecordAfterSave", "Notify", `<actionCalls><name>Notify</name><actionName>Service.send</actionName><actionType>externalService</actionType></actionCalls>`, 1)
	path := summaryRoot + "flows/Integration.flow-meta.xml"
	files[path] = strings.Replace(files[path], "<object>Rb__c</object>", `<filters><field>Mode__c</field><operator>EqualTo</operator><value><stringValue>Earlier</stringValue></value></filters><object>Rb__c</object>`, 1)
	saveRepairSource(files, "classes/RpTest.cls", "ApexClass", `@IsTest private class RpTest {
    static void save(String mode, String reason) {
        insert new Rp__c(Name='a', Note__c='keep');
        insert new Rb__c(Name='x',Mode__c=mode);
        System.assertEquals(reason==null ? 0 : 1,[SELECT COUNT() FROM Rp__c]);
        if (reason!=null) System.assert([SELECT Text__c FROM Rg__c LIMIT 1].Text__c.contains('Glade passed over '+reason));
    }
    @IsTest static void scheduled() { save('Scheduled','Later'); }
    @IsTest static void skipped() { save('Earlier','Notify of flow Integration'); }
    @IsTest static void other() { save('Other',null); }
}`)
	checkSummaryCases(t, files, 3)
}

func TestPassedOverBeforeFlowInNestedBatch(t *testing.T) {
	files := unreadFilterFiles()
	orderedFlow(files, "Parent", "Rb__c", "RecordAfterSave", "Change", `<recordUpdates><name>Change</name><filters><field>Box__c</field><operator>EqualTo</operator><value><booleanValue>false</booleanValue></value></filters><inputAssignments><field>Box__c</field><value><booleanValue>true</booleanValue></value></inputAssignments><object>Rp__c</object></recordUpdates>`, 1)
	orderedFlow(files, "Fill", "Rp__c", "RecordBeforeSave", "Set", `<assignments><name>Set</name><assignmentItems><assignToReference>$Record.Note__c</assignToReference><operator>Assign</operator><value><stringValue>safe</stringValue></value></assignmentItems></assignments>`, 1)
	orderedFlow(files, "Child", "Rp__c", "RecordAfterSave", "Remove", `<recordDeletes><name>Remove</name><faultConnector><targetReference>Tell</targetReference></faultConnector><filters><field>Name</field><operator>NotEqualTo</operator><value><elementReference>$Record.Note__c</elementReference></value></filters><object>Rg__c</object></recordDeletes>
<recordCreates><name>Tell</name><inputAssignments><field>Name</field><value><stringValue>fault</stringValue></value></inputAssignments><inputAssignments><field>Text__c</field><value><elementReference>$Flow.FaultMessage</elementReference></value></inputAssignments><object>Rg__c</object></recordCreates>`, 1)
	for _, name := range []string{"Fill", "Child"} {
		path := summaryRoot + "flows/" + name + ".flow-meta.xml"
		files[path] = strings.Replace(strings.Replace(files[path], "<recordTriggerType>Create", "<recordTriggerType>Update", 1), "<recordTriggerType></recordTriggerType>", "<recordTriggerType>Update</recordTriggerType>", 1)
	}
	saveRepairSource(files, "classes/RpTest.cls", "ApexClass", `@IsTest private class RpTest {
    @IsTest static void batch() {
        insert new Rg__c(Name='safe');
        insert new List<Rp__c>{new Rp__c(Name='a',Box__c=false),new Rp__c(Name='b',Box__c=false)};
        insert new Rb__c(Name='go');
        System.assertEquals(1,[SELECT COUNT() FROM Rg__c WHERE Name='safe']);
        List<Rg__c> faults = [SELECT Text__c FROM Rg__c WHERE Name='fault'];
        System.assertEquals(2, faults.size());
        for (Rg__c row : faults) System.assert(row.Text__c.contains('Delete Records element Remove of flow Child filters by Note__c (Glade passed over before-save flow Fill)'),row.Text__c);
    }
}`)
	checkSummaryCases(t, files, 1)
}
