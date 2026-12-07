package storage

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"math/rand/v2"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"modernc.org/sqlite"
	"modernc.org/sqlite/lib"
)

func TestSQLiteSaveDeltaRandomEditsRoundTrip(t *testing.T) {
	for _, seed := range []uint64{1, 2, 3} {
		t.Run(fmt.Sprint(seed), func(t *testing.T) {
			random := rand.New(rand.NewPCG(seed, 0))
			store, err := OpenSQLite(filepath.Join(t.TempDir(), "org.db"))
			if err != nil {
				t.Fatal(err)
			}
			defer store.Close()

			org := sqliteBenchmarkOrg(30)
			org.Objects["Contact"] = ObjectState{Definition: ObjectDefinition{APIName: "Contact"}}
			if err := store.Save(org); err != nil {
				t.Fatal(err)
			}

			writes := trackSQLiteRecordWrites(t, store)

			for step := range 40 {
				before := org
				org = org.Clone()
				for range 8 {
					name, prefix := "Account", "001"
					if random.IntN(2) == 0 {
						name, prefix = "Contact", "003"
					}
					object := org.Objects[name]
					id := ID(fmt.Sprintf("%s%012d", prefix, random.IntN(45)))
					record := Record{ID: id, Object: name}
					switch random.IntN(5) {
					case 0:
						object.DeleteRecord(id)
					case 1:
						object.PutRecord(id, record)
					case 2:
						record.ExplicitNulls = map[string]bool{"Name": true}
						object.PutRecord(id, record)
					case 3:
						record.Fields = map[string]Value{"Name": NullValue()}
						object.PutRecord(id, record)
					case 4:
						record.Fields = map[string]Value{
							"Name": StringValue(strings.Repeat("<é>&\u2028\n", random.IntN(70))),
						}
						object.PutRecord(id, record)
					}
					org.Objects[name] = object
				}
				if err := store.SaveDelta(before, org); err != nil {
					t.Fatalf("step %d: %v", step, err)
				}
				assertSQLiteDeltaWrites(t, writes, before, org, step)
				clear(writes)
				assertSQLiteSavedRecords(t, store, org, step)
			}
		})
	}
}

type sqliteRecordWrite struct {
	name   string
	id     ID
	action string
}

// Observe writes without installing triggers, which require the full save path.
func trackSQLiteRecordWrites(t *testing.T, store *SQLiteStore) map[sqliteRecordWrite]int {
	t.Helper()
	conn, err := store.db.Conn(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	writes := make(map[sqliteRecordWrite]int)
	if err := conn.Raw(func(driverConn any) error {
		driverConn.(sqlite.HookRegisterer).RegisterPreUpdateHook(func(data sqlite.SQLitePreUpdateData) {
			if data.TableName != "records" {
				return
			}
			var write sqliteRecordWrite
			var keys [2]any
			var err error
			switch data.Op {
			case sqlite3.SQLITE_INSERT:
				write.action = "insert"
				err = data.New(keys[:]...)
			case sqlite3.SQLITE_DELETE:
				write.action = "delete"
				err = data.Old(keys[:]...)
			case sqlite3.SQLITE_UPDATE:
				write.action = "update"
				err = data.New(keys[:]...)
			}
			if err != nil {
				t.Error(err)
				return
			}
			write.name, write.id = keys[0].(string), ID(keys[1].(string))
			writes[write]++
		})
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	return writes
}

func assertSQLiteDeltaWrites(t *testing.T, got map[sqliteRecordWrite]int, before, after OrgState, step int) {
	t.Helper()
	want := make(map[sqliteRecordWrite]int)
	for name, object := range before.Objects {
		nextRecords := after.Objects[name].Records
		for id, record := range object.Records {
			next, kept := nextRecords[id]
			if !kept {
				want[sqliteRecordWrite{name, id, "delete"}]++
				continue
			}
			oldJSON, err := json.Marshal(record)
			if err != nil {
				t.Fatal(err)
			}
			newJSON, err := json.Marshal(next)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(oldJSON, newJSON) {
				want[sqliteRecordWrite{name, id, "delete"}]++
				want[sqliteRecordWrite{name, id, "insert"}]++
			}
		}
		for id := range nextRecords {
			if _, existed := object.Records[id]; !existed {
				want[sqliteRecordWrite{name, id, "insert"}]++
			}
		}
	}
	if !maps.Equal(got, want) {
		for row, count := range got {
			if count != want[row] {
				t.Fatalf("step %d: unexpected %s of %s/%s, touched %d times, want %d", step, row.action, row.name, row.id, count, want[row])
			}
		}
		t.Fatalf("step %d: observed %d distinct record writes, want %d", step, len(got), len(want))
	}

}

func assertSQLiteSavedRecords(t *testing.T, store *SQLiteStore, want OrgState, step int) {
	t.Helper()
	loaded, err := store.Load()
	if err != nil {
		t.Fatalf("step %d reload: %v", step, err)
	}
	rows, err := store.db.Query(`select object_name, id, record_json, typeof(record_json) from records order by object_name, id`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()

	for _, name := range []string{"Account", "Contact"} {
		records := want.Objects[name].Records
		ids := make([]ID, 0, len(records))
		for id := range records {
			ids = append(ids, id)
		}
		slices.Sort(ids)
		reloaded := loaded.Objects[name].Records
		if len(reloaded) != len(records) {
			t.Fatalf("step %d: reloaded %s count = %d, want %d", step, name, len(reloaded), len(records))
		}
		for _, id := range ids {
			if !rows.Next() {
				t.Fatalf("step %d: missing row %s/%s: %v", step, name, id, rows.Err())
			}
			var gotName, gotType string
			var gotID ID
			var raw []byte
			if err := rows.Scan(&gotName, &gotID, &raw, &gotType); err != nil {
				t.Fatal(err)
			}
			wantJSON, err := json.Marshal(records[id])
			if err != nil {
				t.Fatal(err)
			}
			if gotName != name || gotID != id || gotType != "blob" || !bytes.Equal(raw, wantJSON) {
				t.Fatalf("step %d: persisted row differs for %s/%s", step, name, id)
			}
			gotJSON, err := json.Marshal(reloaded[id])
			if err != nil || !bytes.Equal(gotJSON, wantJSON) {
				t.Fatalf("step %d: reloaded row differs for %s/%s: %v", step, name, id, err)
			}
		}
	}
	if rows.Next() || rows.Err() != nil {
		t.Fatalf("step %d: unexpected trailing row or error: %v", step, rows.Err())
	}
}

func TestSQLiteSaveRecordBatchesPreserveTriggers(t *testing.T) {
	store, err := OpenSQLite(filepath.Join(t.TempDir(), "org.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	if _, err := store.db.Exec(`create trigger verify_def_order after insert on object_definitions
		when new.name = 'Contact' and not exists(select 1 from records where object_name = 'Account')
		begin select raise(abort, 'Account rows must precede the Contact definition'); end;
		create trigger reject_record_update before update on records
		begin select raise(abort, 'record updates must use delete and insert'); end`); err != nil {
		t.Fatal(err)
	}
	org := sqliteBenchmarkOrg(2)
	org.Objects["Contact"] = ObjectState{Definition: ObjectDefinition{APIName: "Contact"}}
	if err := store.Save(org); err != nil {
		t.Fatal(err)
	}

	if _, err := store.db.Exec(`drop trigger verify_def_order; drop trigger reject_record_update`); err != nil {
		t.Fatal(err)
	}
	writes := trackSQLiteRecordWrites(t, store)

	after := org.Clone()
	account := after.Objects["Account"]
	record := sqliteBenchmarkRecord(1)
	record.Fields["Name"] = StringValue("Changed")
	account.PutRecord(record.ID, record)
	after.Objects["Account"] = account
	if err := store.SaveDelta(org, after); err != nil {
		t.Fatal(err)
	}
	assertSQLiteDeltaWrites(t, writes, org, after, 0)
	assertSQLiteSavedRecords(t, store, after, 0)
}
