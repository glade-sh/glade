package server

import (
	"fmt"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// Until 0.5.5 a page could store any text in a datetime or a time. Text in UTC
// becomes a value when the database is opened, and so does a time of day. The
// rest keeps its spelling, and Apex gets an exception that it can catch.
func TestOldTimesReachApex(t *testing.T) {
	h, read := meetHost(t, nil)
	definition := h.Org.Objects["Meet__c"].Definition
	for i, tc := range []struct {
		field         string
		value         storage.Value
		stored, what  string
		apex, compute string
	}{
		{"At__c", storage.StringValue("2026-12-28T10:11:00.000Z"), "2026-12-28T10:11:00Z", "gmt", "2026-12-28 10:11:00", "2026-12-28 11:11:00"},
		{"At__c", storage.StringValue("2026-12-28T10:11"), "2026-12-28T10:11", "gmt", "caught System.TypeException: Invalid date/time: 2026-12-28T10:11", ""},
		{"At__c", storage.DateTimeValue("2026-12-28T10:11"), "2026-12-28T10:11", "gmt", "caught System.TypeException: Invalid date/time: 2026-12-28T10:11", ""},
		{"At__c", storage.StringValue("12/28/2026, 9:30 AM"), "12/28/2026, 9:30 AM", "gmt", "caught System.TypeException: Invalid date/time: 12/28/2026, 9:30 AM", ""},
		{"At__c", storage.StringValue("Dec 28, 2026"), "Dec 28, 2026", "gmt", "caught System.TypeException: Invalid date/time: Dec 28, 2026", ""},
		{"Clock__c", storage.StringValue("09:30"), "09:30:00.000Z", "hour", "9:30", ""},
		{"Clock__c", storage.StringValue("9:30 PM"), "21:30:00.000Z", "hour", "21:30", ""},
		{"Clock__c", storage.StringValue("soon"), "soon", "hour", "caught System.TypeException: Invalid time: soon", ""},
	} {
		id, name := storage.ID(fmt.Sprintf("a0000000000090%d", i)), fmt.Sprintf("old %d", i)
		row, _ := storage.RecordForm(definition, storage.Record{ID: id, Object: "Meet__c", Fields: map[string]storage.Value{"Name": storage.StringValue(name), tc.field: tc.value}})
		state := h.Org.Objects["Meet__c"]
		state.PutRecord(id, row)
		h.Org.Objects["Meet__c"] = state
		if got := meetRecord(h, name).Fields[tc.field].String; got != tc.stored {
			t.Errorf("%s: opened as %q, want %q", tc.value.String, got, tc.stored)
		}
		if got := read(name, tc.what); got != tc.apex {
			t.Errorf("%s: Apex reads %q, want %q", tc.value.String, got, tc.apex)
		}
		if tc.what != "gmt" {
			continue
		}
		if tc.compute == "" {
			tc.compute = tc.apex
		}
		if got := read(name, "add"); got != tc.compute {
			t.Errorf("%s: Apex adds to %q, want %q", tc.value.String, got, tc.compute)
		}
		if got := read(name, "assign"); strings.HasPrefix(tc.apex, "caught") && got != tc.apex {
			t.Errorf("%s: Apex assigns %q, want %q", tc.value.String, got, tc.apex)
		}
	}
}
