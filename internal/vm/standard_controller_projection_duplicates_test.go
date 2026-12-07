package vm

import (
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func standardControllerProjectionFixture() (*VM, Value) {
	org := storage.NewOrgState()
	id := storage.ID("001000000000001")
	account := storage.ObjectDefinition{APIName: "Account", KeyPrefix: "001", Fields: map[string]storage.Field{
		"Name": {APIName: "Name", Type: storage.FieldString},
	}}
	org.Objects["Account"] = storage.ObjectState{Definition: account, Records: map[storage.ID]storage.Record{
		id: {ID: id, Object: "Account", Fields: map[string]storage.Value{"Name": storage.StringValue("Acme")}},
	}}
	machine := New(nil)
	machine.SetOrg(&org)
	record := Object("Account")
	record.Fields["Id"] = platformScalar("Id", string(id))
	return machine, record
}

// The projection adds Id itself; a field list that already names Id must not
// make that implicit Id a duplicate.
func TestStandardControllerProjectionDedupesImplicitID(t *testing.T) {
	for _, tc := range []struct {
		name   string
		fields []string
	}{
		{"id listed once", []string{"Id", "Name"}},
		{"id spelled with other case", []string{"ID", "Name"}},
		{"no explicit id", []string{"Name"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			machine, record := standardControllerProjectionFixture()
			values := make([]Value, 0, len(tc.fields))
			for _, field := range tc.fields {
				values = append(values, String(field))
			}
			got, err := machine.standardControllerFieldProjection(record, List(values...))
			if err != nil {
				t.Fatalf("projection error: %v", err)
			}
			if _, name, ok := objectFieldValue(got, "Name"); !ok || name.Text != "Acme" {
				t.Fatalf("projection=%#v want Name=Acme", got)
			}
		})
	}
}

// Fields the caller lists twice on purpose still reach SOQL, which reports its
// native duplicate-field error.
func TestStandardControllerProjectionKeepsExplicitDuplicateError(t *testing.T) {
	for _, fields := range [][]string{{"Name", "Name"}, {"Id", "Id"}, {"Name", "name"}} {
		machine, record := standardControllerProjectionFixture()
		_, err := machine.standardControllerFieldProjection(record, List(String(fields[0]), String(fields[1])))
		if err == nil || !strings.Contains(err.Error(), "duplicate field selected") {
			t.Fatalf("fields %v: err=%v, want duplicate field error", fields, err)
		}
	}
}
