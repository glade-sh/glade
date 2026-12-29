package apextest

import (
	"fmt"
	"strings"
	"testing"
)

// Get, Update and Delete Records with a filter on a formula field of the records, which
// Glade does not calculate: no record is found by it. Where only an empty field fits, the
// save fails with an error that names the field. Up to 0.5.4 Not Equal To found every
// record. Is Null in Get Records follows its Boolean, and text has no case.
//
// NATIVE captures flow-filter-operators xTxt_* isNullUnset and Txt_NotEqualTo_* litABC
// istest 50.0 62.0 67.0 68.0.
func TestFlowFilterOnAFormulaField(t *testing.T) {
	for _, api := range []string{"49.0", "62.0"} {
		t.Run(api, func(t *testing.T) {
			files := unreadFilterFiles()
			summaryField(files, "Rp__c", "Base__c", `<length>80</length><type>Text</type>`)
			summaryField(files, "Rp__c", "Calc__c", `<formula>Base__c</formula><type>Text</type>`)
			body, cases := "", 0
			fails := map[string]bool{}
			for _, c := range []struct{ name, field, op, value, left string }{
				{"EqualNone", "Calc__c", "EqualTo", `<elementReference>none</elementReference>`, "Get Update"},
				{"NotNone", "Calc__c", "NotEqualTo", `<elementReference>none</elementReference>`, ""},
				{"EqualRecord", "Calc__c", "EqualTo", `<elementReference>$Record.Name</elementReference>`, ""},
				{"NotRecord", "Calc__c", "NotEqualTo", `<elementReference>$Record.Name</elementReference>`, "Get Update Delete"},
				{"NotFixed", "Calc__c", "NotEqualTo", `<stringValue>x</stringValue>`, "Get Update Delete"},
				{"NullFlag", "Base__c", "IsNull", `<elementReference>flag</elementReference>`, "bare"},
				{"NotCase", "Base__c", "NotEqualTo", `<stringValue>X</stringValue>`, "same"},
				{"NotRecordCase", "Base__c", "NotEqualTo", `<elementReference>$Record.Name</elementReference>`, "same"},
			} {
				for _, kind := range []string{"Get", "Update", "Delete"} {
					mode, left := kind+c.name, c.left
					if c.field == "Calc__c" {
						fails[mode], left = strings.Contains(c.left, kind), "bare other same"
					}
					unreadFilterFlow(files, mode, kind, c.field, c.op, c.value)
					path := summaryRoot + "flows/F" + mode + ".flow-meta.xml"
					files[path] = strings.Replace(files[path], `<start>`, `<variables><name>flag</name><dataType>Boolean</dataType><isCollection>false</isCollection><isInput>false</isInput><isOutput>false</isOutput></variables><start>`, 1)
					body += fmt.Sprintf("    @IsTest static void %s() { targets('%s', '%s'); }\n", mode, mode, left)
					cases++
				}
			}
			saveRepairSource(files, "classes/RpTest.cls", "ApexClass", `@IsTest private class RpTest {
    static void targets(String mode, String want) {
        insert new List<Rp__c>{ new Rp__c(Name='same', Base__c='x'), new Rp__c(Name='other', Base__c='y'), new Rp__c(Name='bare') };
        insert new Rb__c(Name='X', Mode__c=mode);
        System.assertEquals(0, [SELECT COUNT() FROM Rg__c], 'a fault');
        List<String> left = new List<String>(); for (Rp__c r : [SELECT Name FROM Rp__c WHERE Note__c = null ORDER BY Name]) left.add(r.Name);
        System.assertEquals(want, String.join(left, ' '));
    }
`+body+`}`)
			meta := summaryRoot + "classes/RpTest.cls-meta.xml"
			files[meta] = strings.Replace(files[meta], "62.0", api, 1)
			passed := 0
			for _, suite := range Run(newConformanceProjectCache(t).index(t, "62.0", files), Options{NoDiskCache: true}).Suites {
				for _, row := range suite.Cases {
					if fails[row.MethodName] {
						if row.Problem == nil || !strings.Contains(row.Problem.Message, "filters by Rp__c.Calc__c, which Glade does not calculate for a filter") {
							t.Errorf("%s: want an error that names the field, got %+v", row.MethodName, row.Problem)
							continue
						}
					} else if row.Problem != nil {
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
