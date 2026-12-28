package apextest

import (
	"fmt"
	"slices"
	"testing"
)

func flowChargeFiles() map[string]string {
	const root, ns = "force-app/main/default/", ` xmlns="http://soap.sforce.com/2006/04/metadata">`
	files := map[string]string{"config/project-scratch-def.json": `{"edition":"Developer"}`}
	object := func(name string) {
		files[root+"objects/"+name+"/"+name+".object-meta.xml"] = `<CustomObject` + ns + `<deploymentStatus>Deployed</deploymentStatus><label>` + name + `</label><nameField><label>Name</label><type>Text</type></nameField><pluralLabel>` + name + `</pluralLabel><sharingModel>ReadWrite</sharingModel></CustomObject>`
	}
	text := func(object, name string) {
		files[root+"objects/"+object+"/fields/"+name+".field-meta.xml"] = `<CustomField` + ns + `<fullName>` + name + `</fullName><label>` + name + `</label><length>80</length><type>Text</type></CustomField>`
	}
	class := func(name, body string) {
		files[root+"classes/"+name+".cls"] = body
		files[root+"classes/"+name+".cls-meta.xml"] = `<ApexClass` + ns + `<apiVersion>62.0</apiVersion><status>Active</status></ApexClass>`
	}
	object("Lk__c")
	for _, o := range []string{"Lg__c", "Tg__c"} {
		object(o)
		text(o, "Kind__c")
		text(o, "Ref__c")
	}
	const at = `<locationX>0</locationX><locationY>0</locationY>`
	set := func(field, ref string) string {
		return `<inputAssignments><field>` + field + `</field><value><elementReference>` + ref + `</elementReference></value></inputAssignments>`
	}
	lit := func(field, s string) string {
		return `<inputAssignments><field>` + field + `</field><value><stringValue>` + s + `</stringValue></value></inputAssignments>`
	}
	mine := `<filterLogic>and</filterLogic><filters><field>Name</field><operator>EqualTo</operator><value><elementReference>$Record.Name</elementReference></value></filters>`
	el := func(tag, name, next, body string) string {
		c := ""
		if next != "" {
			c = `<connector><targetReference>` + next + `</targetReference></connector>`
		}
		return `<` + tag + `><name>` + name + `</name><label>` + name + `</label>` + at + c + body + `</` + tag + `>`
	}
	create := func(name, next, kind, extra string) string {
		return el("recordCreates", name, next, extra+set("Name", "$Record.Name")+lit("Kind__c", kind)+`<object>Lg__c</object><storeOutputAutomatically>true</storeOutputAutomatically>`)
	}
	get := func(next string) string {
		return el("recordLookups", "Get", next, mine+`<getFirstRecordOnly>true</getFirstRecordOnly><object>Lg__c</object><storeOutputAutomatically>true</storeOutputAutomatically>`)
	}
	update := func(next string) string {
		return el("recordUpdates", "Upd", next, mine+set("Ref__c", "$Record.Name")+`<object>Tg__c</object>`)
	}
	variable := `<variables><name>v</name><dataType>SObject</dataType><isCollection>false</isCollection><isInput>false</isInput><isOutput>false</isOutput><objectType>Lg__c</objectType></variables><variables><name>vs</name><dataType>SObject</dataType><isCollection>true</isCollection><isInput>false</isInput><isOutput>false</isOutput><objectType>Lg__c</objectType></variables>`
	assign := func(next, more string) string {
		return variable + el("assignments", "Set", next, `<assignmentItems><assignToReference>v.Name</assignToReference><operator>Assign</operator><value><elementReference>$Record.Name</elementReference></value></assignmentItems>`+more)
	}
	graphs := map[string][2]string{
		"get": {"Get", get("")},
		"upd": {"Upd", update("")},
		"del": {"Del", el("recordDeletes", "Del", "", mine+`<object>Tg__c</object>`)},
		"crt": {"Make1", create("Make1", "", "one", "")},
		"two": {"Make1", create("Make1", "Make2", "one", "") + create("Make2", "", "two", "")},
		"use": {"Make1", create("Make1", "Make2", "one", "") + create("Make2", "", "two", set("Ref__c", "Make1"))},
		"flt": {"Make1", create("Make1", "", "one", `<faultConnector><targetReference>Make2</targetReference></faultConnector>`) + create("Make2", "", "two", "")},
		"gcr": {"Get", get("Make1") + create("Make1", "", "one", "")},
		"cge": {"Make1", create("Make1", "Get", "one", "") + get("")},
		"ucr": {"Upd", update("Make1") + create("Make1", "", "one", "")},
		"cup": {"Make1", create("Make1", "Upd", "one", "") + update("")},
		"var": {"Set", assign("Make1", "") + el("recordCreates", "Make1", "", `<inputReference>v</inputReference>`)},
		"col": {"Set", assign("Make1", `<assignmentItems><assignToReference>vs</assignToReference><operator>Add</operator><value><elementReference>v</elementReference></value></assignmentItems>`) + el("recordCreates", "Make1", "", `<inputReference>vs</inputReference>`)},
		"sub": {"Sub", el("subflows", "Sub", "", `<flowName>SubMake</flowName>`)},
	}
	// Data elements that save, and those that search, in each graph.
	charges := map[string][2]int{"get": {0, 1}, "upd": {1, 1}, "del": {1, 1}, "crt": {1, 0}, "two": {2, 0}, "use": {2, 0}, "flt": {1, 0},
		"gcr": {1, 1}, "cge": {1, 1}, "ucr": {2, 1}, "cup": {2, 1}, "var": {1, 0}, "col": {1, 0}, "sub": {1, 0}}
	files[root+"flows/SubMake.flow-meta.xml"] = `<Flow` + ns + `<apiVersion>62.0</apiVersion><label>SubMake</label><processType>AutoLaunchedFlow</processType>` + el("recordCreates", "Make1", "", lit("Name", "sub")+lit("Kind__c", "one")+`<object>Lg__c</object><storeOutputAutomatically>true</storeOutputAutomatically>`) + `<start>` + at + `<connector><targetReference>Make1</targetReference></connector></start><status>Active</status></Flow>`
	var names []string
	for name := range graphs {
		names = append(names, name)
	}
	slices.Sort(names)
	for _, name := range names {
		for _, moment := range []string{"a", "d", "b"} {
			// Glade refuses Delete Records before a delete, as v0.5.4 did.
			// Uncaptured: after a save, a create still saves for each interview, as
			// in v0.5.4, if another element reads or writes records, if a fault
			// path or a record variable follows it, or if a subflow holds it.
			if moment == "a" && slices.Contains([]string{"use", "cge", "flt", "cup", "gcr", "sub", "var"}, name) {
				continue
			}
			if moment == "b" && name != "get" || moment == "d" && name == "del" {
				continue
			}
			saves := charges[name][0]
			if moment == "a" && name == "two" {
				saves = 1 // Creates of one object share an insert after a save.
			}
			src := "S" + moment + name + "__c"
			object(src)
			text(src, "Mode__c")
			trigger := map[string]string{"a": "RecordAfterSave", "b": "RecordBeforeSave", "d": "RecordBeforeDelete"}[moment]
			ops := map[string]string{"a": "CreateAndUpdate", "b": "CreateAndUpdate", "d": "Delete"}[moment]
			files[root+"flows/F"+moment+name+".flow-meta.xml"] = `<Flow` + ns + `<apiVersion>62.0</apiVersion><label>F` + moment + name + `</label><processType>AutoLaunchedFlow</processType>` + graphs[name][1] + `<start>` + at + `<connector><targetReference>` + graphs[name][0] + `</targetReference></connector><filterLogic>and</filterLogic><filters><field>Mode__c</field><operator>EqualTo</operator><value><stringValue>go</stringValue></value></filters><object>` + src + `</object><recordTriggerType>` + ops + `</recordTriggerType><triggerType>` + trigger + `</triggerType></start><status>Active</status></Flow>`
			if moment == "d" {
				files[root+"objects/Lk__c/fields/"+src[:len(src)-3]+"__c.field-meta.xml"] = `<CustomField` + ns + `<fullName>` + src + `</fullName><label>` + src + `</label><deleteConstraint>Restrict</deleteConstraint><referenceTo>` + src + `</referenceTo><relationshipLabel>Locks</relationshipLabel><relationshipName>Locks</relationshipName><type>Lookup</type></CustomField>`
			}
			body := "@IsTest private class T" + moment + name + " {\n"
			for _, op := range map[string][]string{"a": {"ins", "upd"}, "b": {"ins", "upd"}, "d": {"del"}}[moment] {
				if op == "upd" && name != "crt" && name != "use" && name != "upd" {
					continue
				}
				for _, n := range []int{1, 200, 201, 401} {
					// The other sizes repeat what these show.
					if n == 401 && name != "crt" || n == 200 && name != "use" && name != "crt" {
						continue
					}
					body += fmt.Sprintf("@IsTest static void %s_%d() { FlowRun.go('%s','%s',%d,%t,%d,%d,false); }\n", op, n, src, op, n, n != 200, saves, charges[name][1])
				}
				if moment == "d" {
					body += fmt.Sprintf("@IsTest static void refused() { FlowRun.go('%s','del',200,false,%d,%d,true); }\n", src, saves, charges[name][1])
				}
			}
			class("T"+moment+name, body+"}")
		}
	}
	class("FlowRun", `public class FlowRun {
 public static void go(String name, String op, Integer n, Boolean atomic, Integer saves, Integer searches, Boolean refuse) {
  Schema.SObjectType t = Schema.getGlobalDescribe().get(name);
  List<SObject> rows = new List<SObject>(); List<Tg__c> targets = new List<Tg__c>();
  for (Integer i = 0; i < n; i++) { SObject r = t.newSObject(); r.put('Name', 'n' + i); if (op != 'upd') r.put('Mode__c', 'go'); rows.add(r); targets.add(new Tg__c(Name = 'n' + i)); }
  insert targets;
  if (op != 'ins') insert rows;
  if (op == 'upd') for (SObject r : rows) r.put('Mode__c', 'go');
  if (refuse) { SObject k = new Lk__c(Name = 'lock'); k.put(name, rows[7].Id); insert k; }
  Test.startTest();
  Integer s = Limits.getDmlStatements(), q = Limits.getQueries(), ok = 0, batches = (n + 199) / 200;
  if (op == 'del') { for (Database.DeleteResult r : Database.delete(rows, atomic)) if (r.isSuccess()) ok++; }
  else for (Database.SaveResult r : (op == 'ins' ? Database.insert(rows, atomic) : Database.update(rows, atomic))) if (r.isSuccess()) ok++;
  s = Limits.getDmlStatements() - s; q = Limits.getQueries() - q;
  Integer made = [SELECT COUNT() FROM Lg__c], one = [SELECT COUNT() FROM Lg__c WHERE Kind__c != 'two'], two = [SELECT COUNT() FROM Lg__c WHERE Kind__c = 'two'];
  Integer kept = refuse ? n - 1 : n;
  System.assertEquals(kept, ok);
  if (made > 0) System.assertEquals(kept, one);
  if (two > 0) System.assertEquals(kept, two);
  if (refuse) { System.assert(s <= 1 + 3 * saves && q <= 3 * searches, 'refused S=' + s + ' Q=' + q); return; }
  System.assertEquals('S=' + (1 + saves * batches) + ' Q=' + searches * batches, 'S=' + s + ' Q=' + q);
 }
}`)
	return files
}

// NATIVE flow_batch_visits/org.tsv deleteMany and flow_parent_counter/org.tsv:2-13
// istest 50.0 62.0 67.0 68.0 charge one statement and one query for an element
// and all interviews of a batch. The other elements are charged alike. v0.5.4 charged nothing for a flow before a delete, so a statement for
// each record ended deletes that it accepted.
func TestFlowElementsShareOneStatement(t *testing.T) {
	index := newConformanceProjectCache(t).index(t, "62.0", flowChargeFiles())
	run := Run(index, Options{NoDiskCache: true, Parallelism: 2})
	passed := 0
	for _, suite := range run.Suites {
		for _, c := range suite.Cases {
			if c.Problem != nil {
				t.Errorf("%s.%s: %s", c.ClassName, c.MethodName, c.Problem.Message)
				continue
			}
			passed++
		}
	}
	if passed != 66 {
		t.Errorf("passed %d", passed)
	}
}
