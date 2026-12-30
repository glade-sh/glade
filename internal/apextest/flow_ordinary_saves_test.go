package apextest

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// Every save that Glade 0.5.4 makes with an ordinary flow must succeed: each reference
// that can be empty or absent, in each element that can use it, before and after a save,
// on insert and on update. A case that 0.5.4 refuses is not in the table. The test says
// nothing about the values that are stored.
//
// The exception is a Delete Records that finds no record: Salesforce refuses that save,
// see nothingToDelete.
func TestOrdinaryFlowReferencesKeepSaving(t *testing.T) {
	const ns = `xmlns="http://soap.sforce.com/2006/04/metadata"`
	references := map[string]struct{ value, field string }{
		"priorTxt": {"$Record__Prior.Txt__c", "Txt__c"}, "priorNum": {"$Record__Prior.Num__c", "Num__c"}, "priorFlag": {"$Record__Prior.Flag__c", "Flag__c"},
		"priorDay": {"$Record__Prior.Day__c", "Day__c"}, "priorAt": {"$Record__Prior.At__c", "At__c"}, "priorPar": {"$Record__Prior.Par__c", "Par__c"},
		"priorOwner": {"$Record__Prior.OwnerId", "Usr__c"}, "priorName": {"$Record__Prior.Name", "Txt__c"}, "priorId": {"$Record__Prior.Id", "Par__c"},
		"fault": {"$Flow.FaultMessage", "Txt__c"}, "today": {"$Flow.CurrentDate", "Day__c"}, "now": {"$Flow.CurrentDateTime", "At__c"},
		"recTxt": {"$Record.Txt__c", "Txt__c"}, "recCalc": {"$Record.Calc__c", "Num__c"}, "recCreated": {"$Record.CreatedDate", "At__c"},
		"recOwner": {"$Record.OwnerId", "Usr__c"}, "recMod": {"$Record.LastModifiedById", "Usr__c"},
		"parTxt": {"$Record.Par__r.Txt__c", "Txt__c"}, "parNum": {"$Record.Par__r.Num__c", "Num__c"}, "parCalc": {"$Record.Par__r.Calc__c", "Num__c"},
		"parId": {"$Record.Par__r.Id", "Par__c"}, "usrName": {"$Record.Usr__r.LastName", "Txt__c"}, "userId": {"$User.Id", "Usr__c"},
		"varTxt": {"varTxt", "Txt__c"}, "varNum": {"varNum", "Num__c"}, "varFlag": {"varFlag", "Flag__c"}, "varDay": {"varDay", "Day__c"}, "varAt": {"varAt", "At__c"},
		"gotTxt": {"Look.Txt__c", "Txt__c"}, "gotNum": {"Look.Num__c", "Num__c"},
	}
	moments := map[string]struct{ trigger, event string }{
		"created": {"RecordAfterSave", "Create"}, "after": {"RecordAfterSave", "CreateAndUpdate"}, "before": {"RecordBeforeSave", "CreateAndUpdate"},
	}
	const everywhere, afterSave = "created after before", "created after"
	const unset = " varNum varFlag varDay varAt "
	// The references that 0.5.4 refuses in an element, and when.
	type refusal struct{ moments, references string }
	// An empty checkbox value, varFlag and priorFlag on create, is refused as in Salesforce
	// (flow_empty_numbers/org.tsv equalsZero).
	refused := map[string][]refusal{
		"decideNull": {{everywhere, "userId"}},
		"get":        {{everywhere, "parCalc parNum" + unset}},
		"update":     {{afterSave, "parCalc parNum" + unset}},
		"delete":     {{afterSave, "parCalc parId parNum parTxt usrName" + unset}},
		"write":      {{"after", "priorFlag priorId priorNum priorOwner priorPar"}, {afterSave, "parCalc parNum userId" + unset}},
		"writeOwn":   {{"after before", "priorFlag priorId priorOwner priorPar varNum varTxt"}, {afterSave, "parCalc"}, {everywhere, "parNum userId varFlag varDay varAt"}},
		"assign":     {{"after before", "priorFlag"}, {everywhere, "varFlag"}, {"after before", "priorId priorNum priorOwner priorPar"}, {everywhere, "fault gotNum parId parNum recMod recOwner userId varNum"}, {afterSave, "parCalc recCalc"}},
		"assignOwn":  {{afterSave, "fault parCalc parNum varNum"}},
		"create":     {{"after", "priorFlag priorId priorNum priorOwner priorPar"}, {afterSave, "fault parCalc parNum userId" + unset}},
		"subflow":    {{"after", "priorFlag priorId priorNum priorOwner priorPar"}, {afterSave, "parCalc parNum userId varFlag varNum"}},
	}
	// The deletes that find no record, by the save in which that happens. The targets are
	// "a" with a text and a number and "b" with neither; no other field of them is filled.
	// On insert a filled value finds none of them, and so does an empty checkbox. An empty
	// value of another type deletes the targets without one on insert, so that the update
	// after it finds none. NATIVE flow_delete_empty_filter/org.tsv FxTest.text,
	// FxTest.boxPrior istest 50.0 62.0 67.0 68.0; flow_query_rows/org.tsv delNothing.
	nothingToDelete := map[string]string{}
	for step, references := range map[string]string{
		"insert": "priorFlag recTxt recCalc recCreated recOwner recMod today now userId",
		"update": "priorTxt priorNum priorDay priorAt priorPar priorOwner priorName priorId fault varTxt gotTxt gotNum",
	} {
		for _, name := range strings.Fields(references) {
			nothingToDelete["after_"+name+"_delete"] = step
			if step == "insert" && name != "priorFlag" {
				nothingToDelete["created_"+name+"_delete"] = step
			}
		}
	}
	beforeSave := []string{"decide", "decideNull", "get", "updateOwn", "writeOwn", "assign"}
	uses := append(slices.Clone(beforeSave), "update", "write", "delete", "create", "subflow", "assignOwn")

	kinds := map[string]string{"Txt__c": "String", "Num__c": "Number", "Flag__c": "Boolean", "Day__c": "Date", "At__c": "DateTime", "Par__c": "String", "Usr__c": "String"}
	to := func(name string) string {
		return "<connector><targetReference>" + name + "</targetReference></connector>"
	}
	text := func(v string) string { return "<value><stringValue>" + v + "</stringValue></value>" }
	ref := func(v string) string { return "<value><elementReference>" + v + "</elementReference></value>" }
	filter := func(field, operator, value string) string {
		return "<filterLogic>and</filterLogic><filters><field>" + field + "</field><operator>" + operator + "</operator>" + value + "</filters>"
	}
	set := func(field, value string) string {
		return "<inputAssignments><field>" + field + "</field>" + value + "</inputAssignments>"
	}
	node := func(tag, name, next, body string) string {
		return "<" + tag + "><name>" + name + "</name><label>" + name + "</label>" + to(next) + body + "</" + tag + ">"
	}
	const own, target, keep = "<inputReference>$Record</inputReference>", "<object>Tgt__c</object>", "<storeOutputAutomatically>true</storeOutputAutomatically>"
	decide := func(left, operator, right string) string {
		return "<decisions><name>Do</name><label>Do</label><defaultConnector><targetReference>Done</targetReference></defaultConnector><defaultConnectorLabel>No</defaultConnectorLabel><rules><name>Yes</name><conditionLogic>and</conditionLogic><conditions><leftValueReference>" + left + "</leftValueReference><operator>" + operator + "</operator><rightValue>" + right + "</rightValue></conditions>" + to("Done") + "<label>Yes</label></rules></decisions>"
	}
	element := func(use, value, field string) string {
		copied := "copy" + kinds[field]
		if field == "Par__c" || field == "Usr__c" {
			copied = "copyId"
		}
		assign := node("assignments", "Do", "Own", "<assignmentItems><assignToReference>"+copied+"</assignToReference><operator>Assign</operator>"+ref(value)+"</assignmentItems>")
		switch use {
		case "decide":
			return decide("$Record."+field, "NotEqualTo", "<elementReference>"+value+"</elementReference>")
		case "decideNull":
			return decide(value, "IsNull", "<booleanValue>true</booleanValue>")
		case "get":
			return node("recordLookups", "Do", "Done", filter(field, "EqualTo", ref(value))+"<getFirstRecordOnly>true</getFirstRecordOnly>"+target+keep)
		case "update":
			return node("recordUpdates", "Do", "Done", filter(field, "EqualTo", ref(value))+set("Out__c", text("hit"))+target)
		case "write":
			return node("recordUpdates", "Do", "Done", filter("Name", "EqualTo", text("a"))+set(field, ref(value))+target)
		case "delete":
			return node("recordDeletes", "Do", "Done", filter(field, "EqualTo", ref(value))+target)
		case "updateOwn":
			return node("recordUpdates", "Do", "Done", filter(field, "NotEqualTo", ref(value))+set("Out__c", text("own"))+own)
		case "writeOwn":
			return node("recordUpdates", "Do", "Done", set(field, ref(value))+own)
		case "assign":
			return assign + node("recordUpdates", "Own", "Done", set(field, ref(copied))+own)
		case "assignOwn":
			operator := "EqualTo"
			if field == "Num__c" {
				operator = "LessThan"
			}
			return assign + node("recordUpdates", "Own", "Done", filter(field, operator, ref(copied))+set("Txt__c", text("own"))+own)
		case "create":
			return node("recordCreates", "Do", "Done", set("Name", text("made"))+set(field, ref(value))+target+keep)
		case "subflow":
			return node("subflows", "Do", "Done", "<flowName>Sub"+strings.TrimSuffix(field, "__c")+"</flowName><inputAssignments><name>v</name>"+ref(value)+"</inputAssignments>")
		}
		t.Fatalf("no element for %s", use)
		return ""
	}

	root := t.TempDir()
	src := filepath.Join(root, "force-app", "main", "default")
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"62.0"}`)
	for _, object := range []string{"Ord", "Tgt"} {
		dir := filepath.Join(src, "objects", object+"__c")
		writeFile(t, filepath.Join(dir, object+"__c.object-meta.xml"), `<CustomObject `+ns+`><label>`+object+`</label><pluralLabel>`+object+`s</pluralLabel><nameField><label>Name</label><type>Text</type></nameField><deploymentStatus>Deployed</deploymentStatus><sharingModel>ReadWrite</sharingModel></CustomObject>`)
		fields := map[string]string{
			"Txt__c": "<type>Text</type><length>255</length>", "Out__c": "<type>Text</type><length>255</length>", "Num__c": "<type>Number</type><precision>10</precision><scale>2</scale>",
			"Flag__c": "<type>Checkbox</type><defaultValue>false</defaultValue>", "Day__c": "<type>Date</type>", "At__c": "<type>DateTime</type>",
			"Par__c": "<type>Lookup</type><referenceTo>Ord__c</referenceTo><relationshipName>" + object + "Kids</relationshipName>",
			"Usr__c": "<type>Lookup</type><referenceTo>User</referenceTo><relationshipName>" + object + "Users</relationshipName>",
		}
		if object == "Ord" {
			fields["Calc__c"] = "<type>Number</type><precision>18</precision><scale>2</scale><formula>Num__c * 2</formula>"
		}
		for name, body := range fields {
			writeFile(t, filepath.Join(dir, "fields", name+".field-meta.xml"), `<CustomField `+ns+`><fullName>`+name+`</fullName><label>`+strings.TrimSuffix(name, "__c")+`</label>`+body+`</CustomField>`)
		}
	}
	variable := func(name, kind, input string) string {
		return "<variables><name>" + name + "</name><dataType>" + kind + "</dataType><isCollection>false</isCollection><isInput>" + input + "</isInput><isOutput>false</isOutput></variables>"
	}
	flow := func(name, start, body string) {
		writeFile(t, filepath.Join(src, "flows", name+".flow-meta.xml"), `<Flow `+ns+`><apiVersion>62.0</apiVersion><interviewLabel>`+name+`</interviewLabel><label>`+name+`</label><processType>AutoLaunchedFlow</processType>`+body+`<start>`+start+`</start><status>Active</status></Flow>`)
	}
	for field, kind := range kinds {
		flow("Sub"+strings.TrimSuffix(field, "__c"), to("Make"), "<recordCreates><name>Make</name><label>Make</label>"+set("Name", text("sub"))+set(field, ref("v"))+target+keep+"</recordCreates>"+variable("v", kind, "true"))
	}
	variables := variable("varTxt", "String", "false") + variable("varNum", "Number", "false") + variable("varFlag", "Boolean", "false") + variable("varDay", "Date", "false") + variable("varAt", "DateTime", "false") + variable("copyId", "String", "false")
	for _, kind := range []string{"String", "Number", "Boolean", "Date", "DateTime"} {
		variables += variable("copy"+kind, kind, "false")
	}
	look := node("recordLookups", "Look", "Do", filter("Name", "EqualTo", text("nobody"))+"<getFirstRecordOnly>true</getFirstRecordOnly>"+target+keep)
	done := "<recordUpdates><name>Done</name><label>Done</label>" + set("Out__c", text("done")) + own + "</recordUpdates>"
	var methods strings.Builder
	count, refusals, covered := 0, 0, map[string]bool{}
	for moment, at := range moments {
		for name, reference := range references {
			if moment == "created" && strings.HasPrefix(name, "prior") {
				continue // Such a flow has no record before.
			}
			for _, use := range uses {
				if moment == "before" && !slices.Contains(beforeSave, use) || slices.ContainsFunc(refused[use], func(r refusal) bool {
					return slices.Contains(strings.Fields(r.moments), moment) && slices.Contains(strings.Fields(r.references), name)
				}) {
					continue
				}
				id, first, body := moment+"_"+name+"_"+use, "Do", element(use, reference.value, reference.field)
				if strings.HasPrefix(name, "got") {
					first, body = "Look", look+body
				}
				flow(id, to(first)+filter("Name", "EqualTo", text(id))+"<object>Ord__c</object><recordTriggerType>"+at.event+"</recordTriggerType><triggerType>"+at.trigger+"</triggerType>", body+done+variables)
				call := "go('" + id + "')"
				if step := nothingToDelete[id]; step != "" {
					call = "refused('" + id + "', '" + step + "')"
					refusals++
				}
				fmt.Fprintf(&methods, "    @IsTest static void %s() { %s; }\n", id, call)
				count++
				covered[moment+" "+name] = true
			}
		}
	}
	writeFile(t, filepath.Join(src, "classes/OrdinaryTest.cls"), `@IsTest private class OrdinaryTest {
    static void go(String name) {
        insert new List<Tgt__c>{ new Tgt__c(Name = 'a', Txt__c = 'aa', Num__c = 1), new Tgt__c(Name = 'b') };
        Ord__c o = new Ord__c(Name = name, Txt__c = 'value', Num__c = 5);
        insert o;
        update new Ord__c(Id = o.Id, Txt__c = 'next');
        System.assertEquals(1, [SELECT COUNT() FROM Ord__c]);
    }
    static void refused(String name, String step) {
        insert new List<Tgt__c>{ new Tgt__c(Name = 'a', Txt__c = 'aa', Num__c = 1), new Tgt__c(Name = 'b') };
        Ord__c o = new Ord__c(Name = name, Txt__c = 'value', Num__c = 5);
        String at = 'insert', message = 'saved';
        try {
            insert o;
            at = 'update';
            update new Ord__c(Id = o.Id, Txt__c = 'next');
        } catch (DmlException e) {
            System.assertEquals(StatusCode.CANNOT_EXECUTE_FLOW_TRIGGER, e.getDmlType(0));
            message = e.getDmlMessage(0);
        }
        System.assert(message.contains('No records in Salesforce match your delete criteria.'), message);
        System.assertEquals(step, at);
        List<Ord__c> kept = [SELECT Txt__c FROM Ord__c];
        System.assertEquals(step == 'insert' ? 0 : 1, kept.size());
        if (step == 'update') System.assertEquals('value', kept[0].Txt__c);
    }
`+methods.String()+`}`)
	writeFile(t, filepath.Join(src, "classes/OrdinaryTest.cls-meta.xml"), `<ApexClass `+ns+`><apiVersion>62.0</apiVersion><status>Active</status></ApexClass>`)
	seen := 0
	for _, suite := range Run(loadTestIndex(t, root), Options{NoDiskCache: true}).Suites {
		for _, c := range suite.Cases {
			seen++
			if c.Problem != nil {
				t.Errorf("%s: %s", c.MethodName, c.Problem.ResultMessage())
			}
		}
	}
	if seen != count || count < 600 {
		t.Errorf("%d of %d cases answered", seen, count)
	}
	if refusals != len(nothingToDelete) {
		t.Errorf("%d of %d refused deletes have a case", refusals, len(nothingToDelete))
	}
	if want := 3*len(references) - 9; len(covered) != want { // No prior record in a flow on create only.
		t.Errorf("%d of %d references and moments have a save", len(covered), want)
	}
}
