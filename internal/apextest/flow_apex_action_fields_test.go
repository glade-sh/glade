package apextest

import "testing"

// The same object reaches an action as a record, a nested field and a list
// member. Count must replace the field that the formula and the action read.
func TestFlowApexActionFields(t *testing.T) {
	classes := map[string]string{
		"LineValue":     "public class LineValue { @AuraEnabled public String title; @AuraEnabled public Integer units; }",
		"EnvelopeValue": "public class EnvelopeValue { @AuraEnabled public LineValue child; }",
		"ReadLines": `public class ReadLines {
            public class Request {
                @InvocableVariable public LineValue item;
                @InvocableVariable public LineValue original;
                @InvocableVariable public List<LineValue> items;
                @InvocableVariable public Integer computed;
            }
            public class Reply {
                @InvocableVariable public String summary;
                @InvocableVariable public LineValue line;
                @InvocableVariable public List<LineValue> lines;
                @InvocableVariable public List<LineValue> emptyLines;
                @InvocableVariable public LineValue removed;
            }
            @InvocableMethod public static List<Reply> read(List<Request> requests) {
                Request r = requests[0];
                System.assertEquals('keep',r.original.title);
                System.assertEquals(9,r.original.units);
                Reply reply = new Reply();
                reply.line = r.item;
                reply.lines = r.items;
                reply.emptyLines = new List<LineValue>();
                reply.removed = null;
                reply.summary = r.item.title + '/' + r.item.units + '/' + r.items[0].title + '/' + r.computed;
                return new List<Reply>{reply};
            }
        }`,
	}
	const flow = `<Flow xmlns="http://soap.sforce.com/2006/04/metadata">
      <apiVersion>67.0</apiVersion><label>Review lines</label><processType>AutoLaunchedFlow</processType>
      <variables><name>box</name><apexClass>EnvelopeValue</apexClass><dataType>Apex</dataType><isInput>true</isInput><isOutput>true</isOutput></variables>
      <variables><name>items</name><apexClass>LineValue</apexClass><dataType>Apex</dataType><isInput>true</isInput><isCollection>true</isCollection></variables>
      <variables><name>original</name><apexClass>LineValue</apexClass><dataType>Apex</dataType><isInput>true</isInput></variables>
      <variables><name>returnedLine</name><apexClass>LineValue</apexClass><dataType>Apex</dataType><isOutput>true</isOutput></variables>
      <variables><name>returnedLines</name><apexClass>LineValue</apexClass><dataType>Apex</dataType><isCollection>true</isCollection><isOutput>true</isOutput></variables>
      <variables><name>cleared</name><apexClass>LineValue</apexClass><dataType>Apex</dataType><isInput>true</isInput><isOutput>true</isOutput></variables>
      <variables><name>replaced</name><apexClass>LineValue</apexClass><dataType>Apex</dataType><isCollection>true</isCollection><isInput>true</isInput><isOutput>true</isOutput></variables>
      <variables><name>computed</name><dataType>Number</dataType><scale>0</scale><isOutput>true</isOutput></variables>
      <formulas><name>ReadCount</name><dataType>Number</dataType><scale>0</scale><expression>{!box.child.units}</expression></formulas>
      <start><connector><targetReference>Measure</targetReference></connector></start><status>Active</status>
      <assignments><name>Measure</name><label>Measure</label>
        <assignmentItems><assignToReference>box.child.units</assignToReference><operator>AssignCount</operator><value><elementReference>items</elementReference></value></assignmentItems>
        <assignmentItems><assignToReference>computed</assignToReference><operator>Assign</operator><value><elementReference>ReadCount</elementReference></value></assignmentItems>
        <connector><targetReference>Send</targetReference></connector>
      </assignments>
      <actionCalls><name>Send</name><label>Send</label><actionName>ReadLines</actionName><actionType>apex</actionType>
        <inputParameters><name>original</name><value><elementReference>original</elementReference></value></inputParameters>
        <inputParameters><name>item</name><value><elementReference>box.child</elementReference></value></inputParameters>
        <inputParameters><name>items</name><value><elementReference>items</elementReference></value></inputParameters>
        <inputParameters><name>computed</name><value><elementReference>computed</elementReference></value></inputParameters>
        <outputParameters><assignToReference>cleared</assignToReference><name>removed</name></outputParameters>
        <outputParameters><assignToReference>replaced</assignToReference><name>emptyLines</name></outputParameters>
        <outputParameters><assignToReference>returnedLine</assignToReference><name>line</name></outputParameters>
        <outputParameters><assignToReference>returnedLines</assignToReference><name>lines</name></outputParameters>
        <outputParameters><assignToReference>box.child.title</assignToReference><name>summary</name></outputParameters>
      </actionCalls>
    </Flow>`
	checkApexStatements(t, "68.0", classes, map[string]string{"force-app/main/default/flows/ReviewLines.flow-meta.xml": flow}, `
        LineValue line = new LineValue();
        line.title = 'keep';
        line.units = 9;
        EnvelopeValue box = new EnvelopeValue();
        box.child = line;
        Flow.Interview i = Flow.Interview.createInterview('ReviewLines',new Map<String,Object>{'box'=>box,'original'=>line,'cleared'=>line,'replaced'=>new List<LineValue>{line},'items'=>new List<LineValue>{line}});
        i.start();
        EnvelopeValue result = (EnvelopeValue)i.getVariableValue('box');
        System.assertEquals(1,i.getVariableValue('computed'));
        System.assertEquals(1,result.child.units);
        System.assertEquals('keep/1/keep/1',result.child.title);
        LineValue returnedLine = (LineValue)i.getVariableValue('returnedLine');
        List<LineValue> returnedLines = (List<LineValue>)i.getVariableValue('returnedLines');
        System.assertEquals(null,i.getVariableValue('cleared'));
        System.assertEquals(0,((List<LineValue>)i.getVariableValue('replaced')).size());
        System.assertEquals(1,returnedLine.units);
        System.assertEquals(9,returnedLines[0].units);
        System.assertEquals('keep',line.title);
        System.assertEquals(9,box.child.units);
    `)
}
