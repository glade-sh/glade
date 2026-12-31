package apextest

import (
	"fmt"
	"path/filepath"
	"testing"
)

// A flow after a save writes two values to its own record; the second is too long, so the
// update is refused and the flow goes on along the fault path. No later element reads the
// refused values, and neither they nor a later update of $Record stores them: Salesforce
// takes the fault path without storing them, NATIVE save_ends_values/org.tsv fault_fx
// istest 62.0.
func TestRefusedOwnUpdateLeavesTheFlowsRecord(t *testing.T) {
	const ns = `xmlns="http://soap.sforce.com/2006/04/metadata"`
	root := t.TempDir()
	src := filepath.Join(root, "force-app", "main", "default")
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"62.0"}`)
	for object, fields := range map[string][]string{"Own": {"Short", "Other", "Seen"}, "Log": {"Short", "Other"}} {
		dir := filepath.Join(src, "objects", object+"__c")
		writeFile(t, filepath.Join(dir, object+"__c.object-meta.xml"), `<CustomObject `+ns+`><label>`+object+`</label><pluralLabel>`+object+`s</pluralLabel><nameField><label>Name</label><type>Text</type></nameField><deploymentStatus>Deployed</deploymentStatus><sharingModel>ReadWrite</sharingModel></CustomObject>`)
		for _, field := range fields {
			length := "80"
			if object == "Own" && field == "Short" {
				length = "10"
			}
			writeFile(t, filepath.Join(dir, "fields", field+"__c.field-meta.xml"), `<CustomField `+ns+`><fullName>`+field+`__c</fullName><label>`+field+`</label><type>Text</type><length>`+length+`</length></CustomField>`)
		}
	}
	to := func(tag, name string) string {
		return "<" + tag + "><targetReference>" + name + "</targetReference></" + tag + ">"
	}
	set := func(field, value string) string {
		return "<inputAssignments><field>" + field + "</field><value>" + value + "</value></inputAssignments>"
	}
	text := func(value string) string { return "<stringValue>" + value + "</stringValue>" }
	ref := func(value string) string { return "<elementReference>" + value + "</elementReference>" }
	filter := func(field, operator, value string) string {
		return "<filterLogic>and</filterLogic><filters><field>" + field + "</field><operator>" + operator + "</operator><value>" + text(value) + "</value></filters>"
	}
	const own = "<inputReference>$Record</inputReference>"
	assign := func(target, value string) string {
		return "<assignmentItems><assignToReference>" + target + "</assignToReference><operator>Assign</operator><value>" + value + "</value></assignmentItems>"
	}
	condition := filter("Other__c", "NotEqualTo", "none")
	note := func(next, short, other string) string {
		return `<recordCreates><name>Note</name><label>Note</label>` + next + set("Name", text("log")) + set("Short__c", ref(short)) + set("Other__c", ref(other)) + `<object>Log__c</object></recordCreates>`
	}
	mark := `<recordUpdates><name>Mark</name><label>Mark</label>` + set("Seen__c", ref("$Record.Other__c")) + own + `</recordUpdates>`
	thenMark := note(to("connector", "Mark"), "$Record.Short__c", "$Record.Other__c") + mark
	variables := ""
	for _, name := range []string{"short", "other"} {
		variables += "<variables><name>" + name + "</name><dataType>String</dataType><isCollection>false</isCollection><isInput>false</isInput><isOutput>false</isOutput></variables>"
	}
	flows := []struct{ name, condition, fault, path, seen string }{
		{"plain", "", "Note", thenMark, "other"},
		// A filter on the update makes the flow keep apart what it wrote last.
		{"filtered", condition, "Note", thenMark, "other"},
		{"ended", condition, "Note", note("", "$Record.Short__c", "$Record.Other__c"), "null"},
		// An assignment reads the copy of the record that the interview holds.
		{"copied", "", "Copy", `<assignments><name>Copy</name><label>Copy</label>` + assign("short", ref("$Record.Short__c")) + assign("other", ref("$Record.Other__c")) + to("connector", "Note") + `</assignments>` + note(to("connector", "Mark"), "short", "other") + mark, "other"},
		{"assigned", "", "Set", `<assignments><name>Set</name><label>Set</label>` + assign("$Record.Seen__c", text("set")) + to("connector", "Note") + `</assignments>` + thenMark, "other"},
	}
	for _, flow := range flows {
		writeFile(t, filepath.Join(src, "flows", flow.name+".flow-meta.xml"), `<Flow `+ns+`><apiVersion>62.0</apiVersion>`+
			`<interviewLabel>`+flow.name+`</interviewLabel><label>`+flow.name+`</label><processType>AutoLaunchedFlow</processType>`+flow.path+
			`<recordUpdates><name>Write</name><label>Write</label>`+to("faultConnector", flow.fault)+flow.condition+set("Other__c", text("refused"))+set("Short__c", text("more than ten letters"))+own+`</recordUpdates>`+
			`<start>`+to("connector", "Write")+filter("Name", "EqualTo", flow.name)+`<object>Own__c</object><recordTriggerType>CreateAndUpdate</recordTriggerType><triggerType>RecordAfterSave</triggerType></start><status>Active</status>`+variables+`</Flow>`)
	}
	want := 0
	for _, api := range []string{"50", "62"} {
		methods := ""
		for _, flow := range flows {
			methods += fmt.Sprintf(`
    @IsTest static void %[1]s_insert() {
        insert new Own__c(Name = '%[1]s', Short__c = 'short', Other__c = 'other');
        check('%[2]s');
    }
    @IsTest static void %[1]s_update() {
        Own__c o = new Own__c(Name = 'no flow', Short__c = 'before', Other__c = 'before');
        insert o;
        update new Own__c(Id = o.Id, Name = '%[1]s', Short__c = 'short', Other__c = 'other');
        check('%[2]s');
    }`, flow.name, flow.seen)
			want += 2
		}
		writeFile(t, filepath.Join(src, "classes/Own"+api+"Test.cls"), `@IsTest private class Own`+api+`Test {
    static void check(String seen) {
        Log__c read = [SELECT Short__c, Other__c FROM Log__c];
        System.assertEquals('short, other', read.Short__c + ', ' + read.Other__c, 'what the next element reads');
        Own__c kept = [SELECT Short__c, Other__c, Seen__c FROM Own__c];
        System.assertEquals('short, other, ' + seen, kept.Short__c + ', ' + kept.Other__c + ', ' + kept.Seen__c, 'what is stored');
    }`+methods+`
}`)
		writeFile(t, filepath.Join(src, "classes/Own"+api+"Test.cls-meta.xml"), `<ApexClass `+ns+`><apiVersion>`+api+`.0</apiVersion><status>Active</status></ApexClass>`)
	}
	seen := 0
	for _, suite := range Run(loadTestIndex(t, root), Options{NoDiskCache: true}).Suites {
		for _, c := range suite.Cases {
			seen++
			if c.Problem != nil {
				t.Errorf("%s.%s: %s", c.ClassName, c.MethodName, c.Problem.ResultMessage())
			}
		}
	}
	if seen != want {
		t.Errorf("%d of %d cases answered", seen, want)
	}
}
