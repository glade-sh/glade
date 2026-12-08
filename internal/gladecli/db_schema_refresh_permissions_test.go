package gladecli

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestRunDBSchemaRefreshPreservesAdministratorFieldServiceAccess(t *testing.T) {
	const field = "PermissionsFieldServiceAccess"
	lowerField := strings.ToLower(field)
	for _, tc := range []struct {
		name  string
		value map[string]storage.Value
		nulls map[string]bool
	}{
		{name: "explicit null", nulls: map[string]bool{field: true}},
		{name: "differently cased false", value: map[string]storage.Value{lowerField: storage.BooleanValue(false)}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			inspect := func(t *testing.T) {
				t.Helper()
				var stderr bytes.Buffer
				code := Run(context.Background(), []string{"db", "inspect", "--project", root}, &bytes.Buffer{}, &stderr)
				if code != 0 {
					t.Fatalf("db inspect exit code = %d: %s", code, stderr.String())
				}
			}
			writeProjectWithWidgetField(t, root, "Original__c")
			inspect(t)

			store, err := storage.OpenSQLite(filepath.Join(root, ".glade", "envs", "dev.sqlite"))
			if err != nil {
				t.Fatal(err)
			}
			defer store.Close()
			org, err := store.Load()
			if err != nil {
				t.Fatal(err)
			}

			records := map[string]storage.ID{"Profile": storage.DefaultProfileID}
			for id, set := range org.Objects["PermissionSet"].Records {
				if set.Fields["IsOwnedByProfile"].Boolean && storage.IDsEqual(set.Fields["ProfileId"].ID, storage.DefaultProfileID) {
					records["PermissionSet"] = id
					break
				}
			}
			if records["PermissionSet"] == "" {
				t.Fatal("administrator PermissionSet missing")
			}
			for object, id := range records {
				state := org.Objects[object]
				record, ok := state.Records[id]
				if !ok {
					t.Fatalf("administrator %s missing", object)
				}
				delete(record.Fields, field)
				for key, value := range tc.value {
					record.Fields[key] = value
				}
				record.ExplicitNulls = tc.nulls
				state.PutRecord(id, record)
				org.Objects[object] = state
			}
			if err := store.Save(org); err != nil {
				t.Fatal(err)
			}

			checkPermissions := func(t *testing.T, org storage.OrgState) {
				t.Helper()
				for object, id := range records {
					record := org.Objects[object].Records[id]
					// Reseeding may move the stored value to the canonical key. It
					// must never put the seed default there.
					if canonical, exists := record.Fields[field]; exists && (tc.value == nil || canonical.Kind != storage.ValueBoolean || canonical.Boolean) {
						t.Errorf("%s has an unexpected canonical %s value", object, field)
					}
					if got, exists := record.GetField(field); exists != (tc.value != nil) || (exists && (got.Kind != storage.ValueBoolean || got.Boolean)) {
						t.Errorf("%s permission kind = %s, value = %t, present = %t", object, got.Kind, got.Boolean, exists)
					}
					if record.HasExplicitNull(field) != (tc.nulls != nil) {
						t.Errorf("%s explicit null flag changed", object)
					}
				}
			}
			t.Run("reseed", func(t *testing.T) {
				reseeded := org.Clone()
				storage.EnsureDeterministicPlatformData(&reseeded)
				checkPermissions(t, reseeded)
			})

			t.Run("schema refresh", func(t *testing.T) {
				// Replace a field to exercise the full refresh path.
				if err := os.Remove(filepath.Join(root, "force-app/main/default/objects/Widget__c/fields/Original__c.field-meta.xml")); err != nil {
					t.Fatal(err)
				}
				writeProjectWithWidgetField(t, root, "Refreshed__c")
				inspect(t)
				refreshed, err := store.Load()
				if err != nil {
					t.Fatal(err)
				}
				if _, exists := refreshed.Objects["Widget__c"].Definition.Fields["Refreshed__c"]; !exists {
					t.Fatal("database schema was not refreshed")
				}
				checkPermissions(t, refreshed)
			})
		})
	}
}
