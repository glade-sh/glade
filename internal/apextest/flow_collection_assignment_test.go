package apextest

import (
	"os"
	"strings"
	"testing"
)

func TestFlowCountsAssignedApexCollection(t *testing.T) {
	const path = "force-app/main/default/flows/Echo_Things.flow-meta.xml"
	source, err := os.ReadFile("testdata/conformance/flow_inputs_by_case_types/" + path)
	if err != nil {
		t.Fatal(err)
	}
	flow := strings.Replace(string(source), "</assignments>", `<assignmentItems><assignToReference>n</assignToReference><operator>AssignCount</operator>
        <value><elementReference>result</elementReference></value></assignmentItems>
        <connector><targetReference>Each</targetReference></connector></assignments>
        <loops><name>Each</name><label>Each</label><collectionReference>result</collectionReference><iterationOrder>Desc</iterationOrder>
        <nextValueConnector><targetReference>Visit</targetReference></nextValueConnector></loops>
        <assignments><name>Visit</name><label>Visit</label>
        <assignmentItems><assignToReference>seen</assignToReference><operator>Add</operator>
        <value><elementReference>Each.label</elementReference></value></assignmentItems>
        <connector><targetReference>Each</targetReference></connector></assignments>
        <variables><name>seen</name><dataType>String</dataType><isOutput>true</isOutput></variables>
        <variables><name>n</name><dataType>Number</dataType><isCollection>false</isCollection><isOutput>true</isOutput><scale>0</scale></variables>`, 1)
	checkApexStatements(t, "62.0", map[string]string{"EchoThing": `public class EchoThing { @AuraEnabled public String label; }`}, map[string]string{path: flow}, `
        EchoThing one = new EchoThing();
        one.label = 'first';
        EchoThing two = new EchoThing();
        two.label = 'second';
        List<EchoThing> seed = new List<EchoThing>{one, two};
        Flow.Interview i = Flow.Interview.createInterview('Echo_Things',new Map<String,Object>{'seed'=>seed});
        i.start();
        List<EchoThing> result = (List<EchoThing>) i.getVariableValue('result');
        System.assertEquals('first', result[0].label);
        System.assertEquals(2, result.size());
        System.assertEquals(2, i.getVariableValue('n'));
        System.assertEquals('secondfirst', i.getVariableValue('seen'));
    `)
}

func TestFlowEditedApexCollectionFieldAsText(t *testing.T) {
	files := map[string]string{
		"force-app/main/default/flows/Transform.flow-meta.xml": `<Flow xmlns="http://soap.sforce.com/2006/04/metadata">
        <apiVersion>62.0</apiVersion><label>Transform</label><processType>AutoLaunchedFlow</processType>
        <start><connector><targetReference>Each</targetReference></connector></start><status>Active</status>
        <variables><name>seed</name><apexClass>EchoThing</apexClass><dataType>Apex</dataType>
        <isCollection>true</isCollection><isInput>true</isInput></variables>
        <variables><name>result</name><apexClass>EchoThing</apexClass><dataType>Apex</dataType>
        <isCollection>true</isCollection><isOutput>true</isOutput></variables>
        <variables><name>edited</name><dataType>String</dataType><isOutput>true</isOutput></variables>
        <loops><name>Each</name><label>Each</label><collectionReference>seed</collectionReference>
        <iterationOrder>Asc</iterationOrder><nextValueConnector><targetReference>Edit</targetReference></nextValueConnector></loops>
        <assignments><name>Edit</name><label>Edit</label>
        <assignmentItems><assignToReference>Each.label</assignToReference><operator>Assign</operator>
        <value><stringValue>new</stringValue></value></assignmentItems>
        <assignmentItems><assignToReference>result</assignToReference><operator>Add</operator>
        <value><elementReference>Each</elementReference></value></assignmentItems>
        <assignmentItems><assignToReference>edited</assignToReference><operator>Assign</operator>
        <value><elementReference>Each.label</elementReference></value></assignmentItems>
        <connector><targetReference>Each</targetReference></connector></assignments></Flow>`,
	}
	checkApexStatements(t, "62.0", map[string]string{"EchoThing": `public class EchoThing { @AuraEnabled public String label; }`}, files, `
        EchoThing x = new EchoThing();
        x.label = 'old';
        Flow.Interview i = Flow.Interview.createInterview(
            'Transform', new Map<String,Object>{'seed'=>new List<EchoThing>{x}});
        i.start();
        System.assertEquals('new', i.getVariableValue('edited'));
        List<EchoThing> result = (List<EchoThing>)i.getVariableValue('result');
        System.assertEquals('new', result[0].label);
        System.assert(result[0] !== x);
        result[0].label = 'after';
        System.assertEquals('old', x.label);
    `)
}
