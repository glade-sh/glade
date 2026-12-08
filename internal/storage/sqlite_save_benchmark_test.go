package storage

import (
	"path/filepath"
	"testing"
)

func BenchmarkSQLiteSaveDeltaOneRecord(b *testing.B) {
	store, err := OpenSQLite(filepath.Join(b.TempDir(), "org.db"))
	if err != nil {
		b.Fatal(err)
	}
	defer store.Close()

	before := sqliteBenchmarkOrg(5000)
	after := before.Clone()
	object := after.Objects["Account"]
	record := sqliteBenchmarkRecord(1)
	record.Fields["Name"] = StringValue("Changed")
	object.PutRecord(record.ID, record)
	after.Objects["Account"] = object
	if err := store.Save(before); err != nil {
		b.Fatal(err)
	}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if err := store.SaveDelta(before, after); err != nil {
			b.Fatal(err)
		}
		before, after = after, before
	}
}
