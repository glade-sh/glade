package dml

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// NATIVE trig_nortcat standard_recordtype_routes/org.tsv (istest_wide row,
// it_trig_nortcat) istest 50.0-66.0: with every BusinessLicenseApplication
// record type scratch-ungranted, a record inserted without RecordTypeId keeps
// Master and $RecordType.DeveloperName reads empty (formula=[null]). The
// reader applies that only for an Apex chain at a captured API (scratch set).
//
// Boundary: a record type that is unavailable for any other reason (no
// scratch-ungranted marker: a profile, another edition, a schema snapshot)
// keeps the merge-base formula value, and so does a marked record type read
// outside a captured chain (a reader with no Apex API, or a chain below 50.0).
func TestFormulaRecordTypeScratchUngranted(t *testing.T) {
	recordTypes := []storage.RecordTypeInfo{{Name: "Review Record", DeveloperName: "ReviewRecord", Active: true, Unavailable: true}}
	unmarked := storage.ObjectDefinition{APIName: "BusinessLicenseApplication", RecordTypes: recordTypes}
	marked := unmarked
	marked.Metadata = map[string]string{ScratchUngrantedRecordTypesKey: "ReviewRecord"}
	record := storage.Record{Object: "BusinessLicenseApplication"}
	for _, c := range []struct {
		name       string
		definition storage.ObjectDefinition
		scratch    bool
		field      string
		want       string
	}{
		{"unmarked/Name", unmarked, true, "$RecordType.Name", "Review Record"},
		{"unmarked/DeveloperName", unmarked, true, "$RecordType.DeveloperName", "ReviewRecord"},
		{"marked/Name", marked, true, "$RecordType.Name", ""},
		{"marked/DeveloperName", marked, true, "$RecordType.DeveloperName", ""},
		{"markedUncaptured/Name", marked, false, "$RecordType.Name", "Review Record"},
		{"markedUncaptured/DeveloperName", marked, false, "$RecordType.DeveloperName", "ReviewRecord"},
	} {
		if got := formulaRecordTypeValue(c.definition, record, c.field, c.scratch); got != c.want {
			t.Errorf("%s = %q, want %q", c.name, got, c.want)
		}
	}
	if UsesImplicitMasterRecordType(WithoutScratchUngrantedRecordTypes(marked)) {
		t.Error("outside the captured APIs the marked record type must keep the baseline")
	}
	if marked.RecordTypes[0].Unavailable != true {
		t.Error("WithoutScratchUngrantedRecordTypes changed the caller's record types")
	}
}
