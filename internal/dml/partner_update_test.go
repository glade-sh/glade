package dml

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// NATIVE partner_edits/org.tsv:2-9 and partner_upserts/org.tsv:6-9.
// A matched external key must use the same storage update as an Id.
func TestPartnerUpdatesKeepActivation(t *testing.T) {
	for _, route := range []string{"update", "upsert", "external", "inactive", "withoutCommunities", "notApex"} {
		t.Run(route, func(t *testing.T) {
			org := testOrg()
			if route != "withoutCommunities" {
				org.Features = []string{"Communities"}
			}
			fields := org.Objects["Account"].Definition.Fields
			fields["IsPartner"] = storage.Field{APIName: "IsPartner", Type: storage.FieldBoolean}
			fields["Key__c"] = storage.Field{APIName: "Key__c", Type: storage.FieldString, ExternalID: true}
			engine := NewEngine(&org)
			// Only an Apex save has rows. REST and imports store false, as before.
			engine.Options.ApexKeepsPartnerActivation = route != "notApex"
			initial := storage.Record{Object: "Account", Fields: map[string]storage.Value{
				"Name": storage.StringValue("Before"), "Key__c": storage.StringValue("match"),
				"IsPartner": storage.BooleanValue(route != "inactive"),
			}}
			insert := engine.Insert([]storage.Record{initial})[0]
			if !insert.Success {
				t.Fatal(insert.Error)
			}
			change := storage.Record{Object: "Account", ID: insert.ID, Fields: map[string]storage.Value{
				"Name": storage.StringValue("After"), "IsPartner": storage.BooleanValue(false),
			}}
			var saved Result
			switch route {
			case "external":
				change.ID = ""
				change.Fields["Key__c"] = storage.StringValue("match")
				saved = engine.UpsertWithExternalID([]storage.Record{change}, "Key__c")[0]
			case "update":
				saved = engine.Update([]storage.Record{change})[0]
			default:
				saved = engine.Upsert([]storage.Record{change})[0]
			}
			if !saved.Success || saved.Created || saved.ID != insert.ID {
				t.Fatalf("update failed or did not match: %s", saved.Error)
			}
			row := org.Objects["Account"].Records[insert.ID]
			want := route != "inactive" && route != "withoutCommunities" && route != "notApex"
			if row.Fields["Name"].String != "After" || row.Fields["IsPartner"].Boolean != want {
				t.Errorf("got Name=%q IsPartner=%t, want After and %t", row.Fields["Name"].String, row.Fields["IsPartner"].Boolean, want)
			}
		})
	}
}
