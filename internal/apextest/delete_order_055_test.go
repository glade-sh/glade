package apextest

import (
	"fmt"
	"strings"
	"testing"
)

// A flow or a restricting lookup keeps a record from going before its children.
// One list deletes in its order, as v0.5.4 did: a parent before its children
// stays, one behind them goes. The names are shapes of the list, see go below.
func TestDeleteWithFlowsKeepsTheOrderOfTheList(t *testing.T) {
	files := saveRepairFiles()
	for name, constraint := range map[string]string{"Node__c": "SetNull", "Rest__c": "Restrict", "Log__c": ""} {
		files[summaryRoot+"objects/"+name+"/"+name+".object-meta.xml"] = strings.ReplaceAll(files[summaryRoot+"objects/Rb__c/Rb__c.object-meta.xml"], "Rb__c", name)
		if constraint != "" {
			summaryField(files, name, "Parent__c", `<deleteConstraint>`+constraint+`</deleteConstraint><referenceTo>`+name+`</referenceTo><relationshipLabel>Children</relationshipLabel><relationshipName>Children</relationshipName><type>Lookup</type>`)
		}
	}
	orderedFlow(files, "NodeGuard", "Node__c", "RecordBeforeDelete", "Find", `<customErrors><name>Stop</name><label>Stop</label><locationX>0</locationX><locationY>0</locationY><customErrorMessages><errorMessage>has children</errorMessage><isFieldError>false</isFieldError></customErrorMessages></customErrors><decisions><name>Any</name><label>Any</label><locationX>0</locationX><locationY>0</locationY><defaultConnectorLabel>None</defaultConnectorLabel><rules><name>Yes</name><conditionLogic>and</conditionLogic><conditions><leftValueReference>Find</leftValueReference><operator>IsNull</operator><rightValue><booleanValue>false</booleanValue></rightValue></conditions><connector><targetReference>Stop</targetReference></connector><label>Yes</label></rules></decisions><recordLookups><name>Find</name><label>Find</label><locationX>0</locationX><locationY>0</locationY><connector><targetReference>Any</targetReference></connector><filterLogic>and</filterLogic><filters><field>Parent__c</field><operator>EqualTo</operator><value><elementReference>$Record.Id</elementReference></value></filters><getFirstRecordOnly>true</getFirstRecordOnly><object>Node__c</object><storeOutputAutomatically>true</storeOutputAutomatically></recordLookups>`, 1)
	orderedFlow(files, "RestLog", "Rest__c", "RecordBeforeDelete", "Make", `<recordCreates><name>Make</name><label>Make</label><locationX>0</locationX><locationY>0</locationY><inputAssignments><field>Name</field><value><elementReference>$Record.Name</elementReference></value></inputAssignments><object>Log__c</object></recordCreates>`, 1)
	body := `@IsTest private class DeleteOrderTest {
    // shape: p and q are parents, each a one child of p, each b one child of q; A and B are as many as fill the list.
    static void go(String obj, String shape, Integer n, Boolean atomic) {
        Schema.SObjectType t = Schema.getGlobalDescribe().get(obj);
        SObject p = t.newSObject(), q = t.newSObject(); p.put('Name', 'p'); q.put('Name', 'q'); insert new List<SObject>{ p, q };
        Integer groups = 0, singles = 0;
        for (String c : shape.split('')) if (c == 'A' || c == 'B') groups++; else singles++;
        List<SObject> rows = new List<SObject>(), kids = new List<SObject>();
        for (String c : shape.split('')) {
            if (c == 'p') { rows.add(p); continue; }
            if (c == 'q') { rows.add(q); continue; }
            for (Integer i = 0; i < (c == 'A' || c == 'B' ? (n - singles) / groups : 1); i++) { SObject k = t.newSObject(); k.put('Name', 'k' + rows.size()); k.put('Parent__c', c.toLowerCase() == 'a' ? p.Id : q.Id); rows.add(k); kids.add(k); }
        }
        insert kids;
        // What the order of the list gives.
        List<Boolean> expected = new List<Boolean>(); Set<Id> gone = new Set<Id>(); Integer firstBad = -1;
        for (Integer i = 0; i < rows.size(); i++) {
            Boolean ok = true;
            for (SObject k : kids) if (k.get('Parent__c') == rows[i].Id && !gone.contains(k.Id)) { ok = false; break; }
            if (ok) gone.add(rows[i].Id); else if (firstBad < 0) firstBad = i;
            expected.add(ok);
        }
        Test.startTest();
        if (atomic) {
            Integer at = -1; Boolean children = true;
            try { delete rows; } catch (DmlException e) { at = e.getDmlIndex(0); children = e.getMessage().contains('has children') || String.valueOf(e.getDmlType(0)) == 'DELETE_FAILED'; }
            System.assertEquals(firstBad, at); System.assert(children);
            if (firstBad >= 0) gone.clear();
        } else {
            List<Database.DeleteResult> results = Database.delete(rows, false);
            for (Integer i = 0; i < rows.size(); i++) {
                System.assertEquals(expected[i], results[i].isSuccess(), 'row ' + i);
                System.assertEquals(rows[i].Id, results[i].getId());
                if (!expected[i]) System.assert(results[i].getErrors()[0].getMessage().contains('has children') || results[i].getErrors()[0].getStatusCode() == StatusCode.DELETE_FAILED);
            }
        }
        Test.stopTest();
        Set<Id> left = new Set<Id>(); for (SObject r : Database.query('SELECT Id FROM ' + obj)) left.add(r.Id);
        for (SObject r : rows) System.assertEquals(!gone.contains(r.Id), left.contains(r.Id), r.get('Name'));
        if (obj == 'Rest__c') System.assertEquals(gone.size(), [SELECT COUNT() FROM Log__c]);
    }
`
	cases := 0
	for _, object := range []string{"Node", "Rest"} {
		for _, shape := range []string{"pA", "Ap", "ApA", "pAqB", "ApqB", "pqAB", "apabqb"} {
			for _, n := range []int{max(3, len(shape)), 201} {
				for _, atomic := range []bool{true, false} {
					body += fmt.Sprintf("    @IsTest static void m%d() { go('%s__c', '%s', %d, %t); }\n", cases, object, shape, n, atomic)
					cases++
				}
			}
		}
	}
	saveRepairSource(files, "classes/DeleteOrderTest.cls", "ApexClass", body+"}")
	checkSummaryCases(t, files, cases)
}
