package automation

import "testing"

// The value of a filter as the loader gives it to the engine: a formula resource by its
// expression, a field of $Record beside a variable of the same name, a fixed number.
func TestFlowFilterValueIsNamedForTheEngine(t *testing.T) {
	filter := func(value string) string {
		return `<filters><field>Name</field><operator>EqualTo</operator><value>` + value + `</value></filters>`
	}
	data := `<Flow xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>62.0</apiVersion><status>Active</status><processType>AutoLaunchedFlow</processType>
<start><connector><targetReference>Get</targetReference></connector><object>Gadget__c</object><recordTriggerType>Create</recordTriggerType><triggerType>RecordAfterSave</triggerType></start>
<formulas><name>Double</name><dataType>Number</dataType><expression>{!$Record.Num__c} * 2</expression></formulas>
<formulas><name>Clash</name><dataType>String</dataType><expression>{!$Record.Name} &amp; "x"</expression></formulas>
<variables><name>Name</name><dataType>String</dataType><isCollection>false</isCollection></variables>
<recordLookups><name>Get</name><object>Gadget__c</object><filterLogic>1 AND (2 OR 3 OR 4)</filterLogic>` +
		filter(`<elementReference>Double</elementReference>`) + filter(`<elementReference>$Record.Name</elementReference>`) + filter(`<numberValue>9.0</numberValue>`) + filter(`<elementReference>Clash</elementReference>`) +
		`<getFirstRecordOnly>true</getFirstRecordOnly><storeOutputAutomatically>true</storeOutputAutomatically></recordLookups></Flow>`
	flow, diagnostics, err := compileFlowSource("Named.flow-meta.xml", []byte(data), "", "62.0", nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(flow.Rules) != 1 {
		t.Fatalf("%d rules, %v", len(flow.Rules), diagnostics)
	}
	for _, step := range flow.Rules[0].Steps {
		if step.Kind != "recordLookup" {
			continue
		}
		lookup := step.RecordLookup
		if lookup.CriteriaLogic != "1 AND (2 OR 3 OR 4)" || len(lookup.Criteria) != 4 {
			t.Fatalf("lookup %+v", lookup)
		}
		if got := lookup.Criteria[0]; got.Formula != "Num__c * 2" || !got.Certain || got.UnreadReference != "" {
			t.Errorf("formula resource: %+v", got)
		}
		if got := lookup.Criteria[1]; got.SourceField != "$Record.Name" {
			t.Errorf("field beside a variable: %+v", got)
		}
		if got := lookup.Criteria[2]; got.Fixed != "number" || got.Value != "9.0" {
			t.Errorf("number: %+v", got)
		}
		if got := lookup.Criteria[3]; got.Formula != "" || got.SourceField+got.UnreadReference != "Clash" {
			t.Errorf("formula that names both: %+v", got)
		}
		return
	}
	t.Fatalf("no lookup in %+v, %v", flow, diagnostics)
}
