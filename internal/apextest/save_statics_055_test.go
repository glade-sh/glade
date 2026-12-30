package apextest

import (
	"fmt"
	"strings"
	"testing"
)

// If a record of a delete is refused, the others are tried once more without it.
// Apex that a flow before the delete runs, through an action or a trigger on what
// the flow creates, keeps the static variables of both attempts, and only the last
// attempt is charged.
// NATIVE flow_refused_delete/org.tsv istest 50.0 62.0 67.0 68.0, for the trigger.
func TestRefusedDeleteKeepsStatics(t *testing.T) {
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
        List<SObject> rows = (List<SObject>) Type.forName('List<' + source + '>').newInstance();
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
        Integer different = source == 'SrcPlain__c' ? 0 : n;
        Integer seen = different == 0 ? 0 : bad ? n + n - 1 : n;
        if (used) { seen++; different++; }
        System.assertEquals(String.join(new List<Object>{ seen, different, different, seen, seen, seen, seen, seen }, ' '), RpSeen.text());
        if (used) { System.assertEquals(seen, held.size()); System.assertEquals(different + 1, keys.size()); held.add('after'); System.assertEquals(seen + 1, RpSeen.names.size()); }
    }
`
	cases := 0
	for _, source := range []string{"SrcAct", "SrcTrg", "SrcPlain"} {
		for _, n := range []int{1, 2, 200, 201} {
			for _, bad := range []bool{false, true} {
				if n == 1 && bad {
					continue
				}
				deleted := n
				if bad {
					deleted--
				}
				batches := (deleted + 199) / 200
				statements, queries := 1, 0
				if source != "SrcAct" {
					statements += batches
				}
				if source == "SrcTrg" {
					queries = batches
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
