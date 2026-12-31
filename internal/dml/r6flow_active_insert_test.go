package dml

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/glade-sh/glade/internal/storage"
)

// Native direct assignment state: testdata/r6flow_assignment_active/org.tsv,
// API 57.0–68.0, anonymous future and past.
func TestR6FlowAssignmentInsertActiveDefault(t *testing.T) {
	now := time.Date(2030, 1, 2, 12, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		name, expiry string
		want         bool
	}{{"future", "2030-01-04T12:00:00Z", true}, {"past", "2029-12-31T12:00:00Z", false}} {
		t.Run(tc.name, func(t *testing.T) {
			org := storage.NewOrgState()
			engine := NewEngine(&org)
			engine.Now = func() time.Time { return now }
			rec := storage.Record{Object: "PermissionSetAssignment", Fields: map[string]storage.Value{"PermissionSetId": storage.IDValue("0PS000000000001"), "ExpirationDate": storage.DateTimeValue(tc.expiry), "IsActive": storage.BooleanValue(false)}}
			engine.applyPermissionSetAssignmentDefaults(rec.Object, &rec)
			if got := rec.Fields["IsActive"]; got.Kind != storage.ValueBoolean || got.Boolean != tc.want {
				t.Fatalf("IsActive=%v want=%v", got, tc.want)
			}
		})
	}
}

// The same omitted and explicit writes are exercised over REST by
// TestPermissionAssignmentStateNativeConformance.
func TestDeterministicPermissionSetAssignmentInsert(t *testing.T) {
	const object = "PermissionSetAssignment"
	for _, shape := range []string{"current", "lookup-only", "persisted-lookups"} {
		t.Run(shape, func(t *testing.T) {
			org := storage.NewOrgState()
			storage.EnsureDeterministicPlatformData(&org)
			if shape != "current" {
				// Deterministic fixtures persisted before the field was seeded have only the lookups.
				fields := org.Objects[object].Definition.Fields
				for _, name := range []string{"IsActive", "ExpirationDate", "IsRevoked"} {
					delete(fields, name)
				}
			}
			if shape == "persisted-lookups" {
				store, err := storage.OpenSQLite(filepath.Join(t.TempDir(), "legacy.sqlite"))
				if err != nil {
					t.Fatal(err)
				}
				defer store.Close()
				for _, seed := range org.Objects[object].Records {
					delete(seed.Fields, "IsActive")
				}
				if err := store.Save(org); err != nil {
					t.Fatal(err)
				}
				if org, err = store.Load(); err != nil {
					t.Fatal(err)
				}
				next := org.CloneCopyOnWrite()
				state := next.Objects[object]
				state.Definition.Label = "Updated assignment label"
				next.Objects[object] = state
				writer := NewEngine(&next)
				for id := range org.Objects[object].Records {
					if result := writer.Update([]storage.Record{{Object: object, ID: id}})[0]; !result.Success {
						t.Fatal(result.Error)
					}
				}
				if err := store.SaveDelta(org, next); err != nil {
					t.Fatal(err)
				}
			}
			engine := NewEngine(&org)
			setID := scopeInsert(t, &engine, "PermissionSet", map[string]storage.Value{
				"Name": storage.StringValue("ActiveAssignment"), "Label": storage.StringValue("Active Assignment"),
			})
			direct := storage.Record{Object: object, Fields: map[string]storage.Value{
				"AssigneeId": storage.IDValue(storage.DefaultUserID), "PermissionSetId": storage.IDValue(setID),
			}}
			id := scopeInsert(t, &engine, object, direct.Fields)
			state := org.Objects[object]
			countAfterInsert := len(state.Records)
			assignment := state.Records[id]
			if state.Definition.Fields["IsActive"].Type != storage.FieldBoolean {
				t.Fatal("stored assignment has no boolean IsActive field in its schema")
			}
			if got := assignment.Fields["IsActive"]; got.Kind != storage.ValueBoolean || !got.Boolean {
				t.Fatalf("inserted assignment IsActive = %v, want true", got)
			}
			if _, marked := assignment.InsertDefaults["IsActive"]; marked {
				t.Fatal("stored assignment retained input provenance for IsActive")
			}
			for _, value := range []storage.Value{storage.BooleanValue(false), storage.BooleanValue(true), storage.NullValue()} {
				attempt := direct.Clone()
				attempt.Fields["IsActive"] = value
				assertDMLErrorDetail(t, engine.Insert([]storage.Record{attempt})[0], "INVALID_FIELD_FOR_INSERT_UPDATE", "IsActive")
				attempt.ID = assignment.ID
				attempt.Fields = map[string]storage.Value{"IsActive": value}
				assertDMLErrorDetail(t, engine.Update([]storage.Record{attempt})[0], "INVALID_FIELD_FOR_INSERT_UPDATE", "IsActive")
			}
			state = org.Objects[object]
			if len(state.Records) != countAfterInsert || !storage.ValuesEqual(state.Records[assignment.ID].Fields["IsActive"], storage.BooleanValue(true)) {
				t.Fatal("rejected write changed the stored assignments")
			}
			// Revocation changes the effective grant. Clearing it restores that grant.
			for _, revoked := range []bool{true, false} {
				flag := storage.BooleanValue(revoked)
				update := storage.Record{Object: object, ID: id, Fields: map[string]storage.Value{"IsRevoked": flag}}
				if result := engine.Update([]storage.Record{update})[0]; !result.Success {
					t.Fatalf("set IsRevoked=%t: %+v", revoked, result)
				}
				stored := org.Objects[object].Records[id]
				active, known := storage.PermissionAssignmentState(stored, engine.Now)
				if !known || active == revoked || !storage.ValuesEqual(stored.Fields["IsRevoked"], flag) {
					t.Fatalf("after IsRevoked=%t: active=%t known=%t IsRevoked=%v", revoked, active, known, stored.Fields["IsRevoked"])
				}
			}
		})
	}
}
