package server

import (
	"fmt"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// numberFormServer has accounts and contacts with number and text keys. Its
// triggers read the numbers as Apex decimals before and after the save.
func numberFormServer(t *testing.T, unique bool) (*Server, *storage.OrgState) {
	t.Helper()
	root := deployProject(t, map[string]string{"classes/Anchor.cls": "public class Anchor {}"})
	org := testOrg()
	storage.EnsureStandardObject(&org, "Contact")
	for _, name := range []string{"Account", "Contact"} {
		object := org.Objects[name]
		object.Definition = object.Definition.Clone()
		object.Definition.Fields["Num__c"] = storage.Field{APIName: "Num__c", Type: storage.FieldDecimal, DisplayType: "DOUBLE", Precision: 12, Scale: 2, ScaleSpecified: true, ExternalID: true, Unique: unique}
		object.Definition.Fields["Text__c"] = storage.Field{APIName: "Text__c", Type: storage.FieldString, DisplayType: "STRING", Length: 40, ExternalID: true}
		org.Objects[name] = object
	}
	s := deployServer(t, root, &org, nil)
	deployTriggers(t, s, "67.0", `{"testLevel":"NoTestRun"}`, map[string]string{
		"Halve": `trigger Halve on Account (before insert, before update, after insert, after update) {
			for (Account a : Trigger.new) {
				if (a.Num__c == null) continue;
				if (Trigger.isBefore && a.Name == 'Raise') a.Num__c = a.Num__c + 1;
				Decimal half = a.Num__c / 2;
				Decimal old = Trigger.isUpdate ? Trigger.old[0].Num__c : null;
				if (old != null) half = half + old - old;
				if (Trigger.isBefore) a.Description = String.valueOf(half);
				else {
					Decimal queried = ((Account) Database.query('SELECT Num__c FROM Account WHERE Id = \'' + a.Id + '\'')[0]).Num__c / 2;
					if (Decimal.valueOf(a.Description) != half || queried != half) a.addError('After: ' + half + ' ' + queried + ' ' + a.Description);
				}
			}
		}`,
	})
	return s.server, &org
}

func sendAccount(s *Server, method, path, body string) string {
	w := httptest.NewRecorder()
	s.ServeHTTP(w, httptest.NewRequest(method, gateBase("67")+path, strings.NewReader(body)))
	return fmt.Sprintf("%d %s", w.Code, w.Body)
}

func bulkRows(s *Server, op, object, key string, rows ...[]string) string {
	results, _ := s.runBulkCSVRows(httptest.NewRecorder(), httptest.NewRequest("POST", gateBase("67")+"jobs/ingest", nil), op, object, key, rows, true, nil)
	out := ""
	for _, result := range results {
		out += fmt.Sprintf("[%t %t %s %s]", result.Success, result.Created, result.StatusCode, result.Error)
	}
	return out
}

func onlyAccount(t *testing.T, org *storage.OrgState, when string) storage.Record {
	t.Helper()
	if n := len(org.Objects["Account"].Records); n != 1 {
		t.Fatalf("%s: %d accounts", when, n)
	}
	for _, row := range org.Objects["Account"].Records {
		return row
	}
	return storage.Record{}
}

// A number has one form, with triggers and without them.
func TestTriggeredSaveKeepsNumberForm(t *testing.T) {
	for _, form := range []string{`7`, `7.0`, `7.5`, `7.50`, `"7"`, `"7.50"`, `"007"`, `"1e3"`, `0`, `-7`, `1234567890`} {
		for _, bulk := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/bulk=%t", form, bulk), func(t *testing.T) {
				plain := strings.Trim(form, `"`)
				var stored [2][]storage.Value
				for i, triggers := range []bool{false, true} {
					s, org := numberFormServer(t, false)
					if !triggers {
						s.runtime = nil
					}
					answers := []string{}
					note := func(answer string) {
						answers = append(answers, answer)
						row := onlyAccount(t, org, strings.Join(answers, "; "))
						stored[i] = append(stored[i], row.Fields["Num__c"], row.Fields["Text__c"])
						if triggers && row.Fields["Description"].String == "" {
							t.Errorf("no trigger ran: %s", answer)
						}
					}
					if bulk {
						note(bulkRows(s, "insert", "Account", "", []string{"Name", "Num__c", "Text__c"}, []string{"A", plain, plain}))
						note(bulkRows(s, "update", "Account", "", []string{"Id", "Name"}, []string{string(onlyAccount(t, org, "").ID), "B"}))
						note(bulkRows(s, "update", "Account", "", []string{"Id", "Num__c"}, []string{string(onlyAccount(t, org, "").ID), strings.ReplaceAll(plain, "7", "8")}))
						continue
					}
					note(sendAccount(s, "POST", "sobjects/Account", `{"Name":"A","Num__c":`+form+`,"Text__c":`+form+`}`))
					id := string(onlyAccount(t, org, "").ID)
					note(sendAccount(s, "PATCH", "sobjects/Account/"+id, `{"Name":"B"}`))
					note(sendAccount(s, "PATCH", "composite/sobjects", `{"records":[{"attributes":{"type":"Account"},"Id":"`+id+`","Num__c":`+form+`}]}`))
				}
				for i := range stored[0] {
					if fmt.Sprintf("%#v", stored[0][i]) != fmt.Sprintf("%#v", stored[1][i]) {
						t.Errorf("value %d is %+v without triggers and %+v with them", i, stored[0][i], stored[1][i])
					}
				}
			})
		}
	}
}

func TestTriggeredSaveKeepsChangedNumber(t *testing.T) {
	s, org := numberFormServer(t, false)
	answer := sendAccount(s, "POST", "sobjects/Account", `{"Name":"Raise","Num__c":7}`)
	if got := onlyAccount(t, org, answer).Fields["Num__c"]; got.Kind != storage.ValueDecimal || got.Decimal != "8.00" {
		t.Errorf("the trigger's number is %+v", got)
	}
}

// Two records do not get one unique number, whichever of them ran a trigger.
func TestTriggeredSaveKeepsUniqueNumber(t *testing.T) {
	for _, forms := range [][2]string{{"7", "7"}, {"7.5", "7.5"}} {
		for _, first := range []bool{false, true} {
			s, org := numberFormServer(t, true)
			runtime := s.runtime
			save := func(triggers bool, body string) string {
				s.runtime = nil
				if triggers {
					s.runtime = runtime
				}
				return sendAccount(s, "POST", "sobjects/Account", body)
			}
			save(first, `{"Name":"A","Num__c":`+forms[0]+`}`)
			if got := save(!first, `{"Name":"B","Num__c":`+forms[1]+`}`); !strings.Contains(got, "DUPLICATE_VALUE") {
				t.Errorf("second insert, first with triggers=%t: %s", first, got)
			}
			s.runtime = runtime
			if got := sendAccount(s, "PATCH", "sobjects/Account/Text__c/other", `{"Name":"C","Num__c":`+forms[1]+`}`); !strings.Contains(got, "DUPLICATE_VALUE") {
				t.Errorf("upsert by another key: %s", got)
			}
			onlyAccount(t, org, "unique number")
		}
	}
}

func TestBulkReplayFindsNumberKey(t *testing.T) {
	for _, key := range []string{"007", "7", "7.50"} {
		s, org := numberFormServer(t, false)
		bulkRows(s, "insert", "Account", "", []string{"Name", "Num__c"}, []string{"A", key})
		answer := bulkRows(s, "upsert", "Account", "Num__c", []string{"Name", "Num__c"}, []string{"B", key})
		if row := onlyAccount(t, org, key+answer); row.Fields["Name"].String != "B" {
			t.Errorf("%s: %s", key, answer)
		}
		if got := bulkRows(s, "insert", "Contact", "", []string{"LastName", "Account.Num__c"}, []string{"L", key}); !strings.HasPrefix(got, "[true") {
			t.Errorf("parent by %s: %s", key, got)
		}
	}
}

func TestFlowFindsNumberOfTriggeredSave(t *testing.T) {
	s, org := numberFormServer(t, false)
	contacts := org.Objects["Contact"]
	contacts.Definition.FlowRules = []storage.FlowRule{{
		Name: "MarkAccount", Active: true, TriggerType: "RecordAfterSave", RecordTriggerType: "CreateAndUpdate",
		Steps: []storage.FlowStep{{Kind: "recordUpdate", RecordUpdate: storage.FlowRecordUpdate{Name: "Mark", ObjectName: "Account",
			Criteria:         []storage.WorkflowCriteriaItem{{Field: "Num__c", Operation: "equals", SourceField: "Num__c"}},
			InputAssignments: []storage.WorkflowFieldUpdate{{Name: "Name", Field: "Name", LiteralValue: "Marked"}}}}},
	}}
	org.Objects["Contact"] = contacts
	sendAccount(s, "POST", "sobjects/Account", `{"Name":"A","Num__c":7}`)
	answer := sendAccount(s, "PATCH", "composite/sobjects/Contact/Text__c", `{"records":[{"attributes":{"type":"Contact"},"LastName":"L","Text__c":"c","Num__c":7}]}`)
	if row := onlyAccount(t, org, answer); row.Fields["Name"].String != "Marked" {
		t.Errorf("the flow did not find the account: %s", answer)
	}
	if n := len(org.Objects["Contact"].Records); n != 1 {
		t.Errorf("%d contacts: %s", n, answer)
	}
}

// Every kind of field is stored as without triggers, and Apex reads each form
// before the save, after it and in a query.
func TestTriggeredSaveKeepsRequestForm(t *testing.T) {
	const parent = "001000000000901"
	text := storage.Field{Type: storage.FieldString, DisplayType: "STRING", Length: 40}
	fields := map[string]storage.Field{
		"Text__c":  text,
		"Num__c":   {Type: storage.FieldDecimal, DisplayType: "DOUBLE", Precision: 12, Scale: 2, ScaleSpecified: true},
		"Pct__c":   {Type: storage.FieldDecimal, DisplayType: "PERCENT", Precision: 12, Scale: 2, ScaleSpecified: true},
		"Cur__c":   {Type: storage.FieldDecimal, DisplayType: "CURRENCY", Precision: 12, Scale: 2, ScaleSpecified: true},
		"Int__c":   {Type: storage.FieldInteger, DisplayType: "INTEGER"},
		"Box__c":   {Type: storage.FieldBoolean, DisplayType: "BOOLEAN"},
		"Day__c":   {Type: storage.FieldDate, DisplayType: "DATE"},
		"At__c":    {Type: storage.FieldDateTime, DisplayType: "DATETIME"},
		"Time__c":  {Type: storage.FieldTime, DisplayType: "TIME"},
		"Up__c":    {Type: storage.FieldReference, DisplayType: "REFERENCE", ReferenceTo: []string{"Account"}, RelationshipName: "Up__r"},
		"Pick__c":  {Type: storage.FieldPicklist, DisplayType: "PICKLIST", PicklistValues: []storage.PicklistValue{{Value: "A", Label: "A", Active: true}, {Value: "B", Label: "B", Active: true}}},
		"Multi__c": {Type: storage.FieldMultiPicklist, DisplayType: "MULTIPICKLIST", PicklistValues: []storage.PicklistValue{{Value: "A", Label: "A", Active: true}, {Value: "B", Label: "B", Active: true}}},
		"Long__c":  {Type: storage.FieldString, DisplayType: "TEXTAREA", LongTextArea: true, Length: 1000},
	}
	// The expression uses the value as its own Apex type.
	use := map[string]string{
		"Text__c": "a.Text__c.length() > 0", "Num__c": "a.Num__c / 2 * 2 == a.Num__c && a.Num__c.setScale(1) != null", "Pct__c": "a.Pct__c / 2 * 2 == a.Pct__c", "Cur__c": "a.Cur__c / 2 * 2 == a.Cur__c",
		"Int__c": "a.Int__c + 1 > a.Int__c", "Box__c": "a.Box__c || !a.Box__c", "Day__c": "a.Day__c.addDays(1) > a.Day__c", "At__c": "a.At__c.addDays(1) > a.At__c",
		"Time__c": "a.Time__c.hour() == 10", "Up__c": "String.valueOf(a.Up__c).startsWith('001000000000901')", "Pick__c": "a.Pick__c.length() > 0", "Multi__c": "a.Multi__c.split(';').size() > 0", "Long__c": "a.Long__c.length() > 0",
	}
	forms := []struct{ field, json string }{
		{"Text__c", `"K"`}, {"Text__c", `" K "`}, {"Text__c", `7`}, {"Text__c", `true`}, {"Text__c", `""`}, {"Text__c", `null`},
		{"Num__c", `7`}, {"Num__c", `7.5`}, {"Num__c", `"7.50"`}, {"Num__c", `"007"`}, {"Num__c", `1e3`}, {"Num__c", `null`},
		{"Pct__c", `7`}, {"Pct__c", `"7"`}, {"Cur__c", `7`}, {"Cur__c", `"7"`}, {"Int__c", `7`}, {"Int__c", `"7"`},
		{"Box__c", `true`}, {"Box__c", `false`}, {"Box__c", `"true"`}, {"Box__c", `"False"`}, {"Box__c", `1`}, {"Box__c", `0`},
		{"Day__c", `"2026-12-28"`}, {"Day__c", `""`}, {"Day__c", `null`},
		{"At__c", `"2026-12-28T10:11:12Z"`}, {"At__c", `"2026-12-28T10:11:12.000+0000"`}, {"At__c", `"2026-12-28T10:11:12.345Z"`}, {"At__c", `"2026-12-28T12:11:12+02:00"`}, {"At__c", `""`},
		{"Time__c", `"10:11:12.000Z"`}, {"Up__c", `"` + parent + `"`}, {"Up__c", `"` + parent + `AAA"`}, {"Up__c", `null`},
		{"Pick__c", `"A"`}, {"Pick__c", `""`}, {"Multi__c", `"B;A"`}, {"Multi__c", `""`}, {"Long__c", `"a\n\n"`},
	}
	namespace := ""
	server := func(field string, triggers bool) (*Server, *storage.OrgState) {
		root := deployProject(t, map[string]string{"classes/Anchor.cls": "public class Anchor {}"})
		if namespace != "" {
			writeServerTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app"}],"sourceApiVersion":"67.0","namespace":"`+namespace+`"}`)
		}
		org := testOrg()
		org.Namespace = namespace
		account := org.Objects["Account"]
		account.Definition = account.Definition.Clone()
		for name, definition := range fields {
			if namespace != "" {
				name = namespace + "__" + name
			}
			definition.APIName = name
			account.Definition.Fields[name] = definition
		}
		account.PutRecord(parent, storage.Record{ID: parent, Object: "Account", Fields: map[string]storage.Value{"Name": storage.StringValue("Parent")}})
		org.Objects["Account"] = account
		s := deployServer(t, root, &org, nil).server
		if triggers {
			deployTriggers(t, &gatePageState{server: s}, "67.0", `{"testLevel":"NoTestRun"}`, map[string]string{
				"Use": `trigger Use on Account (before insert, before update, after insert, after update) {
					List<Account> rows = new List<Account>(Trigger.new);
					if (Trigger.isUpdate) rows.addAll(Trigger.old);
					if (Trigger.isAfter) for (SObject row : Database.query('SELECT ` + field + ` FROM Account WHERE Id = \'' + Trigger.new[0].Id + '\'')) rows.add((Account) row);
					for (Account a : rows) if (a.` + field + ` != null && !(` + use[field] + `)) Trigger.new[0].addError('Cannot use ' + a.` + field + `);
					if (Trigger.isBefore) for (Account a : Trigger.new) a.Description = 'ran';
				}`})
		}
		return s, &org
	}
	for _, namespace = range []string{"", "acme"} {
		for _, field := range []string{"Text__c", "Num__c", "Pct__c", "Cur__c", "Int__c", "Box__c", "Day__c", "At__c", "Time__c", "Up__c", "Pick__c", "Multi__c", "Long__c"} {
			t.Run(namespace+field, func(t *testing.T) {
				stored := field
				if namespace != "" {
					stored = namespace + "__" + field
				}
				plain, plainOrg := server(field, false)
				triggered, triggeredOrg := server(field, true)
				for _, form := range forms {
					if form.field != field {
						continue
					}
					for _, route := range []string{"REST", "Bulk 1", "Bulk 2"} {
						cell := strings.NewReplacer(`\n`, "\n").Replace(strings.Trim(form.json, `"`))
						if route != "REST" && form.json == "null" {
							if cell = "#N/A"; route == "Bulk 1" {
								continue
							}
						}
						run := func(s *Server, org *storage.OrgState) (out []string) {
							look := func(answer string) {
								for id, row := range org.Objects["Account"].Records {
									if id != parent {
										out = append(out, fmt.Sprintf("%#v null=%t", row.Fields[stored], row.ExplicitNulls[stored]))
										if s == triggered && row.Fields["Description"].String != "ran" {
											t.Errorf("%s %s: no trigger ran: %s", route, form.json, answer)
										}
										return
									}
								}
								out = append(out, answer)
							}
							id := ""
							if route == "REST" {
								look(sendAccount(s, "POST", "sobjects/Account", `{"Name":"A","`+field+`":`+form.json+`}`))
							} else {
								results, _ := s.runBulkCSVRows(httptest.NewRecorder(), httptest.NewRequest("POST", gateBase("67")+"jobs/ingest", nil), "insert", "Account", "", [][]string{{"Name", field}, {"A", cell}}, route == "Bulk 2", nil)
								look(fmt.Sprintf("%+v", results))
							}
							for key := range org.Objects["Account"].Records {
								if key != parent {
									id = string(key)
								}
							}
							if id == "" {
								return out
							}
							// The value stays as it is, then comes again.
							look(sendAccount(s, "PATCH", "sobjects/Account/"+id, `{"Name":"B"}`))
							if route == "REST" {
								look(sendAccount(s, "PATCH", "sobjects/Account/"+id, `{"`+field+`":`+form.json+`}`))
							} else {
								results, _ := s.runBulkCSVRows(httptest.NewRecorder(), httptest.NewRequest("POST", gateBase("67")+"jobs/ingest", nil), "update", "Account", "", [][]string{{"Id", field}, {id, cell}}, route == "Bulk 2", nil)
								look(fmt.Sprintf("%+v", results))
							}
							accounts := org.Objects["Account"]
							accounts.DeleteRecord(storage.ID(id))
							org.Objects["Account"] = accounts
							return out
						}
						want, got := run(plain, plainOrg), run(triggered, triggeredOrg)
						if form.json == `""` && field != "Text__c" {
							// A blank can be a blank text without a trigger and null with one.
							// Only a REST date refuses it, see request_values/org.tsv day_empty.
							for _, row := range append(want, got...) {
								if refused := route == "REST" && field == "Day__c"; refused != strings.HasPrefix(row, "400 ") || !refused && !strings.HasPrefix(row, "storage.Value{") {
									t.Errorf("%s blank: %s", route, row)
								}
							}
							continue
						}
						if strings.Join(want, "\n") != strings.Join(got, "\n") {
							t.Errorf("%s %s:\nwithout triggers %s\nwith triggers    %s", route, form.json, strings.Join(want, "; "), strings.Join(got, "; "))
						}
					}
				}
			})
		}
	}
}

// The saves that a trigger, a flow or a roll-up of a request makes keep the
// form of the fields that they do not change.
func TestNestedSaveKeepsStoredForm(t *testing.T) {
	for _, own := range []bool{false, true} {
		for _, form := range []string{`7`, `"7"`, `"007"`, `7.5`} {
			for _, how := range []string{"named", "queried", "upsert", "flow"} {
				t.Run(fmt.Sprintf("%s/%s/trigger=%t", how, form, own), func(t *testing.T) {
					s, org := numberFormServer(t, true)
					change := map[string]string{
						"named":   "update new Account(Id = c.AccountId, Name = 'Changed');",
						"queried": "Account a = (Account) Database.query('SELECT Id, Name, Num__c, Text__c FROM Account LIMIT 1')[0]; a.Name = 'Changed'; update a;",
						"upsert":  "Account a = new Account(Id = c.AccountId, Name = 'Changed'); upsert a;",
						"flow":    "c.Id = c.Id;",
					}[how]
					triggers := map[string]string{"Nested": "trigger Nested on Contact (after insert) { for (Contact c : Trigger.new.deepClone(true)) { " + change + " } }"}
					if !own {
						triggers["Halve"] = "trigger Halve on Account (after undelete) {}"
					}
					deployTriggers(t, &gatePageState{server: s}, "67.0", `{"testLevel":"NoTestRun"}`, triggers)
					if how == "flow" {
						contacts := org.Objects["Contact"]
						contacts.Definition = contacts.Definition.Clone()
						contacts.Definition.FlowRules = []storage.FlowRule{{
							Name: "Rename", Active: true, TriggerType: "RecordAfterSave", RecordTriggerType: "Create",
							Steps: []storage.FlowStep{{Kind: "recordUpdate", RecordUpdate: storage.FlowRecordUpdate{Name: "Rename", ObjectName: "Account",
								Criteria:         []storage.WorkflowCriteriaItem{{Field: "Id", Operation: "equals", SourceField: "AccountId"}},
								InputAssignments: []storage.WorkflowFieldUpdate{{Name: "Name", Field: "Name", LiteralValue: "Changed"}}}}},
						}}
						org.Objects["Contact"] = contacts
					}
					const upsert = "composite/sobjects/Account/Num__c"
					sendAccount(s, "PATCH", upsert, `{"records":[{"attributes":{"type":"Account"},"Name":"A","Text__c":7,"Num__c":`+form+`}]}`)
					first := onlyAccount(t, org, "first upsert")
					answer := sendAccount(s, "POST", "sobjects/Contact", `{"LastName":"L","AccountId":"`+string(first.ID)+`"}`)
					row := onlyAccount(t, org, answer)
					if row.Fields["Name"].String != "Changed" {
						t.Fatalf("the account did not change: %s", answer)
					}
					for _, field := range []string{"Num__c", "Text__c"} {
						if before, after := fmt.Sprintf("%#v", first.Fields[field]), fmt.Sprintf("%#v", row.Fields[field]); before != after {
							t.Errorf("%s was %s and is %s", field, before, after)
						}
					}
					answer = sendAccount(s, "PATCH", upsert, `{"records":[{"attributes":{"type":"Account"},"Name":"Again","Num__c":`+form+`}]}`)
					onlyAccount(t, org, answer)
				})
			}
		}
	}
}

func TestBlankCheckboxCellWithFlow(t *testing.T) {
	s, org := numberFormServer(t, false)
	account := org.Objects["Account"]
	account.Definition = account.Definition.Clone()
	account.Definition.Fields["Box__c"] = storage.Field{APIName: "Box__c", Type: storage.FieldBoolean, DisplayType: "BOOLEAN"}
	account.Definition.FlowRules = []storage.FlowRule{{Name: "Before", Active: true, TriggerType: "RecordBeforeSave", RecordTriggerType: "Create",
		Steps: []storage.FlowStep{{Kind: "fieldUpdate", FieldUpdates: []storage.WorkflowFieldUpdate{{Field: "Text__c", LiteralValue: "flow"}}}}}}
	org.Objects["Account"] = account
	for _, triggers := range []bool{true, false} {
		if !triggers {
			s.runtime = s.runtime.CloneRuntime(nil)
			s.runtime.Triggers = nil
		}
		results, _ := s.runBulkCSVRows(httptest.NewRecorder(), httptest.NewRequest("POST", gateBase("67")+"jobs/ingest", nil), "insert", "Account", "", [][]string{{"Name", "Box__c"}, {"A", ""}}, false, nil)
		if len(results) != 1 || !results[0].Success {
			t.Errorf("triggers=%t: %+v", triggers, results)
		}
	}
	for _, row := range org.Objects["Account"].Records {
		if row.Fields["Text__c"].String != "flow" {
			t.Errorf("the flow did not run: %+v", row.Fields)
		}
	}
}

// A query finds a date that a request stored as text, also by the value that
// Apex read from it.
func TestQueryFindsDateOfRequest(t *testing.T) {
	s, org := numberFormServer(t, false)
	account := org.Objects["Account"]
	account.Definition = account.Definition.Clone()
	account.Definition.Fields["Day__c"] = storage.Field{APIName: "Day__c", Type: storage.FieldDate, DisplayType: "DATE"}
	account.Definition.Fields["At__c"] = storage.Field{APIName: "At__c", Type: storage.FieldDateTime, DisplayType: "DATETIME"}
	for i, day := range []storage.Value{storage.StringValue("2026-12-28"), storage.DateValue("2026-12-27"), storage.StringValue("2026-12-26")} {
		id := storage.ID(fmt.Sprintf("00100000000090%d", i))
		at := storage.StringValue(day.String + "T10:11:12.000+0000")
		if day.Kind == storage.ValueDate {
			at = storage.DateTimeValue(day.String + "T10:11:12Z")
		}
		// A load and a fixture pass the older forms through RecordForm.
		row, _ := storage.RecordForm(account.Definition, storage.Record{ID: id, Object: "Account", Fields: map[string]storage.Value{"Name": storage.StringValue(day.String), "Day__c": day, "At__c": at}})
		account.PutRecord(id, row)
	}
	org.Objects["Account"] = account
	for query, want := range map[string]string{
		"WHERE Day__c = 2026-12-28":                                     "2026-12-28",
		"WHERE Day__c > 2026-12-26 ORDER BY Day__c":                     "2026-12-27 2026-12-28",
		"WHERE Day__c < 2026-12-28 ORDER BY Day__c DESC":                "2026-12-27 2026-12-26",
		"WHERE At__c = 2026-12-28T10:11:12Z":                            "2026-12-28",
		"WHERE At__c >= 2026-12-27T10:11:12Z ORDER BY At__c":            "2026-12-27 2026-12-28",
		"WHERE Day__c != 2026-12-28 AND Day__c != null ORDER BY Day__c": "2026-12-26 2026-12-27",
	} {
		w := sendAccount(s, "GET", "query?q="+url.QueryEscape("SELECT Name FROM Account "+query), "")
		var names []string
		for _, part := range strings.Split(w, `"Name":"`)[1:] {
			names = append(names, part[:10])
		}
		if got := strings.Join(names, " "); got != want {
			t.Errorf("%s: %q, want %q: %.300s", query, got, want, w)
		}
	}
	code := `for (SObject a : Database.query('SELECT Id, Day__c, At__c FROM Account')) {
		Object day = a.get('Day__c'); Object at = a.get('At__c');
		System.assertEquals(1, Database.query('SELECT Id FROM Account WHERE Day__c = :day AND At__c = :at').size());
	}`
	if got := sendAccount(s, "GET", "tooling/executeAnonymous/?anonymousBody="+url.QueryEscape(code), ""); !strings.Contains(got, `"success":true`) {
		t.Errorf("bind of a read date: %s", got)
	}
}

// The second row of a record does not take the first one back.
func TestTriggeredSaveOfOneRecordTwice(t *testing.T) {
	s, org := numberFormServer(t, false)
	bulkRows(s, "insert", "Account", "", []string{"Name", "Num__c"}, []string{"A", "007"})
	id := string(onlyAccount(t, org, "insert").ID)
	answer := bulkRows(s, "update", "Account", "", []string{"Id", "Num__c", "Name"}, []string{id, "008", ""}, []string{id, "", "B"})
	if row := onlyAccount(t, org, answer); row.Fields["Num__c"].Decimal != "8" || row.Fields["Name"].String != "B" {
		t.Errorf("stored %+v: %s", row.Fields, answer)
	}
}

// The answer for a single record has numbers, like a query.
func TestRecordAnswerHasNumbers(t *testing.T) {
	for _, triggers := range []bool{false, true} {
		s, org := numberFormServer(t, false)
		if !triggers {
			s.runtime = nil
		}
		for _, form := range []string{`7`, `7.0`, `"7"`, `"007"`, `7.50`} {
			sendAccount(s, "POST", "sobjects/Account", `{"Name":"A","Num__c":`+form+`}`)
			row := onlyAccount(t, org, form)
			want := `"Num__c":7.0`
			if form == `7.50` {
				want = `"Num__c":7.5`
			}
			for _, path := range []string{"sobjects/Account/" + string(row.ID), "sobjects/Account/" + string(row.ID) + "?fields=Num__c", "query?q=SELECT+Num__c+FROM+Account"} {
				if got := sendAccount(s, "GET", path, ""); !strings.Contains(got, want) {
					t.Errorf("%s by %.30s: %s, want %s", form, path, got, want)
				}
			}
			accounts := org.Objects["Account"]
			accounts.DeleteRecord(row.ID)
			org.Objects["Account"] = accounts
		}
	}
}
