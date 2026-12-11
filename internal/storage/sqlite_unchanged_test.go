package storage

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"

	"modernc.org/libc"
	"modernc.org/sqlite"
	"modernc.org/sqlite/lib"
)

func TestSQLiteSaveIfChanged(t *testing.T) {
	path := filepath.Join(t.TempDir(), "org.db")
	store, err := OpenSQLite(path)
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
	baseline, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	// An unchanged save must not invoke even a single DELETE.
	if _, err := store.db.Exec(`create trigger prohibit_delete before delete on records begin select raise(abort, 'write'); end`); err != nil {
		t.Fatal(err)
	}
	if err := store.SaveIfChanged(org); err != nil {
		t.Fatalf("unchanged: %v", err)
	}
	// A changed sequence, metadata, definition, or record must still save and fail
	// atomically if the database rejects the rewrite.
	for name, mutate := range map[string]func(*OrgState){
		"sequence":   func(o *OrgState) { o.IDSequences["Account"]++ },
		"metadata":   func(o *OrgState) { o.Metadata.DataCategoryGroups = []DataCategoryGroup{{Name: "Changed"}} },
		"definition": func(o *OrgState) { x := o.Objects["Account"]; x.Definition.Label = "Changed"; o.Objects["Account"] = x },
		"record": func(o *OrgState) {
			x := o.Objects["Account"]
			for id, rec := range x.Records {
				rec.Fields["Name"] = StringValue("Changed")
				x.Records[id] = rec
				break
			}
			o.Objects["Account"] = x
		},
	} {
		t.Run(name, func(t *testing.T) {
			changed := org.Clone()
			mutate(&changed)
			if err := store.SaveIfChanged(changed); err == nil {
				t.Fatal("changed save succeeded despite rejecting trigger")
			}
			loaded, err := store.Load()
			if err != nil {
				t.Fatal(err)
			}
			if !loaded.PersistedFieldsIdentical(baseline) {
				t.Fatal("failed save changed persisted state")
			}
		})
	}
	if _, err := store.db.Exec(`drop trigger prohibit_delete`); err != nil {
		t.Fatal(err)
	}
	other, err := OpenSQLite(path)
	if err != nil {
		t.Fatal(err)
	}
	defer other.Close()
	newer := org.Clone()
	newer.IDSequences["Account"]++
	if err := other.Save(newer); err != nil {
		t.Fatal(err)
	}
	// A stale state cannot be mistaken for an unchanged database.
	if err := store.SaveIfChanged(org); err != nil {
		t.Fatal(err)
	}
	loaded, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	if loaded.IDSequences["Account"] != org.IDSequences["Account"] {
		t.Fatal("stale save incorrectly skipped")
	}
}

func TestSQLiteSaveIfChangedWithIgnoredUpdateTrigger(t *testing.T) {
	store, err := OpenSQLite(filepath.Join(t.TempDir(), "org.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	org := benchmarkFixtureOrg()
	if err := ApplyFixture(&org, benchmarkFixture(1)); err != nil {
		t.Fatal(err)
	}
	if err := store.Save(org); err != nil {
		t.Fatal(err)
	}
	if _, err := store.db.Exec(`create table ignored_updates (id text);
		create trigger ignore_record_update before update on records begin
			insert into ignored_updates values (old.id);
			select raise(ignore);
		end`); err != nil {
		t.Fatal(err)
	}
	const updatedName = "Updated"
	var key ID
	for id, record := range org.Objects["Account"].Records {
		key = id
		record.Fields["Name"] = StringValue(updatedName)
		org.Objects["Account"].Records[id] = record
	}
	if err := store.SaveIfChanged(org); err != nil {
		t.Fatal(err)
	}
	loaded, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	if got := loaded.Objects["Account"].Records[key].Fields["Name"]; got.Kind != ValueString || got.String != updatedName {
		t.Errorf("saved Name = %q (%s), want %q", got.String, got.Kind, updatedName)
	}
	var ignoredUpdates int
	if err := store.db.QueryRow(`select count(*) from ignored_updates`).Scan(&ignoredUpdates); err != nil {
		t.Fatal(err)
	}
	if ignoredUpdates != 0 {
		t.Errorf("persisted %d side effects of the ignored update", ignoredUpdates)
	}
}

func TestSQLiteSaveIfChangedMatchesSaveWithUpdateTriggers(t *testing.T) {
	for _, tc := range []struct {
		name    string
		trigger string
	}{
		{"before update aborts", `create trigger probe_update before update on records
			begin select raise(abort, 'unexpected update'); end`},
		{"after update reverts and deletes", `create trigger probe_update after update on records
			begin
				update records set record_json = old.record_json where rowid = new.rowid;
				delete from records where rowid <> new.rowid;
			end`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			org := benchmarkFixtureOrg()
			if err := ApplyFixture(&org, benchmarkFixture(2)); err != nil {
				t.Fatal(err)
			}
			open := func(name string) *SQLiteStore {
				t.Helper()
				store, err := OpenSQLite(filepath.Join(t.TempDir(), name))
				if err != nil {
					t.Fatal(err)
				}
				t.Cleanup(func() { store.Close() })
				if err := store.Save(org); err != nil {
					t.Fatal(err)
				}
				if _, err := store.db.Exec(tc.trigger); err != nil {
					t.Fatal(err)
				}
				return store
			}
			baseline := open("baseline.db")
			candidate := open("candidate.db")

			for _, record := range org.Objects["Account"].Records {
				record.Fields["Name"] = StringValue("Updated")
				break
			}
			// origin/main uses a full save when any record has changed.
			if err := baseline.Save(org); err != nil {
				t.Fatalf("full save: %v", err)
			}
			if err := candidate.SaveIfChanged(org); err != nil {
				t.Fatalf("changed save: %v", err)
			}
			want, err := baseline.Load()
			if err != nil {
				t.Fatal(err)
			}
			got, err := candidate.Load()
			if err != nil {
				t.Fatal(err)
			}
			if !got.PersistedFieldsIdentical(want) {
				t.Fatalf("changed save persisted %d records, full save persisted %d, or payloads differed",
					len(got.Objects["Account"].Records), len(want.Objects["Account"].Records))
			}
		})
	}
}

func BenchmarkSQLiteUnchangedSave(b *testing.B) {
	for _, mode := range []string{"baseline", "unchanged"} {
		b.Run(mode, func(b *testing.B) {
			store, err := OpenSQLite(filepath.Join(b.TempDir(), "org.db"))
			if err != nil {
				b.Fatal(err)
			}
			defer store.Close()
			org := benchmarkFixtureOrg()
			if err := ApplyFixture(&org, benchmarkFixture(5000)); err != nil {
				b.Fatal(err)
			}
			if err := store.Save(org); err != nil {
				b.Fatal(err)
			}
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				if mode == "baseline" {
					err = store.Save(org)
				} else {
					err = store.SaveIfChanged(org)
				}
				if err != nil {
					b.Fatal(fmt.Errorf("save: %w", err))
				}
			}
		})
	}
}

func TestSQLiteSaveIfChangedConcurrentWriters(t *testing.T) {
	path := filepath.Join(t.TempDir(), "org.db")
	a, err := OpenSQLite(path)
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	org := benchmarkFixtureOrg()
	if err := ApplyFixture(&org, benchmarkFixture(3)); err != nil {
		t.Fatal(err)
	}
	if err := a.Save(org); err != nil {
		t.Fatal(err)
	}
	b, err := OpenSQLite(path)
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	first, second := org.Clone(), org.Clone()
	first.IDSequences["Account"] = 100
	second.IDSequences["Account"] = 200
	start := make(chan struct{})
	errs := make(chan error, 2)
	var wg sync.WaitGroup
	for i, store := range []*SQLiteStore{a, b} {
		state := first
		if i == 1 {
			state = second
		}
		wg.Add(1)
		go func() { defer wg.Done(); <-start; errs <- store.SaveIfChanged(state) }()
	}
	close(start)
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatal(err)
		}
	}
	loaded, err := a.Load()
	if err != nil {
		t.Fatal(err)
	}
	if got := loaded.IDSequences["Account"]; got != 100 && got != 200 {
		t.Fatalf("sequence = %d", got)
	}
	if len(loaded.Objects["Account"].Records) != 3 {
		t.Fatal("partial write")
	}
}

func TestSQLiteSaveIfChangedMatchesSave(t *testing.T) {
	for name, mutate := range map[string]func(*OrgState){
		"metadata":   func(o *OrgState) { o.Metadata.DataCategoryGroups = []DataCategoryGroup{{Name: "Changed"}} },
		"sequence":   func(o *OrgState) { o.IDSequences["Account"]++ },
		"definition": func(o *OrgState) { x := o.Objects["Account"]; x.Definition.Label = "Changed"; o.Objects["Account"] = x },
		"record": func(o *OrgState) {
			x := o.Objects["Account"]
			for id := range x.Records {
				delete(x.Records, id)
				break
			}
			o.Objects["Account"] = x
		},
	} {
		t.Run(name, func(t *testing.T) {
			a, err := OpenSQLite(filepath.Join(t.TempDir(), "a.db"))
			if err != nil {
				t.Fatal(err)
			}
			defer a.Close()
			b, err := OpenSQLite(filepath.Join(t.TempDir(), "b.db"))
			if err != nil {
				t.Fatal(err)
			}
			defer b.Close()
			org := benchmarkFixtureOrg()
			if err := ApplyFixture(&org, benchmarkFixture(3)); err != nil {
				t.Fatal(err)
			}
			if err := a.Save(org); err != nil {
				t.Fatal(err)
			}
			if err := b.Save(org); err != nil {
				t.Fatal(err)
			}
			mutate(&org)
			if err := a.SaveIfChanged(org); err != nil {
				t.Fatal(err)
			}
			if err := b.Save(org); err != nil {
				t.Fatal(err)
			}
			dump := func(s *SQLiteStore) []string {
				t.Helper()
				var result []string
				for _, q := range []string{`select key || ':' || quote(value) from org_meta order by key`, `select name || ':' || quote(definition_json) from object_definitions order by name`, `select object_name || ':' || id || ':' || quote(record_json) from records order by object_name, id`, `select object_name || ':' || sequence from id_sequences order by object_name`} {
					rows, err := s.db.Query(q)
					if err != nil {
						t.Fatal(err)
					}
					for rows.Next() {
						var row string
						if err := rows.Scan(&row); err != nil {
							t.Fatal(err)
						}
						result = append(result, row)
					}
					if err := rows.Err(); err != nil {
						t.Fatal(err)
					}
					rows.Close()
				}
				return result
			}
			if !reflect.DeepEqual(dump(a), dump(b)) {
				t.Fatal("persistent rows differ from Save")
			}
		})
	}
}

func TestSQLiteSaveIfChangedReadOnlyDatabase(t *testing.T) {
	path := filepath.Join(t.TempDir(), "org.db")
	store, err := OpenSQLite(path)
	if err != nil {
		t.Fatal(err)
	}
	org := benchmarkFixtureOrg()
	if err := ApplyFixture(&org, benchmarkFixture(3)); err != nil {
		t.Fatal(err)
	}
	if err := store.Save(org); err != nil {
		t.Fatal(err)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	readonly, err := OpenSQLite("file:" + filepath.ToSlash(path) + "?mode=ro")
	if err != nil {
		t.Fatal(err)
	}
	defer readonly.Close()
	if err := readonly.SaveIfChanged(org); err != nil {
		t.Fatalf("unchanged read-only save: %v", err)
	}
	org.IDSequences["Account"]++
	if err := readonly.SaveIfChanged(org); err == nil {
		t.Fatal("changed read-only save succeeded")
	}
}

func TestSQLiteSaveIfChangedUTF16ReadOnly(t *testing.T) {
	for _, encoding := range []string{"UTF-16le", "UTF-16be"} {
		t.Run(encoding, func(t *testing.T) {
			path := "file:" + filepath.ToSlash(filepath.Join(t.TempDir(), "org.db"))
			store, err := OpenSQLite(path + "?_pragma=encoding('" + encoding + "')")
			if err != nil {
				t.Fatal(err)
			}
			defer store.Close()

			// These names and IDs can sort differently in UTF-8 and UTF-16.
			org := NewOrgState()
			for _, name := range []string{"A", "Ā", "\ue000", "\U00010000"} {
				object := ObjectState{Definition: ObjectDefinition{APIName: name}}
				for _, key := range []ID{"A", "Ā", "\ue000", "\U00010000"} {
					object.PutRecord(key, Record{ID: key, Object: name})
				}
				org.Objects[name] = object
			}
			if err := store.Save(org); err != nil {
				t.Fatal(err)
			}
			if err := store.Close(); err != nil {
				t.Fatal(err)
			}
			readonly, err := OpenSQLite(path + "?mode=ro")
			if err != nil {
				t.Fatal(err)
			}
			defer readonly.Close()
			if err := readonly.SaveIfChanged(org); err != nil {
				t.Fatalf("unchanged UTF-16 read-only save: %v", err)
			}
		})
	}
}

func TestSQLiteSaveIfChangedUTF16HeapLimit(t *testing.T) {
	const child = "GLADE_TEST_SQLITE_HEAP_LIMIT"
	// SQLite's memory accounting and heap limit are process-wide.
	if os.Getenv(child) == "" {
		executable, err := os.Executable()
		if err != nil {
			t.Fatal(err)
		}
		cmd := exec.CommandContext(t.Context(), executable, "-test.run=^"+t.Name()+"$")
		cmd.Env = append(os.Environ(), child+"=1")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("heap limit subprocess: %v\n%s", err, out)
		}
		return
	}

	tls := libc.NewTLS()
	defer tls.Close()
	args := tls.Alloc(8)
	rc := sqlite3.Xsqlite3_config(tls, sqlite3.SQLITE_CONFIG_MEMSTATUS, libc.VaList(args, int32(1)))
	tls.Free(8)
	if rc != sqlite3.SQLITE_OK {
		t.Fatalf("enable SQLite memory accounting: %d", rc)
	}

	path := "file:" + filepath.ToSlash(filepath.Join(t.TempDir(), "org.db"))
	writer, err := OpenSQLite(path + "?_pragma=encoding('UTF-16le')")
	if err != nil {
		t.Fatal(err)
	}
	defer writer.Close()
	org := benchmarkFixtureOrg()
	account := org.Objects["Account"]
	payload := StringValue(strings.Repeat("a", 16*1024))
	for i := range 768 {
		id := ID(fmt.Sprintf("001%015d", i))
		account.PutRecord(id, Record{ID: id, Object: "Account", Fields: map[string]Value{"Name": payload}})
	}
	if err := writer.Save(org); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}

	reader, err := OpenSQLite(path + "?mode=ro&_pragma=cache_size(-512)&_pragma=temp_store(memory)")
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	sqlite3.Xsqlite3_hard_heap_limit64(tls, 8*1024*1024)
	if err := reader.SaveIfChanged(org); err != nil {
		t.Fatalf("unchanged UTF-16 read-only save under an 8 MiB SQLite heap limit: %v", err)
	}
}

// commitHookConnector runs a test hook at the transaction commit boundary.
type commitHookConnector struct {
	driver  driver.Driver
	name    string
	hook    func() error
	prepare func(string)

	afterCommit bool
}

func (c *commitHookConnector) Connect(context.Context) (driver.Conn, error) {
	conn, err := c.driver.Open(c.name)
	if err != nil {
		return nil, err
	}
	return &commitHookConn{Conn: conn, hook: c.hook, prepare: c.prepare, afterCommit: c.afterCommit}, nil
}
func (c *commitHookConnector) Driver() driver.Driver { return c.driver }

type commitHookConn struct {
	driver.Conn
	hook    func() error
	prepare func(string)

	afterCommit bool
}

func (c *commitHookConn) Prepare(query string) (driver.Stmt, error) {
	if c.prepare != nil {
		c.prepare(query)
	}
	return c.Conn.Prepare(query)
}

func (c *commitHookConn) BeginTx(ctx context.Context, opts driver.TxOptions) (driver.Tx, error) {
	tx, err := c.Conn.(driver.ConnBeginTx).BeginTx(ctx, opts)
	if err != nil {
		return nil, err
	}
	return &commitHookTx{Tx: tx, hook: c.hook, afterCommit: c.afterCommit}, nil
}

type commitHookTx struct {
	driver.Tx
	hook func() error

	afterCommit bool
}

func (tx *commitHookTx) Commit() error {
	if tx.afterCommit {
		if err := tx.Tx.Commit(); err != nil {
			return err
		}
		return tx.hook()
	}
	if err := tx.hook(); err != nil {
		_ = tx.Tx.Rollback()
		return err
	}
	return tx.Tx.Commit()
}

func TestSQLiteSaveDeltaLostCommitAcknowledgement(t *testing.T) {
	withName := func(org OrgState, row int, name string) OrgState {
		org = org.Clone()
		record := sqliteBenchmarkRecord(row)
		record.Fields["Name"] = StringValue(name)
		account := org.Objects["Account"]
		account.PutRecord(record.ID, record)
		org.Objects["Account"] = account
		return org
	}
	before := sqliteBenchmarkOrg(3)
	after := withName(before, 1, "Callback")
	peer := withName(before, 2, "Peer")
	for _, committed := range []bool{true, false} {
		t.Run(fmt.Sprintf("committed=%t", committed), func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "org.db")
			writer := openSQLiteSaveTest(t, path)
			// The delta starts from before the peer's independent edit.
			if err := writer.Save(peer); err != nil {
				t.Fatal(err)
			}
			store := &SQLiteStore{db: sql.OpenDB(&commitHookConnector{
				driver: &sqlite.Driver{}, name: path, afterCommit: committed,
				hook: func() error { return fmt.Errorf("commit acknowledgement lost") },
			})}
			defer store.Close()
			if err := store.SaveDelta(before, after); (err == nil) != committed ||
				!committed && err.Error() != "commit acknowledgement lost" {
				t.Errorf("SaveDelta error = %v, committed = %t", err, committed)
			}
			want := peer
			if committed {
				want = withName(peer, 1, "Callback")
			}
			assertSQLiteSavedRecords(t, writer, want, 0)
		})
	}
}

func TestSQLiteSaveIfChangedConcurrentCommit(t *testing.T) {
	path := filepath.Join(t.TempDir(), "org.db")
	writer, err := OpenSQLite(path)
	if err != nil {
		t.Fatal(err)
	}
	defer writer.Close()
	if _, err := writer.db.Exec(`pragma journal_mode=WAL`); err != nil {
		t.Fatal(err)
	}
	org := benchmarkFixtureOrg()
	if err := ApplyFixture(&org, benchmarkFixture(3)); err != nil {
		t.Fatal(err)
	}
	if err := writer.Save(org); err != nil {
		t.Fatal(err)
	}
	newer := org.Clone()
	newer.IDSequences["Account"]++
	called := false
	var expected OrgState
	reader := &SQLiteStore{db: sql.OpenDB(&commitHookConnector{
		driver: &sqlite.Driver{}, name: path,
		hook: func() error {
			called = true
			done := make(chan error, 1)
			go func() {
				if err := writer.Save(newer); err != nil {
					done <- err
					return
				}
				expected, err = writer.Load()
				done <- err
			}()
			return <-done
		},
	})}
	defer reader.Close()
	if err := reader.SaveIfChanged(org); err != nil {
		t.Fatalf("unchanged save during writer commit: %v", err)
	}
	if !called {
		t.Fatal("read transaction did not reach commit")
	}
	loaded, err := writer.Load()
	if err != nil {
		t.Fatal(err)
	}
	if !loaded.PersistedFieldsIdentical(expected) || loaded.IDSequences["Account"] != newer.IDSequences["Account"] {
		t.Fatal("unchanged save replaced the concurrent writer's state")
	}
}
