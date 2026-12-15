package storage

import (
	"database/sql"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"modernc.org/sqlite"
)

func TestSQLiteRecordDigestCoversPersistedFields(t *testing.T) {
	checkSQLiteDigestFields(t, Record{}, func(record Record) Record { return record })
	checkSQLiteDigestFields(t, Value{}, func(value Value) Record {
		return Record{Fields: map[string]Value{"Field": value}}
	})
	checkSQLiteDigestFields(t, SystemFields{}, func(system SystemFields) Record {
		return Record{System: system}
	})
	checkSQLiteDigestFields(t, ClearedReference{}, func(reference ClearedReference) Record {
		return Record{ClearedReferences: map[string]ClearedReference{"Field": reference}}
	})
	checkSQLiteDigestFields(t, FeedItemBodySegment{}, func(segment FeedItemBodySegment) Record {
		return Record{FeedItemBodySegments: []FeedItemBodySegment{segment}}
	})
}

func TestSQLiteRecordDigestPreservesFeedItemBodySegmentOrder(t *testing.T) {
	record := Record{FeedItemBodySegments: []FeedItemBodySegment{
		{Text: "Hello "},
		{UserID: "005000000000001AAA"},
	}}
	hasher := sqliteRecordHasher{seed: sqliteRecordDigestSeeds[0]}
	before := hasher.record(record, 0)
	record.FeedItemBodySegments[0], record.FeedItemBodySegments[1] = record.FeedItemBodySegments[1], record.FeedItemBodySegments[0]
	if hasher.record(record, 0) == before {
		t.Fatal("reordering body segments did not invalidate the digest")
	}
}

func checkSQLiteDigestFields[V any](t *testing.T, original V, record func(V) Record) {
	t.Helper()
	valueType := reflect.TypeFor[V]()
	hasher := sqliteRecordHasher{seed: sqliteRecordDigestSeeds[0]}
	want := hasher.record(record(original), 0)
	for field := range valueType.Fields() {
		if !field.IsExported() || field.Tag.Get("json") == "-" {
			continue
		}
		t.Run(valueType.Name()+"/"+field.Name, func(t *testing.T) {
			var changed V
			value := reflect.ValueOf(&changed).Elem().FieldByIndex(field.Index)
			switch value.Kind() {
			case reflect.Map:
				value.Set(reflect.MakeMap(value.Type()))
				key := reflect.ValueOf("example").Convert(value.Type().Key())
				value.SetMapIndex(key, reflect.Zero(value.Type().Elem()))
			case reflect.Slice:
				value.Set(reflect.MakeSlice(value.Type(), 1, 1))
			default:
				setFingerprintTestValue(t, value)
			}
			if got := hasher.record(record(changed), 0); got == want {
				t.Fatal("persisted change did not invalidate the digest")
			}
		})
	}
}

func TestSQLiteSaveIfChangedDigestSkipsRecordScan(t *testing.T) {
	path := filepath.Join(t.TempDir(), "org.db")
	writer, err := OpenSQLite(path)
	if err != nil {
		t.Fatal(err)
	}
	defer writer.Close()
	org := sqliteBenchmarkOrg(2)
	if err := writer.Save(org); err != nil {
		t.Fatal(err)
	}
	recordScans := 0
	reader := &SQLiteStore{db: sql.OpenDB(&commitHookConnector{
		driver: &sqlite.Driver{},
		name:   path,
		hook:   func() error { return nil },
		prepare: func(query string) {
			if strings.Contains(query, "select object_name, id, record_json from records") {
				recordScans++
			}
		},
	})}
	defer reader.Close()
	if _, err := reader.LoadForSave(); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err := reader.SaveIfChanged(org); err != nil {
			t.Fatal(err)
		}
	}
	if recordScans != 1 {
		t.Fatalf("load and two unchanged saves scanned records %d times, want 1", recordScans)
	}
	newer := org.Clone()
	account := newer.Objects["Account"]
	record := sqliteBenchmarkRecord(1)
	record.Fields["Name"] = StringValue("Other writer")
	account.PutRecord(record.ID, record)
	newer.Objects["Account"] = account
	if err := writer.Save(newer); err != nil {
		t.Fatal(err)
	}
	if err := reader.SaveIfChanged(org); err != nil {
		t.Fatal(err)
	}
	if recordScans != 2 {
		t.Fatalf("save after a competing commit scanned records %d times total, want 2", recordScans)
	}
	if _, err := writer.db.Exec(`update records set record_json = cast(record_json || ' ' as blob)`); err != nil {
		t.Fatal(err)
	}
	if _, err := reader.LoadForSave(); err != nil {
		t.Fatal(err)
	}
	if err := reader.SaveIfChanged(org); err != nil {
		t.Fatal(err)
	}
	if recordScans != 4 {
		t.Fatalf("noncanonical records produced %d scans total, want 4", recordScans)
	}

}
