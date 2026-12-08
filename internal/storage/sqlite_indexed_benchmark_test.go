package storage

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

const sqliteBenchmarkID ID = "001000000050000"

// A preseeded file lets a separate process measure read RSS without counting
// fixture construction. Use an empty path with -benchtime=1x to seed it first.
func BenchmarkSQLiteIndexedStorage(b *testing.B) {
	path := os.Getenv("GLADE_SQLITE_BENCH_DB")
	if path == "" {
		path = filepath.Join(b.TempDir(), "org.db")
	}
	const size = 100000
	var org OrgState
	store, err := OpenSQLite(path)
	if err != nil {
		b.Fatal(err)
	}
	defer store.Close()
	var rows int
	if err := store.db.QueryRow(`select count(*) from records`).Scan(&rows); err != nil {
		b.Fatal(err)
	}
	if rows == 0 {
		org = sqliteBenchmarkOrg(size)
		if err := store.Save(org); err != nil {
			b.Fatal(err)
		}
	} else if rows != size {
		b.Fatalf("fixture has %d rows, want %d", rows, size)
	}
	info, err := os.Stat(path)
	if err != nil {
		b.Fatal(err)
	}
	b.Run("OneID", func(b *testing.B) {
		reader, indexed := any(store).(interface {
			LoadRecordsByID(string, ID) (map[ID]Record, error)
		})
		record := sqliteBenchmarkRecord(50000)
		want := map[ID]Record{record.ID: record}
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			var got map[ID]Record
			if indexed {
				got, err = reader.LoadRecordsByID("Account", sqliteBenchmarkID)
			} else {
				var loaded OrgState
				loaded, err = store.Load()
				got = make(map[ID]Record)
				for id, record := range loaded.Objects["Account"].Records {
					if IDsEqual(id, sqliteBenchmarkID) {
						got[id] = record
					}
				}
			}
			if err != nil || !reflect.DeepEqual(got, want) {
				b.Fatalf("unexpected ID lookup result: %v, error %v", got, err)
			}
		}
		b.ReportMetric(float64(info.Size()), "db-bytes")
	})
	b.Run("OneRecordUpdate", func(b *testing.B) {
		if rows != 0 {
			org = sqliteBenchmarkOrg(size)
			if err := store.Save(org); err != nil {
				b.Fatal(err)
			}
		}
		object := org.Objects["Account"]
		id := sqliteBenchmarkRecord(50000).ID
		record := object.Records[id]
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			// Sub-benchmark samples can reuse the same database and org.
			name := "Updated 000000000"
			if record.Fields["Name"].String == name {
				name = "Updated 000000001"
			}
			record.Fields["Name"] = StringValue(name)
			object.Records[id] = record
			if err := store.SaveIfChanged(org); err != nil {
				b.Fatal(err)
			}
		}
		b.StopTimer()
		loaded, err := store.Load()
		if err != nil || !reflect.DeepEqual(loaded.Objects["Account"].Records, object.Records) {
			b.Fatalf("saved records differ from input, error %v", err)
		}
	})
	b.Run("BulkSave", func(b *testing.B) {
		if rows != 0 {
			org = sqliteBenchmarkOrg(size)
		}
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			if err := store.Save(org); err != nil {
				b.Fatal(err)
			}
		}
		b.StopTimer()
		loaded, err := store.Load()
		if err != nil || !reflect.DeepEqual(loaded.Objects["Account"].Records, org.Objects["Account"].Records) {
			b.Fatalf("saved records differ from input, error %v", err)
		}
	})
}

func sqliteBenchmarkOrg(size int) OrgState {
	org := NewOrgState()
	object := ObjectState{
		Definition: ObjectDefinition{APIName: "Account", KeyPrefix: "001", Fields: map[string]Field{
			"Name": {APIName: "Name", Type: FieldString},
		}},
		Records: make(map[ID]Record, size),
	}
	for i := range size {
		record := sqliteBenchmarkRecord(i)
		object.Records[record.ID] = record
	}
	org.Objects["Account"] = object
	return org
}

func sqliteBenchmarkRecord(i int) Record {
	id := fmt.Sprintf("001%012d", i)
	if i%5 == 0 {
		id = ID18(id)
	}
	return Record{
		ID:     ID(id),
		Object: "Account",
		Fields: map[string]Value{"Name": StringValue(fmt.Sprintf("Account %d", i))},
	}
}
