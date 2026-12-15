package apextest

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestProjectProfileAllocationSkipsOccupiedIDs(t *testing.T) {
	const start = 50_000
	for _, tc := range []struct {
		name     string
		occupied []bool // true stores the 18-character form
	}{
		{name: "free next ID"},
		{name: "occupied IDs", occupied: []bool{false, true}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			org := storage.NewOrgState()
			storage.EnsureStandardObject(&org, "Profile")
			state := org.Objects["Profile"]
			positions := storage.NewStandardIDGenerator()
			positions.Sequences["Profile"] = start
			next := func() storage.ID {
				id, err := positions.Next("Profile")
				if err != nil {
					t.Fatal(err)
				}
				return id
			}
			var occupied []storage.ID
			for _, long := range tc.occupied {
				id := next()
				if long {
					id = storage.ID(storage.ID18(string(id)))
				}
				occupied = append(occupied, id)
				state.PutRecord(id, storage.Record{
					ID: id, Object: "Profile", Fields: map[string]storage.Value{"Name": storage.StringValue("Fixture Profile")},
				})
			}
			want := next()

			generator := storage.NewStandardIDGenerator()
			generator.Sequences["Profile"] = start
			addProjectProfileRecord(&org, &state, &generator, "Project Profile")
			for _, id := range occupied {
				if name := state.Records[id].Fields["Name"].String; name != "Fixture Profile" {
					t.Errorf("occupied profile %q has name %q, want Fixture Profile", id, name)
				}
			}
			if got, _ := recordFieldID(state, "Name", "Project Profile"); got != want {
				t.Errorf("project Profile ID = %q, want %q", got, want)
			}
			if got := generator.Sequences["Profile"]; got != positions.Sequences["Profile"] {
				t.Errorf("project Profile sequence = %d, want %d", got, positions.Sequences["Profile"])
			}
		})
	}
}
