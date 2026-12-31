package apextest

import (
	"fmt"
	"strings"
	"testing"
)

// Filters that Glade compared in its own way up to 0.5.5. The value of each case is the names of the records
// that the element does not find; "none" stands for an element that finds nothing, "fails"
// for the error of a value that Glade cannot read, and "refused" for a filter that
// Salesforce does not save. NATIVE flow-filter-operators, the rows named beside the cases.
func TestFlowFiltersOfTheOldFallback(t *testing.T) {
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
				// A text formula is compared without regard to case (more-types Fx_*).
				{"CaseFormula", "Calc__c", "NotEqualTo", `<stringValue>X</stringValue>`, "same", "same", "same"},
				// A formula whose own formula cannot be calculated, against an empty value.
				{"NestedBad", "Outer__c", "EqualTo", none, "fails", "fails", "fails"},
				// A text has no Greater Than (deploy.tsv).
				{"FormulaGreater", "Calc__c", "GreaterThan", none, "refused", "refused", "refused"},
				// A Percent formula of 0.05 is 5 (letters-ijk K_Pf_*).
				{"PercentTarget", "PctCalc__c", "EqualTo", `<numberValue>5</numberValue>`, "", "", ""},
				// Not In with a collection (letters-ijk J_Txt_NotIn_* and J_Fx_NotIn_*).
				{"NotInList", "Base__c", "NotIn", `<elementReference>list</elementReference>`, "same", "same", "same"},
				{"NotInFormula", "Calc__c", "NotIn", `<elementReference>list</elementReference>`, "same", "same", "same"},
				// A formula with a global variable that Glade does not read, as the value.
				{"GlobalFormula", "Base__c", "EqualTo", `<elementReference>$Record.OrgName__c</elementReference>`, "fails", "fails", "fails"},
				// Starts With has to fit the value and the label of a picklist (Pck_StartsWith_*).
				{"PickLabel", "Pick__c", "StartsWith", `<elementReference>given</elementReference>`, "none", "none", "none"},
				// A number is in no text (checkbox-places N).
				{"DecimalPrefix", "Base__c", "StartsWith", `<elementReference>num</elementReference>`, "none", "none", "none"},
				// A field of a parent: Salesforce does not save such a flow.
				{"Related", "Up__r.Base__c", "NotEqualTo", `<stringValue>X</stringValue>`, "refused", "refused", "refused"},
				// A Percent formula of $Record of 0.05 as the value is 5 (letters-ijk K_Pct_Eq_recPg).
				{"PercentValue", "Pct__c", "EqualTo", `<elementReference>$Record.Pg__c</elementReference>`, "bare other", "bare other", "bare other"},
			} {
				for kind, left := range map[string]string{"Get": c.get, "Update": c.update, "Delete": c.delete} {
					if left == "none" {
						left = all
						if kind == "Delete" && api != "49.0" {
							left = "nothing" // A delete that finds nothing is a fault from Apex 50.0 on.
						}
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
        if (want == 'nothing') { System.assertEquals('No records in Salesforce match your delete criteria.', fault); return; }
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
