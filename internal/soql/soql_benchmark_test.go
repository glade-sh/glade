package soql

import (
	"fmt"
	"runtime"
	"strconv"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func BenchmarkParseAndExecute(b *testing.B) {
	org := benchmarkSOQLOrg(1000)
	query := "SELECT Id, Name FROM Account WHERE Active = true ORDER BY Name LIMIT 50"
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		result, err := ParseAndExecute(org, query)
		if err != nil {
			b.Fatal(err)
		}
		if result.Rows != 50 {
			b.Fatalf("rows = %d", result.Rows)
		}
	}
}

func BenchmarkParseAndExecuteIndexedWhereShapes(b *testing.B) {
	org := benchmarkSOQLOrg(10000)
	storage.RebuildIndexes(&org)
	queries := map[string]string{
		"equals": "SELECT Id, Name FROM Account WHERE Active = true ORDER BY Name LIMIT 50",
		"in":     "SELECT Id, Name FROM Account WHERE Active IN (true) ORDER BY Name LIMIT 50",
		"or":     "SELECT Id, Name FROM Account WHERE Active = true OR Active = false ORDER BY Name LIMIT 50",
	}
	for name, query := range queries {
		b.Run(name, func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				result, err := ParseAndExecute(org, query)
				if err != nil {
					b.Fatal(err)
				}
				if result.Rows != 50 {
					b.Fatalf("rows = %d", result.Rows)
				}
			}
		})
	}
}

func BenchmarkExecuteLargeResult(b *testing.B) {
	const rows = 50000
	org := benchmarkSOQLOrg(rows)
	query, err := Parse("SELECT Id, Name, Active FROM Account")
	if err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	for b.Loop() {
		result, err := Execute(org, query)
		if err != nil {
			b.Fatal(err)
		}
		if result.Rows != rows || len(result.Records) != rows ||
			result.Records[0].ID != "001000000000001" || result.Records[rows-1].ID != "001000000050000" {
			b.Fatalf("unexpected result for %d rows", rows)
		}
	}
	runtime.ReadMemStats(&after)
	bytesPerRow := float64(after.TotalAlloc-before.TotalAlloc) / float64(b.N*rows)
	b.ReportMetric(bytesPerRow, "B/row")
	// Leave headroom for fixed query costs while detecting a second row buffer.
	const maxBytesPerRow = 1600
	if bytesPerRow > maxBytesPerRow {
		b.Fatalf("allocated %.1f B/row, ceiling %d", bytesPerRow, maxBytesPerRow)
	}
}

func benchmarkSOQLOrg(records int) storage.OrgState {
	org := storage.NewOrgState()
	object := storage.ObjectState{
		Definition: storage.ObjectDefinition{
			APIName: "Account",
			Indexes: []storage.IndexDefinition{{
				Name:   "Account.Active",
				Object: "Account",
				Fields: []string{"Active"},
			}},
		},
		Records: make(map[storage.ID]storage.Record, records),
	}
	for i := 0; i < records; i++ {
		id := storage.ID(fmt.Sprintf("001%012d", i+1))
		object.Records[id] = storage.Record{
			ID:     id,
			Object: "Account",
			Fields: map[string]storage.Value{
				"Name":   storage.StringValue(fmt.Sprintf("Account %04d", records-i)),
				"Active": storage.BooleanValue(i%2 == 0),
			},
		}
	}
	org.Objects["Account"] = object
	return org
}

// BenchmarkParseAndExecuteGatedAccountPrefix measures the Account Name prefix
// LIKE shape that returns index (Name) order without ORDER BY.
func BenchmarkParseAndExecuteGatedAccountPrefix(b *testing.B) {
	for _, size := range []int{1000, 10000} {
		org := benchmarkSOQLOrg(size)
		b.Run(fmt.Sprintf("rows%d", size), func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				result, err := ParseAndExecute(org, "SELECT Id, Name FROM Account WHERE Name LIKE 'Account%'")
				if err != nil {
					b.Fatal(err)
				}
				if result.Rows != size {
					b.Fatalf("rows = %d", result.Rows)
				}
			}
		})
	}
}

// BenchmarkLargeTableWhereOrderScan exercises an unindexed predicate and
// explicit ordering over enough rows to expose per-record field access costs.
func BenchmarkLargeTableWhereOrderScan(b *testing.B) {
	const size = 20000
	org := benchmarkSOQLOrg(size)
	object := org.Objects["Account"]
	object.Definition.Fields = map[string]storage.Field{
		"Name":          {APIName: "Name", Type: storage.FieldString},
		"NumberOfItems": {APIName: "NumberOfItems", Type: storage.FieldInteger},
	}
	for id, record := range object.Records {
		sequence, err := strconv.Atoi(string(id)[3:])
		if err != nil {
			b.Fatal(err)
		}
		record.Fields["NumberOfItems"] = storage.IntegerValue(int64((sequence * 37) % size))
	}
	org.Objects["Account"] = object
	for _, column := range []string{"NumberOfItems", "Name"} {
		b.Run(column, func(b *testing.B) {
			query := "SELECT Id FROM Account WHERE Account.numberofitems >= 10000 ORDER BY " + column + " LIMIT 50"
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				result, err := ParseAndExecute(org, query)
				if err != nil {
					b.Fatal(err)
				}
				if result.Rows != 50 {
					b.Fatalf("rows = %d", result.Rows)
				}
			}
		})
	}
}
