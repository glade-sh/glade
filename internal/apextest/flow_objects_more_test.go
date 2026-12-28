package apextest

import "testing"

func TestFlowObjectsMoreNativeConformance(t *testing.T) {
	inBothTiers(t, func(t *testing.T) { compareCapturedAnswers(t, "flow_objects_more") })
}

// Compose the field and list edits through a typed interview. An edit copies
// the path to the field. Other references still name the same Apex object.
func TestFlowApexFieldAndListEdits(t *testing.T) {
	classes := map[string]string{
		"EntryValue":   "public class EntryValue { @AuraEnabled public String title; }",
		"SectionValue": "public class SectionValue { @AuraEnabled public EntryValue lead; @AuraEnabled public List<EntryValue> entries; }",
		"BookValue":    "public class BookValue { @AuraEnabled public SectionValue section; }",
	}
	const flow = `<Flow xmlns="http://soap.sforce.com/2006/04/metadata">
		<apiVersion>67.0</apiVersion><label>Revise</label><processType>AutoLaunchedFlow</processType>
		<variables><name>book</name><apexClass>BookValue</apexClass><dataType>Apex</dataType><isInput>true</isInput><isOutput>true</isOutput></variables>
		<variables><name>nextEntry</name><apexClass>EntryValue</apexClass><dataType>Apex</dataType><isInput>true</isInput></variables>
		<variables><name>heading</name><dataType>String</dataType><isOutput>true</isOutput></variables>
		<formulas><name>TitleText</name><dataType>String</dataType><expression>{!book.section.lead.title}</expression></formulas>
		<start><connector><targetReference>Edit</targetReference></connector></start><status>Active</status>
		<assignments><name>Edit</name><label>Edit</label>
			<assignmentItems><assignToReference>book.section.lead.title</assignToReference><operator>Assign</operator><value><stringValue>revised</stringValue></value></assignmentItems>
			<assignmentItems><assignToReference>book.section.entries</assignToReference><operator>Add</operator><value><elementReference>nextEntry</elementReference></value></assignmentItems>
			<assignmentItems><assignToReference>heading</assignToReference><operator>Assign</operator><value><elementReference>TitleText</elementReference></value></assignmentItems>
		</assignments>
	</Flow>`
	files := map[string]string{"force-app/main/default/flows/Revise.flow-meta.xml": flow}
	checkApexStatements(t, "66.0", classes, files, `
		EntryValue original = new EntryValue();
		original.title = 'first';
		BookValue b = new BookValue();
		b.section = new SectionValue();
		b.section.lead = original;
		b.section.entries = new List<EntryValue>{null,original,original};
		Flow.Interview i = new Flow.Interview.Revise(new Map<String,Object>{'book'=>b,'nextEntry'=>original});
		i.start();
		BookValue r = (BookValue)i.getVariableValue('book');
		System.assertEquals('revised', i.getVariableValue('heading'));
		System.assertEquals('revised', r.section.lead.title);
		System.assertEquals('first', original.title);
		System.assertEquals(3, b.section.entries.size());
		System.assertEquals(4, r.section.entries.size());
		System.assertEquals(null, r.section.entries[0]);
		System.assert(r.section.entries[1] === original);
		System.assert(r.section.entries[2] === original);
		System.assert(r.section.entries[3] !== original);
		r.section.entries[1].title = 'shared';
		System.assertEquals('shared', original.title);
		System.assertEquals('shared', r.section.entries[2].title);
		System.assertEquals('first', r.section.entries[3].title);
		System.assertEquals('revised', r.section.lead.title);
	`)
}
