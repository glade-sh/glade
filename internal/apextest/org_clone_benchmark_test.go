package apextest

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/typesys"
)

func BenchmarkTestOrgClone(b *testing.B) {
	seed, err := orgFromIndexWithError(typesys.Index{})
	if err != nil {
		b.Fatal(err)
	}
	storage.EnsureStandardObject(&seed, "Account")
	storage.PrimeObjectNameIndex(seed)
	for _, name := range []string{"empty-table", "populated-table"} {
		if name == "populated-table" {
			account := seed.Objects["Account"]
			account.PutRecord("001000000000001", storage.Record{
				ID: "001000000000001", Object: "Account",
				Fields: map[string]storage.Value{"Name": storage.StringValue("Fixture")},
			})
			seed.Objects["Account"] = account
		}
		b.Run(name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				clone := cloneRuntimeOrgForClass(seed, "FixtureTest", "test")
				if len(clone.Objects) != len(seed.Objects) {
					b.Fatal("cloned org has different object count")
				}
			}
		})
	}
}
