package apextest

import (
	"fmt"
	"strings"
	"testing"
)

// Apex that a flow before a delete runs, through an action or a trigger on what
// the flow creates, sees each deleted record once, also if another record is
// refused. v0.5.4 ran the action once for each record and the trigger not at all,
// so a query in the trigger must not run for each record either.
func TestRefusedDeleteTakesStaticsBack(t *testing.T) {
	files := saveRepairFiles()
	objects := func(names ...string) {
		for _, name := range names {
			files[summaryRoot+"objects/"+name+"/"+name+".object-meta.xml"] = strings.ReplaceAll(files[summaryRoot+"objects/Rb__c/Rb__c.object-meta.xml"], "Rb__c", name)
		}
	}
	objects("SrcAct__c", "SrcTrg__c", "SrcPlain__c", "LogTrg__c", "LogPlain__c")
	log := func(object string) string {
		return `<recordCreates><name>Make</name><label>Make</label>` + flowAt + `<inputAssignments><field>Name</field><value><elementReference>$Record.Name</elementReference></value></inputAssignments><object>` + object + `</object></recordCreates>`
	}
	act := `<actionCalls><name>Act</name><label>Act</label>` + flowAt + `<actionName>RpAct</actionName><actionType>apex</actionType><flowTransactionModel>CurrentTransaction</flowTransactionModel><inputParameters><name>names</name><value><elementReference>$Record.Name</elementReference></value></inputParameters></actionCalls>`
	stop := `<customErrors><name>Stop</name><label>Stop</label>` + flowAt + `<customErrorMessages><errorMessage>stop</errorMessage><isFieldError>false</isFieldError></customErrorMessages></customErrors>`
	for source, first := range map[string][2]string{"SrcAct": {"Act", act}, "SrcTrg": {"Make", log("LogTrg__c")}, "SrcPlain": {"Make", log("LogPlain__c")}} {
		orderedFlow(files, source+"A", source+"__c", "RecordBeforeDelete", first[0], first[1], 1)
		orderedFlow(files, source+"B", source+"__c", "RecordBeforeDelete", "Stop", stop, 2)
		path := summaryRoot + "flows/" + source + "B.flow-meta.xml"
		files[path] = strings.Replace(files[path], `<object>`+source+`__c</object>`, `<filterLogic>and</filterLogic><filters><field>Name</field><operator>EqualTo</operator><value><stringValue>bad</stringValue></value></filters><object>`+source+`__c</object>`, 1)
	}
	saveRepairSource(files, "classes/RpSeen.cls", "ApexClass", `public class RpSeen {
    public class Holder { public List<String> names = new List<String>(); public Integer count = 0; }
    public static List<String> names = new List<String>();
    public static Set<String> unique = new Set<String>();
    public static Map<String, List<String>> byName = new Map<String, List<String>>{ 'all' => names };
    public static Holder holder = new Holder();
    public static Account row = new Account(NumberOfEmployees=0);
    public static Integer count = 0;
    public static void add(String name) {
        names.add(name); unique.add(name); byName.put(name, new List<String>{ name }); holder.names.add(name); holder.count++; row.NumberOfEmployees++; count++;
    }
    public static String text() {
        return names.size() + ' ' + unique.size() + ' ' + (byName.size() - 1) + ' ' + byName.get('all').size() + ' ' + holder.names.size() + ' ' + holder.count + ' ' + row.NumberOfEmployees + ' ' + count;
    }
}`)
	saveRepairSource(files, "classes/RpAct.cls", "ApexClass", `public class RpAct { @InvocableMethod public static void act(List<String> names) { for (String name : names) RpSeen.add(name); } }`)
	saveRepairSource(files, "triggers/LogSeen.trigger", "ApexTrigger", `trigger LogSeen on LogTrg__c (before insert) { Integer n = [SELECT COUNT() FROM Rb__c]; for (LogTrg__c r : Trigger.new) RpSeen.add(r.Name); }`)
	body := `@IsTest private class RpTest {
    // used: the class was in use before the delete, and this code holds its lists.
    static void go(String source, Integer n, Boolean bad, Boolean used, String charged) {
        Schema.SObjectType t = Schema.getGlobalDescribe().get(source);
        List<SObject> rows = new List<SObject>();
        for (Integer i = 0; i < n; i++) { SObject r = t.newSObject(); r.put('Name', bad && i == n / 2 ? 'bad' : 'r' + i); rows.add(r); }
        insert rows;
        List<String> held; Set<String> keys;
        if (used) { RpSeen.add('before'); held = RpSeen.names; keys = RpSeen.byName.keySet(); }
        Test.startTest();
        Integer s = Limits.getDmlStatements(), q = Limits.getQueries(), ok = 0;
        for (Database.DeleteResult r : Database.delete(rows, false)) if (r.isSuccess()) ok++; else System.assertEquals('stop', r.getErrors()[0].getMessage());
        s = Limits.getDmlStatements() - s; q = Limits.getQueries() - q;
        Test.stopTest();
        System.assertEquals(bad ? n - 1 : n, ok);
        System.assertEquals(charged, 'S=' + s + ' Q=' + q);
        Integer seen = source == 'SrcPlain__c' ? 0 : n;
        if (used) seen++;
        List<String> same = new List<String>(); for (Integer i = 0; i < 8; i++) same.add(String.valueOf(seen));
        System.assertEquals(String.join(same, ' '), RpSeen.text());
        if (used) { System.assertEquals(seen, held.size()); System.assertEquals(seen + 1, keys.size()); held.add('after'); System.assertEquals(seen + 1, RpSeen.names.size()); }
    }
`
	cases := 0
	for _, source := range []string{"SrcAct", "SrcTrg", "SrcPlain"} {
		for _, n := range []int{1, 2, 200, 201} {
			for _, bad := range []bool{false, true} {
				if n == 1 && bad {
					continue
				}
				batches := (n + 199) / 200
				statements, queries := 1, 0
				if source != "SrcAct" {
					statements += batches
				}
				if source == "SrcTrg" {
					queries = batches
					if bad {
						// The refused record runs its flows at its own place,
						// and parts the others.
						queries += 1 + min(n-2, 1)
					}
				}
				for _, used := range []bool{false, true} {
					body += fmt.Sprintf("    @IsTest static void %s_%d_%t_%t() { go('%s__c', %d, %t, %t, 'S=%d Q=%d'); }\n", source, n, bad, used, source, n, bad, used, statements, queries)
					cases++
				}
			}
		}
	}
	saveRepairSource(files, "classes/RpTest.cls", "ApexClass", body+"}")
	checkSummaryCases(t, files, cases)
}
