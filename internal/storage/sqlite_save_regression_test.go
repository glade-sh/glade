package storage

import (
	"database/sql"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
)

func TestSQLiteSaveDeltaPreservesPeerOfDeleteTrigger(t *testing.T) {
	path := filepath.Join(t.TempDir(), "org.db")
	store := openSQLiteSaveTest(t, path)
	before := sqliteBenchmarkOrg(2)
	if err := store.Save(before); err != nil {
		t.Fatal(err)
	}

	changed, peer := sqliteBenchmarkRecord(1), sqliteBenchmarkRecord(2)
	writer, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer writer.Close()
	// SaveDelta must merge the peer committed outside its caller's snapshot.
	raw, err := json.Marshal(peer)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := writer.Exec(`insert into records values ('Account', ?, ?)`, peer.ID, raw); err != nil {
		t.Fatal(err)
	}
	execSQLiteSaveTest(t, store, `create trigger delete_peer after delete on records
		when old.id = '001000000000001'
		begin delete from records where object_name = old.object_name and id = '001000000000002'; end`)

	after := before.Clone()
	account := after.Objects["Account"]
	changed.Fields["Name"] = StringValue("Changed")
	account.PutRecord(changed.ID, changed)
	after.Objects["Account"] = account
	if err := store.SaveDelta(before, after); err != nil {
		t.Fatal(err)
	}
	reloaded, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	records := reloaded.Objects["Account"].Records
	if records[peer.ID].Fields["Name"].String != peer.Fields["Name"].String ||
		records[changed.ID].Fields["Name"].String != changed.Fields["Name"].String {
		t.Fatalf("changed record or concurrent peer missing after save: %v", records)
	}
}

func TestSQLiteSaveDeltaRewritesUntouchedRecordsWithDeleteEffects(t *testing.T) {
	const cascadeDDL = `create table delete_effects (
		object_name text, id text,
		foreign key (object_name, id) references RECORDS(object_name, id) on delete cascade
	);
	insert into delete_effects select object_name, id from records`
	const emptyRestrictDDL = `create table empty_restrict (
		name text references object_definitions(name) on delete restrict
	);`
	for _, tc := range []struct {
		name string
		ddl  string
		want int
	}{
		{
			name: "foreign key cascade",
			ddl:  cascadeDDL,
			want: 0,
		},
		{
			name: "foreign key cascade with shadowed pragma",
			ddl:  `create table pragma_foreign_key_list (unused); ` + cascadeDDL,
			want: 0,
		},
		{
			name: "foreign key cascade with empty restrict child",
			ddl:  emptyRestrictDDL + cascadeDDL,
			want: 0,
		},
		{
			name: "foreign key cascade with empty restrict child and shadowed pragma",
			ddl:  `create table pragma_foreign_key_list (unused); ` + cascadeDDL + `; ` + emptyRestrictDDL,
			want: 0,
		},
		{
			name: "delete trigger",
			ddl: `create table delete_effects (id text);
			create trigger audit_delete after delete on RECORDS
			begin insert into delete_effects values (old.id); end`,
			want: 1,
		},
		{
			name: "temporary delete trigger",
			ddl: `create table delete_effects (id text);
			create temp trigger audit_delete after delete on main.records
			begin insert into delete_effects values (old.id); end`,
			want: 1,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			store := openSQLiteSaveTest(t, "")
			org := sqliteBenchmarkOrg(1)
			if err := store.Save(org); err != nil {
				t.Fatal(err)
			}
			execSQLiteSaveTest(t, store, tc.ddl)
			before, err := store.LoadForSave()
			if err != nil {
				t.Fatal(err)
			}
			after := before
			after.APIVersion = "67.0"
			if err := store.SaveDelta(before, after); err != nil {
				t.Fatal(err)
			}
			reloaded, err := store.Load()
			if err != nil {
				t.Fatal(err)
			}
			wantRecord := sqliteBenchmarkRecord(0)
			gotRecords := reloaded.Objects["Account"].Records
			if reloaded.APIVersion != after.APIVersion || len(gotRecords) != 1 ||
				!sqliteValueEqual(gotRecords[wantRecord.ID], wantRecord) {
				t.Fatal("save failed to persist the metadata change and retain the untouched record")
			}
			var count int
			if err := store.db.QueryRow(`select count(*) from delete_effects`).Scan(&count); err != nil {
				t.Fatal(err)
			}
			if count != tc.want {
				t.Fatalf("delete effects table has %d rows, want %d", count, tc.want)
			}
		})
	}
}

func TestSQLiteSaveDeltaPreservesUntouchedRecords(t *testing.T) {
	const emptyMixedChildDDL = `create table children (
		object_name text, id text, name text,
		foreign key (object_name, id) references records(object_name, id) on delete restrict,
		foreign key (name) references object_definitions(name) on delete no action
	);`
	for _, tc := range []struct {
		name          string
		ddl           string
		checkChildren string
	}{
		{
			name: "shadowed foreign key pragma without foreign keys",
			ddl:  `create table pragma_foreign_key_list (unused)`,
		},
		{
			name: "default no action parent",
			ddl: `create table children (
				object_name text, id text,
				foreign key (object_name, id) references RECORDS(object_name, id)
			);
			insert into children select object_name, id from records;
			create table definition_children (name text references object_definitions on delete cascade);
			insert into definition_children select name from object_definitions`,
			checkChildren: `select (select count(*) from children) + (select count(*) from definition_children)`,
		},
		{
			name: "empty cascade child",
			ddl: `create table children (
				object_name text, id text,
				foreign key (object_name, id) references RECORDS(object_name, id) on delete cascade
			)`,
		},
		{
			name: "temporary cascade child",
			ddl: `create temp table children (
				object_name text, id text,
				foreign key (object_name, id) references RECORDS(object_name, id) on delete cascade
			)`,
		},
		{
			name: "restricted parent",
			ddl: `create table children (
				object_name text, id text,
				foreign key (object_name, id) references RECORDS(object_name, id) on delete restrict
			);
			insert into children select object_name, id from records`,
		},
		{
			name: "empty restrict child without other foreign keys",
			ddl: `create table children (
				object_name text, id text,
				foreign key (object_name, id) references RECORDS(object_name, id) on delete restrict
			)`,
		},
		{
			name: "empty restrict and no action child",
			ddl:  emptyMixedChildDDL,
		},
		{
			name: "empty restrict and no action child with shadowed pragma",
			ddl:  `create table pragma_foreign_key_list (unused); ` + emptyMixedChildDDL,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			store := openSQLiteSaveTest(t, "")
			if err := store.Save(sqliteBenchmarkOrg(1)); err != nil {
				t.Fatal(err)
			}
			execSQLiteSaveTest(t, store, `alter table records add column custom_note text;
				update records set custom_note = 'keep me'`)
			execSQLiteSaveTest(t, store, tc.ddl)

			before, err := store.LoadForSave()
			if err != nil {
				t.Fatal(err)
			}
			after := before
			after.APIVersion = "67.0"
			if err := store.SaveDelta(before, after); err != nil {
				t.Fatal(err)
			}
			var version string
			var note sql.NullString
			if err := store.db.QueryRow(`select value, custom_note from org_meta, records where key = 'apiVersion'`).Scan(&version, &note); err != nil {
				t.Fatal(err)
			}
			if version != after.APIVersion || !note.Valid || note.String != "keep me" {
				t.Fatalf("API version = %q, custom note = %#v, want %q and 'keep me'", version, note, after.APIVersion)
			}
			if tc.checkChildren != "" {
				var children int
				if err := store.db.QueryRow(tc.checkChildren).Scan(&children); err != nil {
					t.Fatal(err)
				}
				if children != 2 {
					t.Fatalf("children after save = %d, want 2", children)
				}
			}
		})
	}
}

// A rewrite needed for a populated CASCADE child must still keep the values
// of columns outside the save on untouched rows, as the delta does.
func TestSQLiteSaveDeltaCascadeRewriteKeepsUntouchedColumns(t *testing.T) {
	const cascadeDDL = `create table delete_effects (
		object_name text, id text,
		foreign key (object_name, id) references RECORDS(object_name, id) on delete cascade
	);
	insert into delete_effects select object_name, id from records`
	const emptyRestrictDDL = `create table empty_restrict (
		name text references object_definitions(name) on delete restrict
	);`
	for _, tc := range []struct{ name, ddl string }{
		{name: "foreign key cascade", ddl: cascadeDDL},
		{name: "foreign key cascade with empty restrict child", ddl: emptyRestrictDDL + cascadeDDL},
		{
			name: "foreign key cascade with empty restrict child and shadowed pragma",
			ddl:  `create table pragma_foreign_key_list (unused); create table pragma_table_info (unused); ` + cascadeDDL + `; ` + emptyRestrictDDL,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			store := openSQLiteSaveTest(t, "")
			if err := store.Save(sqliteBenchmarkOrg(2)); err != nil {
				t.Fatal(err)
			}
			execSQLiteSaveTest(t, store, `alter table records add column custom_note text;
				update records set custom_note = 'keep me';
				alter table object_definitions add column "definition ""note""" text;
				update object_definitions set "definition ""note""" = 'keep definition'`)
			execSQLiteSaveTest(t, store, tc.ddl)

			before, err := store.LoadForSave()
			if err != nil {
				t.Fatal(err)
			}
			after := before.Clone()
			after.APIVersion = "67.0"
			changed := sqliteBenchmarkRecord(1)
			changed.Fields["Name"] = StringValue("Changed")
			account := after.Objects["Account"]
			account.PutRecord(changed.ID, changed)
			after.Objects["Account"] = account
			if err := store.SaveDelta(before, after); err != nil {
				t.Fatal(err)
			}
			var effects int
			if err := store.db.QueryRow(`select count(*) from delete_effects`).Scan(&effects); err != nil {
				t.Fatal(err)
			}
			if effects != 0 {
				t.Fatalf("delete effects table has %d rows, want 0", effects)
			}
			notes := make(map[string]sql.NullString)
			rows, err := store.db.Query(`select id, custom_note from records`)
			if err != nil {
				t.Fatal(err)
			}
			defer rows.Close()
			for rows.Next() {
				var id string
				var note sql.NullString
				if err := rows.Scan(&id, &note); err != nil {
					t.Fatal(err)
				}
				notes[id] = note
			}
			if err := rows.Err(); err != nil {
				t.Fatal(err)
			}
			untouched := sqliteBenchmarkRecord(0).ID
			if note := notes[string(untouched)]; len(notes) != 2 || !note.Valid || note.String != "keep me" {
				t.Fatalf("custom notes = %v, want 'keep me' on untouched record %s", notes, untouched)
			}
			// The delta rewrites a changed record, dropping columns it does not own.
			if note := notes[string(changed.ID)]; note.Valid {
				t.Fatalf("changed record kept custom note %q", note.String)
			}
			var definitionNote sql.NullString
			if err := store.db.QueryRow(`select "definition ""note""" from object_definitions where name = 'Account'`).Scan(&definitionNote); err != nil {
				t.Fatal(err)
			}
			if !definitionNote.Valid || definitionNote.String != "keep definition" {
				t.Fatalf("definition note = %#v, want 'keep definition'", definitionNote)
			}
			var version string
			if err := store.db.QueryRow(`select value from org_meta where key = 'apiVersion'`).Scan(&version); err != nil {
				t.Fatal(err)
			}
			if version != after.APIVersion {
				t.Fatalf("API version = %q, want %q", version, after.APIVersion)
			}
		})
	}
}

func TestSQLiteSaveDeltaAdvancesSequenceWithBlobAlias(t *testing.T) {
	store := openSQLiteSaveTest(t, "?_pragma=reverse_unordered_selects(ON)")
	if err := store.Save(sqliteBenchmarkOrg(0)); err != nil {
		t.Fatal(err)
	}
	execSQLiteSaveTest(t, store, `insert into id_sequences values ('Account', 7), (cast('Account' as blob), 12)`)
	before, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	if got := before.IDSequences["Account"]; got != 7 {
		t.Fatalf("loaded sequence = %d, want 7", got)
	}
	after := before.Clone()
	after.IDSequences["Account"] = 8
	if err := store.SaveDelta(before, after); err != nil {
		t.Fatal(err)
	}
	reloaded, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	if got := reloaded.IDSequences["Account"]; got != 8 {
		t.Fatalf("reloaded sequence = %d, want 8", got)
	}
}

func TestSQLiteSaveInsertTriggerSeesSingleRowChanges(t *testing.T) {
	store := openSQLiteSaveTest(t, "")
	execSQLiteSaveTest(t, store, `create trigger require_single_change before insert on records
		when changes() <> 1
		begin select raise(abort, 'preceding insert must affect one row'); end`)
	org := sqliteBenchmarkOrg(129)
	if err := store.Save(org); err != nil {
		t.Fatal(err)
	}
	reloaded, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	if got := len(reloaded.Objects["Account"].Records); got != 129 {
		t.Fatalf("saved %d records, want 129", got)
	}
}

func TestSQLiteSaveDeltaRejectsAdoptingOrphan(t *testing.T) {
	for _, key := range []string{"'Contact'", "cast('Contact' as blob)"} {
		t.Run(key, func(t *testing.T) {
			store := openSQLiteSaveTest(t, "")
			before := sqliteBenchmarkOrg(0)
			if err := store.Save(before); err != nil {
				t.Fatal(err)
			}
			execSQLiteSaveTest(t, store, `insert into records values (`+key+`, '003000000000001', '{}')`)
			after := before.Clone()
			after.Objects["Contact"] = ObjectState{Definition: ObjectDefinition{APIName: "Contact"}}
			err := store.SaveDelta(before, after)
			if err == nil || !strings.Contains(err.Error(), "orphan record row for undefined object Contact/003000000000001") {
				t.Fatalf("save error = %v, want orphan record error", err)
			}
			var count int
			if err := store.db.QueryRow(`select count(*) from object_definitions where name = 'Contact'`).Scan(&count); err != nil {
				t.Fatal(err)
			}
			if count != 0 {
				t.Fatal("save committed a definition for the orphan")
			}
		})
	}
}

func TestSQLiteSaveIfChangedWithPragmaNamedTables(t *testing.T) {
	store := openSQLiteSaveTest(t, "")
	org := sqliteBenchmarkOrg(2)
	if err := store.Save(org); err != nil {
		t.Fatal(err)
	}
	execSQLiteSaveTest(t, store, `create table pragma_data_version (x text); create table pragma_schema_version (x text)`)
	if err := store.SaveIfChanged(org); err != nil {
		t.Fatal(err)
	}
}

func TestSQLiteLoadForSaveWithImmediateTransactionMode(t *testing.T) {
	path := filepath.Join(t.TempDir(), "org.db")
	store := openSQLiteSaveTest(t, path+"?_txlock=immediate&_pragma=busy_timeout(0)")
	org := sqliteBenchmarkOrg(2)
	org.APIVersion = "67.0"
	if err := store.Save(org); err != nil {
		t.Fatal(err)
	}
	writer, err := sql.Open("sqlite", path+"?_txlock=immediate")
	if err != nil {
		t.Fatal(err)
	}
	defer writer.Close()
	tx, err := writer.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`update org_meta set value = '62.0' where key = 'apiVersion'`); err != nil {
		t.Fatal(err)
	}
	reloaded, err := store.LoadForSave()
	if err != nil {
		t.Fatal(err)
	}
	if reloaded.APIVersion != org.APIVersion || len(reloaded.Objects["Account"].Records) != 2 {
		t.Fatal("initial load did not see the committed snapshot")
	}
}

func TestSQLiteLoadForSaveRestoresQueryOnly(t *testing.T) {
	store := openSQLiteSaveTest(t, "")
	org := sqliteBenchmarkOrg(1)
	if err := store.Save(org); err != nil {
		t.Fatal(err)
	}
	// The view reads query_only on the same connection while the load is
	// running and makes any unguarded read fail record decoding.
	execSQLiteSaveTest(t, store, `create temp view records as
		select object_name, id,
			case when (select query_only from pragma_query_only) then record_json else 'invalid JSON' end as record_json
		from main.records`)
	if _, err := store.LoadForSave(); err != nil {
		t.Fatalf("load with query_only observer: %v", err)
	}
	execSQLiteSaveTest(t, store, `drop view temp.records`)

	execSQLiteSaveTest(t, store, `update records set record_json = 'invalid JSON'`)
	if _, err := store.LoadForSave(); err == nil || !strings.Contains(err.Error(), "decode record") {
		t.Fatalf("load error = %v, want invalid record JSON error", err)
	}
	if err := store.Save(org); err != nil {
		t.Fatalf("save after failed load: %v", err)
	}

	execSQLiteSaveTest(t, store, `pragma query_only = on`)
	if _, err := store.LoadForSave(); err != nil {
		t.Fatal(err)
	}
	var queryOnly bool
	if err := store.db.QueryRow(`pragma query_only`).Scan(&queryOnly); err != nil {
		t.Fatal(err)
	}
	if !queryOnly {
		t.Fatal("load cleared the existing query_only setting")
	}
}

func openSQLiteSaveTest(t *testing.T, dsn string) *SQLiteStore {
	t.Helper()
	if dsn == "" || strings.HasPrefix(dsn, "?") {
		dsn = filepath.Join(t.TempDir(), "org.db") + dsn
	}
	store, err := OpenSQLite(dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	return store
}

func execSQLiteSaveTest(t *testing.T, store *SQLiteStore, query string) {
	t.Helper()
	if _, err := store.db.Exec(query); err != nil {
		t.Fatal(err)
	}
}

func TestSQLiteSaveDeltaLogicalIDCollision(t *testing.T) {
	const short = "00100000000abCD"
	long := ID18(short)
	for _, merged := range []bool{false, true} {
		for _, tc := range []struct {
			name, peerID, insertedID string
			conflict                 bool
		}{
			{"peer long", long, short, true},
			{"peer short", short, long, true},
			{"different case", long, strings.ToUpper(short), false},
			{"different suffix", short, short + "AAA", false},
		} {
			name := tc.name
			if merged {
				name += " with trigger"
			}
			t.Run(name, func(t *testing.T) {
				path := filepath.Join(t.TempDir(), "org.db")
				store := openSQLiteSaveTest(t, path)
				before := sqliteBenchmarkOrg(0)
				if err := store.Save(before); err != nil {
					t.Fatal(err)
				}
				peer := openSQLiteSaveTest(t, path)
				withRow := func(id, value string) OrgState {
					org := before.Clone()
					account := org.Objects["Account"]
					record := Record{ID: ID(id), Object: "Account", Fields: map[string]Value{"Name": StringValue(value)}}
					account.PutRecord(record.ID, record)
					org.Objects["Account"] = account
					return org
				}
				if err := peer.SaveDelta(before, withRow(tc.peerID, "peer")); err != nil {
					t.Fatal(err)
				}
				if merged {
					execSQLiteSaveTest(t, store, "create trigger observe_save after insert on records begin select 1; end")
				}
				after := withRow(tc.insertedID, "new")
				after.APIVersion = "67.0"
				err := store.SaveDelta(before, after)
				if tc.conflict && (err == nil || !strings.Contains(err.Error(), "concurrent SQLite write")) {
					t.Fatalf("expected record conflict, got %v", err)
				}
				if !tc.conflict && err != nil {
					t.Fatal(err)
				}
				got, err := peer.Load()
				if err != nil {
					t.Fatal(err)
				}
				rows := got.Objects["Account"].Records
				if rows[ID(tc.peerID)].Fields["Name"].String != "peer" {
					t.Fatal("peer row changed")
				}
				if tc.conflict {
					if len(rows) != 1 || got.APIVersion != before.APIVersion {
						t.Fatal("rejected delta changed database")
					}
				} else if len(rows) != 2 || rows[ID(tc.insertedID)].Fields["Name"].String != "new" {
					t.Fatal("distinct row missing")
				}
			})
		}
	}
}
