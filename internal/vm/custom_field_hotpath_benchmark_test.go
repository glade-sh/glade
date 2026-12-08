package vm

import (
	"fmt"
	"github.com/glade-sh/glade/internal/storage"
	"testing"
)

func customFieldHotpathFixture() (*VM, Value) {
	org := storage.NewOrgState()
	org.Objects["Probe__c"] = storage.ObjectState{Definition: storage.ObjectDefinition{APIName: "Probe__c", Fields: map[string]storage.Field{
		"Name": {APIName: "Name", Type: storage.FieldString}, "Count__c": {APIName: "Count__c", Type: storage.FieldInteger},
	}}, Records: map[storage.ID]storage.Record{}}
	definition := org.Objects["Probe__c"]
	for i := 0; i < 16; i++ {
		name := fmt.Sprintf("Extra%02d__c", i)
		definition.Definition.Fields[name] = storage.Field{APIName: name, Type: storage.FieldString}
	}
	org.Objects["Probe__c"] = definition
	machine := New(nil)
	machine.SetOrg(&org)
	row := Object("Probe__c")
	row.Fields["Name"] = String("probe")
	row.Fields["Count__c"] = Int(1)
	for i := 0; i < 8; i++ {
		row.Fields[fmt.Sprintf("Extra%02d__c", i)] = String("value")
	}
	return machine, row
}

func BenchmarkCustomFieldDottedGetSet(b *testing.B) {
	machine, row := customFieldHotpathFixture()
	machine.Globals["row"] = row
	program, err := CompileAnonymous(`row.Count__c = row.Count__c + 1;`)
	if err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := machine.Execute(program); err != nil {
			b.Fatal(err)
		}
	}
	b.StopTimer()
	if got := machine.Globals["row"].Fields["Count__c"]; got.Int != int64(b.N+1) {
		b.Fatalf("Count__c = %#v, want %d", got, b.N+1)
	}
}

func BenchmarkCustomFieldDMLRecordConversion(b *testing.B) {
	machine, row := customFieldHotpathFixture()
	record, err := machine.recordFromValue(&row)
	if err != nil {
		b.Fatal(err)
	}
	if len(record.Fields) != 10 {
		b.Fatalf("converted %d fields, want 10", len(record.Fields))
	}
	for i := 0; i < 8; i++ {
		name := fmt.Sprintf("Extra%02d__c", i)
		if got, ok := record.GetField(name); !ok || got.Kind != storage.ValueString || got.String != "value" {
			b.Fatalf("converted %s = %#v, present=%v", name, got, ok)
		}
	}
	if got, ok := record.GetField("Count__c"); !ok || got.Kind != storage.ValueInteger || got.Integer != 1 {
		b.Fatalf("converted Count__c = %#v, present=%v", got, ok)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := machine.recordFromValue(&row); err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkCustomFieldDMLInsert includes real inserts of populated records.
func BenchmarkCustomFieldDMLInsert(b *testing.B) {
	program, err := CompileAnonymous(`
for (Integer i = 0; i < 25; i++) {
  insert new Probe__c(Name='probe', Count__c=1, Extra00__c='value', Extra01__c='value', Extra02__c='value', Extra03__c='value', Extra04__c='value', Extra05__c='value', Extra06__c='value', Extra07__c='value');
}`)
	if err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		machine, _ := customFieldHotpathFixture()
		if _, err := machine.Execute(program); err != nil {
			b.Fatal(err)
		}
		if got := len(machine.Org.Objects["Probe__c"].Records); got != 25 {
			b.Fatalf("inserted %d records, want 25", got)
		}
	}
}
