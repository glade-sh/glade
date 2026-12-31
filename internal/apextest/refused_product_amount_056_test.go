package apextest_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/server"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/vm"
)

// The products of two opportunities with a typed Amount are saved together and one
// is refused. Its opportunity keeps its Amount, through Apex and through a REST
// collection, whatever wrote to the product before it was refused. Once an
// opportunity has products, its Amount is their total.
func TestRefusedProductKeepsTheAmount(t *testing.T) {
	const root, ns = "force-app/main/default/", ` xmlns="http://soap.sforce.com/2006/04/metadata">`
	const at = `<locationX>0</locationX><locationY>0</locationY>`
	files := map[string]string{"config/project-scratch-def.json": `{"edition":"Developer"}`}
	files[root+"objects/OpportunityLineItem/fields/Code__c.field-meta.xml"] = `<CustomField` + ns + `<fullName>Code__c</fullName><externalId>true</externalId><label>Code</label><length>40</length><type>Text</type><unique>true</unique></CustomField>`
	source := func(path, kind, text string) {
		files[root+path] = text
		files[root+path+"-meta.xml"] = `<` + kind + ns + `<apiVersion>62.0</apiVersion><status>Active</status></` + kind + `>`
	}
	files[root+"objects/OpportunityLineItem/fields/Note__c.field-meta.xml"] = `<CustomField` + ns + `<fullName>Note__c</fullName><label>Note</label><length>40</length><type>Text</type></CustomField>`
	files[root+"objects/OpportunityLineItem/validationRules/Val.validationRule-meta.xml"] = `<ValidationRule` + ns + `<fullName>Val</fullName><active>true</active><errorConditionFormula>CONTAINS(Description, "val")</errorConditionFormula><errorMessage>val refused</errorMessage></ValidationRule>`
	files[root+"workflows/OpportunityLineItem.workflow-meta.xml"] = `<Workflow` + ns + `
    <fieldUpdates><fullName>Price</fullName><field>TotalPrice</field><literalValue>77</literalValue><name>Price</name><operation>Literal</operation></fieldUpdates>
    <fieldUpdates><fullName>Tell</fullName><field>Note__c</field><literalValue>told</literalValue><name>Tell</name><operation>Literal</operation></fieldUpdates>
    <rules><fullName>Price</fullName><actions><name>Price</name><type>FieldUpdate</type></actions><active>true</active><formula>CONTAINS(Description, "wf")</formula><triggerType>onAllChanges</triggerType></rules>
    <rules><fullName>Tell</fullName><actions><name>Tell</name><type>FieldUpdate</type></actions><active>true</active><formula>CONTAINS(Description, "other")</formula><triggerType>onAllChanges</triggerType></rules>
</Workflow>`
	flow := func(name, trigger, kind, word, element string) {
		files[root+"flows/"+name+".flow-meta.xml"] = `<Flow` + ns + `<apiVersion>62.0</apiVersion><label>` + name + `</label><processType>AutoLaunchedFlow</processType>` + element + `<start>` + at + `<connector><targetReference>Do</targetReference></connector><filterLogic>and</filterLogic><filters><field>Description</field><operator>Contains</operator><value><stringValue>` + word + `</stringValue></value></filters><object>OpportunityLineItem</object><recordTriggerType>` + kind + `</recordTriggerType><triggerType>` + trigger + `</triggerType></start><status>Active</status></Flow>`
	}
	fail := `<customErrors><name>Do</name><label>Do</label>` + at + `<customErrorMessages><errorMessage>flow refused</errorMessage><isFieldError>false</isFieldError></customErrorMessages></customErrors>`
	flow("ASet", "RecordAfterSave", "CreateAndUpdate", "fset", `<recordUpdates><name>Do</name><label>Do</label>`+at+`<inputAssignments><field>UnitPrice</field><value><numberValue>33</numberValue></value></inputAssignments><inputReference>$Record</inputReference></recordUpdates>`)
	flow("ATotal", "RecordAfterSave", "CreateAndUpdate", "ftot", `<recordUpdates><name>Do</name><label>Do</label>`+at+`<inputAssignments><field>TotalPrice</field><value><numberValue>55</numberValue></value></inputAssignments><inputReference>$Record</inputReference></recordUpdates>`)
	flow("ZRefuse", "RecordAfterSave", "CreateAndUpdate", "flow", fail)
	flow("ZKeep", "RecordBeforeDelete", "Delete", "keep", fail)
	source("triggers/LineRun.trigger", "ApexTrigger", `trigger LineRun on OpportunityLineItem (after insert, after update, before delete) {
    if (Trigger.isDelete) { for (OpportunityLineItem l : Trigger.old) if (l.Description != null && l.Description.contains('hold')) l.addError('trigger refused'); }
    else for (OpportunityLineItem l : Trigger.new) if (l.Description != null && l.Description.contains('trg')) l.addError('trigger refused');
}`)
	// a and b are the amounts afterwards. A server without a project runs no
	// trigger, so it is not asked for those cases.
	type probe struct{ name, op, word, rows, atomic, a, b string }
	probes := []probe{
		{"workflowThenFlow", "insert", "wf flow", "2", "false", "500", "10"},
		{"flowOnly", "insert", "flow", "2", "false", "500", "10"},
		{"rule", "insert", "val", "2", "false", "500", "10"},
		{"triggerOnly", "insert", "trg", "2", "false", "500", "10"},
		{"workflowThenTrigger", "insert", "wf trg", "2", "false", "500", "10"},
		{"workflowAndRule", "insert", "wf val", "2", "false", "500", "10"},
		{"otherFieldThenFlow", "insert", "other flow", "2", "false", "500", "10"},
		{"flowPriceThenFlow", "insert", "fset flow", "2", "false", "500", "10"},
		{"flowTotalThenFlow", "insert", "ftot flow", "2", "false", "500", "10"},
		// A collection upsert saves without the VM, which gives the others one.
		{"upsertWorkflowThenFlow", "upsert", "wf flow", "2", "false", "500", "10"},
		{"upsertFlowTotalThenFlow", "upsert", "ftot flow", "2", "false", "500", "10"},
		{"upsertFlowOnly", "upsert", "flow", "2", "false", "500", "10"},
		{"upsertAccepted", "upsert", "wf", "2", "false", "77", "10"},
		{"single", "insert", "wf flow", "1", "false", "500", "500"},
		{"atomic", "insert", "wf flow", "2", "true", "500", "500"},
		{"updateWorkflowThenFlow", "update", "wf flow", "2", "false", "10", "30"},
		{"updateFlow", "update", "flow", "2", "false", "10", "30"},
		{"deleteFlow", "delete", "keep", "2", "false", "10", "0"},
		{"deleteTrigger", "delete", "hold", "2", "false", "10", "0"},
		{"accepted", "insert", "wf", "2", "false", "77", "10"},
	}
	const seed = `Id book = BOOK;
Product2 p = new Product2(Name='p', IsActive=true); insert p;
PricebookEntry e = new PricebookEntry(Pricebook2Id=book, Product2Id=p.Id, UnitPrice=1, IsActive=true); insert e;
Opportunity a = new Opportunity(Name='A', StageName='Prospecting', CloseDate=Date.newInstance(2030, 1, 1), Pricebook2Id=book, Amount=500);
Opportunity b = new Opportunity(Name='B', StageName='Prospecting', CloseDate=Date.newInstance(2030, 1, 1), Pricebook2Id=book, Amount=500);
insert new List<Opportunity>{ a, b };
`
	line := func(who, desc string) string {
		return `new OpportunityLineItem(OpportunityId=` + who + `.Id, PricebookEntryId=e.Id, Quantity=1, UnitPrice=10, Description='` + desc + `', Code__c='` + who + `')`
	}
	const deleteWords = "keep hold"
	stored := func(p probe) string {
		if p.op == "insert" || p.op == "upsert" {
			return ""
		}
		first := "plain"
		if strings.Contains(deleteWords, p.word) {
			first = p.word
		}
		return "List<OpportunityLineItem> old = new List<OpportunityLineItem>{ " + line("a", first) + ", " + line("b", "plain") + " }; insert old;\n"
	}
	var class strings.Builder
	class.WriteString("@IsTest private class LineMeasure {\n    static String show() { String s = ''; for (Opportunity o : [SELECT Name, Amount FROM Opportunity ORDER BY Name]) s += ' ' + o.Name + '=' + o.Amount.intValue(); return s; }\n")
	for _, p := range probes {
		class.WriteString("    @IsTest static void " + p.name + "() {\n" + strings.Replace(seed, "BOOK", "Test.getStandardPricebookId()", 1) + stored(p) + "String before = show(), got = '';\n")
		rows := line("a", p.word)
		if p.rows == "2" {
			rows += ", " + line("b", "plain")
		}
		switch p.op {
		case "insert":
			class.WriteString("try { for (Database.SaveResult r : Database.insert(new List<OpportunityLineItem>{ " + rows + " }, " + p.atomic + ")) got += r.isSuccess() ? ' ok' : ' ' + r.getErrors()[0].getMessage(); } catch (DmlException x) { got = ' caught ' + x.getDmlMessage(0); }\n")
		case "upsert":
			class.WriteString("for (Database.UpsertResult r : Database.upsert(new List<OpportunityLineItem>{ " + rows + " }, OpportunityLineItem.Code__c, false)) got += r.isSuccess() ? ' ok' : ' ' + r.getErrors()[0].getMessage();\n")
		case "update":
			class.WriteString("for (Database.SaveResult r : Database.update(new List<OpportunityLineItem>{ new OpportunityLineItem(Id=old[0].Id, Description='" + p.word + "', UnitPrice=20), new OpportunityLineItem(Id=old[1].Id, UnitPrice=30) }, false)) got += r.isSuccess() ? ' ok' : ' ' + r.getErrors()[0].getMessage();\n")
		case "delete":
			class.WriteString("for (Database.DeleteResult r : Database.delete(old, false)) got += r.isSuccess() ? ' ok' : ' ' + r.getErrors()[0].getMessage();\n")
		}
		class.WriteString("System.assert(false, 'before' + before + ' |' + got + ' | after' + show());\n    }\n")
	}
	class.WriteString("}\n")
	source("classes/LineMeasure.cls", "ApexClass", class.String())
	dir := t.TempDir()
	files["sfdx-project.json"] = `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"62.0"}`
	for name, text := range files {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0644); err != nil {
			t.Fatal(err)
		}
	}
	proj, err := project.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	sch, err := schema.LoadProject(proj)
	if err != nil {
		t.Fatal(err)
	}
	index := typesys.Build(proj, sch)
	seen := 0
	for _, suite := range apextest.Run(index, apextest.Options{NoDiskCache: true}).Suites {
		for _, row := range suite.Cases {
			message := ""
			if row.Problem != nil {
				message = row.Problem.Message
			}
			for _, p := range probes {
				if p.name != row.MethodName {
					continue
				}
				seen++
				if want := "after A=" + p.a + " B=" + p.b; !strings.HasSuffix(message, want) {
					t.Errorf("apex %s: %s, want %s", p.name, message, want)
				}
			}
		}
	}
	if seen != len(probes) {
		t.Errorf("%d Apex cases, want %d", seen, len(probes))
	}
	for _, p := range probes {
		if strings.Contains(strings.ToLower(p.name), "trigger") {
			continue
		}
		org := apextest.OrgFromIndex(index)
		org.APIVersion = "62.0"
		storage.EnsureDeterministicPlatformData(&org)
		program, err := vm.CompileAnonymous("update new Pricebook2(Id=[SELECT Id FROM Pricebook2 WHERE IsStandard=true LIMIT 1].Id, IsActive=true);\n" + strings.Replace(seed, "BOOK", "[SELECT Id FROM Pricebook2 WHERE IsStandard=true LIMIT 1].Id", 1) + stored(p))
		if err != nil {
			t.Fatal(err)
		}
		machine := vm.New(nil)
		machine.SetOrg(&org)
		if _, err := machine.Execute(program); err != nil {
			t.Fatalf("%s seed: %v", p.name, err)
		}
		h := server.New(&org)
		call := func(method, path string, body any) string {
			raw, _ := json.Marshal(body)
			req := httptest.NewRequest(method, "/services/data/v62.0"+path, strings.NewReader(string(raw)))
			req.Header.Set("Content-Type", "application/json")
			res := httptest.NewRecorder()
			h.ServeHTTP(res, req)
			return res.Body.String()
		}
		show := func() string {
			amounts := map[string]string{}
			for _, row := range org.Objects["Opportunity"].Records {
				amounts[row.Fields["Name"].String], _, _ = strings.Cut(row.Fields["Amount"].Decimal, ".")
			}
			return "A=" + amounts["A"] + " B=" + amounts["B"]
		}
		ids := map[string]string{}
		for id, row := range org.Objects["Opportunity"].Records {
			ids[row.Fields["Name"].String] = string(id)
		}
		entry := ""
		for id := range org.Objects["PricebookEntry"].Records {
			entry = string(id)
		}
		lines := map[string]string{}
		for id, l := range org.Objects["OpportunityLineItem"].Records {
			for name, parent := range ids {
				if storage.IDsEqual(l.Fields["OpportunityId"].ID, storage.ID(parent)) {
					lines[name] = string(id)
				}
			}
		}
		typed := func(fields map[string]any) map[string]any {
			fields["attributes"] = map[string]any{"type": "OpportunityLineItem"}
			return fields
		}
		got := ""
		switch p.op {
		case "insert", "upsert":
			rows := []any{typed(map[string]any{"OpportunityId": ids["A"], "PricebookEntryId": entry, "Quantity": 1, "UnitPrice": 10, "Description": p.word, "Code__c": "a"})}
			if p.rows == "2" {
				rows = append(rows, typed(map[string]any{"OpportunityId": ids["B"], "PricebookEntryId": entry, "Quantity": 1, "UnitPrice": 10, "Description": "plain", "Code__c": "b"}))
			}
			method, path := http.MethodPost, "/composite/sobjects"
			if p.op == "upsert" {
				method, path = http.MethodPatch, path+"/OpportunityLineItem/Code__c"
			}
			got = call(method, path, map[string]any{"allOrNone": p.atomic == "true", "records": rows})
		case "update":
			got = call(http.MethodPatch, "/composite/sobjects", map[string]any{"allOrNone": false, "records": []any{typed(map[string]any{"id": lines["A"], "Description": p.word, "UnitPrice": 20}), typed(map[string]any{"id": lines["B"], "UnitPrice": 30})}})
		case "delete":
			got = call(http.MethodDelete, "/composite/sobjects?ids="+lines["A"]+","+lines["B"]+"&allOrNone=false", nil)
		}
		if after, want := show(), "A="+p.a+" B="+p.b; after != want {
			t.Errorf("server %s: %s, want %s\n%.400s", p.name, after, want, got)
		}
		h.Close()
	}
}
