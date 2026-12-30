package vm

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// A number in another form is no change of the field, and two events that differ only
// in it have the same body.
func TestChangeEventTakesNumbersByValue(t *testing.T) {
	org := testDataOrg()
	account := org.Objects["Account"]
	account.Definition.Fields["Level__c"] = storage.Field{APIName: "Level__c", Type: storage.FieldDecimal, DisplayType: "DOUBLE", Precision: 18, ScaleSpecified: true}
	org.Objects["Account"] = account
	machine := New(nil)
	machine.SetOrg(&org)
	machine.EnableTestContext()
	machine.Triggers["AccountChangeEvent"] = []Trigger{{Name: "Observer", Object: "AccountChangeEvent", Timing: triggerTimingAfter, Operation: "insert"}}
	entry := func(id storage.ID, before, after string) changeDataCaptureEntry {
		record := func(text, description string) storage.Record {
			return storage.Record{Object: "Account", ID: id, Fields: map[string]storage.Value{
				"Name": storage.StringValue("Cedar"), "Description": storage.StringValue(description), "Level__c": storage.DecimalValue(text)}}
		}
		return changeDataCaptureEntry{operation: "UPDATE", before: record(before, "before"), after: record(after, "after"), user: "005000000000001"}
	}
	changed := func(event storage.Record) (names string) {
		for _, name := range event.Fields["ChangeEventHeader.changedFields"].List {
			names += name.String + " "
		}
		return names
	}
	events := machine.materializeChangeDataCapture([]changeDataCaptureEntry{entry("001000000000001", "1", "1.0")})
	if len(events) != 1 || changed(events[0]) != "Description " || events[0].Fields["Level__c"].Kind != storage.ValueNull {
		t.Errorf("1 to 1.0: %+v", events)
	}
	events = machine.materializeChangeDataCapture([]changeDataCaptureEntry{entry("001000000000001", "1", "2"), entry("001000000000002", "1", "2.0")})
	if len(events) != 1 || changed(events[0]) != "Description Level__c " || len(events[0].Fields["ChangeEventHeader.recordIds"].List) != 2 {
		t.Errorf("two records to 2: %+v", events)
	}
}
