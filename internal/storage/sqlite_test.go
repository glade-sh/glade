package storage

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
)

func TestSQLiteStorePersistsOrgState(t *testing.T) {
	path := filepath.Join(t.TempDir(), "glade.db")
	store, err := OpenSQLite(path)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	org := NewOrgState()
	org.OrgID = "00D000000000mH2"
	org.Objects["Account"] = ObjectState{
		Definition: ObjectDefinition{APIName: "Account", KeyPrefix: "001", Fields: map[string]Field{"Name": {APIName: "Name", Type: FieldString}}},
		Records: map[ID]Record{
			"001000000000001": {ID: "001000000000001", Object: "Account", Fields: map[string]Value{"Name": StringValue("Acme")}},
		},
	}
	org.IDSequences["Account"] = 1
	if err := store.Save(org); err != nil {
		t.Fatal(err)
	}

	loaded, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	if loaded.OrgID != org.OrgID || loaded.Objects["Account"].Records["001000000000001"].Fields["Name"].String != "Acme" {
		t.Fatalf("loaded = %#v", loaded)
	}
	summary, err := store.Inspect(path)
	if err != nil {
		t.Fatal(err)
	}
	if summary.SchemaVersion != sqliteSchemaVersion || summary.Objects != 1 || summary.Records != 1 || summary.ByObject["Account"] != 1 {
		t.Fatalf("summary = %#v", summary)
	}
}

func TestSQLiteStorePersistsOrgMetadata(t *testing.T) {
	path := filepath.Join(t.TempDir(), "glade.db")
	store, err := OpenSQLite(path)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	org := NewOrgState()
	org.Metadata.DataCategoryGroups = []DataCategoryGroup{{
		Name: "Products", SObjectName: "Knowledge__kav",
		Categories: []DataCategory{{Name: "Hardware"}},
	}}
	if err := store.Save(org); err != nil {
		t.Fatal(err)
	}
	loaded, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded.Metadata.DataCategoryGroups) != 1 || loaded.Metadata.DataCategoryGroups[0].Name != "Products" || len(loaded.Metadata.DataCategoryGroups[0].Categories) != 1 {
		t.Fatalf("loaded metadata = %#v", loaded.Metadata)
	}
}

func TestSQLiteSaveDeltaEmptyPreservesPersistedRows(t *testing.T) {
	path := filepath.Join(t.TempDir(), "glade.db")
	store, err := OpenSQLite(path)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	const id ID = "001000000000001"
	org := NewOrgState()
	org.Objects["Account"] = ObjectState{
		Definition: ObjectDefinition{APIName: "Account"},
		Records:    map[ID]Record{id: {ID: id, Object: "Account"}},
	}
	if err := store.Save(org); err != nil {
		t.Fatal(err)
	}
	// SQLite allows TEXT and BLOB IDs with the same bytes. Loading the
	// records into a Go map cannot distinguish the two rows.
	if _, err := store.db.Exec(`insert into records
		select object_name, cast(id as blob), record_json from records`); err != nil {
		t.Fatal(err)
	}
	if _, err := store.db.Exec(`create table deleted_records (id);
		create trigger count_record_delete after delete on records
		begin insert into deleted_records values (old.id); end`); err != nil {
		t.Fatal(err)
	}

	if err := store.SaveDelta(org, org); err != nil {
		t.Fatal(err)
	}
	var records, deletes int
	if err := store.db.QueryRow(`select (select count(*) from records),
		(select count(*) from deleted_records)`).Scan(&records, &deletes); err != nil {
		t.Fatal(err)
	}
	if records != 2 || deletes != 0 {
		t.Errorf("empty delta left %d records and triggered %d deletes, want 2 records and 0 deletes", records, deletes)
	}

	// An equal, detached snapshot also needs no writer lock. Hold the lock
	// from another connection and give the caller a zero wait budget.
	if _, err := store.db.Exec(`pragma busy_timeout=0`); err != nil {
		t.Fatal(err)
	}
	other, err := OpenSQLite(path)
	if err != nil {
		t.Fatal(err)
	}
	defer other.Close()
	tx, err := other.db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`update id_sequences set sequence = sequence where 0`); err != nil {
		t.Fatal(err)
	}
	if err := store.SaveDelta(org, org.Clone()); err != nil {
		t.Errorf("empty delta under an active writer: %v", err)
	}
}

func TestSQLiteSaveDeltaRejectsConflictingRowAtomically(t *testing.T) {
	path := filepath.Join(t.TempDir(), "glade.db")
	store, err := OpenSQLite(path)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	other, err := OpenSQLite(path)
	if err != nil {
		t.Fatal(err)
	}
	defer other.Close()

	const oldID, newID ID = "001000000000001", "001000000000002"
	original := NewOrgState()
	original.Objects["Account"] = ObjectState{
		Definition: ObjectDefinition{APIName: "Account"},
		Records:    map[ID]Record{oldID: {ID: oldID, Object: "Account"}},
	}
	if err := store.Save(original); err != nil {
		t.Fatal(err)
	}
	withName := func(name string) Record {
		return Record{ID: oldID, Object: "Account", Fields: map[string]Value{"Name": StringValue(name)}}
	}
	intervening, err := other.Load()
	if err != nil {
		t.Fatal(err)
	}
	intervening.Objects["Account"].Records[oldID] = withName("intervening update")
	if err := other.Save(intervening); err != nil {
		t.Fatal(err)
	}
	after := original.Clone()
	after.Objects["Account"].Records[oldID] = withName("callback update")
	after.Objects["Account"].Records[newID] = Record{ID: newID, Object: "Account"}
	if err := store.SaveDelta(original, after); err == nil || !strings.Contains(err.Error(), "concurrent SQLite write") {
		t.Fatalf("expected a concurrent write conflict, got %v", err)
	}
	loaded, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	records := loaded.Objects["Account"].Records
	if len(records) != 1 || records[oldID].Fields["Name"].String != "intervening update" {
		t.Fatalf("conflict changed SQLite records: %v", records)
	}
}

func TestSQLiteDeltaMergeAdvancesRecordsVersion(t *testing.T) {
	const name = "Account"
	const updatedID, deletedID, insertedID, unrelatedID ID = "001000000000001", "001000000000002", "001000000000003", "001000000000004"
	previous := Record{ID: updatedID, Object: name, Fields: map[string]Value{"Name": StringValue("previous")}}
	updated := Record{ID: updatedID, Object: name, Fields: map[string]Value{"Name": StringValue("updated")}}
	deleted := Record{ID: deletedID, Object: name}
	inserted := Record{ID: insertedID, Object: name}
	unrelated := Record{ID: unrelatedID, Object: name}
	objectsWith := func(records ...Record) map[string]ObjectState {
		var object ObjectState
		for _, record := range records {
			object.PutRecord(record.ID, record)
		}
		return map[string]ObjectState{name: object}
	}
	current := objectsWith(previous, deleted, unrelated)
	before := objectsWith(previous, deleted)
	after := objectsWith(updated, inserted)
	live := current[name]
	version := live.RecordsVersion()

	if err := mergeSQLiteObjects(current, before, after); err != nil {
		t.Fatal(err)
	}
	if got := live.RecordsVersion(); got != version+3 {
		t.Errorf("record map version = %d, want %d after three writes", got, version+3)
	}
	records := current[name].Records
	if len(records) != 3 || records[updatedID].Fields["Name"].String != "updated" ||
		records[insertedID].ID != insertedID || records[unrelatedID].ID != unrelatedID {
		t.Errorf("merged records = %v, want updated, inserted, and unrelated rows", records)
	}
}

func TestSQLiteDeltaRecordMergeAdvancesVersion(t *testing.T) {
	const updated, deleted, inserted, independent ID = "updated", "deleted", "inserted", "independent"
	var before ObjectState
	before.PutRecord(updated, Record{ID: updated})
	before.PutRecord(deleted, Record{ID: deleted})

	after := before.Clone()
	after.PutRecord(updated, Record{ID: updated, Fields: map[string]Value{"Name": StringValue("Updated")}})
	after.DeleteRecord(deleted)
	after.PutRecord(inserted, Record{ID: inserted})

	live := before.Clone()
	live.PutRecord(independent, Record{ID: independent})
	version := live.RecordsVersion()
	current := map[string]ObjectState{"Account": live}
	if err := mergeSQLiteObjects(current, map[string]ObjectState{"Account": before}, map[string]ObjectState{"Account": after}); err != nil {
		t.Fatal(err)
	}

	merged := current["Account"]
	if got := merged.RecordsVersion(); got != version+3 {
		t.Errorf("records version = %d, want %d", got, version+3)
	}
	if len(merged.Records) != 3 || merged.Records[updated].Fields["Name"].String != "Updated" ||
		merged.Records[inserted].ID != inserted || merged.Records[independent].ID != independent {
		t.Error("record delta did not apply all three changes and preserve the independent row")
	}
}

func TestSQLiteStoreAppliesMigrations(t *testing.T) {
	path := filepath.Join(t.TempDir(), "glade.db")
	store, err := OpenSQLite(path)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	version, err := store.SchemaVersion()
	if err != nil {
		t.Fatal(err)
	}
	if version != sqliteSchemaVersion {
		t.Fatalf("schema version = %d", version)
	}
	var applied int
	if err := store.db.QueryRow(`select count(*) from schema_migrations where version = ?`, sqliteSchemaVersion).Scan(&applied); err != nil {
		t.Fatal(err)
	}
	if applied != 1 {
		t.Fatalf("applied migrations = %d", applied)
	}
	for _, table := range []string{"org_meta", "object_definitions", "records", "id_sequences"} {
		var name string
		if err := store.db.QueryRow(`select name from sqlite_master where type = 'table' and name = ?`, table).Scan(&name); err != nil {
			t.Fatalf("table %s missing: %v", table, err)
		}
	}
}

func TestSQLiteStoreUsesSingleConnectionPool(t *testing.T) {
	path := filepath.Join(t.TempDir(), "glade.db")
	store, err := OpenSQLite(path)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	stats := store.db.Stats()
	if stats.MaxOpenConnections != 1 {
		t.Fatalf("MaxOpenConnections = %d, want 1", stats.MaxOpenConnections)
	}
}

func TestSQLiteStoreLoadRejectsOrphanRecordRows(t *testing.T) {
	path := filepath.Join(t.TempDir(), "glade.db")
	store, err := OpenSQLite(path)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	record := Record{
		ID:     "a00000000000001",
		Object: "Missing__c",
		Fields: map[string]Value{"Name": StringValue("Orphan")},
	}
	raw, err := json.Marshal(record)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.db.Exec(`insert into records(object_name, id, record_json) values(?, ?, ?)`, "Missing__c", record.ID, raw); err != nil {
		t.Fatal(err)
	}

	_, err = store.Load()
	if err == nil {
		t.Fatalf("Load() error = nil, want orphan record error")
	}
	if !strings.Contains(err.Error(), "orphan record row") || !strings.Contains(err.Error(), "Missing__c") {
		t.Fatalf("Load() error = %v, want orphan record detail", err)
	}
}

func TestSQLiteStoreSavesAndLoadsLargeFixture(t *testing.T) {
	path := filepath.Join(t.TempDir(), "glade.db")
	store, err := OpenSQLite(path)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	org := benchmarkFixtureOrg()
	fixture := benchmarkFixture(1500)
	if err := ApplyFixture(&org, fixture); err != nil {
		t.Fatal(err)
	}
	if err := store.Save(org); err != nil {
		t.Fatal(err)
	}
	loaded, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	account := loaded.Objects["Account"]
	if len(account.Records) != 1500 {
		t.Fatalf("loaded Account records = %d, want 1500", len(account.Records))
	}
	foundLast := false
	for _, record := range account.Records {
		if record.Fields["Name"].String == "Account 1499" {
			foundLast = true
			break
		}
	}
	if !foundLast {
		t.Fatalf("missing last generated Account record")
	}
}

func TestSQLiteStoreOrgDomainURLRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "glade.db")
	store, err := OpenSQLite(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	org, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	if org.DomainURL != "" {
		t.Fatalf("old/unset org materialized a domain: %q", org.DomainURL)
	}
	org.DomainURL = " https://stored.example.test:8443/ "
	if err := store.Save(org); err != nil {
		t.Fatal(err)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	store, err = OpenSQLite(path)
	if err != nil {
		t.Fatal(err)
	}
	loaded, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	if loaded.DomainURL != "https://stored.example.test:8443" {
		t.Fatalf("persisted origin = %q", loaded.DomainURL)
	}
	version, err := store.SchemaVersion()
	if err != nil || version != 1 {
		t.Fatalf("schema version = %d, %v; want unchanged version 1", version, err)
	}
}

func TestSQLiteStoreRejectsInvalidOrgDomainURLWithoutReplacingState(t *testing.T) {
	store, err := OpenSQLite(filepath.Join(t.TempDir(), "glade.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	org := NewOrgState()
	org.OrgID = "original-org"
	org.DomainURL = "https://stored.example.test"
	if err := store.Save(org); err != nil {
		t.Fatal(err)
	}
	org.OrgID = "replacement-org"
	org.DomainURL = "https://invalid.example.test#fragment"
	if err := store.Save(org); err == nil {
		t.Fatal("Save accepted an origin with a fragment")
	}
	loaded, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	if loaded.OrgID != "original-org" || loaded.DomainURL != "https://stored.example.test" {
		t.Fatalf("invalid Save replaced stored metadata: %#v", loaded)
	}
	if _, err := store.db.Exec(`update org_meta set value = ? where key = ?`, "https://invalid.example.test?", metaOrgDomainURL); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Load(); err == nil {
		t.Fatal("Load accepted an invalid persisted origin")
	}
}

func TestSQLiteDowngradeProtection(t *testing.T) {
	for _, tc := range []struct {
		name  string
		write func(*SQLiteStore, OrgState, OrgState) error
	}{
		{"project binding", func(s *SQLiteStore, _, _ OrgState) error {
			return s.SetProjectBinding(ProjectBinding{ProjectRoot: t.TempDir()})
		}},
		{"fixture save", func(s *SQLiteStore, _, after OrgState) error { return s.Save(after) }},
		{"fixture changed save", func(s *SQLiteStore, _, after OrgState) error { return s.SaveIfChanged(after) }},
		{"fixture delta", (*SQLiteStore).SaveDelta},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "org.sqlite")
			store := openSQLiteSaveTest(t, path)
			before := NewOrgState()
			if err := store.Save(before); err != nil {
				t.Fatal(err)
			}
			if version, err := store.SchemaVersion(); err != nil || version != 1 {
				t.Fatalf("standalone schema version = %d, err %v", version, err)
			}
			after := before.Clone()
			after.Metadata.FixtureFeatures = []string{"EnableSetPasswordInApi"}
			if err := tc.write(store, before, after); err != nil {
				t.Fatal(err)
			}
			reopened := openSQLiteSaveTest(t, "file:"+filepath.ToSlash(path)+"?mode=ro")
			if version, err := reopened.SchemaVersion(); err != nil || version != sqliteSchemaVersion {
				t.Fatalf("table schema = %d, err %v", version, err)
			}
			var version int
			if err := reopened.db.QueryRow(`pragma user_version`).Scan(&version); err != nil || version != sqliteProjectStateVersion {
				t.Fatalf("minimum reader = %d, err %v", version, err)
			}
		})
	}
}

func TestSQLiteSaveRefusesNewerReaderVersion(t *testing.T) {
	store := openSQLiteSaveTest(t, "")
	org := NewOrgState()
	org.Namespace = "saved"
	if err := store.Save(org); err != nil {
		t.Fatal(err)
	}
	// A newer writer opened the database after this store.
	execSQLiteSaveTest(t, store, `pragma user_version = 99`)
	org.Namespace = "replacement"
	if err := store.Save(org); err == nil || !strings.Contains(err.Error(), "newer than supported") {
		t.Fatalf("save over newer database: %v", err)
	}
	loaded, err := store.Load()
	if err != nil || loaded.Namespace != "saved" {
		t.Fatalf("refused save changed the namespace; got %q, err %v", loaded.Namespace, err)
	}
}

func TestSQLiteToolingStateRequiresNewerReader(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change func(*OrgState)
	}{
		{"Tooling write", func(org *OrgState) {
			org.Metadata.ToolingRecords = []SavedToolingRecord{{Object: "MetadataContainer", Name: "Saved", ID: "1dc000000000001"}}
		}},
		{"purged record", func(org *OrgState) {
			object := org.Objects["Widget__c"]
			object.SetPurgedID("a00000000000001", true)
			org.Objects["Widget__c"] = object
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "org.sqlite")
			store := openSQLiteSaveTest(t, path)
			before := NewOrgState()
			before.Objects["Widget__c"] = ObjectState{Definition: ObjectDefinition{APIName: "Widget__c"}}
			if err := store.Save(before); err != nil {
				t.Fatal(err)
			}
			after := before.Clone()
			tc.change(&after)
			if err := store.SaveDelta(before, after); err != nil {
				t.Fatal(err)
			}
			reopened := openSQLiteSaveTest(t, "file:"+filepath.ToSlash(path)+"?mode=ro")
			if version, err := reopened.SchemaVersion(); err != nil || version != sqliteSchemaVersion {
				t.Fatalf("table schema = %d, err %v", version, err)
			}
			var version int
			if err := reopened.db.QueryRow(`pragma user_version`).Scan(&version); err != nil || version != sqliteToolingStateVersion {
				t.Fatalf("minimum reader = %d, err %v", version, err)
			}
		})
	}
}

func TestPackageNamespaceIdentityAfterReopen(t *testing.T) {
	store, err := OpenSQLite(filepath.Join(t.TempDir(), "schema.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	before := NewOrgState()
	before.Objects["Note__c"] = ObjectState{Definition: ObjectDefinition{APIName: "Note__c"}}
	before.Metadata.DeclaredPackages = []string{"sub", "next", "other"}
	if err := store.Save(before); err != nil {
		t.Fatal(err)
	}
	after := SnapshotRuntimeOrg(&before)
	sources := []string{"sub"}
	after.SetSourceNamespaces(sources)
	sources[0] = "other"
	if before.PersistedFieldsEqual(after) || before.PersistedFieldsIdentical(after) {
		t.Fatal("namespace-only delta ignored")
	}
	if err := store.SaveDelta(before, after); err != nil {
		t.Fatal(err)
	}
	loaded, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	clone := SnapshotRuntimeOrg(&loaded)
	clone.SetSourceNamespaces([]string{"next"})
	for _, tc := range []struct {
		org    OrgState
		prefix string
		want   bool
	}{{before, "sub", false}, {after, "sub", true}, {loaded, "sub", true}, {clone, "sub", false}, {clone, "next", true}, {loaded, "next", false}, {loaded, "other", false}} {
		if got, ok := ResolveObjectName(tc.org, tc.prefix+"__Note__c"); ok != tc.want || ok && got != "Note__c" {
			t.Errorf("prefix %q = %q, %t, want found %t", tc.prefix, got, ok, tc.want)
		}
	}
}
