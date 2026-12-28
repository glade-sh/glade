package apextest

import (
	"fmt"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

// The code that deletes can hold a collection of a static variable too, in a
// variable, a field or an element. A flow's Apex changes the static variable in
// an attempt that is taken back. All of them have the content from before then,
// and share the next change.
func TestRefusedDeleteKeepsOneContentForAllHolders(t *testing.T) {
	restore := vm.SetSharedCollectionVerification(true)
	defer restore()
	files := saveRepairFiles()
	for _, name := range []string{"SrcTrg__c", "LogTrg__c"} {
		files[summaryRoot+"objects/"+name+"/"+name+".object-meta.xml"] = strings.ReplaceAll(files[summaryRoot+"objects/Rb__c/Rb__c.object-meta.xml"], "Rb__c", name)
	}
	orderedFlow(files, "SrcTrgA", "SrcTrg__c", "RecordBeforeDelete", "Make", `<recordCreates><name>Make</name><label>Make</label>`+flowAt+`<inputAssignments><field>Name</field><value><elementReference>$Record.Name</elementReference></value></inputAssignments><object>LogTrg__c</object></recordCreates>`, 1)
	orderedFlow(files, "SrcTrgB", "SrcTrg__c", "RecordBeforeDelete", "Stop", `<customErrors><name>Stop</name><label>Stop</label>`+flowAt+`<customErrorMessages><errorMessage>stop</errorMessage><isFieldError>false</isFieldError></customErrorMessages></customErrors>`, 2)
	path := summaryRoot + "flows/SrcTrgB.flow-meta.xml"
	files[path] = strings.Replace(files[path], `<object>SrcTrg__c</object>`, `<filterLogic>and</filterLogic><filters><field>Name</field><operator>EqualTo</operator><value><stringValue>bad</stringValue></value></filters><object>SrcTrg__c</object>`, 1)
	// Only the attempt makes the three records with one statement.
	saveRepairSource(files, "triggers/LogSeen.trigger", "ApexTrigger", `trigger LogSeen on LogTrg__c (before insert) { if (Trigger.new.size() == 3) { RpHold.whole++; RpHold.touch('x'); RpHold.touch('y'); } }`)

	type holder struct{ name, typ, value, change string }
	var holders []holder
	add := func(typ, change string, values ...string) {
		for _, value := range values {
			holders = append(holders, holder{fmt.Sprintf("h%d", len(holders)), typ, value, change})
		}
	}
	add("List<String>", "add(x)", "new List<String>{ 'a' }", "new List<String>()", "(List<String>) JSON.deserialize('[\"a\"]', List<String>.class)", "'a,b'.split(',')", "new List<String>(new Set<String>{ 'a' })")
	add("List<Object>", "add(x)", "(List<Object>) JSON.deserializeUntyped('[\"a\"]')", "(List<Object>) ((Map<String, Object>) JSON.deserializeUntyped('{\"k\":[1]}')).get('k')")
	add("List<Rp__c>", "add(new Rp__c(Name=x))", "[SELECT Id, Name FROM Rp__c]", "Database.query('SELECT Id, Name FROM Rp__c')", "(List<Rp__c>) JSON.deserialize('[{\"Name\":\"a\"}]', List<Rp__c>.class)")
	add("List<Schema.ChildRelationship>", "add(null)", "Rp__c.SObjectType.getDescribe().getChildRelationships()")
	add("List<Schema.RecordTypeInfo>", "add(null)", "Rp__c.SObjectType.getDescribe().getRecordTypeInfos()")
	add("Set<String>", "add(x)", "new Set<String>{ 'a' }", "new Set<String>()", "(Set<String>) JSON.deserialize('[\"a\"]', Set<String>.class)", "new Set<String>('a,b'.split(','))")
	add("Map<String, String>", "put(x, x)", "new Map<String, String>{ 'a' => 'a' }", "new Map<String, String>()", "(Map<String, String>) JSON.deserialize('{\"a\":\"a\"}', Map<String, String>.class)")
	add("Map<String, Object>", "put(x, x)", "(Map<String, Object>) JSON.deserializeUntyped('{\"k\":[1]}')", "new Rp__c(Name='a').getPopulatedFieldsAsMap().clone()")
	add("Map<String, Rp__c>", "put(x, new Rp__c(Name=x))", "new Map<String, Rp__c>([SELECT Id, Name FROM Rp__c])")
	add("Map<String, Schema.RecordTypeInfo>", "put(x, null)", "Rp__c.SObjectType.getDescribe().getRecordTypeInfosByName()")

	// An object is its own holder of the fields: the change is one of a field.
	objects := []holder{
		{"o0", "Rp__c", "new Rp__c(Name='a')", ""}, {"o1", "Rp__c", "[SELECT Id, Name FROM Rp__c]", ""},
		{"o2", "Rp__c", "(Rp__c) JSON.deserialize('{\"Name\":\"a\"}', Rp__c.class)", ""}, {"o3", "RpHold.Named", "new RpHold.Named()", ""},
		{"o4", "RpHold.Named", "(RpHold.Named) JSON.deserialize('{\"Name\":\"a\"}', RpHold.Named.class)", ""},
	}
	hold := "public class RpHold {\n    public class Named { public String Name = 'a'; }\n    public static Integer whole = 0;\n"
	box := "public class RpBox {\n"
	touch := ""
	body := `@IsTest private class RpTest {
    @TestSetup static void setup() { insert new Rp__c(Name='p'); }
    static void del() { del('bad', 2, 0); }
    static void del(String name, Integer gone, Integer whole) {
        List<SrcTrg__c> rows = new List<SrcTrg__c>{ new SrcTrg__c(Name='r0'), new SrcTrg__c(Name=name), new SrcTrg__c(Name='r2') }; insert rows;
        Integer ok = 0; for (Database.DeleteResult r : Database.delete(rows, false)) if (r.isSuccess()) ok++;
        System.assertEquals(gone, ok); System.assertEquals(whole, RpHold.whole, 'triggers with the whole batch that stand');
    }
    @IsTest static void nothingRefused() {
        RpHold.h0 = new List<String>(); List<String> local = RpHold.h0; del('r1', 3, 1);
        System.assertEquals(3, RpHold.h0.size()); System.assertEquals(3, local.size());
    }
`
	cases := 1
	for _, h := range holders {
		hold += fmt.Sprintf("    public static %s %s;\n", h.typ, h.name)
		box += fmt.Sprintf("    public %s %s;\n", h.typ, h.name)
		touch += fmt.Sprintf("        if (%s != null) %s.%s;\n", h.name, h.name, h.change)
		change := func(on string) string {
			return on + "." + strings.ReplaceAll(strings.ReplaceAll(h.change, "(x", "('z' + n"), "=x", "='z'") + ";"
		}
		change0 := func(on string) string { return strings.ReplaceAll(change(on), ", x)", ", 'z')") }
		places := map[string][2]string{
			"static":  {"", "RpHold." + h.name},
			"local":   {h.typ + " local = RpHold." + h.name + ";", "local"},
			"field":   {"RpBox box = new RpBox(); box." + h.name + " = RpHold." + h.name + ";", "box." + h.name},
			"element": {"List<" + h.typ + "> items = new List<" + h.typ + ">{ RpHold." + h.name + " };", "items[0]"},
			"entry":   {"Map<String, " + h.typ + "> entries = new Map<String, " + h.typ + ">{ 'k' => RpHold." + h.name + " };", "entries.get('k')"},
		}
		if strings.HasPrefix(h.typ, "Map<") {
			places["keys"] = [2]string{"Set<String> keys = RpHold." + h.name + ".keySet();", "keys"}
		}
		if h.change == "add(x)" && strings.HasPrefix(h.typ, "List") {
			// Changes that leave the size to the attempt's next step.
			touch += fmt.Sprintf("        if (%[1]s != null && x == 'y') { %[1]s.add(0, x); %[1]s.remove(1); %[1]s.addAll(new List<String>{ x }); %[1]s.set(0, 'set'); }\n", h.name)
		}
		order := []string{"static", "local", "field", "element", "entry", "keys"}
		for _, only := range append(order[1:], "all", "changed") {
			if only == "keys" && places["keys"][0] == "" {
				continue
			}
			var held []string
			for _, place := range order {
				if places[place][1] != "" && (place == "static" || place == only || only == "all" || only == "changed") {
					held = append(held, place)
				}
			}
			body += fmt.Sprintf("    @IsTest static void %s_%s() {\n        Integer n = 0; RpHold.%s = %s;\n", h.name, only, h.name, h.value)
			for _, place := range held {
				body += "        " + places[place][0] + "\n"
			}
			if only == "changed" {
				body += "        " + change0("RpHold."+h.name) + " n++;\n"
			}
			body += "        Integer size = RpHold." + h.name + ".size();\n        del();\n"
			check := func(when string) {
				for _, place := range held {
					body += fmt.Sprintf("        System.assertEquals(size, %s.size(), '%s: %s');\n", places[place][1], when, place)
				}
			}
			check("after the attempt")
			for _, place := range held {
				if place != "keys" {
					body += "        " + change0(places[place][1]) + " n++; size++;\n"
					check("after a change through " + place)
				}
			}
			body += "    }\n"
			cases++
		}
	}
	for _, h := range objects {
		hold += fmt.Sprintf("    public static %s %s;\n", h.typ, h.name)
		touch += fmt.Sprintf("        if (%s != null) %s.Name += x;\n", h.name, h.name)
		body += fmt.Sprintf(`    @IsTest static void %[1]s() {
        RpHold.%[1]s = %[3]s; %[2]s local = RpHold.%[1]s; List<%[2]s> items = new List<%[2]s>{ local }; Map<String, %[2]s> entries = new Map<String, %[2]s>{ 'k' => local };
        String name = local.Name; del();
        for (String more : new List<String>{ '', 'z' }) {
            RpHold.%[1]s.Name += more; name += more;
            System.assertEquals(name, RpHold.%[1]s.Name); System.assertEquals(name, local.Name); System.assertEquals(name, items[0].Name); System.assertEquals(name, entries.get('k').Name);
        }
        local.Name += '!'; System.assertEquals(name + '!', RpHold.%[1]s.Name);
    }
`, h.name, h.typ, h.value)
		cases++
	}
	// The class gives these their value, and nothing assigns them.
	seeds := map[string][2]string{"List<String>": {"new List<String>{ 'a' }", "add(x)"}, "Set<String>": {"new Set<String>{ 'a' }", "add(x)"}, "Map<String, String>": {"new Map<String, String>{ 'a' => 'a' }", "put(x, x)"}}
	for i, typ := range []string{"List<String>", "Set<String>", "Map<String, String>"} {
		name := fmt.Sprintf("s%d", i)
		seed := "        " + name + "." + seeds[typ][1] + ";\n"
		hold += fmt.Sprintf("    public static %s %s = %s;\n", typ, name, seeds[typ][0])
		touch += seed
		body += fmt.Sprintf(`    @IsTest static void %[1]s_seen() {
        %[2]s local = RpHold.%[1]s; List<%[2]s> items = new List<%[2]s>{ local }; del();
        System.assertEquals(1, RpHold.%[1]s.size()); System.assertEquals(1, local.size()); System.assertEquals(1, items[0].size());
        String x = 'z'; local.%[3]s; System.assertEquals(2, RpHold.%[1]s.size()); System.assertEquals(2, items[0].size());
        x = 'w'; RpHold.%[1]s.%[3]s; System.assertEquals(3, local.size()); System.assertEquals(3, items[0].size());
    }
    @IsTest static void %[1]s_unseen() { del(); System.assertEquals(1, RpHold.%[1]s.size()); }
`, name, typ, seeds[typ][1])
		cases += 2
	}
	saveRepairSource(files, "classes/RpHold.cls", "ApexClass", hold+"    public static void touch(String x) {\n"+touch+"    }\n}")
	saveRepairSource(files, "classes/RpBox.cls", "ApexClass", box+"}")
	saveRepairSource(files, "classes/RpTest.cls", "ApexClass", body+"}")
	for _, fault := range vm.SharedCollectionFaultsIn(func() { checkSummaryCases(t, files, cases) }) {
		t.Error(fault)
	}
}
