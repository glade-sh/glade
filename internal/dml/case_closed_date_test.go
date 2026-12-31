package dml

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// A project that writes ClosedDate itself, as with audit fields, keeps its value through later
// saves of the closed case, and loses it when the case is opened again.
func TestCaseClosedDateKeepsAWrittenValue(t *testing.T) {
	org := storage.NewOrgState()
	storage.EnsureStandardObject(&org, "User")
	storage.EnsureStandardObject(&org, "Case")
	definition := org.Objects["Case"].Definition // A project with audit fields can write it.
	field := definition.Fields["ClosedDate"]
	field.Createable, field.Updateable = storage.BoolFlag(true), storage.BoolFlag(true)
	definition.Fields["ClosedDate"] = field
	engine := NewEngine(&org)
	text := storage.StringValue
	written := storage.DateTimeValue("2020-01-02T03:04:05Z")
	stored := func(id storage.ID) string {
		value, _ := org.Objects["Case"].Records[id].GetField("ClosedDate")
		return value.String
	}
	insert := func(fields map[string]storage.Value) storage.ID {
		t.Helper()
		row := engine.Insert([]storage.Record{{Object: "Case", Fields: fields}})[0]
		if !row.Success {
			t.Fatal(row.Error)
		}
		return row.ID
	}
	update := func(id storage.ID, fields map[string]storage.Value) {
		t.Helper()
		if row := engine.Update([]storage.Record{{Object: "Case", ID: id, Fields: fields}})[0]; !row.Success {
			t.Fatal(row.Error)
		}
	}
	id := insert(map[string]storage.Value{"Status": text("Closed"), "ClosedDate": written})
	if got := stored(id); got != written.String {
		t.Fatalf("written ClosedDate = %q", got)
	}
	update(id, map[string]storage.Value{"Subject": text("x")})
	if got := stored(id); got != written.String {
		t.Fatalf("ClosedDate after a later save = %q", got)
	}
	update(id, map[string]storage.Value{"Status": text("New"), "ClosedDate": written})
	if got := stored(id); got != "" {
		t.Fatalf("ClosedDate of an open case = %q", got)
	}
	update(id, map[string]storage.Value{"Status": text("Closed")})
	if got := stored(id); got == "" || got == written.String {
		t.Fatalf("ClosedDate after closing = %q", got)
	}
	if got := stored(insert(map[string]storage.Value{"Status": text("New")})); got != "" {
		t.Fatalf("ClosedDate of a new case = %q", got)
	}
}
