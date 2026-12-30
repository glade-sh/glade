package server

import (
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"

	gladeschema "github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/sobject"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/visualforce"
)

// engineRouteHost has a flow that writes one Mark__c for each save of an
// Item__c, and a roll-up of the items' amounts. No trigger is on these objects.
func engineRouteHost(t *testing.T) asyncDrainHost {
	t.Helper()
	object := func(name, sharing string) string {
		return `<CustomObject><label>` + name + `</label><pluralLabel>` + name + `s</pluralLabel><nameField><label>Name</label><type>Text</type></nameField><sharingModel>` + sharing + `</sharingModel><deploymentStatus>Deployed</deploymentStatus></CustomObject>`
	}
	files := map[string]string{
		"pages/Objects.page":                            `<apex:page><apex:remoteObjects><apex:remoteObjectModel name="Item__c" fields="Id,Name,Total__c,Amount__c,Day__c,Text__c"/></apex:remoteObjects></apex:page>`,
		"pages/Objects.page-meta.xml":                   `<ApexPage><apiVersion>62.0</apiVersion><label>Objects</label></ApexPage>`,
		"objects/Total__c/Total__c.object-meta.xml":     object("Total", "ReadWrite"),
		"objects/Item__c/Item__c.object-meta.xml":       object("Item", "ControlledByParent"),
		"objects/Mark__c/Mark__c.object-meta.xml":       object("Mark", "ReadWrite"),
		"objects/Total__c/fields/Sum__c.field-meta.xml": `<CustomField><fullName>Sum__c</fullName><label>Sum</label><type>Summary</type><summarizedField>Item__c.Amount__c</summarizedField><summaryForeignKey>Item__c.Total__c</summaryForeignKey><summaryOperation>sum</summaryOperation></CustomField>`,
	}
	for name, kind := range map[string]string{
		"Total__c":  `<type>MasterDetail</type><referenceTo>Total__c</referenceTo><relationshipName>Items</relationshipName><relationshipOrder>0</relationshipOrder>`,
		"Amount__c": `<type>Number</type><precision>12</precision><scale>2</scale>`,
		"Day__c":    `<type>Date</type>`, "At__c": `<type>DateTime</type>`, "Box__c": `<type>Checkbox</type><defaultValue>false</defaultValue>`,
		"Text__c": `<type>Text</type><length>40</length>`, "Key__c": `<type>Text</type><length>40</length><externalId>true</externalId>`,
	} {
		files["objects/Item__c/fields/"+name+".field-meta.xml"] = `<CustomField><fullName>` + name + `</fullName><label>` + name + `</label>` + kind + `</CustomField>`
	}
	files["classes/Later.cls"] = `public class Later {
		@InvocableMethod public static void act(List<Id> ids) { note(); }
		@future static void note() { insert new Mark__c(Name='future'); }
	}`
	files["classes/Later.cls-meta.xml"] = `<ApexClass><apiVersion>62.0</apiVersion><status>Active</status></ApexClass>`
	host := newAsyncDrainHostWithFiles(t, "62.0", files)
	schema, err := gladeschema.LoadProject(host.handler.Source.Project)
	if err != nil {
		t.Fatal(err)
	}
	for name, describe := range sobject.BuildDescribeRegistry(schema).Objects {
		if strings.HasSuffix(name, "__c") {
			host.org.Objects[name] = storage.ObjectState{Definition: sobject.ToObjectDefinition(describe), Records: map[storage.ID]storage.Record{}}
		}
	}
	items := host.org.Objects["Item__c"]
	mark := func(name, when, on string) storage.FlowRule {
		return storage.FlowRule{Name: name, Active: true, TriggerType: when, RecordTriggerType: on,
			Steps: []storage.FlowStep{{Kind: "recordCreate", RecordCreate: storage.FlowRecordCreate{Name: "Mark", ObjectName: "Mark__c", InputAssignments: []storage.WorkflowFieldUpdate{{Name: "Name", Field: "Name", SourceField: "Name"}}}}}}
	}
	items.Definition.FlowRules = []storage.FlowRule{mark("Saved", "RecordAfterSave", "CreateAndUpdate"), mark("Gone", "RecordBeforeDelete", "Delete")}
	host.org.Objects["Item__c"] = items
	totals := host.org.Objects["Total__c"]
	totals.Definition.KeyPrefix = "a0T"
	totals.PutRecord("a0T000000000001", storage.Record{ID: "a0T000000000001", Object: "Total__c", Fields: map[string]storage.Value{"Name": storage.StringValue("T")}})
	host.org.Objects["Total__c"] = totals
	// The owner of the records. A future method adds the User table.
	storage.EnsureStandardObject(host.org, "User")
	users := host.org.Objects["User"]
	users.PutRecord("005000000000aBLAAY", storage.Record{ID: "005000000000aBLAAY", Object: "User", Fields: map[string]storage.Value{"Username": storage.StringValue("owner@example.invalid"), "IsActive": storage.BooleanValue(true)}})
	host.org.Objects["User"] = users
	host.org.ClearRuntimeSchemaStamp()
	return host
}

var savedAtText = regexp.MustCompile(`"\d{4}-[^"]*Z"`)

var recordIDText = regexp.MustCompile(`\b[0-9a-zA-Z]{3}0[0-9a-zA-Z]{11}([A-Z0-5]{3})?\b`)

// A save through the server runs each record flow once for each record and adds
// up the roll-ups. testdata/save_engine_route.txt holds Glade's own output, not
// Salesforce's: it came from v0.5.4 and was written again for 0.5.6. It only
// shows a change. What a query answers after each route's first save is compared
// with the captured rows of request_values. Since 0.5.6 the stored values have
// the kind of their field, and a flow of a collection sees the whole batch and
// can call Apex. The cases "wrong parent" and "refused before the save" of a
// collection answer as rest_lookup_bad_ids, missing_lookup_http and
// flow_before_save_refusal show.
// GLADE_ROUTE_TABLE names a file for the present table.
func TestSavesTakeTheEngineRoute(t *testing.T) {
	const day, at = `"2026-12-28"`, `"2026-12-28T10:11:12.000+0000"`
	values := func(name, amount string) string {
		return fmt.Sprintf(`"Name":%q,"Total__c":"a0T000000000001","Amount__c":%s,"Day__c":%s,"At__c":%s,"Box__c":true,"Text__c":" K "`, name, amount, day, at)
	}
	typed := `"attributes":{"type":"Item__c"},`
	csv := func(name, amount string) ([]string, []string) {
		return []string{"Name", "Total__c", "Amount__c", "Day__c", "At__c", "Box__c", "Text__c"}, []string{name, "a0T000000000001", amount, "2026-12-28", "2026-12-28T10:11:12.000Z", "true", " K "}
	}
	var table []string
	for _, route := range []string{"record", "collection", "composite", "tree", "bulk1", "bulk2", "ui", "lightning", "remote", "soap", "record key", "collection key", "bulk1 key", "bulk2 key"} {
		host := engineRouteHost(t)
		s := host.handler
		send := func(method, path, body string) string {
			req := httptest.NewRequest(method, path, strings.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			s.ServeHTTP(rec, req)
			return fmt.Sprintf("%d %s", rec.Code, rec.Body)
		}
		bulk := func(op, key string, header, row []string) string {
			results, ok := s.runBulkCSVRows(httptest.NewRecorder(), httptest.NewRequest("POST", gateBase("62")+"jobs/ingest", nil), op, "Item__c", key, [][]string{header, row}, strings.HasPrefix(route, "bulk2"), nil)
			out := fmt.Sprint(ok)
			for _, r := range results {
				out += fmt.Sprintf(" [%t %t %s %s]", r.Success, r.Created, r.StatusCode, r.Error)
			}
			return out
		}
		remote := func(op, id, fields string) string {
			req := httptest.NewRequest("GET", "/apex/Objects", nil)
			rec := httptest.NewRecorder()
			s.ServeHTTP(rec, req)
			page := rec.Body.String()
			return send("POST", "/apex/Objects/remoteObjects", fmt.Sprintf(`{"operation":%q,"objectName":"Item__c","fields":{%s},"ids":[%q],"viewState":%q,"csrf":%q}`, op, fields, id,
				extractHTMLInput(page, visualforce.ViewStateFormFieldName()), extractHTMLInput(page, "__vf_csrf")))
		}
		if route == "remote" {
			configureVisualforceTestPrincipal(t, s)
		}
		live := func() (id string) {
			for key, row := range host.handler.Org.Objects["Item__c"].Records {
				if !row.System.IsDeleted {
					id = string(key)
				}
			}
			return id
		}
		note := func(op, answer string) {
			org := s.Org
			line := route + " " + op + ": " + savedAtText.ReplaceAllString(recordIDText.ReplaceAllString(answer, "ID"), `"now"`)
			table = append(table, strings.TrimSpace(strings.Join(strings.Fields(line), " ")))
			if id := live(); id != "" {
				row := org.Objects["Item__c"].Records[storage.ID(id)]
				var fields []string
				for name, value := range row.Fields {
					if strings.HasSuffix(name, "__c") || name == "Name" {
						text, _ := json.Marshal(value)
						fields = append(fields, fmt.Sprintf("%s=%s:%s", name, value.Kind, text))
					}
				}
				slices.Sort(fields)
				table = append(table, "  stored "+recordIDText.ReplaceAllString(strings.Join(fields, " "), "ID"))
			}
			var marks []string
			for _, row := range org.Objects["Mark__c"].Records {
				marks = append(marks, row.Fields["Name"].String)
			}
			slices.Sort(marks)
			sum, _ := json.Marshal(org.Objects["Total__c"].Records["a0T000000000001"].Fields["Sum__c"])
			table = append(table, fmt.Sprintf("  items=%t marks=%q sum=%s", live() != "", marks, sum))
			if op != "insert" && op != "upsert new" {
				return
			}
			saved := send("GET", gateBase("62")+"query?q=SELECT+Amount__c,Day__c,At__c,Box__c+FROM+Item__c", "")
			for field, captured := range map[string][2]string{"Amount__c": {"num_int", "Num__c"}, "Day__c": {"day", "Day__c"}, "At__c": {"at_z", "At__c"}, "Box__c": {"box_true", "Box__c"}} {
				if (field == "At__c" || field == "Box__c") && (route == "remote" || route == "soap") {
					continue // These requests do not send the field.
				}
				if want := `"` + field + `":` + capturedValue(t, captured[0], captured[1]); !strings.Contains(saved, want) {
					t.Errorf("%s: a query answers %s, want %s", route, saved, want)
				}
			}
		}
		base := gateBase("62")
		header, row := csv("one", "7")
		_, second := csv("two", "7.50")
		switch route {
		case "record":
			note("insert", send("POST", base+"sobjects/Item__c", "{"+values("one", "7")+"}"))
			note("update", send("PATCH", base+"sobjects/Item__c/"+live(), `{"Name":"two","Amount__c":7.50}`))
			note("delete", send("DELETE", base+"sobjects/Item__c/"+live(), ""))
		case "collection":
			note("insert", send("POST", base+"composite/sobjects", `{"records":[{`+typed+values("one", "7")+"}]}"))
			note("update", send("PATCH", base+"composite/sobjects", `{"records":[{`+typed+`"id":"`+live()+`","Name":"two","Amount__c":7.50}]}`))
			note("delete", send("DELETE", base+"composite/sobjects?ids="+live(), ""))
		case "composite":
			sub := func(method, path, body string) string {
				return send("POST", base+"composite", `{"compositeRequest":[{"method":"`+method+`","url":"`+base+path+`","referenceId":"r"`+body+`}]}`)
			}
			note("insert", sub("POST", "sobjects/Item__c", `,"body":{`+values("one", "7")+"}"))
			note("update", sub("PATCH", "sobjects/Item__c/"+live(), `,"body":{"Name":"two","Amount__c":7.50}`))
			note("delete", sub("DELETE", "sobjects/Item__c/"+live(), ""))
		case "tree":
			note("insert", send("POST", base+"composite/tree/Item__c", `{"records":[{"attributes":{"type":"Item__c","referenceId":"t"},`+values("one", "7")+"}]}"))
		case "bulk1", "bulk2":
			note("insert", bulk("insert", "", header, row))
			note("update", bulk("update", "", []string{"Id", "Name", "Amount__c"}, []string{live(), "two", "7.50"}))
			note("delete", bulk("delete", "", []string{"Id"}, []string{live()}))
		case "ui":
			note("insert", send("POST", base+"ui-api/records", `{"apiName":"Item__c","fields":{`+values("one", "7")+"}}"))
		case "lightning":
			note("insert", send("POST", "/lightning/wire/createRecord", `{"apiName":"Item__c","fields":{`+values("one", "7")+"}}"))
			note("update", send("POST", "/lightning/wire/updateRecord", `{"fields":{"Id":"`+live()+`","Name":"two","Amount__c":7.50}}`))
			note("delete", send("POST", "/lightning/wire/deleteRecord", `{"recordId":"`+live()+`"}`))
		case "remote":
			note("insert", remote("create", "", `"Name":"one","Total__c":"a0T000000000001","Amount__c":7,"Day__c":"2026-12-28","Text__c":" K "`))
			note("update", remote("update", live(), `"Name":"two","Amount__c":7.50`))
			note("delete", remote("delete", live(), ""))
		case "soap":
			upsert := func(name, amount string) string {
				rec := partnerSOAPPost(s, partnerSOAPEnvelope(`<urn:upsert><urn:externalIDFieldName>Key__c</urn:externalIDFieldName><urn:sObjects xsi:type="sf:Item__c"><sf:type>Item__c</sf:type><sf:Key__c>k</sf:Key__c><sf:Name>`+name+`</sf:Name><sf:Total__c>a0T000000000001</sf:Total__c><sf:Amount__c>`+amount+`</sf:Amount__c><sf:Day__c>2026-12-28</sf:Day__c></urn:sObjects></urn:upsert>`))
				return fmt.Sprintf("%d %s", rec.Code, rec.Body)
			}
			note("upsert new", upsert("one", "7"))
			note("upsert old", upsert("two", "7.50"))
		case "record key":
			note("upsert new", send("PATCH", base+"sobjects/Item__c/Key__c/k", "{"+values("one", "7")+"}"))
			note("upsert old", send("PATCH", base+"sobjects/Item__c/Key__c/k", `{"Name":"two","Amount__c":7.50}`))
		case "collection key":
			note("upsert new", send("PATCH", base+"composite/sobjects/Item__c/Key__c", `{"records":[{`+typed+`"Key__c":"k",`+values("one", "7")+"}]}"))
			note("upsert old", send("PATCH", base+"composite/sobjects/Item__c/Key__c", `{"records":[{`+typed+`"Key__c":"k","Name":"two","Amount__c":7.50}]}`))
		default:
			note("upsert new", bulk("upsert", "Key__c", append(header, "Key__c"), append(row, "k")))
			note("upsert old", bulk("upsert", "Key__c", append(header, "Key__c"), append(second, "k")))
		}
	}
	table = append(table, engineRouteBatches(t)...)
	table = append(table, engineRouteEvents(t)...)
	got := strings.Join(table, "\n") + "\n"
	if file := os.Getenv("GLADE_ROUTE_TABLE"); file != "" {
		if err := os.WriteFile(file, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile("testdata/save_engine_route.txt")
	if err != nil {
		t.Fatal(err)
	}
	old := strings.Split(string(want), "\n")
	for i, line := range strings.Split(got, "\n") {
		if i >= len(old) || old[i] != line {
			before := "nothing"
			if i < len(old) {
				before = old[i]
			}
			t.Errorf("line %d\n   now %s\nbefore %s", i+1, line, before)
		}
	}
}

// capturedValue is what Salesforce's query answers for a case of request_values.
func capturedValue(t *testing.T, name, field string) string {
	t.Helper()
	data, err := os.ReadFile("testdata/conformance/request_values/org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	_, rest, _ := strings.Cut(string(data), "\n62.0\t1\tValueForm__c\t"+name+"\trest query\t"+field+"\t")
	_, rest, _ = strings.Cut(rest, `"`+field+`": `)
	value, _, ok := strings.Cut(rest, `, "Seen__c"`)
	if !ok {
		t.Fatalf("no row for %s", name)
	}
	return value
}

// engineRouteBatches saves three items at once, with a flow that can refuse one
// of them, read the others or call Apex.
func engineRouteBatches(t *testing.T) (table []string) {
	item := func(id, name, total string) string {
		if id != "" {
			id = `"id":"` + id + `",`
		}
		if total != "" {
			total = `,"Total__c":"` + total + `"`
		}
		return `{"attributes":{"type":"Item__c"},` + id + `"Name":"` + name + `","Amount__c":2` + total + `}`
	}
	lookup := func(when, name string) storage.FlowRule {
		return storage.FlowRule{Name: "Look" + name, Active: true, TriggerType: when, RecordTriggerType: "CreateAndUpdate", Steps: []storage.FlowStep{
			{Kind: "recordLookup", RecordLookup: storage.FlowRecordLookup{Name: "Sibling", ObjectName: "Item__c", GetFirstRecordOnly: true, StoreOutputAutomatically: true, Criteria: []storage.WorkflowCriteriaItem{{Field: "Name", Operation: "equals", Value: name}}}},
			{Kind: "fieldUpdate", FieldUpdates: []storage.WorkflowFieldUpdate{{Field: "Text__c", SourceField: "Sibling.Name"}}},
		}}
	}
	refuse := func(when, on string) storage.FlowRule {
		return storage.FlowRule{Name: "Refuse", Active: true, TriggerType: when, RecordTriggerType: on, Criteria: []storage.WorkflowCriteriaItem{{Field: "Name", Operation: "equals", Value: "bad"}},
			Steps: []storage.FlowStep{{Kind: "customError", CustomError: storage.FlowCustomError{Name: "Stop", Messages: []storage.FlowCustomErrorMessage{{Message: "a flow refused"}}}}}}
	}
	for _, tc := range []struct {
		name   string
		flows  []storage.FlowRule
		middle string
	}{
		{"plain", nil, "bad"},
		{"wrong parent", nil, "orphan"},
		{"refused before the save", []storage.FlowRule{refuse("RecordBeforeSave", "CreateAndUpdate")}, "bad"},
		{"refused after the save", []storage.FlowRule{refuse("RecordAfterSave", "CreateAndUpdate")}, "bad"},
		{"refused before the delete", []storage.FlowRule{refuse("RecordBeforeDelete", "Delete")}, "bad"},
		{"look for the first before the save", []storage.FlowRule{lookup("RecordBeforeSave", "a")}, "b"},
		{"look for the last after the save", []storage.FlowRule{lookup("RecordAfterSave", "c")}, "b"},
		{"Apex action", []storage.FlowRule{{Name: "Call", Active: true, TriggerType: "RecordAfterSave", RecordTriggerType: "Create", Steps: []storage.FlowStep{{Kind: "action",
			Action: storage.FlowAction{Name: "Act", ActionType: "apex", ActionName: "Later", ClassName: "Later", MethodName: "act", Inputs: []storage.WorkflowFieldUpdate{{Name: "ids", Field: "ids", SourceField: "Id"}}}}}}}, "b"},
	} {
		for _, all := range []bool{false, true} {
			for _, bulk := range []bool{false, true} {
				if bulk && all {
					continue
				}
				host := engineRouteHost(t)
				s := host.handler
				items := s.Org.Objects["Item__c"]
				items.Definition.FlowRules = append(items.Definition.FlowRules, tc.flows...)
				s.Org.Objects["Item__c"] = items
				total := "a0T000000000001"
				middle := total
				if tc.middle == "orphan" {
					middle = "a0T000000000009"
				}
				ids := func() (out []string) {
					for id, row := range s.Org.Objects["Item__c"].Records {
						if !row.System.IsDeleted {
							out = append(out, string(id))
						}
					}
					slices.Sort(out)
					return out
				}
				note := func(op, answer string) {
					table = append(table, fmt.Sprintf("%s all=%t bulk=%t %s: %s", tc.name, all, bulk, op, strings.TrimSpace(savedAtText.ReplaceAllString(recordIDText.ReplaceAllString(answer, "ID"), `"now"`))))
					var rows, marks []string
					for _, id := range ids() {
						row := s.Org.Objects["Item__c"].Records[storage.ID(id)]
						rows = append(rows, row.Fields["Name"].String+"/"+row.Fields["Text__c"].String)
					}
					for _, row := range s.Org.Objects["Mark__c"].Records {
						marks = append(marks, row.Fields["Name"].String)
					}
					slices.Sort(marks)
					sum, _ := json.Marshal(s.Org.Objects["Total__c"].Records["a0T000000000001"].Fields["Sum__c"])
					table = append(table, fmt.Sprintf("  rows=%q marks=%q sum=%s", rows, marks, sum))
				}
				base := gateBase("62")
				if bulk {
					run := func(op string, rows [][]string) string {
						results, ok := s.runBulkCSVRows(httptest.NewRecorder(), httptest.NewRequest("POST", base+"jobs/ingest", nil), op, "Item__c", "", rows, true, nil)
						out := fmt.Sprint(ok)
						for _, r := range results {
							out += fmt.Sprintf(" [%t %s %s]", r.Success, r.StatusCode, r.Error)
						}
						return out
					}
					note("insert", run("insert", [][]string{{"Name", "Amount__c", "Total__c"}, {"a", "2", total}, {tc.middle, "2", middle}, {"c", "2", total}}))
					rows, gone := [][]string{{"Id", "Name", "Text__c"}}, [][]string{{"Id"}}
					for i, id := range ids() {
						rows = append(rows, []string{id, []string{"a", tc.middle, "c"}[i], "x"})
						gone = append(gone, []string{id})
					}
					if len(rows) > 1 {
						note("update", run("update", rows))
						note("delete", run("delete", gone))
					}
					continue
				}
				send := func(method, path, body string) string {
					req := httptest.NewRequest(method, base+path, strings.NewReader(body))
					req.Header.Set("Content-Type", "application/json")
					rec := httptest.NewRecorder()
					s.ServeHTTP(rec, req)
					return fmt.Sprintf("%d %s", rec.Code, rec.Body)
				}
				note("insert", send("POST", "composite/sobjects", fmt.Sprintf(`{"allOrNone":%t,"records":[%s,%s,%s]}`, all, item("", "a", total), item("", tc.middle, middle), item("", "c", total))))
				var rows []string
				for i, id := range ids() {
					rows = append(rows, item(id, []string{"a", tc.middle, "c"}[i], ""))
				}
				if len(rows) > 0 {
					note("update", send("PATCH", "composite/sobjects", fmt.Sprintf(`{"allOrNone":%t,"records":[%s]}`, all, strings.Join(rows, ","))))
					note("delete", send("DELETE", fmt.Sprintf("composite/sobjects?allOrNone=%t&ids=%s", all, strings.Join(ids(), ",")), ""))
				}
			}
		}
	}
	return table
}

// engineRouteEvents publishes an event directly and from a flow. The trigger of
// the event would insert an account.
func engineRouteEvents(t *testing.T) (table []string) {
	for _, route := range []string{"record", "collection", "flow", "flow of a collection"} {
		host := engineRouteHost(t)
		s := host.handler
		path, body := "sobjects/AsyncEvt__e", `{"Tag__c":"t"}`
		if strings.HasPrefix(route, "flow") {
			items := s.Org.Objects["Item__c"]
			items.Definition.FlowRules = []storage.FlowRule{{Name: "Publish", Active: true, TriggerType: "RecordAfterSave", RecordTriggerType: "Create",
				Steps: []storage.FlowStep{{Kind: "recordCreate", RecordCreate: storage.FlowRecordCreate{Name: "Event", ObjectName: "AsyncEvt__e", InputAssignments: []storage.WorkflowFieldUpdate{{Name: "Tag__c", Field: "Tag__c", SourceField: "Name"}}}}}}}
			s.Org.Objects["Item__c"] = items
			path, body = "sobjects/Item__c", `{"Name":"one","Total__c":"a0T000000000001"}`
		}
		if strings.HasSuffix(route, "collection") {
			body = `{"records":[{"attributes":{"type":"` + strings.TrimPrefix(path, "sobjects/") + `"},` + body[1:] + `]}`
			path = "composite/sobjects"
		}
		req := httptest.NewRequest("POST", gateBase("62")+path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		s.ServeHTTP(rec, req)
		table = append(table, fmt.Sprintf("event by %s: %d %s", route, rec.Code, recordIDText.ReplaceAllString(strings.TrimSpace(rec.Body.String()), "ID")),
			fmt.Sprintf("  events=%d items=%d accounts=%d", len(s.Org.Objects["AsyncEvt__e"].Records), len(s.Org.Objects["Item__c"].Records), len(s.Org.Objects["Account"].Records)))
	}
	return table
}

// Triggers of the project change neither what a restricted user's save refuses
// nor what it stores.
func TestRestrictedSavesTakeTheEngineRoute(t *testing.T) {
	var tables [2]string
	for i, triggers := range []bool{false, true} {
		f := signedInServer(t, "Standard User", "67.0", 1)
		if triggers {
			deployTriggers(t, &gatePageState{server: f.s}, "67.0", `{"testLevel":"NoTestRun"}`, map[string]string{
				"SeeEntry": `trigger SeeEntry on Entry__c (before insert, before update, before delete) { System.debug(Trigger.size); }`})
		}
		entries := f.s.Org.Objects["Entry__c"]
		key := entries.Definition.Fields["Visible__c"]
		key.ExternalID = true
		entries.Definition.Fields["Visible__c"] = key
		f.s.Org.Objects["Entry__c"] = entries
		f.s.Org.AdvanceStoredIDSequences() // As when a database is opened.
		typed := `{"attributes":{"type":"Entry__c"},`
		note := func(what, answer string) {
			tables[i] += what + ": " + strings.TrimSpace(savedAtText.ReplaceAllString(recordIDText.ReplaceAllString(answer, "ID"), `"now"`)) + "\n"
			var rows []string
			for id, row := range f.s.Org.Objects["Entry__c"].Records {
				kind := "made"
				if id == f.hidden {
					kind = "hidden"
				} else if id == f.visible {
					kind = "visible"
				}
				rows = append(rows, fmt.Sprintf("%s %q %q deleted=%t", kind, row.Fields["Name"].String, row.Fields["Visible__c"].String, row.System.IsDeleted))
			}
			slices.Sort(rows)
			tables[i] += "  " + strings.Join(rows, ", ") + "\n"
		}
		send := func(what, method, path, body string) {
			w := f.request(method, path, body)
			note(what, fmt.Sprintf("%d %s", w.Code, w.Body))
		}
		bulk := func(what, op, key string, rows ...[]string) {
			r := httptest.NewRequest("POST", f.base+"jobs/ingest", nil)
			r.Header.Set("X-GLADE-User-Id", string(f.actor))
			results, ok := f.s.runBulkCSVRows(httptest.NewRecorder(), r, op, "Entry__c", key, rows, true, nil)
			out := fmt.Sprint(ok)
			for _, result := range results {
				out += fmt.Sprintf(" [%t %s %s]", result.Success, result.StatusCode, result.Error)
			}
			note(what, out)
		}
		send("insert", "POST", "sobjects/Entry__c", `{"Name":"record"}`)
		send("insert of a denied field", "POST", "sobjects/Entry__c", `{"Name":"record","Secret__c":"x"}`)
		send("tree", "POST", "composite/tree/Entry__c", `{"records":[{"attributes":{"type":"Entry__c","referenceId":"t"},"Name":"tree"}]}`)
		send("UI", "POST", "ui-api/records", `{"apiName":"Entry__c","fields":{"Name":"ui"}}`)
		send("Lightning", "POST", "/lightning/wire/createRecord", `{"apiName":"Entry__c","fields":{"Name":"wire"}}`)
		send("update", "PATCH", "sobjects/Entry__c/"+string(f.visible), `{"Name":"changed"}`)
		send("update of a hidden record", "PATCH", "sobjects/Entry__c/"+string(f.hidden), `{"Name":"changed"}`)
		send("collection", "PATCH", "composite/sobjects", `{"records":[`+typed+`"id":"`+string(f.visible)+`","Name":"again"},`+typed+`"id":"`+string(f.hidden)+`","Name":"again"}]}`)
		send("upsert", "PATCH", "sobjects/Entry__c/Visible__c/new", `{"Name":"key"}`)
		send("collection upsert", "PATCH", "composite/sobjects/Entry__c/Visible__c", `{"records":[`+typed+`"Visible__c":"new","Name":"key again"},`+typed+`"Visible__c":"other","Name":"other key"}]}`)
		bulk("bulk insert", "insert", "", []string{"Name"}, []string{"bulk"})
		bulk("bulk update", "update", "", []string{"Id", "Name"}, []string{string(f.visible), "bulk"}, []string{string(f.hidden), "bulk"})
		bulk("bulk upsert", "upsert", "Visible__c", []string{"Visible__c", "Name"}, []string{"new", "bulk key"})
		send("delete of a hidden record", "DELETE", "sobjects/Entry__c/"+string(f.hidden), "")
		send("delete", "DELETE", "sobjects/Entry__c/"+string(f.visible), "")
	}
	if tables[0] != tables[1] {
		t.Errorf("without triggers\n%s\nwith triggers\n%s", tables[0], tables[1])
	}
	for _, want := range []string{`made "bulk" ""`, `made "bulk key" "new"`, `made "other key" "other"`, `made "record" ""`, `made "tree" ""`, `made "ui" ""`, `made "wire" ""`, `hidden "Invisible" "Sample" deleted=false`, `visible "bulk" "Sample" deleted=true`} {
		if !strings.Contains(tables[1][strings.LastIndex(tables[1][:len(tables[1])-1], "\n"):], want) {
			t.Errorf("no %s after the saves:\n%s", want, tables[1])
		}
	}
}
