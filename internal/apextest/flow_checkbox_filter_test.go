package apextest

import (
	"fmt"
	"strings"
	"testing"
)

// A checkbox compared with an empty Boolean: Equal To finds no record and Not Equal To
// the checked one only, for each element that filters and each value that can be empty.
// An element that finds nothing goes on, but Delete Records takes its fault path. With a value that is set each finds its records.
//
// Not Equal To holds for both values of $Record itself.
//
// NATIVE captures/delete-empty-filter box, boxPrior, boxNe and boxTrue istest 50.0 62.0
// 67.0 68.0, for the records that Delete Records leaves, and
// flow-filter-operators/empty-matrix B, F and H istest 62.0, and for Update Records
// flow-filter-operators/update-others run1 and run2 istest 62.0. Apex below 50.0 has no row.
func TestFlowCheckboxFilterWithAnEmptyBoolean(t *testing.T) {
	const look = `<recordLookups><name>Look</name><label>Look</label>` + flowAt + `<connector><targetReference>Do</targetReference></connector><filterLogic>and</filterLogic><filters><field>Name</field><operator>EqualTo</operator><value><stringValue>nobody</stringValue></value></filters><getFirstRecordOnly>true</getFirstRecordOnly><object>Rp__c</object><storeOutputAutomatically>true</storeOutputAutomatically></recordLookups>`
	const flag = `<variables><name>flag</name><dataType>Boolean</dataType><isCollection>false</isCollection><isInput>false</isInput><isOutput>false</isOutput></variables>`
	for _, api := range []string{"49.0", "50.0", "62.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			files := unreadFilterFiles()
			summaryField(files, "Rb__c", "Box__c", `<defaultValue>false</defaultValue><type>Checkbox</type>`)
			insert, read := "insert ", ""
			if api == "68.0" { // User mode is the default there.
				insert, read = "insert as system ", " WITH SYSTEM_MODE"
			}
			body, cases := "", 0
			for source, value := range map[string]string{"Unset": "flag", "Prior": "$Record__Prior.Box__c", "Got": "Look.Box__c", "Set": "$Record.Box__c"} {
				for _, op := range []string{"EqualTo", "NotEqualTo"} {
					for _, kind := range []string{"Get", "Update", "Delete", "Own"} {
						if kind == "Own" && source == "Set" {
							continue // A field always equals itself.
						}
						mode, call := kind+op+source, "targets"
						want := map[string]string{"EqualTo": "checked clear", "NotEqualTo": "clear"}[op]
						if source == "Set" { // The source record is checked.
							want = map[string]string{"EqualTo": "clear", "NotEqualTo": "checked"}[op]
						}
						path := summaryRoot + "flows/F" + mode + ".flow-meta.xml"
						swap := func(old, new string) {
							if !strings.Contains(files[path], old) {
								t.Fatalf("%s has no %s", mode, old)
							}
							files[path] = strings.Replace(files[path], old, new, 1)
						}
						if kind == "Own" {
							call, want = "own", map[string]string{"EqualTo": "checked clear", "NotEqualTo": "hit hit"}[op]
							orderedFlow(files, "F"+mode, "Rb__c", "RecordAfterSave", "Look", `<recordUpdates><name>Do</name><label>Do</label>`+flowAt+`<filterLogic>and</filterLogic><filters><field>Box__c</field><operator>`+op+`</operator><value><elementReference>`+value+`</elementReference></value></filters><inputAssignments><field>Name</field><value><stringValue>hit</stringValue></value></inputAssignments><inputReference>$Record</inputReference></recordUpdates>`, 1)
							swap(`<object>Rb__c</object><recordTriggerType>`, `<filterLogic>and</filterLogic><filters><field>Mode__c</field><operator>EqualTo</operator><value><stringValue>`+mode+`</stringValue></value></filters><object>Rb__c</object><recordTriggerType>`)
						} else {
							unreadFilterFlow(files, mode, kind, "Box__c", op, `<elementReference>`+value+`</elementReference>`)
							swap(`<targetReference>Do</targetReference></connector></assignments>`, `<targetReference>Look</targetReference></connector></assignments>`)
						}
						swap(`<start>`, look+flag+`<start>`)
						if source == "Prior" {
							swap(`<recordTriggerType>Create</recordTriggerType>`, `<recordTriggerType>CreateAndUpdate</recordTriggerType>`)
						}
						if kind == "Delete" && op == "EqualTo" && source != "Set" && api != "49.0" {
							want = "none" // Since 0.5.6 a delete that finds nothing is a fault: boxFault, boxPriorFault.
						}
						body += fmt.Sprintf("    @IsTest static void %s() { %s('%s', '%s'); }\n", mode, call, mode, want)
						cases++
					}
				}
			}
			saveRepairSource(files, "classes/RpTest.cls", "ApexClass", `@IsTest private class RpTest {
    static void targets(String mode, String want) {
        `+insert+`new List<Rp__c>{ new Rp__c(Name='checked', Box__c=true), new Rp__c(Name='clear') };
        `+insert+`new Rb__c(Name='x', Mode__c=mode, Box__c=true);
        if (want == 'none') {
            System.assertEquals('No records in Salesforce match your delete criteria.', [SELECT Text__c FROM Rg__c`+read+`].Text__c);
            System.assertEquals(2, [SELECT COUNT() FROM Rp__c`+read+`]);
            return;
        }
        System.assertEquals(0, [SELECT COUNT() FROM Rg__c`+read+`], 'a fault');
        List<String> left = new List<String>(); for (Rp__c r : [SELECT Name FROM Rp__c WHERE Note__c = null`+read+` ORDER BY Name]) left.add(r.Name);
        System.assertEquals(want, String.join(left, ' '));
    }
    static void own(String mode, String want) {
        `+insert+`new List<Rb__c>{ new Rb__c(Name='checked', Mode__c=mode, Box__c=true), new Rb__c(Name='clear', Mode__c=mode) };
        List<String> left = new List<String>(); for (Rb__c r : [SELECT Name FROM Rb__c`+read+` ORDER BY Name]) left.add(r.Name);
        System.assertEquals(want, String.join(left, ' '));
    }
`+body+`}`)
			meta := summaryRoot + "classes/RpTest.cls-meta.xml"
			files[meta] = strings.Replace(files[meta], "62.0", api, 1)
			passed := 0
			for _, suite := range Run(newConformanceProjectCache(t).index(t, "62.0", files), Options{NoDiskCache: true}).Suites {
				for _, row := range suite.Cases {
					if row.Problem != nil {
						t.Errorf("%s: %s", row.MethodName, row.Problem.Message)
						continue
					}
					passed++
				}
			}
			if passed != cases {
				t.Errorf("%d of %d cases passed", passed, cases)
			}
		})
	}
}
