package apextest

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

// A formula on the left of a condition reads every field that it names: one that the
// record stores, a formula field, a field of the parent and a formula field of the parent.
// The record stores only the first. The answers follow flow_assign_routes/org.tsv brAfter
// for the formula field of the record and flow_parent_decisions/org.tsv for the parents.
func TestFlowDecisionFormulasReadEveryField(t *testing.T) {
	const ns = `xmlns="http://soap.sforce.com/2006/04/metadata"`
	root := t.TempDir()
	src := filepath.Join(root, "force-app/main/default")
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"62.0"}`)
	for _, object := range []string{"Row__c", "Par__c"} {
		dir := filepath.Join(src, "objects", object)
		writeFile(t, filepath.Join(dir, object+".object-meta.xml"), `<CustomObject `+ns+`><deploymentStatus>Deployed</deploymentStatus><label>`+object+`</label><nameField><label>Name</label><type>Text</type></nameField><pluralLabel>`+object+`</pluralLabel><sharingModel>ReadWrite</sharingModel></CustomObject>`)
		field := func(name, body string) {
			writeFile(t, filepath.Join(dir, "fields", name+".field-meta.xml"), `<CustomField `+ns+`><fullName>`+name+`</fullName><label>`+strings.TrimSuffix(name, "__c")+`</label>`+body+`</CustomField>`)
		}
		field("Num__c", `<precision>9</precision><scale>2</scale><type>Number</type>`)
		field("Calc__c", `<formula>Num__c * 2</formula><formulaTreatBlanksAs>BlankAsBlank</formulaTreatBlanksAs><precision>9</precision><scale>2</scale><type>Number</type>`)
		if object == "Row__c" {
			field("Up__c", `<referenceTo>Par__c</referenceTo><relationshipLabel>Rows</relationshipLabel><relationshipName>Rows</relationshipName><type>Lookup</type>`)
			field("Mode__c", `<length>40</length><type>Text</type>`)
			field("Out__c", `<length>40</length><type>Text</type>`)
		}
	}
	at := `<locationX>0</locationX><locationY>0</locationY>`
	to := func(tag, name string) string {
		return `<` + tag + `><targetReference>` + name + `</targetReference></` + tag + `>`
	}
	var methods strings.Builder
	for name, tc := range map[string]struct{ expression, after string }{
		"Stored":     {"{!$Record.Num__c} + 1", "yes no no"},
		"Calculated": {"{!$Record.Calc__c} + 1", "yes no no"},
		"Parent":     {"{!$Record.Up__r.Num__c} + 1", "yes no no"},
		"ParentCalc": {"{!$Record.Up__r.Calc__c} + 1", "yes no no"},
		"Variable":   {"{!$Record.Up__r.Num__c} + {!one}", "yes no no"},
		"Shadow":     {"{!$Record.Num__c} + {!Num__c}", "yes no no"}, // A variable with the name of the field.
	} {
		mark := func(answer string) string {
			return `<recordUpdates><name>` + answer + `</name><label>` + answer + `</label>` + at + `<inputAssignments><field>Out__c</field><value><stringValue>` + answer + `</stringValue></value></inputAssignments><inputReference>$Record</inputReference></recordUpdates>`
		}
		one := func(name string) string {
			return `<variables><name>` + name + `</name><dataType>Number</dataType><isCollection>false</isCollection><isInput>false</isInput><isOutput>false</isOutput><scale>0</scale><value><numberValue>1.0</numberValue></value></variables>`
		}
		writeFile(t, filepath.Join(src, "flows/F"+name+".flow-meta.xml"), `<Flow `+ns+`><apiVersion>62.0</apiVersion><decisions><name>D</name><label>D</label>`+at+to("defaultConnector", "no")+`<defaultConnectorLabel>no</defaultConnectorLabel><rules><name>R</name><conditionLogic>and</conditionLogic><conditions><leftValueReference>fx</leftValueReference><operator>GreaterThan</operator><rightValue><numberValue>5.0</numberValue></rightValue></conditions>`+to("connector", "yes")+`<label>R</label></rules></decisions><formulas><name>fx</name><dataType>Number</dataType><expression>`+tc.expression+`</expression><scale>2</scale></formulas><interviewLabel>F</interviewLabel><label>F</label><processType>AutoLaunchedFlow</processType>`+mark("yes")+mark("no")+`<start>`+at+to("connector", "D")+`<filterLogic>and</filterLogic><filters><field>Mode__c</field><operator>EqualTo</operator><value><stringValue>`+name+`</stringValue></value></filters><object>Row__c</object><recordTriggerType>Create</recordTriggerType><triggerType>RecordAfterSave</triggerType></start><status>Active</status>`+one("one")+one("Num__c")+`</Flow>`)
		fmt.Fprintf(&methods, "    @IsTest static void %s() { System.assertEquals('%s', go('%s')); }\n", name, tc.after, name)
	}
	writeFile(t, filepath.Join(src, "classes/FormulaFieldsTest.cls"), `@IsTest private class FormulaFieldsTest {
    // A record and its parent with 7, with -7, and an empty record without a parent.
    static String go(String mode) {
        List<Par__c> parents = new List<Par__c>{ new Par__c(Name = 'a', Num__c = 7), new Par__c(Name = 'b', Num__c = -7) };
        insert parents;
        List<Row__c> rows = new List<Row__c>{ new Row__c(Name = '1', Mode__c = mode, Num__c = 7, Up__c = parents[0].Id), new Row__c(Name = '2', Mode__c = mode, Num__c = -7, Up__c = parents[1].Id), new Row__c(Name = '3', Mode__c = mode) };
        insert rows;
        List<String> out = new List<String>();
        for (Row__c r : [SELECT Out__c FROM Row__c ORDER BY Name]) out.add(r.Out__c);
        return String.join(out, ' ');
    }
`+methods.String()+`}`)
	writeFile(t, filepath.Join(src, "classes/FormulaFieldsTest.cls-meta.xml"), `<ApexClass `+ns+`><apiVersion>62.0</apiVersion><status>Active</status></ApexClass>`)
	seen := 0
	for _, suite := range Run(loadTestIndex(t, root), Options{NoDiskCache: true}).Suites {
		for _, c := range suite.Cases {
			seen++
			if c.Problem != nil {
				t.Errorf("%s: %s", c.MethodName, c.Problem.ResultMessage())
			}
		}
	}
	if seen != 6 {
		t.Errorf("%d cases answered", seen)
	}
}
