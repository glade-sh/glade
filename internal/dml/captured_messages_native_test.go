package dml

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// capturedOutcomes gives the outcome cell of each row of one case.
func capturedOutcomes(t *testing.T, family, id string) []string {
	t.Helper()
	data, err := os.ReadFile("testdata/conformance/" + family + "/org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for line := range strings.SplitSeq(string(data), "\n") {
		if cells := strings.Split(line, "\t"); len(cells) > 5 && cells[0] == id {
			out = append(out, strings.ReplaceAll(strings.TrimPrefix(cells[5], "System.AssertException: Assertion Failed: "), `\n`, "\n"))
		}
	}
	if len(out) != 4 {
		t.Fatalf("%d rows of %s", len(out), id)
	}
	return out
}

func TestRestrictedDeleteNamesBothBlockers(t *testing.T) {
	org := storage.NewOrgState()
	name := storage.Field{APIName: "Name", Type: storage.FieldString}
	org.Objects["MsgP__c"] = storage.ObjectState{
		Definition: storage.ObjectDefinition{APIName: "MsgP__c", KeyPrefix: "a00", Fields: map[string]storage.Field{"Name": name}},
		Records:    map[storage.ID]storage.Record{},
	}
	org.Objects["MsgR__c"] = storage.ObjectState{
		Definition: storage.ObjectDefinition{APIName: "MsgR__c", PluralLabel: "Msg Rs", KeyPrefix: "a01", Fields: map[string]storage.Field{
			"Name":   name,
			"Par__c": {APIName: "Par__c", Type: storage.FieldReference, ReferenceTo: []string{"MsgP__c"}},
		}, Relations: []storage.Relationship{{Field: "Par__c", ParentObjects: []string{"MsgP__c"}, RestrictedDelete: true}}},
		Records: map[storage.ID]storage.Record{},
	}
	engine := NewEngine(&org)
	engine.BlockerReadable = func(string, storage.Record) bool { return true }
	insert := func(object string, fields map[string]storage.Value) storage.ID {
		result := engine.Insert([]storage.Record{{Object: object, Fields: fields}})[0]
		if !result.Success {
			t.Fatal(result)
		}
		return result.ID
	}
	parent := insert("MsgP__c", map[string]storage.Value{"Name": storage.StringValue("p")})
	for _, child := range []string{"r1", "r2"} {
		insert("MsgR__c", map[string]storage.Value{"Name": storage.StringValue(child), "Par__c": storage.IDValue(parent)})
	}
	result := engine.Delete([]storage.Record{{Object: "MsgP__c", ID: parent}})[0]
	for _, row := range capturedOutcomes(t, "restrict_blocker_names", "twoSame") {
		want, ok := strings.CutPrefix(row, "DELETE_FAILED ")
		want, empty := strings.CutSuffix(want, " ()")
		if !ok || !empty {
			t.Fatalf("row %q", row)
		}
		if result.Success || result.StatusCode != "DELETE_FAILED" || result.Error != want || len(result.Fields) != 0 {
			t.Errorf("got %+v, want %q", result, want)
		}
	}
}

func TestLiveChatEventTypesAreTheCapturedValues(t *testing.T) {
	field := withCapturedPicklist("LiveChatTranscriptEvent", "Type", storage.Field{APIName: "Type"})
	values := make([]string, len(field.PicklistValues))
	for i, value := range field.PicklistValues {
		values[i] = value.Value
	}
	want := "LiveChatTranscriptEvent.Type=true " + strings.Join(values, ",") + "\n"
	for _, row := range capturedOutcomes(t, "live_chat_event_types", "liveChatValues") {
		if row != want {
			t.Errorf("got %q, want %q", want, row)
		}
	}
}

// Code saved before API 50 keeps the answer of 0.5.4: no row covers it.
func TestCapturedValueRefusalsStartAtAPI50(t *testing.T) {
	org := storage.NewOrgState()
	engine := NewEngine(&org)
	event := storage.ObjectDefinition{APIName: "LiveChatTranscriptEvent", Fields: map[string]storage.Field{"Type": {APIName: "Type", Type: storage.FieldString}}}
	order := storage.ObjectDefinition{APIName: "WorkOrder", Fields: map[string]storage.Field{"Subject": {APIName: "Subject", Type: storage.FieldString}}}
	for _, earlier := range []bool{false, true} {
		engine.EarlierRefusalsOnly = earlier
		err := engine.validateCapturedPicklist(event, storage.Record{Object: "LiveChatTranscriptEvent", Fields: map[string]storage.Value{"Type": storage.StringValue("No such type")}})
		if (err == nil) != earlier {
			t.Errorf("before 50 %t: bad type %v", earlier, err)
		}
		long := storage.Record{Object: "WorkOrder", Fields: map[string]storage.Value{"Subject": storage.StringValue(strings.Repeat("x", 256))}}
		if err := engine.applyStringLengthRules(order, &long, false, false); (err == nil) != earlier {
			t.Errorf("before 50 %t: long subject %v", earlier, err)
		}
	}
}

// Two child objects, more blockers than the message names, and a standard
// parent.
func TestRestrictedDeleteTextOfManyBlockers(t *testing.T) {
	name := storage.Field{APIName: "Name", Type: storage.FieldString}
	for _, tc := range []struct {
		id, parent string
		children   []string
		count      int
	}{
		{"twoObjects", "MsgP__c", []string{"MsgS__c", "MsgR__c"}, 1},
		{"manyMany", "MsgP__c", []string{"MsgS__c", "MsgR__c"}, 12},
		{"standardParent", "Account", []string{"MsgT__c"}, 1},
	} {
		org := storage.NewOrgState()
		org.Objects[tc.parent] = storage.ObjectState{
			Definition: storage.ObjectDefinition{APIName: tc.parent, KeyPrefix: "a00", Fields: map[string]storage.Field{"Name": name}},
			Records:    map[storage.ID]storage.Record{},
		}
		for i, child := range tc.children {
			letter := strings.TrimSuffix(strings.TrimPrefix(child, "Msg"), "__c")
			org.Objects[child] = storage.ObjectState{
				Definition: storage.ObjectDefinition{APIName: child, PluralLabel: "Msg " + letter + "s", KeyPrefix: "a0" + string(rune('1'+i)), Fields: map[string]storage.Field{
					"Name":   name,
					"Par__c": {APIName: "Par__c", Type: storage.FieldReference, ReferenceTo: []string{tc.parent}},
				}, Relations: []storage.Relationship{{Field: "Par__c", ParentObjects: []string{tc.parent}, RestrictedDelete: true}}},
				Records: map[storage.ID]storage.Record{},
			}
		}
		engine := NewEngine(&org)
		engine.BlockerReadable = func(string, storage.Record) bool { return true }
		insert := func(object string, fields map[string]storage.Value) storage.ID {
			result := engine.Insert([]storage.Record{{Object: object, Fields: fields}})[0]
			if !result.Success {
				t.Fatal(tc.id, result)
			}
			return result.ID
		}
		parent := insert(tc.parent, map[string]storage.Value{"Name": storage.StringValue("p")})
		for _, child := range tc.children {
			letter := strings.ToLower(strings.TrimSuffix(strings.TrimPrefix(child, "Msg"), "__c"))
			for i := range tc.count {
				text := letter
				if tc.count > 1 {
					text = fmt.Sprintf("%s%d", letter, i)
				}
				insert(child, map[string]storage.Value{"Name": storage.StringValue(text), "Par__c": storage.IDValue(parent)})
			}
		}
		result := engine.Delete([]storage.Record{{Object: tc.parent, ID: parent}})[0]
		for _, row := range capturedOutcomes(t, "restrict_blocker_names", tc.id) {
			want := strings.TrimSuffix(strings.TrimPrefix(row, "DELETE_FAILED "), " ()")
			if result.Success || result.StatusCode != "DELETE_FAILED" || result.Error != want {
				t.Errorf("%s: got %+v, want %q", tc.id, result, want)
			}
		}
	}
}

func TestLiveChatStatusesAreTheCapturedValues(t *testing.T) {
	data, err := os.ReadFile("testdata/conformance/live_chat_event_types/status.tsv")
	if err != nil {
		t.Fatal(err)
	}
	field := withCapturedPicklist("LiveChatTranscript", "Status", storage.Field{APIName: "Status"})
	values := make([]string, len(field.PicklistValues))
	for i, value := range field.PicklistValues {
		values[i] = value.Value
	}
	if !field.RestrictedPicklist || !strings.Contains(string(data), "values="+strings.Join(values, ",")) {
		t.Errorf("values %v", values)
	}
}
