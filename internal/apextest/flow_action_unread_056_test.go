package apextest

import (
	"fmt"
	"strings"
	"testing"
)

// unreadActionFlow calls ActEcho or ActWrap with one value, after the save of a FiTrig__c
// of that kind, or from Apex when kind starts with Auto.
func unreadActionFlow(files map[string]string, kind, class, input, value, more string) {
	start := `<filterLogic>and</filterLogic><filters><field>Kind__c</field><operator>EqualTo</operator><value><stringValue>` + kind + `</stringValue></value></filters><object>FiTrig__c</object><recordTriggerType>Create</recordTriggerType><triggerType>RecordAfterSave</triggerType>`
	if len(kind) > 4 && kind[:4] == "Auto" {
		start = ""
	}
	files[summaryRoot+"flows/Un_"+kind+".flow-meta.xml"] = `<Flow` + summaryNS + `<apiVersion>62.0</apiVersion><label>Un_` + kind + `</label><processType>AutoLaunchedFlow</processType><status>Active</status><start>` + flowAt + `<connector><targetReference>Call</targetReference></connector>` + start + `</start><actionCalls><name>Call</name><label>Call</label>` + flowAt + class + `<inputParameters><name>` + input + `</name><value>` + value + `</value></inputParameters></actionCalls>` + more + `</Flow>`
}

// An input of an Apex action in a flow of a save gets the value that an interview started
// by Apex gets (NATIVE flow_action_answers/org.tsv 5.* and 6.*); the routes of a save
// remain uncaptured. A value that Glade cannot read is null, as in 0.5.5, also in a formula
// that would hide it, and the save goes through: flowdrops names the input. An interview
// that Apex starts fails with the flow, the input and the resource named.
func TestFlowActionInputsOfASave(t *testing.T) {
	files := flowActionInputFiles(t)
	delete(files, summaryRoot+"classes/FcInvoke.cls")
	delete(files, summaryRoot+"classes/FcInvoke.cls-meta.xml")
	files[summaryRoot+"objects/Conf__c/Conf__c.object-meta.xml"] = `<CustomObject` + summaryNS + `<customSettingsType>Hierarchy</customSettingsType><label>Conf</label><visibility>Public</visibility></CustomObject>`
	summaryField(files, "Conf__c", "Text__c", `<length>80</length><type>Text</type>`)
	files[summaryRoot+"labels/CustomLabels.labels-meta.xml"] = `<CustomLabels` + summaryNS + `<labels><fullName>Here</fullName><language>en_US</language><protected>false</protected><shortDescription>Here</shortDescription><value>from the label</value></labels></CustomLabels>`
	saveRepairSource(files, "classes/ActEcho.cls", "ApexClass", `public class ActEcho { public static List<String> got = new List<String>(); @InvocableMethod public static void run(List<String> vals) { got.addAll(vals); } }`)
	saveRepairSource(files, "classes/ActWrap.cls", "ApexClass", `public class ActWrap { public class Req { @InvocableVariable public String text; } @InvocableMethod public static void run(List<Req> vals) { for (Req one : vals) ActEcho.got.add(one.text); } }`)
	const echo, wrap = `<actionName>ActEcho</actionName><actionType>apex</actionType>`, `<actionName>ActWrap</actionName><actionType>apex</actionType>`
	const email = `<actionName>emailSimple</actionName><actionType>emailSimple</actionType><inputParameters><name>emailAddresses</name><value><stringValue>a@example.com</stringValue></value></inputParameters><inputParameters><name>emailBody</name><value><stringValue>b</stringValue></value></inputParameters>`
	ref := func(name string) string { return `<elementReference>` + name + `</elementReference>` }
	formula := func(text string) string {
		return `<formulas><name>f</name><dataType>String</dataType><expression>` + text + `</expression></formulas>`
	}
	variable := func(value string) string {
		return `<variables><name>v</name><dataType>String</dataType><isCollection>false</isCollection><isInput>false</isInput><isOutput>false</isOutput>` + value + `</variables>`
	}
	session, setup, nowhere := ref("$Api.Session_ID"), ref("$Setup.Conf__c.Text__c"), ref("$Label.Nowhere")
	defaults := func(reference string) string { return variable(`<value>` + reference + `</value>`) }
	const hides = `BLANKVALUE({!v},"fallback")`
	body, want := "", make(map[string]string)
	for _, c := range []struct{ kind, class, input, value, more, want string }{
		{"Session", echo, "vals", session, "", "'********'"},
		{"SessionWrap", wrap, "text", session, "", "'********'"},
		{"SessionFormula", echo, "vals", ref("f"), formula(`"a" &amp; {!$Api.Session_ID}`), "'a********'"},
		{"SessionDefault", echo, "vals", ref("v"), defaults(session), "'********'"},
		{"HiddenDefault", echo, "vals", ref("f"), defaults(session) + formula(hides), "'********'"},
		{"Setup", echo, "vals", setup, "", "'set'"},
		{"SetupWrap", wrap, "text", setup, "", "'set'"},
		{"SetupFormula", echo, "vals", ref("f"), formula(`{!$Setup.Conf__c.Text__c} &amp; "!"`), "'set!'"},
		{"SetupDefault", echo, "vals", ref("v"), defaults(setup), "'set'"},
		{"NoLabel", echo, "vals", nowhere, "", "null"},
		{"NoLabelWrap", wrap, "text", nowhere, "", "null"},
		{"NoLabelFormula", echo, "vals", ref("f"), formula(`"a" &amp; {!$Label.Nowhere}`), "null"},
		{"NoLabelDefault", echo, "vals", ref("f"), defaults(nowhere) + formula(hides), "null"},
		{"Server", echo, "vals", ref("$Api.Enterprise_Server_URL_620"), "", "null"},
		{"Label", echo, "vals", ref("$Label.Here"), "", "'from the label'"},
		{"LabelFormula", echo, "vals", ref("f"), formula(`{!$Label.Here} &amp; "!"`), "'from the label!'"},
		{"Organization", echo, "vals", ref("$Organization.Id"), "", "UserInfo.getOrganizationId().left(15)"},
		{"Profile", echo, "vals", ref("$Profile.Name"), "", "[SELECT Name FROM Profile WHERE Id = :UserInfo.getProfileId()].Name"},
		{"LabelDefault", echo, "vals", ref("f"), defaults(ref("$Label.Here")) + formula(hides), "'from the label'"},
		{"EmptyDefault", echo, "vals", ref("f"), variable("") + formula(hides), "'fallback'"},
		{"EmptyVariable", echo, "vals", ref("v"), variable(""), "null"},
		{"EmptyField", echo, "vals", ref("$Record.NoTxt__c"), "", "null"},
		{"EmptyFormula", echo, "vals", ref("f"), formula(`{!$Record.NoTxt__c}`), "null"},
	} {
		unreadActionFlow(files, c.kind, c.class, c.input, c.value, c.more)
		body += "    @IsTest static void t" + c.kind + "() { " + fmt.Sprintf("arrives('%s', %s);", c.kind, c.want) + " }\n"
	}
	// A flow before the delete.
	unreadActionFlow(files, "Gone", echo, "vals", nowhere, "")
	gone := summaryRoot + "flows/Un_Gone.flow-meta.xml"
	files[gone] = strings.Replace(files[gone], `<recordTriggerType>Create</recordTriggerType><triggerType>RecordAfterSave</triggerType>`, `<recordTriggerType>Delete</recordTriggerType><triggerType>RecordBeforeDelete</triggerType>`, 1)
	unreadActionFlow(files, "Email", email, "emailSubject", session, "")
	unreadActionFlow(files, "Guid", echo, "vals", ref("$Flow.InterviewGuid"), "")
	unreadActionFlow(files, "Origin", echo, "vals", ref("$System.OriginDateTime"), "")
	unreadActionFlow(files, "AutoSession", echo, "vals", session, "")
	unreadActionFlow(files, "AutoHidden", echo, "vals", ref("f"), defaults(session)+formula(hides))
	unreadActionFlow(files, "AutoNoLabel", echo, "vals", nowhere, "")
	unreadActionFlow(files, "AutoNoLabelHidden", echo, "vals", ref("f"), defaults(nowhere)+formula(hides))
	want["tStartedNoLabel"] = "Call of flow Un_AutoNoLabel fills vals with $Label.Nowhere, which Glade cannot read"
	want["tStartedNoLabelHidden"] = "Call of flow Un_AutoNoLabelHidden fills vals with $Label.Nowhere"
	// The action has not failed, so its fault connector is not taken.
	unreadActionFlow(files, "Fault", echo+`<faultConnector><targetReference>Tell</targetReference></faultConnector>`, "vals", nowhere, `<actionCalls><name>Tell</name><label>Tell</label>`+flowAt+echo+`<inputParameters><name>vals</name><value>`+ref("$Flow.FaultMessage")+`</value></inputParameters></actionCalls>`)
	const rows = `    static List<FiTrig__c> rows(String kind) { return new List<FiTrig__c>{ new FiTrig__c(Name = 'a', Kind__c = kind), new FiTrig__c(Name = 'b', Kind__c = kind) }; }
`
	saveRepairSource(files, "classes/UnreadTest.cls", "ApexClass", "@IsTest private class UnreadTest {\n"+rows+body+`
    static void arrives(String kind, String want) { insert new Conf__c(SetupOwnerId = UserInfo.getOrganizationId(), Text__c = 'set'); insert rows(kind); System.assertEquals(new List<String>{ want, want }, ActEcho.got); }
    @IsTest static void tFault() { arrives('Fault', null); }
    @IsTest static void tGone() { List<FiTrig__c> made = rows('Gone'); insert made; delete made; System.assertEquals(new List<String>{ null, null }, ActEcho.got); }
    @IsTest static void tEmail() { insert rows('Email'); }
    @IsTest static void tGuid() { insert rows('Guid'); System.assertEquals(2, new Set<String>(ActEcho.got).size()); for (String one : ActEcho.got) System.assert(one.length() == 44 && one.contains('-'), one); }
    @IsTest static void tOrigin() { insert rows('Origin'); System.assertEquals(2, ActEcho.got.size()); for (String one : ActEcho.got) System.assert(one != null && one.contains('1900') || one != null && one.contains('1899'), one); }
    @IsTest static void tStartedNoLabel() { Flow.Interview.createInterview('Un_AutoNoLabel', new Map<String, Object>()).start(); }
    @IsTest static void tStartedNoLabelHidden() { Flow.Interview.createInterview('Un_AutoNoLabelHidden', new Map<String, Object>()).start(); }
    @IsTest static void tStarted() { Flow.Interview.createInterview('Un_AutoSession', new Map<String, Object>()).start(); System.assertEquals(new List<String>{'********'}, ActEcho.got); }
    @IsTest static void tStartedHidden() { Flow.Interview.createInterview('Un_AutoHidden', new Map<String, Object>()).start(); System.assertEquals(new List<String>{'********'}, ActEcho.got); }
}`)
	// Apex saved before API 50 keeps the null of 0.5.5.
	saveRepairSource(files, "classes/UnreadOldTest.cls", "ApexClass", "@IsTest private class UnreadOldTest {\n"+rows+"    @IsTest static void tOld() { insert rows('Session'); System.assertEquals(new List<String>{ null, null }, ActEcho.got); }\n}")
	files[summaryRoot+"classes/UnreadOldTest.cls-meta.xml"] = `<ApexClass` + summaryNS + `<apiVersion>49.0</apiVersion><status>Active</status></ApexClass>`
	inBothTiers(t, func(t *testing.T) {
		seen := 0
		for _, suite := range Run(newConformanceProjectCache(t).index(t, "62.0", files), Options{NoDiskCache: true}).Suites {
			for _, row := range suite.Cases {
				seen++
				got := ""
				if row.Problem != nil {
					got = row.Problem.Message
				}
				if text := want[row.MethodName]; (text == "") != (got == "") || !strings.Contains(got, text) {
					t.Errorf("%s: got %q, want %q", row.MethodName, got, text)
				}
			}
		}
		if seen != 33 {
			t.Errorf("%d of 33 cases", seen)
		}
	})
}

// Each result of an Invocable.Action has the output at the place of its invocation, one
// refused invocation in between has none, and the writes of the first of two calls are
// taken back. The number of calls is captured (flow_action_inputs FcInvoke c60 to c66),
// the outputs and the writes are not.
func TestInvocableActionGivesEachInvocationItsOutput(t *testing.T) {
	files := map[string]string{"config/project-scratch-def.json": `{"edition":"Developer"}`}
	saveRepairSource(files, "classes/ActPair.cls", "ApexClass", `public class ActPair {
    public static List<Integer> sizes = new List<Integer>();
    public class Req { @InvocableVariable public String text; @InvocableVariable public Id key; }
    public class Out { @InvocableVariable public String text; }
    @InvocableMethod public static List<Out> run(List<Req> vals) {
        sizes.add(vals.size()); List<Out> out = new List<Out>(); List<Account> made = new List<Account>();
        for (Req one : vals) { Out o = new Out(); o.text = one.text + '!'; out.add(o); made.add(new Account(Name = one.text)); }
        insert made; vals.clear();
        return out;
    }
}`)
	saveRepairSource(files, "classes/ActText.cls", "ApexClass", `public class ActText { @InvocableMethod public static List<String> run(List<String> vals) { if (vals.contains('boom')) throw new IllegalArgumentException('no'); List<String> out = new List<String>(); for (String one : vals) out.add(one + '!'); return out; } }`)
	saveRepairSource(files, "classes/PairTest.cls", "ApexClass", `@IsTest private class PairTest {
    static List<Invocable.Action.Result> run(String name, String input, List<String> texts, String badKey) {
        Invocable.Action a = Invocable.Action.createCustomAction('apex', name);
        for (Integer i = 0; i < texts.size(); i++) { if (i > 0) a.addInvocation(); a.setInvocationParameter(input, texts[i]); if (texts[i] == badKey) a.setInvocationParameter('key', 'nope'); }
        return a.invoke();
    }
    @IsTest static void objects() {
        List<Invocable.Action.Result> r = run('ActPair', 'text', new List<String>{ 'a', 'b', 'c' }, null);
        for (Integer i = 0; i < 3; i++) System.assertEquals('abc'.substring(i, i + 1) + '!', r[i].getOutputParameters().get('text'));
        System.assertEquals(new List<Integer>{ 3 }, ActPair.sizes);
    }
    @IsTest static void refusedBetween() {
        List<Invocable.Action.Result> r = run('ActPair', 'text', new List<String>{ 'a', 'b', 'c' }, 'b');
        System.assertEquals('a!', r[0].getOutputParameters().get('text'));
        System.assertEquals('c!', r[2].getOutputParameters().get('text'));
        System.assertEquals(false, r[1].isSuccess());
        System.assertEquals('INVALID_INPUT', r[1].getErrors()[0].getCode());
        System.assertEquals(new List<Integer>{ 2, 2 }, ActPair.sizes);
        System.assertEquals(2, [SELECT COUNT() FROM Account]);
    }
    @IsTest static void texts() {
        List<Invocable.Action.Result> r = run('ActText', 'vals', new List<String>{ 'a', 'b' }, null);
        System.assertEquals('a!', r[0].getOutputParameters().get('output'));
        System.assertEquals('b!', r[1].getOutputParameters().get('output'));
    }
    @IsTest static void thrown() {
        for (Invocable.Action.Result r : run('ActText', 'vals', new List<String>{ 'a', 'boom' }, null)) {
            System.assertEquals(false, r.isSuccess());
            System.assertEquals('APEX_FAILED', r.getErrors()[0].getCode());
            System.assertEquals('An Apex error occurred: System.IllegalArgumentException: no', r.getErrors()[0].getMessage());
        }
    }
}`)
	checkSummaryCases(t, files, 4)
}

// The call that is taken back does not empty a list that the second call reads: the valid
// invocation keeps its write once, as with an input that stays as it is. NATIVE
// flow_action_answers/org.tsv 11.badName2; a method that changes its input has no row.
func TestInvocableActionRetryReadsItsInputsUnchanged(t *testing.T) {
	files := map[string]string{"config/project-scratch-def.json": `{"edition":"Developer"}`}
	saveRepairSource(files, "classes/ActNames.cls", "ApexClass", `public class ActNames {
    public class Req { @InvocableVariable public List<String> names; @InvocableVariable public List<Account> rows; }
    @InvocableMethod public static List<String> run(List<Req> vals) {
        List<Account> made = new List<Account>(); List<String> out = new List<String>();
        for (Req one : vals) { for (String n : one.names) made.add(new Account(Name = n)); one.names.clear(); if (one.rows != null) for (Account a : one.rows) { made.add(new Account(Name = a.Name)); a.Name = 'changed'; } out.add('' + made.size()); }
        insert made; return out;
    }
}`)
	saveRepairSource(files, "classes/NamesTest.cls", "ApexClass", `@IsTest private class NamesTest {
    @IsTest static void cleared() {
        List<String> names = new List<String>{ 'p' }; Account row = new Account(Name = 'r');
        Invocable.Action a = Invocable.Action.createCustomAction('apex', 'ActNames');
        a.setInvocationParameter('names', names); a.setInvocationParameter('rows', new List<Account>{ row });
        a.addInvocation(); a.setInvocationParameter('other', 1);
        List<Invocable.Action.Result> r = a.invoke();
        System.assertEquals(true, r[0].isSuccess()); System.assertEquals(false, r[1].isSuccess());
        System.assertEquals('2', r[0].getOutputParameters().get('output'));
        System.assertEquals(2, [SELECT COUNT() FROM Account WHERE Name IN ('p', 'r')]);
        System.assertEquals(2, [SELECT COUNT() FROM Account]);
    }
    // The requests are constructed once each, as in 0.5.5; no row has a constructor that writes.
    @IsTest static void constructed() {
        Invocable.Action a = Invocable.Action.createCustomAction('apex', 'ActAudit');
        a.setInvocationParameter('text', 'p'); a.addInvocation(); a.setInvocationParameter('other', 1);
        System.assertEquals(true, a.invoke()[0].isSuccess());
        System.assertEquals(2, [SELECT COUNT() FROM Account WHERE Name = 'audit']);
        System.assertEquals(1, [SELECT COUNT() FROM Account WHERE Name = 'p']);
        System.assertEquals(3, Limits.getDmlStatements());
    }
}`)
	saveRepairSource(files, "classes/ActAudit.cls", "ApexClass", `public class ActAudit {
    public class Req { @InvocableVariable public String text; public Req() { insert new Account(Name = 'audit'); } }
    @InvocableMethod public static void run(List<Req> vals) { for (Req one : vals) insert new Account(Name = one.text); }
}`)
	checkSummaryCases(t, files, 2)
}
