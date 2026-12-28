package apextest

import (
	"fmt"
	"testing"
)

// An autolaunched interview is created and started at every class API version,
// by name and by its type. Local control: no row is needed for what Apex has
// offered since API 50.0.
func TestFlowInterviewStartsAtEveryVersion(t *testing.T) {
	files := map[string]string{"force-app/main/default/flows/Echo.flow-meta.xml": `<?xml version="1.0" encoding="UTF-8"?>
<Flow xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>62.0</apiVersion><interviewLabel>Echo</interviewLabel><label>Echo</label><processType>AutoLaunchedFlow</processType>
<assignments><name>Copy</name><label>Copy</label><locationX>0</locationX><locationY>0</locationY><assignmentItems><assignToReference>result</assignToReference><operator>Assign</operator><value><elementReference>given</elementReference></value></assignmentItems></assignments>
<start><locationX>0</locationX><locationY>0</locationY><connector><targetReference>Copy</targetReference></connector></start><status>Active</status>
<variables><name>given</name><dataType>String</dataType><isCollection>false</isCollection><isInput>true</isInput><isOutput>false</isOutput></variables>
<variables><name>result</name><dataType>String</dataType><isCollection>false</isCollection><isInput>false</isInput><isOutput>true</isOutput></variables></Flow>`}
	for version := 50; version <= 68; version++ {
		t.Run(fmt.Sprint(version), func(t *testing.T) {
			checkApexStatements(t, fmt.Sprintf("%d.0", version), map[string]string{}, files, `
                Flow.Interview one = Flow.Interview.createInterview('Echo', new Map<String,Object>{'given'=>'a'});
                one.start();
                System.assertEquals('a', one.getVariableValue('result'));
                Flow.Interview.Echo two = new Flow.Interview.Echo(new Map<String,Object>{'given'=>'b'});
                two.start();
                System.assertEquals('b', two.getVariableValue('result'));
                System.assertEquals('b', two.result);
            `)
		})
	}
}
