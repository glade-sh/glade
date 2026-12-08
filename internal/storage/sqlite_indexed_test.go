package storage

import (
	"context"
	"database/sql"
	"fmt"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestSQLiteMigrateRecordLookup(t *testing.T) {
	path := filepath.Join(t.TempDir(), "org.db")
	legacy, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	old := &SQLiteStore{db: legacy}
	defer old.Close()
	for _, stmt := range sqliteMigrations[0].statements {
		if _, err := legacy.Exec(stmt); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := legacy.Exec(`insert into schema_migrations(version) values(1); pragma user_version = 1`); err != nil {
		t.Fatal(err)
	}

	org := NewOrgState()
	const id ID = "001Ab0000000001"
	object := ObjectState{Definition: ObjectDefinition{APIName: "Account"}, Records: map[ID]Record{
		id:         {ID: "payload-id", Object: "Account"},
		id18Key:    {ID: id18Key, Object: "Account", System: SystemFields{IsDeleted: true}},
		otherCase:  {ID: otherCase, Object: "Account"},
		"short":    {ID: "short", Object: "Account"},
		"":         {Object: "Account"},
		"éééééééé": {ID: "éééééééé", Object: "Account"},
	}}
	org.Objects["Account"] = object
	org.Objects["Contact"] = ObjectState{Definition: ObjectDefinition{APIName: "Contact"}, Records: map[ID]Record{
		id: {ID: id, Object: "Contact"},
	}}
	if err := old.Save(org); err != nil {
		t.Fatal(err)
	}
	baseline, err := old.Load()
	if err != nil {
		t.Fatal(err)
	}
	readonly, err := OpenSQLite("file:" + filepath.ToSlash(path) + "?mode=ro")
	if err != nil {
		t.Fatal(err)
	}
	assertSQLiteIDCandidates(t, readonly, baseline)
	if err := readonly.Close(); err != nil {
		t.Fatal(err)
	}

	t.Run("full database", func(t *testing.T) {
		if _, err := legacy.Exec(`vacuum`); err != nil {
			t.Fatal(err)
		}
		var pages int
		if err := legacy.QueryRow(`pragma page_count`).Scan(&pages); err != nil {
			t.Fatal(err)
		}
		dsn := "file:" + filepath.ToSlash(path) + "?_pragma=max_page_count(" + strconv.Itoa(pages) + ")"
		store, err := OpenSQLite(dsn)
		if err != nil {
			t.Fatal(err)
		}
		defer store.Close()

		var migrated bool
		if err := store.db.QueryRow(`select exists(select 1 from schema_migrations where version = ?)
			or exists(select 1 from sqlite_schema where name = 'records_by_id_prefix')`, sqliteRecordLookupMigration).Scan(&migrated); err != nil || migrated {
			t.Fatalf("full database left lookup migration state: %t, error %v", migrated, err)
		}
		loaded, err := store.Load()
		if err != nil || !loaded.PersistedFieldsIdentical(baseline) {
			t.Fatalf("load from full database differed from baseline, error %v", err)
		}
		assertSQLiteIDCandidates(t, store, baseline)
	})

	for _, cache := range []string{"private", "shared"} {
		t.Run("active writer with "+cache+" cache", func(t *testing.T) {
			dsn := "file:" + filepath.ToSlash(path) + "?cache=" + cache
			writer, err := sql.Open("sqlite", dsn+"&_txlock=immediate")
			if err != nil {
				t.Fatal(err)
			}
			defer writer.Close()

			// Release the writer if a regression causes OpenSQLite to wait.
			ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
			defer cancel()
			tx, err := writer.BeginTx(ctx, nil)
			if err != nil {
				t.Fatal(err)
			}
			defer tx.Rollback()

			store, err := OpenSQLite(dsn)
			if err != nil {
				t.Fatal(err)
			}
			defer store.Close()
			loaded, err := store.Load()
			if err != nil || !loaded.PersistedFieldsIdentical(baseline) {
				t.Fatalf("load while the writer held the lock: %v", err)
			}
			assertSQLiteIDCandidates(t, store, baseline)
			if err := tx.Rollback(); err != nil {
				t.Fatalf("open and read stalled while the writer held the lock: %v", err)
			}
		})
	}

	if _, err := legacy.Exec(`create trigger stop_lookup_migration before insert on schema_migrations
		when new.version = 2 begin select raise(abort, 'interrupted migration'); end`); err != nil {
		t.Fatal(err)
	}
	if failed, err := OpenSQLite(path); err == nil {
		failed.Close()
		t.Fatal("migration unexpectedly succeeded")
	}
	var indexCount int
	if err := legacy.QueryRow(`select count(*) from sqlite_schema where name = 'records_by_id_prefix'`).Scan(&indexCount); err != nil || indexCount != 0 {
		t.Fatalf("failed migration left %d indexes, error %v", indexCount, err)
	}
	if _, err := legacy.Exec(`drop trigger stop_lookup_migration`); err != nil {
		t.Fatal(err)
	}

	for range 2 {
		store, err := OpenSQLite(path)
		if err != nil {
			t.Fatal(err)
		}
		defer store.Close()
		var count int
		if err := store.db.QueryRow(`select count(*) from sqlite_schema where type = 'index' and name = 'records_by_id_prefix'`).Scan(&count); err != nil || count != 1 {
			t.Fatalf("record lookup index absent after migration: count %d, error %v", count, err)
		}
		assertSQLiteLookupPlan(t, store, id)
		assertSQLiteIDCandidates(t, store, baseline)
		after, err := store.Load()
		if err != nil || !after.PersistedFieldsIdentical(baseline) {
			t.Fatal("migration changed persisted records")
		}
	}
}

func TestSQLiteLoadRecordsByIDBlobKeys(t *testing.T) {
	store, err := OpenSQLite(filepath.Join(t.TempDir(), "org.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	const object = "Account"
	const exactID ID = "001Ab0000000001"
	const sharedID ID = "001Ab0000000002"
	org := NewOrgState()
	org.Objects[object] = ObjectState{
		Definition: ObjectDefinition{APIName: object},
		Records: map[ID]Record{
			"shared": {ID: "text-payload", Object: object},
			sharedID: {ID: "text-payload", Object: object},
			id18Key:  {ID: id18Key, Object: object},
		},
	}
	if err := store.Save(org); err != nil {
		t.Fatal(err)
	}
	for _, key := range []ID{"", "short", "shared", exactID, sharedID} {
		if _, err := store.db.Exec(`insert into records(object_name, id, record_json) values(?, cast(? as blob), ?)`,
			object, string(key), `{"id":"blob-payload","object":"Account"}`); err != nil {
			t.Fatal(err)
		}
	}
	full, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	for _, query := range []ID{"", "short", "shared", exactID, id18Key, sharedID} {
		assertSQLiteIDCandidate(t, store, full, object, query)
	}
}

func TestSQLiteLoadRecordsByIDDuplicateStorageClasses(t *testing.T) {
	for _, encoding := range []string{"UTF-8", "UTF-16le", "UTF-16be"} {
		t.Run(encoding, func(t *testing.T) {
			path := filepath.ToSlash(filepath.Join(t.TempDir(), "org.db"))
			store, err := OpenSQLite("file:" + path + "?_pragma=encoding('" + encoding + "')")
			if err != nil {
				t.Fatal(err)
			}
			defer store.Close()

			const object = "Account"
			org := NewOrgState()
			org.Objects[object] = ObjectState{Definition: ObjectDefinition{APIName: object}}
			if err := store.Save(org); err != nil {
				t.Fatal(err)
			}
			for _, key := range []ID{"short", "001Ab0000000001", id18Key} {
				// Insert the BLOB first so natural row order disagrees with Load.
				if _, err := store.db.Exec(`insert into records values (?, ?, ?), (?, ?, ?)`,
					object, []byte(key), `{"id":"blob-payload","object":"Account"}`,
					object, string(key), `{"id":"text-payload","object":"Account"}`); err != nil {
					t.Fatal(err)
				}
			}
			full, err := store.Load()
			if err != nil {
				t.Fatal(err)
			}
			for _, query := range []ID{"short", "001Ab0000000001", id18Key} {
				t.Run(string(query), func(t *testing.T) {
					if got := full.Objects[object].Records[query].ID; got != "blob-payload" {
						t.Fatalf("Load payload = %q, want blob-payload", got)
					}
					got, err := store.LoadRecordsByID(object, query)
					if err != nil || got[query].ID != "blob-payload" {
						t.Errorf("lookup payload = %q, want blob-payload, error %v", got[query].ID, err)
					}
					assertSQLiteIDCandidate(t, store, full, object, query)
				})
			}
		})
	}
}

func TestSQLiteLoadRecordsByIDBlobObjectName(t *testing.T) {
	store, err := OpenSQLite(filepath.Join(t.TempDir(), "org.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	const object = "Account"
	org := NewOrgState()
	org.Objects[object] = ObjectState{Definition: ObjectDefinition{APIName: object}}
	if err := store.Save(org); err != nil {
		t.Fatal(err)
	}
	for _, key := range []ID{"short", "001Ab0000000001", id18Key} {
		// Load orders by object name before ID. A BLOB object with a TEXT
		// ID wins over a TEXT object with a BLOB ID for the same Go key.
		if _, err := store.db.Exec(`insert into records values (?, ?, ?), (?, ?, ?)`,
			[]byte(object), string(key), `{"id":"blob-object","object":"Account"}`,
			object, []byte(key), `{"id":"text-object","object":"Account"}`); err != nil {
			t.Fatal(err)
		}
	}
	const blobOnlyLong ID = "001Ab0000000002AAA"
	for _, key := range []ID{"blob-only", blobOnlyLong} {
		if _, err := store.db.Exec(`insert into records values (?, ?, ?)`,
			[]byte(object), string(key), `{"id":"blob-only","object":"Account"}`); err != nil {
			t.Fatal(err)
		}
	}
	full, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	for _, query := range []ID{"blob-only", blobOnlyLong, "short", "001Ab0000000001", id18Key} {
		t.Run(string(query), func(t *testing.T) {
			assertSQLiteIDCandidate(t, store, full, object, query)
		})
	}
	assertSQLiteIDCandidate(t, store, full, "account", id18Key)
}

func TestSQLiteLoadRecordsByIDUTF16(t *testing.T) {
	for _, encoding := range []string{"UTF-16le", "UTF-16be"} {
		t.Run(encoding, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "org.db")
			store, err := OpenSQLite("file:" + filepath.ToSlash(path) + "?_pragma=encoding('" + encoding + "')")
			if err != nil {
				t.Fatal(err)
			}
			defer store.Close()
			var actualEncoding string
			if err := store.db.QueryRow("pragma encoding").Scan(&actualEncoding); err != nil || actualEncoding != encoding {
				t.Fatalf("database encoding = %q, want %q, error %v", actualEncoding, encoding, err)
			}

			org := NewOrgState()
			const replacementObject = "Custom\ufffd"
			const replacementID ID = "short\ufffd"
			account := ObjectState{Definition: ObjectDefinition{APIName: "Account"}}
			for _, key := range []ID{id18Key, otherCase, "short", replacementID, "éééééééé", "éééééééê", "éééééééa"} {
				account.PutRecord(key, Record{ID: key, Object: "Account"})
			}
			org.Objects["Account"] = account
			org.Objects["Contact"] = ObjectState{Definition: ObjectDefinition{APIName: "Contact"}, Records: map[ID]Record{
				id18Key: {ID: id18Key, Object: "Contact"},
			}}
			org.Objects[replacementObject] = ObjectState{Definition: ObjectDefinition{APIName: replacementObject}, Records: map[ID]Record{
				id18Key: {ID: id18Key, Object: replacementObject},
				"short": {ID: "short", Object: replacementObject},
			}}
			if err := store.Save(org); err != nil {
				t.Fatal(err)
			}
			full, err := store.Load()
			if err != nil {
				t.Fatal(err)
			}
			assertSQLiteIDCandidates(t, store, full)
			assertSQLiteIDCandidate(t, store, full, "Account", replacementID)
			assertSQLiteIDCandidate(t, store, full, replacementObject, id18Key)
			for _, converted := range []string{"\xc0\xaf", "\ufffe"} {
				assertSQLiteIDCandidate(t, store, full, "Account", ID("short"+converted))
				assertSQLiteIDCandidate(t, store, full, "Custom"+converted, id18Key)
				assertSQLiteIDCandidate(t, store, full, "Custom"+converted, "short")
				assertSQLiteIDCandidate(t, store, full, "Account", ID("001Ab0000000001"+converted))
			}
		})
	}
}

func TestSQLiteUTF16NonRoundTrippingKeys(t *testing.T) {
	const name = "Account"
	const malformed ID = "a\xed\xa0\x80"
	const replacement ID = "a\ufffd"
	for _, encoding := range []string{"UTF-16le", "UTF-16be"} {
		t.Run(encoding, func(t *testing.T) {
			for _, operation := range []string{"update", "delete"} {
				t.Run(operation, func(t *testing.T) {
					org := NewOrgState()
					org.ensureFeatureProfile()
					org.Objects[name] = ObjectState{
						Definition: ObjectDefinition{APIName: name},
						Records:    map[ID]Record{replacement: {ID: replacement, Object: name}},
					}
					open := func() *SQLiteStore {
						t.Helper()
						path := filepath.ToSlash(filepath.Join(t.TempDir(), "org.db"))
						store, err := OpenSQLite("file:" + path + "?_pragma=encoding('" + encoding + "')")
						if err != nil {
							t.Fatal(err)
						}
						t.Cleanup(func() { store.Close() })
						if err := store.Save(org); err != nil {
							t.Fatal(err)
						}
						// Write the unpaired U+D800 directly in the database encoding.
						key := []byte{0x61, 0x00, 0x00, 0xd8}
						if encoding == "UTF-16be" {
							key = []byte{0x00, 0x61, 0xd8, 0x00}
						}
						if _, err := store.db.Exec(`insert into records values (?, cast(? as text), ?)`,
							name, key, []byte(`{"object":"Account","id":"payload"}`)); err != nil {
							t.Fatal(err)
						}
						return store
					}
					baseline, store := open(), open()
					org, err := store.Load()
					if err != nil {
						t.Fatal(err)
					}
					object := org.Objects[name]
					record, exists := object.Records[malformed]
					if !exists || len(object.Records) != 2 {
						t.Fatalf("fixture loaded %d records, surrogate key present: %t", len(object.Records), exists)
					}
					assertSQLiteIDCandidate(t, store, org, name, malformed)
					assertSQLiteIDCandidate(t, store, org, name, replacement)

					if operation == "update" {
						record.Fields = map[string]Value{"Name": StringValue("Updated")}
						object.PutRecord(malformed, record)
					} else {
						object.DeleteRecord(malformed)
					}
					org.Objects[name] = object
					// A full rewrite can normalize a malformed key when it is rebound.
					wantErr := baseline.Save(org)
					if gotErr := store.SaveIfChanged(org); fmt.Sprint(gotErr) != fmt.Sprint(wantErr) {
						t.Fatalf("changed save error = %v, full save error = %v", gotErr, wantErr)
					}
					want, err := baseline.Load()
					if err != nil {
						t.Fatal(err)
					}
					saved, err := store.Load()
					if err != nil {
						t.Fatal(err)
					}
					if !saved.PersistedFieldsIdentical(want) {
						t.Fatal("changed save persisted different records than a full save")
					}
					if operation == "delete" && (wantErr != nil || !reflect.DeepEqual(saved.Objects[name].Records, object.Records)) {
						t.Fatalf("delete did not preserve the replacement key, error %v", wantErr)
					}
				})
			}
		})
	}
}

const (
	id18Key   ID = "001Ab0000000001AAA"
	otherCase ID = "001ab0000000001"
)

func assertSQLiteLookupPlan(t *testing.T, store *SQLiteStore, id ID) {
	t.Helper()
	rows, err := store.db.Query("explain query plan "+sqliteLoadRecordsByID, "Account", string(id), []byte(id))
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var indexed bool
	for rows.Next() {
		var node, parent, unused int
		var plan string
		if err := rows.Scan(&node, &parent, &unused, &plan); err != nil {
			t.Fatal(err)
		}
		indexed = indexed || strings.Contains(plan, "records_by_id_prefix")
	}
	if err := rows.Err(); err != nil || !indexed {
		t.Fatalf("lookup failed to use the prefix index, error %v", err)
	}
}

func assertSQLiteIDCandidates(t *testing.T, store *SQLiteStore, full OrgState) {
	t.Helper()
	for _, object := range []string{"Account", "Contact", "account", "Missing"} {
		for _, id := range []ID{"001Ab0000000001", id18Key, otherCase, "001Ab0000000001extra", "short", "éééééééé", "éééééééa", "missing", ""} {
			assertSQLiteIDCandidate(t, store, full, object, id)
		}
	}
}

func assertSQLiteIDCandidate(t *testing.T, store *SQLiteStore, full OrgState, object string, id ID) {
	t.Helper()
	want := make(map[ID]Record)
	for key, rec := range full.Objects[object].Records {
		if IDsEqual(key, id) {
			want[key] = rec
		}
	}
	got, err := store.LoadRecordsByID(object, id)
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("object %q, id %q: got %d records, want %d, error %v", object, id, len(got), len(want), err)
	}
}

func TestSQLiteIndexedLookupAfterRecordUpdate(t *testing.T) {
	store, err := OpenSQLite(filepath.Join(t.TempDir(), "org.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	org := benchmarkFixtureOrg()
	if err := ApplyFixture(&org, benchmarkFixture(3)); err != nil {
		t.Fatal(err)
	}
	if err := store.Save(org); err != nil {
		t.Fatal(err)
	}
	object := org.Objects["Account"]
	var target ID
	for id := range object.Records {
		target = id
		break
	}
	record := object.Records[target]
	record.Fields["Name"] = StringValue("Changed")
	object.Records[target] = record

	if err := store.SaveIfChanged(org); err != nil {
		t.Fatal(err)
	}
	loaded, err := store.LoadRecordsByID("Account", target)
	if err != nil || len(loaded) != 1 || loaded[target].Fields["Name"].String != "Changed" {
		t.Fatalf("indexed lookup after update returned %d rows, error %v", len(loaded), err)
	}
}

func TestSQLiteIndexedInsertAndDelete(t *testing.T) {
	store, err := OpenSQLite(filepath.Join(t.TempDir(), "org.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	org := NewOrgState()
	object := ObjectState{Definition: ObjectDefinition{APIName: "Account"}}
	org.Objects["Account"] = object
	if err := store.Save(org); err != nil {
		t.Fatal(err)
	}
	object.PutRecord(id18Key, Record{ID: id18Key, Object: "Account"})
	org.Objects["Account"] = object
	if err := store.SaveIfChanged(org); err != nil {
		t.Fatal(err)
	}
	const prefix ID = "001Ab0000000001"
	got, err := store.LoadRecordsByID("Account", prefix)
	if err != nil || len(got) != 1 || got[id18Key].ID != id18Key {
		t.Fatalf("indexed lookup after insert returned %d rows, error %v", len(got), err)
	}
	object.DeleteRecord(id18Key)
	if err := store.SaveIfChanged(org); err != nil {
		t.Fatal(err)
	}
	got, err = store.LoadRecordsByID("Account", prefix)
	if err != nil || len(got) != 0 {
		t.Fatalf("indexed lookup after delete returned %d rows, error %v", len(got), err)
	}
}

func TestSQLiteIndexedConcurrentRecordSaves(t *testing.T) {
	path := filepath.Join(t.TempDir(), "org.db")
	first, err := OpenSQLite(path)
	if err != nil {
		t.Fatal(err)
	}
	defer first.Close()
	if _, err := first.db.Exec(`pragma journal_mode = WAL`); err != nil {
		t.Fatal(err)
	}
	second, err := OpenSQLite(path)
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()

	assertSQLiteConcurrentRecordSaves(t, first, second)
}

func TestSQLiteIndexedSharedCacheConcurrentRecordSaves(t *testing.T) {
	dsn := "file:" + filepath.ToSlash(filepath.Join(t.TempDir(), "org.db")) + "?cache=shared"
	first, err := OpenSQLite(dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer first.Close()
	second, err := OpenSQLite(dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	assertSQLiteConcurrentRecordSaves(t, first, second)
}

func assertSQLiteConcurrentRecordSaves(t *testing.T, first, second *SQLiteStore) {
	t.Helper()
	org := sqliteBenchmarkOrg(1000)
	if err := first.Save(org); err != nil {
		t.Fatal(err)
	}
	states := []OrgState{org.Clone(), org.Clone()}
	start := make(chan struct{})
	errs := make(chan error, len(states))
	var wg sync.WaitGroup
	for i, store := range []*SQLiteStore{first, second} {
		object := states[i].Objects["Account"]
		record := sqliteBenchmarkRecord(i)
		record.Fields["Name"] = StringValue("Changed")
		object.PutRecord(record.ID, record)
		states[i].Objects["Account"] = object
		wg.Go(func() {
			<-start
			errs <- store.SaveIfChanged(states[i])
		})
	}
	close(start)
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatal(err)
		}
	}
	loaded, err := first.Load()
	if err != nil {
		t.Fatal(err)
	}
	got := loaded.Objects["Account"].Records
	if !reflect.DeepEqual(got, states[0].Objects["Account"].Records) && !reflect.DeepEqual(got, states[1].Objects["Account"].Records) {
		t.Fatal("concurrent saves produced a mixture of the two snapshots")
	}
}
