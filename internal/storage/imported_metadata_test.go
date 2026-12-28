package storage

import (
	"testing"

	"github.com/glade-sh/glade/internal/schema"
)

func TestSourceMetadataSkipsImportedIDs(t *testing.T) {
	const name = "Flag__mdt"
	org := NewOrgState()
	state := NewObjectState(ObjectDefinition{APIName: name, KeyPrefix: "m0X"})
	short := ID("m0X100000000001")
	long := ID(ID18("m0X100000000002"))
	for _, id := range []ID{short, long} {
		state.PutRecord(id, Record{ID: id, Object: name, Fields: map[string]Value{"Label": StringValue("Saved")}})
	}
	org.Objects[name] = state
	if err := ApplyCustomMetadataRecords(&org, []schema.CustomMetadataRecord{{ObjectName: name, DeveloperName: "New"}}); err != nil {
		t.Fatal(err)
	}
	rows := org.Objects[name].Records
	if len(rows) != 3 || rows[short].Fields["Label"].String != "Saved" || rows[long].Fields["Label"].String != "Saved" || rows["m0X100000000003"].Fields["DeveloperName"].String != "New" {
		t.Fatal("source metadata did not use the first free identity")
	}
}
