package apextest

import (
	"fmt"
	"strings"
	"testing"
)

// The filters of Get, Update and Delete Records for which no captured row of Salesforce
// proves an answer. Each is answered as release 0.5.4 answered it, so that a flow finds
// no record that it did not find before. Where 0.5.4 found a record only because it took
// a value that it could not read, or a calculated field without a stored value, for
// empty, the element fails with an error that names it. An element that found nothing
// goes on. The cases are those of the two reviews of the first repairs.
//
// NATIVE flow-filter-operators/letters-ijk/run2 K_Pct_Eq_recPg for the Percent formula
// of $Record that a filter reads.
//
// "same" has the text x, "other" has y and "bare" has none. left names the records that
// the element does not find; "fails" stands for the error of a value that Glade cannot
// read, and "refused" for the criteria that 0.5.4 did not support.
func TestFlowFiltersWithoutARowAnswerAsBefore(t *testing.T) {
	const all = "bare other same"
	none := `<elementReference>none</elementReference>`
	for _, api := range []string{"49.0", "62.0"} {
		t.Run(api, func(t *testing.T) {
			files := unreadFilterFiles()
			summaryField(files, "Rp__c", "Base__c", `<length>80</length><type>Text</type>`)
			summaryField(files, "Rp__c", "Calc__c", `<formula>Base__c</formula><type>Text</type>`)
			summaryField(files, "Rp__c", "Bad__c", `<formula>NOSUCHFUNCTION(Base__c)</formula><type>Text</type>`)
			summaryField(files, "Rp__c", "Outer__c", `<formula>Bad__c</formula><type>Text</type>`)
			summaryField(files, "Rp__c", "Pct__c", `<precision>12</precision><scale>2</scale><type>Percent</type>`)
			summaryField(files, "Rp__c", "PctCalc__c", `<formula>0.05</formula><precision>12</precision><scale>2</scale><type>Percent</type>`)
			summaryField(files, "Rp__c", "Pick__c", `<type>Picklist</type><valueSet><valueSetDefinition><sorted>false</sorted><value><fullName>Xa</fullName><default>false</default><label>Zoo</label></value><value><fullName>Beta</fullName><default>false</default><label>Beta</label></value></valueSetDefinition></valueSet>`)
			summaryField(files, "Rp__c", "Up__c", `<referenceTo>Rp__c</referenceTo><relationshipLabel>Downs</relationshipLabel><relationshipName>Downs</relationshipName><type>Lookup</type>`)
			summaryField(files, "Rb__c", "OrgName__c", `<formula>$Organization.Name</formula><type>Text</type>`)
			summaryField(files, "Rb__c", "Pg__c", `<formula>0.05</formula><precision>12</precision><scale>2</scale><type>Percent</type>`)
			body, cases := "", 0
			for _, c := range []struct {
				name, field, op, value string
				get, update, delete    string
			}{
				// A text formula that differs only in case: 0.5.4 took the formula for empty
				// and found every record.
				{"CaseFormula", "Calc__c", "NotEqualTo", `<stringValue>X</stringValue>`, "fails", "fails", "fails"},
				// A formula whose own formula cannot be calculated, against an empty value.
				{"NestedBad", "Outer__c", "EqualTo", none, "fails", "fails", all},
				// A text formula with Greater Than.
				{"FormulaGreater", "Calc__c", "GreaterThan", none, "refused", "refused", all},
				// A Percent formula as the filtered field: 0.5.4 did not calculate it.
				{"PercentTarget", "PctCalc__c", "EqualTo", `<numberValue>5</numberValue>`, all, all, all},
				// Not In with a collection in Delete Records: 0.5.4 took the collection for
				// an empty text and found every record with a text.
				{"NotInList", "Base__c", "NotIn", `<elementReference>list</elementReference>`, "", "", "fails"},
				// The same on a formula field: 0.5.4 found nothing.
				{"NotInFormula", "Calc__c", "NotIn", `<elementReference>list</elementReference>`, "", "", all},
				// A formula with a global variable as the value: 0.5.4 took it for empty.
				{"GlobalFormula", "Base__c", "EqualTo", `<elementReference>$Record.OrgName__c</elementReference>`, "fails", "fails", all},
				// A picklist whose label differs from its value, with Starts With.
				{"PickLabel", "Pick__c", "StartsWith", `<elementReference>given</elementReference>`, "refused", "refused", "refused"},
				// A number with a value in a comparison of text.
				{"DecimalPrefix", "Base__c", "StartsWith", `<elementReference>num</elementReference>`, "refused", "refused", "refused"},
				// A field of a parent: the loader keeps only the field, and 0.5.4 compared it
				// with regard to case.
				{"Related", "Up__r.Base__c", "NotEqualTo", `<stringValue>X</stringValue>`, "", "", ""},
				// A Percent formula of $Record of 0.05 as the value reads 5.
				{"PercentValue", "Pct__c", "EqualTo", `<elementReference>$Record.Pg__c</elementReference>`, "bare other", "", ""},
			} {
				for kind, left := range map[string]string{"Get": c.get, "Update": c.update, "Delete": c.delete} {
					if left == "" && c.name != "Related" {
						continue
					}
					mode := kind + c.name
					unreadFilterFlow(files, mode, kind, c.field, c.op, c.value)
					path := summaryRoot + "flows/F" + mode + ".flow-meta.xml"
					flow := strings.Replace(files[path], `<start>`, `<variables><name>list</name><dataType>String</dataType><isCollection>true</isCollection><isInput>false</isInput><isOutput>false</isOutput></variables><variables><name>num</name><dataType>Number</dataType><isCollection>false</isCollection><isInput>false</isInput><isOutput>false</isOutput><scale>1</scale><value><numberValue>9.5</numberValue></value></variables><start>`, 1)
					files[path] = strings.Replace(flow, `</assignmentItems><connector>`, `</assignmentItems><assignmentItems><assignToReference>list</assignToReference><operator>Add</operator><value><stringValue>x</stringValue></value></assignmentItems><connector>`, 1)
					body += fmt.Sprintf("    @IsTest static void %s() { targets('%s', '%s'); }\n", mode, mode, left)
					cases++
				}
			}
			saveRepairSource(files, "classes/RpTest.cls", "ApexClass", `@IsTest private class RpTest {
    static void targets(String mode, String want) {
        insert new List<Rp__c>{ new Rp__c(Name='same', Base__c='x', Pct__c=5, Pick__c='Xa'), new Rp__c(Name='other', Base__c='y', Pct__c=7, Pick__c='Beta'), new Rp__c(Name='bare') };
        insert new Rb__c(Name='X', Mode__c=mode);
        String fault = ''; for (Rg__c g : [SELECT Text__c FROM Rg__c]) fault = g.Text__c == null ? 'a fault' : g.Text__c;
        if (want == 'fails') { System.assert(fault.contains('which Glade cannot read'), 'fault: ' + fault); return; }
        if (want == 'refused') { System.assert(fault.contains('unsupported criteria'), 'fault: ' + fault); return; }
        System.assertEquals('', fault);
        List<String> left = new List<String>(); for (Rp__c r : [SELECT Name FROM Rp__c WHERE Note__c = null ORDER BY Name]) left.add(r.Name);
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
