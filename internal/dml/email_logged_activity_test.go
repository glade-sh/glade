package dml

import (
	"encoding/csv"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func sendLoggedFlowEmail(t *testing.T, engine Engine, subject string) (storage.Record, storage.Record) {
	t.Helper()
	org := engine.Org
	accountID := scopeInsert(t, &engine, "Account", map[string]storage.Value{"Name": storage.StringValue("Email parent")})
	rule := loggedFlowEmailRule(accountID, subject)
	rule.APIVersion = "62.0"
	if err := engine.RunAutolaunchedFlow(rule, FlowInterviewInput{}); err != nil {
		t.Fatal(err)
	}
	message := org.Objects["EmailMessage"].Records[emailFixtureID(t, org, "EmailMessage", 1)]
	task, ok := org.Objects["Task"].Records[message.Fields["ActivityId"].ID]
	if !ok {
		t.Fatal("logged message has no linked Task")
	}
	return message, task
}

func TestLoggedFlowEmailTaskClosed(t *testing.T) {
	org, _ := emailTransactionEngine(false)
	_, task := sendLoggedFlowEmail(t, NewEngine(org), "Closed")
	if task.Fields["Status"].String != "Completed" || !task.Fields["IsClosed"].Boolean {
		t.Fatalf("generated Task status=%v, IsClosed=%v", task.Fields["Status"], task.Fields["IsClosed"])
	}
}

func TestLoggedFlowEmailActivityIndexes(t *testing.T) {
	org, _ := emailTransactionEngine(false)
	for name, field := range map[string]string{"Task": "WhatId", "EmailMessage": "ActivityId"} {
		storage.EnsureStandardObject(org, name)
		object := org.Objects[name]
		object.Definition.Indexes = []storage.IndexDefinition{{Name: field, Object: name, Fields: []string{field}}}
		org.Objects[name] = object
		storage.RebuildObjectIndexes(org, name)
	}
	message, task := sendLoggedFlowEmail(t, NewEngine(org), "Indexed")
	checkIndex := func(name, field string, value storage.Value, row storage.ID) {
		t.Helper()
		object := org.Objects[name]
		ids, ok := storage.LookupIndex(object, field, value)
		if !ok || len(ids) != 1 || ids[0] != row {
			t.Errorf("%s.%s index candidates = %v, want [%s]", name, field, ids, row)
		}
		if ids, _ := storage.LookupIndex(object, field, storage.NullValue()); len(ids) != 0 {
			t.Errorf("%s.%s index retains null candidates %v", name, field, ids)
		}
	}
	checkIndex("Task", "WhatId", message.Fields["RelatedToId"], task.ID)
	checkIndex("EmailMessage", "ActivityId", storage.IDValue(task.ID), message.ID)
}

func TestLoggedFlowEmailTaskFieldsNativeConformance(t *testing.T) {
	file, err := os.Open("testdata/logged_flow_activity/org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil || len(rows) != 77 {
		t.Fatalf("expected header and 76 native observations, got %d rows: %v", len(rows), err)
	}
	for _, row := range rows[1:] {
		t.Run(strings.Join(row[:3], "/"), func(t *testing.T) {
			inputCount, inputErr := strconv.Atoi(row[2])
			repeatCount, repeatErr := strconv.Atoi(row[5])
			if inputErr != nil || repeatErr != nil {
				t.Fatalf("invalid input or expected subject length: %v, %v", inputErr, repeatErr)
			}
			org, _ := emailTransactionEngine(false)
			engine := NewEngine(org)
			engine.SourceAPIVersion = row[0]
			engine.Options.IsolatedApexTest = row[1] == "isTest"
			subject := strings.Repeat("é", inputCount)
			message, task := sendLoggedFlowEmail(t, engine, subject)
			linked := message.Fields["ActivityId"].ID == task.ID && task.Fields["WhatId"].ID == message.Fields["RelatedToId"].ID
			got := []string{strconv.FormatBool(message.Fields["Subject"].String == subject), task.Fields["Subject"].String, task.Fields["Status"].String, strconv.FormatBool(task.Fields["IsClosed"].Boolean), strconv.FormatBool(linked)}
			want := []string{row[3], row[4] + strings.Repeat("é", repeatCount) + row[6], row[7], row[8], row[9]}
			if !slices.Equal(got, want) {
				t.Errorf("unchanged message subject, Task subject, status, closed, linked: got %q, native %q", got, want)
			}
		})
	}
}
