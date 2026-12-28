package resource

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestGroupRefreshKeepsExplicitValues(t *testing.T) {
	org, p := ownerSharingMetadataFixture(t, ownedReadRuleSource)
	var id storage.ID
	for key, row := range org.Objects["Group"].Records {
		if row.Fields["DeveloperName"].String == "OwnedTarget" {
			id = key
		}
	}
	if id == "" {
		t.Fatal("missing group")
	}
	f := storage.NewFixture()
	f.Objects = []storage.FixtureObject{{Name: "Group", Records: []storage.FixtureRecord{{
		ID: id, Fields: map[string]storage.Value{
			"DeveloperName": storage.StringValue("OwnedTarget"),
			"Type":          storage.StringValue("Regular"),
		}, ExplicitNulls: []string{"Name"},
	}}}}
	if err := storage.ApplyFixture(&org, f); err != nil {
		t.Fatal(err)
	}
	for _, flag := range []string{"false", "true", "false"} {
		writeFile(t, p.GroupFiles[1], "<Group><name>Replacement</name><doesIncludeBosses>"+flag+"</doesIncludeBosses></Group>")
		if err := RefreshProjectOwnerSharingRules(&org, p); err != nil {
			t.Fatal(err)
		}
		got := org.Objects["Group"].Records[id]
		if !got.HasExplicitNull("Name") || got.Fields["Name"].Kind != "" {
			t.Error("explicit null replaced")
		}
		if got.Fields["DoesIncludeBosses"].Kind != storage.ValueBoolean || got.Fields["DoesIncludeBosses"].Boolean != (flag == "true") {
			t.Errorf("missing setting did not follow the project setting %s", flag)
		}
	}
}

func TestGroupRefreshDistinguishesUnmarkedRows(t *testing.T) {
	for _, mode := range []string{"generated", "audited", "imported", "both edited", "extra field"} {
		t.Run(mode, func(t *testing.T) {
			org, p := ownerSharingMetadataFixture(t, ownedReadRuleSource)
			groups := org.Objects["Group"]
			var id storage.ID
			for key, r := range groups.Records {
				if r.Fields["DeveloperName"].String == "OwnedTarget" {
					id = key
				}
			}
			if id == "" {
				t.Fatal("missing target")
			}
			row := groups.Records[id]
			if mode != "both edited" {
				row.InsertDefaults = nil
			}
			row.Fields["Name"] = storage.StringValue("Local label")
			row.Fields["DoesIncludeBosses"] = storage.BooleanValue(true)
			switch mode {
			case "audited":
				row.System.LastModifiedDate = "2025-01-01T00:00:00Z"
			case "imported":
				delete(row.Fields, "Id")
			case "extra field":
				row.Fields["Email"] = storage.NullValue()
			}
			groups.PutRecord(id, row)
			org.Objects["Group"] = groups
			for range 2 {
				if err := RefreshProjectOwnerSharingRules(&org, p); err != nil {
					t.Fatal(err)
				}
				got := org.Objects["Group"].Records[id]
				want := "Local label"
				if mode == "generated" {
					want = "OwnedTarget"
				}
				if got.Fields["Name"].String != want || got.Fields["DoesIncludeBosses"].Boolean != (mode != "generated") {
					t.Error("wrong label or hierarchy setting")
				}
			}
		})
	}
}
