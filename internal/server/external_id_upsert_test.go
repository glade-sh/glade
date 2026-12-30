package server

import (
	"net/http/httptest"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// A trigger or a record flow on the object does not change how an upsert by
// external ID finds its records: row by row, by the engine's comparison. The
// answers are those of v0.5.4, apart from two rows with the same text key, which are
// both refused (TestUpsertKeyRoutesNativeConformance). In 0.5.5 no trigger ran here. Now it runs, once
// for each row, as an insert or an update like the answer says.
func TestExternalIDUpsertMatchesInOrder(t *testing.T) {
	text, number := storage.FieldString, storage.FieldDecimal
	for _, tc := range []struct {
		name    string
		kind    storage.FieldType
		stored  storage.Value // the key of the record that exists
		rows    [][]string    // Id, key, name
		want    []string      // the names that are left
		created []bool
	}{
		{"padded", text, storage.StringValue("K"), [][]string{{"", " K ", "Changed"}}, []string{"Changed"}, []bool{false}},
		{"other case", text, storage.StringValue("K"), [][]string{{"", "k", "Changed"}}, []string{"Changed"}, []bool{false}},
		{"changed key", text, storage.StringValue("old"), [][]string{{"own", "new", "First"}, {"", "new", "Second"}}, []string{"Second"}, []bool{false, false}},
		{"freed key", text, storage.StringValue("old"), [][]string{{"own", "new", "First"}, {"", "old", "Second"}}, []string{"First", "Second"}, []bool{false, true}},
		{"repeated number", number, storage.DecimalValue("1"), [][]string{{"", "7.5", "First"}, {"", "7.5", "Second"}}, []string{"Own", "Second"}, []bool{true, false}},
		{"repeated whole number", number, storage.DecimalValue("1"), [][]string{{"", "7", "First"}, {"", "7", "Second"}}, []string{"Own", "Second"}, []bool{true, false}},
	} {
		for _, automation := range []string{"trigger", "flow"} {
			for _, unique := range []bool{false, true} {
				t.Run(tc.name+"/"+automation+"/unique="+strconv.FormatBool(unique), func(t *testing.T) {
					s, org := externalIDUpsertServer(t, automation, tc.kind, unique, tc.stored)
					data := [][]string{{"Id", "Key__c", "Name"}}
					inserts := 0
					for i, row := range tc.rows {
						id := row[0]
						if id != "" {
							id = "001000000000001"
						}
						data = append(data, []string{id, row[1], row[2]})
						if tc.created[i] {
							inserts++
						}
					}
					results, ok := s.runBulkCSVRows(httptest.NewRecorder(), httptest.NewRequest("POST", gateBase("67")+"jobs/ingest", nil), "upsert", "Account", "Key__c", data, true, nil)
					if !ok || len(results) != len(tc.created) {
						t.Fatalf("results = %+v", results)
					}
					for i, result := range results {
						if !result.Success || result.Created != tc.created[i] {
							t.Errorf("row %d = %+v, want created=%t", i, result, tc.created[i])
						}
					}
					if got := accountNames(org); !slices.Equal(got, tc.want) {
						t.Errorf("records %q, want %q", got, tc.want)
					}
					if automation == "trigger" {
						checkTriggerMarks(t, org, results)
					}
					// The flow runs once for each new record.
					if n := len(org.Objects["Contact"].Records); automation == "flow" && n != inserts || automation == "trigger" && n != 0 {
						t.Errorf("%d contacts from the flow, %d inserts", n, inserts)
					}
				})
			}
		}
	}
}

func TestExternalIDUpsertRoutes(t *testing.T) {
	for _, automation := range []string{"trigger", "flow"} {
		t.Run(automation, func(t *testing.T) {
			s, org := externalIDUpsertServer(t, automation, storage.FieldString, false, storage.StringValue("K"))
			send := func(path, body string) string {
				w := httptest.NewRecorder()
				s.ServeHTTP(w, httptest.NewRequest("PATCH", gateBase("67")+path, strings.NewReader(body)))
				return strconv.Itoa(w.Code) + " " + w.Body.String()
			}
			if got := send("sobjects/Account/Key__c/%20K%20", `{"Name":"One"}`); !strings.HasPrefix(got, "200") || !strings.Contains(got, `"created":false`) {
				t.Errorf("record: %s", got)
			}
			const collection = "composite/sobjects/Account/Key__c"
			if got := send(collection, `{"allOrNone":true,"records":[{"Name":"New","Key__c":"m"},{"Key__c":"nameless"}]}`); strings.Contains(got, `"success":true`) || strings.Count(got, `"success":false`) != 2 {
				t.Errorf("all or none: %s", got)
			}
			if got := accountNames(org); !slices.Equal(got, []string{"One"}) || len(org.Objects["Contact"].Records) != 0 {
				t.Errorf("after a refused request: %q and %d contacts", got, len(org.Objects["Contact"].Records))
			}
			got := send(collection, `{"records":[{"Name":"Two","Key__c":" k"},{"Name":"First","Key__c":"n"},{"Name":"Second","Key__c":"N "}]}`)
			if strings.Count(got, `"success":true`) != 1 || strings.Count(got, "Duplicate external id specified: n") != 2 {
				t.Errorf("collection: %s", got)
			}
			if got := accountNames(org); !slices.Equal(got, []string{"Two"}) {
				t.Errorf("records %q", got)
			}
		})
	}
}

// A trigger's save stores the number 7 of a request as a decimal. An upsert
// with 7 finds it, and finds an integer of an earlier version too.
func TestExternalIDUpsertFindsWholeNumber(t *testing.T) {
	for _, stored := range []storage.Value{storage.IntegerValue(7), storage.DecimalValue("7"), storage.DecimalValue("7.00")} {
		for _, unique := range []bool{false, true} {
			for _, path := range []string{"sobjects/Account/Key__c/7", "composite/sobjects/Account/Key__c"} {
				s, org := externalIDUpsertServer(t, "trigger", storage.FieldDecimal, unique, stored)
				body := `{"Name":"New"}`
				if strings.HasPrefix(path, "composite") {
					body = `{"records":[{"Name":"New","Key__c":7}]}`
				}
				w := httptest.NewRecorder()
				s.ServeHTTP(w, httptest.NewRequest("PATCH", gateBase("67")+path, strings.NewReader(body)))
				if got := accountNames(org); !slices.Equal(got, []string{"New"}) {
					t.Errorf("%s with %+v stored, unique=%t: records %q, HTTP %d %s", path, stored, unique, got, w.Code, w.Body)
				}
			}
		}
	}
}

func accountNames(org *storage.OrgState) (names []string) {
	for _, row := range org.Objects["Account"].Records {
		names = append(names, row.Fields["Name"].String)
	}
	slices.Sort(names)
	return names
}

// checkTriggerMarks compares what the triggers of each record's last save saw
// with the answers of the upsert.
func checkTriggerMarks(t *testing.T, org *storage.OrgState, results []bulkCSVResult) {
	t.Helper()
	last := map[storage.ID]string{}
	for _, result := range results {
		last[storage.ID(result.ID)] = map[bool]string{false: "update", true: "insert"}[result.Created]
	}
	for id, want := range last {
		_, row, _ := storage.LookupRecordByID(org.Objects["Account"].Records, id)
		if got := row.Fields["Description"].String; got != want {
			t.Errorf("%s: the triggers saw %q, the answer says %q", row.Fields["Name"].String, got, want)
		}
	}
}

// externalIDUpsertServer has an account with the given key. Its trigger notes
// the operation, and its flow writes a contact for each new account.
func externalIDUpsertServer(t *testing.T, automation string, kind storage.FieldType, unique bool, stored storage.Value) (*Server, *storage.OrgState) {
	t.Helper()
	root := deployProject(t, map[string]string{"classes/Anchor.cls": "public class Anchor {}"})
	org := testOrg()
	storage.EnsureStandardObject(&org, "Contact")
	s := deployServer(t, root, &org, nil)
	if automation == "trigger" {
		deployTriggers(t, s, "67.0", `{"testLevel":"NoTestRun"}`, map[string]string{
			"Mark": "trigger Mark on Account (before insert, before update) { for (Account a : Trigger.new) a.Description = Trigger.isInsert ? 'insert' : 'update'; }"})
	}
	accounts := org.Objects["Account"]
	accounts.Definition = accounts.Definition.Clone()
	accounts.Definition.Fields["Key__c"] = storage.Field{APIName: "Key__c", Type: kind, DisplayType: "STRING", ExternalID: true, Unique: unique}
	if automation == "flow" {
		accounts.Definition.FlowRules = []storage.FlowRule{{
			Name: "AddContact", Active: true, TriggerType: "RecordAfterSave", RecordTriggerType: "Create",
			RecordCreates: []storage.FlowRecordCreate{{Name: "Contact", ObjectName: "Contact",
				InputAssignments: []storage.WorkflowFieldUpdate{{Name: "LastName", Field: "LastName", SourceField: "Name"}}}},
		}}
	}
	const own = "001000000000001"
	accounts.PutRecord(own, storage.Record{ID: own, Object: "Account", Fields: map[string]storage.Value{"Name": storage.StringValue("Own"), "Key__c": stored}})
	org.Objects["Account"] = accounts
	storage.RebuildObjectIndexes(&org, "Account")
	return s.server, &org
}

// Request upserts check each unique value against the records saved so far.
// A later row cannot release its key early just because a trigger runs.
func TestUpsertChecksUniqueValueBeforeLaterRowMoves(t *testing.T) {
	for _, automation := range []string{"none", "trigger"} {
		t.Run(automation, func(t *testing.T) {
			s, org := externalIDUpsertServer(t, automation, storage.FieldString, true, storage.StringValue("first"))
			first := onlyAccount(t, org, "before upsert").ID
			second := storage.ID("001000000000002")
			putAccount(org, second, map[string]storage.Value{"Name": storage.StringValue("Other"), "Key__c": storage.StringValue("taken")})
			got := bulkRows(s, "upsert", "Account", "Key__c", []string{"Id", "Key__c"},
				[]string{string(first), "taken"}, []string{string(second), "free"})
			if !strings.HasPrefix(got, "[false false DUPLICATE_VALUE ") || !strings.HasSuffix(got, "[true false  ]") {
				t.Errorf("results: %s", got)
			}
			rows := org.Objects["Account"].Records
			if a, b := rows[first].Fields["Key__c"].String, rows[second].Fields["Key__c"].String; a != "first" || b != "free" {
				t.Errorf("stored keys %q and %q", a, b)
			}
		})
	}
}
