package dml

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// The same assertions run on the integration base and on the email DML change.
// An occupied Account slot is visible to ordinary DML as a per-row error. The
// counter advances past it, and a validation failure consumes no slot.
func TestOrdinaryDMLSequenceDifferential(t *testing.T) {
	for _, mode := range []string{"standalone", "ambient journal"} {
		t.Run(mode, func(t *testing.T) {
			org := testOrg()
			account := func(name string) storage.Record {
				return storage.Record{Object: "Account", Fields: map[string]storage.Value{"Name": storage.StringValue(name)}}
			}
			ids := storage.NewRuntimeIDGeneratorForOrg(&org)
			var slots [4]storage.ID
			for i := range slots {
				id, err := ids.Next("Account")
				if err != nil {
					t.Fatal(err)
				}
				slots[i] = id
			}
			occupied := account("Occupied")
			occupied.ID = slots[1]
			accounts := org.Objects["Account"]
			accounts.PutRecord(occupied.ID, occupied)
			org.Objects["Account"] = accounts

			engine := NewEngine(&org)
			if mode == "ambient journal" {
				engine.IsolationJournal = storage.NewIsolationJournal(&org)
			}
			insert := engine.Insert([]storage.Record{account("First"), account("Collision"), {Object: "Account"}, account("Third")})
			if len(insert) != 4 || !insert[0].Success || insert[0].ID != slots[0] ||
				insert[1].Success || insert[1].StatusCode != "DUPLICATE_VALUE" ||
				insert[2].Success || insert[2].StatusCode != "REQUIRED_FIELD_MISSING" ||
				!insert[3].Success || insert[3].ID != slots[2] {
				t.Fatalf("partial insert = %+v", insert)
			}
			if org.IDSequences["Account"] != 3 || engine.RecordCreations.Contains(slots[1]) {
				t.Fatalf("partial insert sequence = %d, occupied slot marked created = %t", org.IDSequences["Account"], engine.RecordCreations.Contains(slots[1]))
			}

			fresh := NewEngine(&org)
			fresh.IsolationJournal = engine.IsolationJournal
			changed := account("Changed")
			changed.ID = slots[0]
			upsert := fresh.Upsert([]storage.Record{changed, {Object: "Account"}, account("Fourth")})
			if len(upsert) != 3 || !upsert[0].Success || upsert[0].Created || upsert[0].ID != slots[0] ||
				upsert[1].Success || !upsert[1].UpsertCreated || upsert[1].StatusCode != "REQUIRED_FIELD_MISSING" ||
				!upsert[2].Success || !upsert[2].Created || upsert[2].ID != slots[3] {
				t.Fatalf("fresh-engine partial upsert = %+v", upsert)
			}
			rows := org.Objects["Account"].Records
			if len(rows) != len(slots) || org.IDSequences["Account"] != 4 {
				t.Fatalf("stored rows = %d, sequence = %d", len(rows), org.IDSequences["Account"])
			}
			for i, want := range []string{"Changed", "Occupied", "Third", "Fourth"} {
				if got := rows[slots[i]].Fields["Name"].String; got != want {
					t.Errorf("slot %d Name = %q, want %q", i+1, got, want)
				}
			}
		})
	}
}
