package storage

import (
	"path/filepath"
	"reflect"
	"testing"
)

func TestDefaultSalesforceLicenseSeedsUsedLicenses(t *testing.T) {
	org := NewOrgState()
	EnsureDeterministicPlatformData(&org)
	license := org.Objects["UserLicense"].Records[DefaultSalesforceLicenseID]
	if !ValuesEqual(license.Fields["TotalLicenses"], IntegerValue(2)) || !ValuesEqual(license.Fields["UsedLicenses"], IntegerValue(1)) {
		t.Fatalf("default Salesforce license fields = %v, want 2 total and 1 used", license.Fields)
	}
}

// Fixtures reuse the default license Id for other licenses. The used-seat
// default belongs to the Salesforce license only.
func TestReseedLeavesOtherLicenseAtDefaultIDWithoutUsedLicenses(t *testing.T) {
	for name, fields := range map[string]map[string]Value{
		"definition key": {"Name": StringValue("Customer Community"), "LicenseDefinitionKey": StringValue("PID_Customer_Community")},
		"name only":      {"Name": StringValue("Customer Community")},
	} {
		t.Run(name, func(t *testing.T) {
			org := NewOrgState()
			EnsureStandardObject(&org, "UserLicense")
			licenses := org.Objects["UserLicense"]
			licenses.Records = map[ID]Record{DefaultSalesforceLicenseID: {ID: DefaultSalesforceLicenseID, Object: "UserLicense", Fields: fields}}
			org.Objects["UserLicense"] = licenses
			EnsureDeterministicPlatformData(&org)
			license := org.Objects["UserLicense"].Records[DefaultSalesforceLicenseID]
			if _, present := license.GetField("UsedLicenses"); present {
				t.Errorf("Customer Community license gained UsedLicenses: %v", license.Fields)
			}
			if !ValuesEqual(license.Fields["Name"], StringValue("Customer Community")) {
				t.Errorf("license Name = %v", license.Fields["Name"])
			}
		})
	}
}

// A database saved before the used-seat seed loads exactly as stored: no
// backfilled count, no audit fields, and so no difference for a save to see.
func TestSQLiteLoadReturnsLegacySalesforceLicenseAsStored(t *testing.T) {
	legacy := NewOrgState()
	EnsureDeterministicPlatformData(&legacy)
	licenses := legacy.Objects["UserLicense"]
	stored := licenses.Records[DefaultSalesforceLicenseID]
	delete(stored.Fields, "UsedLicenses")
	stored.System = SystemFields{}
	licenses.PutRecord(stored.ID, stored)
	legacy.Objects["UserLicense"] = licenses

	loads := map[string]func(*SQLiteStore) (OrgState, error){
		"Load":        (*SQLiteStore).Load,
		"LoadForSave": (*SQLiteStore).LoadForSave,
		"LoadWithProjectBinding": func(s *SQLiteStore) (OrgState, error) {
			org, _, _, err := s.LoadWithProjectBinding()
			return org, err
		},
		"RefreshProjectBinding": func(s *SQLiteStore) (OrgState, error) {
			var current OrgState
			_, err := s.RefreshProjectBinding(ProjectBinding{}, func(org OrgState, _ ProjectBinding, _ bool) (OrgState, bool, error) {
				current = org
				return org, false, nil
			})
			return current, err
		},
	}
	for name, load := range loads {
		t.Run(name, func(t *testing.T) {
			store, err := OpenSQLite(filepath.Join(t.TempDir(), "org.db"))
			if err != nil {
				t.Fatal(err)
			}
			defer store.Close()
			if err := store.Save(legacy); err != nil {
				t.Fatal(err)
			}
			loaded, err := load(store)
			if err != nil {
				t.Fatal(err)
			}
			got := loaded.Objects["UserLicense"].Records[DefaultSalesforceLicenseID]
			if !reflect.DeepEqual(got.Fields, stored.Fields) || got.System != (SystemFields{}) {
				t.Fatalf("loaded license fields=%v system=%+v, want the stored row %v without audit fields", got.Fields, got.System, stored.Fields)
			}

			// An unchanged save must not write, even to a read-only database.
			for _, op := range []string{"insert", "update", "delete"} {
				if _, err := store.db.Exec(`create trigger no_` + op + ` before ` + op + ` on records begin select raise(abort, 'write'); end`); err != nil {
					t.Fatal(err)
				}
			}
			if err := store.SaveIfChanged(loaded); err != nil {
				t.Fatalf("unchanged SaveIfChanged wrote: %v", err)
			}
			for _, op := range []string{"insert", "update", "delete"} {
				if _, err := store.db.Exec(`drop trigger no_` + op); err != nil {
					t.Fatal(err)
				}
			}

			// Updating the legacy license is not a concurrent write.
			for save, run := range map[string]func(before, after OrgState) error{
				"SaveDelta":     store.SaveDelta,
				"SaveIfChanged": func(_, after OrgState) error { return store.SaveIfChanged(after) },
			} {
				before, err := load(store)
				if err != nil {
					t.Fatal(err)
				}
				after := before.Clone()
				EnsureMutableObjectRecords(&after, "UserLicense")
				changed := after.Objects["UserLicense"]
				license := changed.Records[DefaultSalesforceLicenseID]
				total := license.Fields["TotalLicenses"].Integer + 1
				license.Fields["TotalLicenses"] = IntegerValue(total)
				changed.PutRecord(license.ID, license)
				after.Objects["UserLicense"] = changed
				if err := run(before, after); err != nil {
					t.Fatalf("%s after updating the legacy license: %v", save, err)
				}
				reloaded, err := store.Load()
				if err != nil {
					t.Fatal(err)
				}
				saved := reloaded.Objects["UserLicense"].Records[DefaultSalesforceLicenseID]
				if _, present := saved.GetField("UsedLicenses"); present || !ValuesEqual(saved.Fields["TotalLicenses"], IntegerValue(total)) {
					t.Fatalf("%s stored license fields = %v, want only TotalLicenses changed to %d", save, saved.Fields, total)
				}
			}
		})
	}
}
