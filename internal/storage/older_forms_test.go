package storage

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// testdata/older_forms holds the tables that v0.5.4 and a 0.5.5 candidate wrote
// for requests with every form of number, date, checkbox and Id.
var olderForms = []string{"v0.5.4", "v0.5.5-candidate"}

func olderDatabase(t *testing.T, version string, statements ...string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "old.sqlite")
	store, err := OpenSQLite(path)
	if err != nil {
		t.Fatal(err)
	}
	store.Close()
	script, err := os.ReadFile("testdata/older_forms/" + version + ".sql")
	if err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	for _, statement := range append([]string{"delete from org_meta", string(script)}, statements...) {
		if _, err := db.Exec(statement); err != nil {
			t.Fatalf("%v in %.80s", err, statement)
		}
	}
	return path
}

// settleOlderDatabase writes the metadata and definitions as this version does.
// The script leaves some out, and only the records are to differ from a save.
func settleOlderDatabase(t *testing.T, path string) {
	t.Helper()
	org, err := LoadSQLite(path)
	if err != nil {
		t.Fatal(err)
	}
	meta := map[string]string{}
	if err := applySQLiteOrgMetadata(meta, org, org.DomainURL); err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	write := func(statement string, args ...any) {
		t.Helper()
		if _, err := db.Exec(statement, args...); err != nil {
			t.Fatal(err)
		}
	}
	write("delete from org_meta")
	for key, value := range meta {
		if value != "" {
			write("insert into org_meta(key, value) values(?, ?)", key, value)
		}
	}
	write("delete from id_sequences")
	for name, sequence := range org.IDSequences {
		write("insert into id_sequences(object_name, sequence) values(?, ?)", name, sequence)
	}
	write("delete from object_definitions")
	for name, object := range org.Objects {
		definition, err := json.Marshal(object.Definition)
		if err != nil {
			t.Fatal(err)
		}
		write("insert into object_definitions(name, definition_json) values(?, ?)", name, definition)
	}
}

func rawRows(t *testing.T, path string) map[string]string {
	t.Helper()
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	rows, err := db.Query("select object_name || '/' || id, cast(record_json as text) from records")
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	out := map[string]string{}
	for rows.Next() {
		var key, row string
		if err := rows.Scan(&key, &row); err != nil {
			t.Fatal(err)
		}
		out[key] = row
	}
	return out
}

func openOlder(t *testing.T, path string) (*SQLiteStore, OrgState) {
	t.Helper()
	store, err := OpenSQLite(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	org, _, _, err := store.LoadWithProjectBinding()
	if err != nil {
		t.Fatal(err)
	}
	return store, org
}

func itemNamed(t *testing.T, org OrgState, name string) ID {
	t.Helper()
	for id, record := range org.Objects["Item__c"].Records {
		if record.Fields["Name"].String == name {
			return id
		}
	}
	t.Fatalf("no item %q", name)
	return ""
}

// withItem returns org with one changed field, as a request's private copy.
func withItem(org OrgState, id ID, field string, value Value) OrgState {
	next := org.Clone()
	object := next.Objects["Item__c"]
	record := object.Records[id].Clone()
	record.Fields[field] = value
	object.PutRecord(id, record)
	next.Objects["Item__c"] = object
	return next
}

func TestOlderFormsLoad(t *testing.T) {
	for _, version := range olderForms {
		t.Run(version, func(t *testing.T) {
			path := olderDatabase(t, version)
			settleOlderDatabase(t, path)
			before := rawRows(t, path)
			store, org := openOlder(t, path)
			count := 0
			for name, object := range org.Objects {
				count += len(object.Records)
				for id, record := range object.Records {
					if _, changed := RecordForm(object.Definition, record); changed != nil {
						t.Errorf("%s/%s still has an older form in %v", name, id, changed)
					}
				}
			}
			if count != len(before) {
				t.Errorf("loaded %d of %d records", count, len(before))
			}
			fields := func(name string) map[string]Value {
				return org.Objects["Item__c"].Records[itemNamed(t, org, name)].Fields
			}
			for _, want := range []struct {
				item, field string
				value       Value
			}{
				{"json 7", "Num__c", DecimalValue("7")}, {"json 7", "Key__c", StringValue("7")}, {"json 7", "Cur__c", DecimalValue("7")}, {"json 7", "Box__c", BooleanValue(true)},
				{"json 7", "Day__c", DateValue("2026-12-28")}, {"json 7", "At__c", DateTimeValue("2026-12-28T10:11:12Z")}, {"text 8", "Num__c", DecimalValue("8")},
				{"text 8", "Box__c", BooleanValue(true)}, {"text 8", "At__c", DateTimeValue("2026-12-28T10:11:12Z")}, {"text 8", "Day__c", StringValue("")},
				{"empty", "Num__c", StringValue("")}, {"no number", "Num__c", StringValue("abc")}, {"lookup", "Up__c", IDValue(itemNamed(t, org, "json 7"))},
			} {
				if got := fields(want.item)[want.field]; !sqliteScalarValuesEqual(got, want.value) {
					t.Errorf("%s %s = %+v, want %+v", want.item, want.field, got, want.value)
				}
			}
			// A save without a change writes nothing, by either way.
			if err := store.SaveIfChanged(org); err != nil {
				t.Fatal(err)
			}
			if err := store.SaveDelta(org, org.Clone()); err != nil {
				t.Fatal(err)
			}
			if !maps.Equal(before, rawRows(t, path)) {
				t.Error("an unchanged save rewrote the records")
			}
			loaded, err := store.LoadForSave()
			if err != nil {
				t.Fatal(err)
			}
			if err := store.SaveIfChanged(loaded); err != nil || !maps.Equal(before, rawRows(t, path)) {
				t.Errorf("an unchanged save after LoadForSave rewrote the records: %v", err)
			}
			// A full save keeps every record in the new form.
			if err := store.Save(org); err != nil {
				t.Fatal(err)
			}
			again, err := store.Load()
			if err != nil {
				t.Fatal(err)
			}
			for name, object := range org.Objects {
				if !object.sqliteRecordsEqual(again.Objects[name]) {
					t.Errorf("%s differs after a full save", name)
				}
			}
		})
	}
}

// Two processes have the database open and save different records.
func TestOlderFormsTwoProcesses(t *testing.T) {
	const trigger = `create trigger seen after insert on records begin select 1; end`
	for _, version := range olderForms {
		for _, merged := range []bool{false, true} {
			name := version
			var statements []string
			if merged {
				// A trigger makes each save write the merged snapshot.
				name, statements = version+"/merged", []string{trigger}
			}
			t.Run(name, func(t *testing.T) {
				path := olderDatabase(t, version, statements...)
				count := len(rawRows(t, path))
				first, one := openOlder(t, path)
				second, two := openOlder(t, path)
				seven, eight, fraction := itemNamed(t, one, "json 7"), itemNamed(t, one, "text 8"), itemNamed(t, one, "json 9.5")

				next := withItem(one, seven, "Name", StringValue("first"))
				if err := first.SaveDelta(one, next); err != nil {
					t.Fatalf("first process: %v", err)
				}
				one = next
				next = withItem(two, eight, "Num__c", DecimalValue("80"))
				if err := second.SaveDelta(two, next); err != nil {
					t.Fatalf("second process, another record: %v", err)
				}
				// Its view of the first record is old, and that is a real conflict.
				if err := second.SaveDelta(two, withItem(two, seven, "Name", StringValue("second"))); !errors.Is(err, ErrSQLiteWriteConflict) {
					t.Errorf("same record in both processes: %v", err)
				}
				two = next

				// An older process writes a record again in its own form.
				older := func(statement string, args ...any) {
					t.Helper()
					db, err := sql.Open("sqlite", path)
					if err != nil {
						t.Fatal(err)
					}
					defer db.Close()
					if result, err := db.Exec(statement, args...); err != nil {
						t.Fatal(err)
					} else if n, _ := result.RowsAffected(); n != 1 {
						t.Fatalf("changed %d rows", n)
					}
				}
				seventh := itemNamed(t, one, "bulk 7")
				older(`update records set record_json = cast(replace(cast(record_json as text), '{"kind":"decimal","decimal":"7"}', '{"kind":"integer","integer":7}') as blob) where id = ?`, string(seventh))
				if err := first.SaveDelta(one, withItem(one, seventh, "Name", StringValue("same value"))); err != nil {
					t.Errorf("the other process changed only the form: %v", err)
				}
				older(`update records set record_json = cast(replace(cast(record_json as text), '"decimal":"9.5"', '"decimal":"9.6"') as blob) where id = ?`, string(fraction))
				if err := first.SaveDelta(one, withItem(one, fraction, "Name", StringValue("lost"))); !errors.Is(err, ErrSQLiteWriteConflict) {
					t.Errorf("the other process changed the value: %v", err)
				}

				// A deleted and a new record.
				gone := two.Clone()
				object := gone.Objects["Item__c"]
				object.DeleteRecord(itemNamed(t, two, "no number"))
				object.PutRecord("a00100000000999", Record{ID: "a00100000000999", Object: "Item__c", Fields: map[string]Value{"Name": StringValue("new")}})
				gone.Objects["Item__c"] = object
				if err := second.SaveDelta(two, gone); err != nil {
					t.Errorf("delete and insert: %v", err)
				}
				if got := len(rawRows(t, path)); got != count {
					t.Errorf("%d records, want %d", got, count)
				}
				_, end := openOlder(t, path)
				for name, want := range map[string]string{"first": "7", "text 8": "80", "same value": "7", "json 9.5": "9.6", "bulk 9.50": "9.50"} {
					if got := end.Objects["Item__c"].Records[itemNamed(t, end, name)].Fields["Num__c"].Decimal; got != want {
						t.Errorf("%s has the number %q, want %q", name, got, want)
					}
				}
			})
		}
	}
}

// Records of an older version can share a unique value. All stay, and one
// warning names them.
func TestOlderFormsSharedUniqueValue(t *testing.T) {
	for _, version := range olderForms {
		t.Run(version, func(t *testing.T) {
			sharedUniqueValues.Clear()
			var output bytes.Buffer
			log.SetOutput(&output)
			defer log.SetOutput(os.Stderr)
			path := olderDatabase(t, version)
			store, org := openOlder(t, path)
			shared := []string{string(itemNamed(t, org, "json 7")), string(itemNamed(t, org, "bulk 7"))}
			slices.Sort(shared)
			text := output.String()
			if strings.Count(text, "\n") != 2 || !strings.Contains(text, "2 Item__c records have the same value 7 in the unique field Num__c: "+strings.Join(shared, ", ")) || !strings.Contains(text, "value 9.5") {
				t.Errorf("warnings: %s", text)
			}
			output.Reset()
			if _, err := store.Load(); err != nil || output.Len() != 0 {
				t.Errorf("second load: %v %s", err, output.String())
			}
			if len(org.Objects["Item__c"].Records)+len(org.Objects["Line__c"].Records) != len(rawRows(t, path)) {
				t.Error("a record is missing")
			}
		})
	}
}
