package soql

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/glade-sh/glade/internal/storage"
)

func TestInvalidFromRelationshipIsolatesLazyLookupTarget(t *testing.T) {
	const target = "AIFeatureExtractor"
	org := storage.NewOrgState()
	org.EnableStandardSpreadSource()
	if _, ok := storage.LazyStandardObjectName(&org, target); !ok {
		t.Fatalf("%s is unavailable for lazy installation", target)
	}
	account := org.Objects["Account"]
	account.Definition = account.Definition.Clone()
	account.Definition.Fields["Extractor__c"] = storage.Field{
		APIName: "Extractor__c", Type: storage.FieldReference,
		RelationshipName: "Extractor__r", ReferenceTo: []string{target},
	}
	org.Objects["Account"] = account
	before := slices.Sorted(maps.Keys(org.Objects))
	const missing = "Account.Missing__r"
	const raw = "SELECT Id FROM Account, Account.Extractor__r extractor, " + missing + " missing"
	query, err := Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	path, offset, invalid := InvalidFromRelationship(org, query)
	if !invalid || path != missing || offset != strings.Index(raw, missing) {
		t.Fatalf("unexpected invalid relationship: %q at %d (%t)", path, offset, invalid)
	}
	if after := slices.Sorted(maps.Keys(org.Objects)); !slices.Equal(before, after) {
		t.Fatal("validation changed the live org object inventory")
	}
}

func TestInvalidFromRelationshipUsesCachedSourceOffsetAndLiveSchema(t *testing.T) {
	org := storage.NewOrgState()
	storage.EnsureStandardObject(&org, "Account")
	storage.EnsureStandardObject(&org, "User")
	const relationship = "Account.Extra__r"
	const unindented = "SELECT Name FROM Account, " + relationship + " extra"
	now := time.Date(2026, 11, 25, 0, 0, 0, 0, time.UTC)
	for _, raw := range []string{unindented, "\n  " + unindented, unindented} {
		query, err := ParseAt(raw, now)
		if err != nil {
			t.Fatal(err)
		}
		path, offset, invalid := InvalidFromRelationship(org, query)
		if !invalid || path != relationship || offset != strings.Index(raw, relationship) {
			t.Fatalf("unexpected cached relationship for %q: %q at %d (%t)", raw, path, offset, invalid)
		}
	}

	account := org.Objects["Account"]
	account.Definition = account.Definition.Clone()
	account.Definition.Fields["Extra__c"] = storage.Field{
		APIName: "Extra__c", Type: storage.FieldReference, RelationshipName: "Extra__r", ReferenceTo: []string{"User"},
	}
	org.Objects["Account"] = account
	query, err := ParseAt(unindented, now)
	if err != nil {
		t.Fatal(err)
	}
	if path, _, invalid := InvalidFromRelationship(org, query); invalid {
		t.Fatalf("validation missed the new relationship %s", path)
	}
}

func TestInvalidFromRelationshipAllocationsDoNotScaleWithUnrelatedRecords(t *testing.T) {
	empty := invalidFromRelationshipAllocations(t, 0)
	loaded := invalidFromRelationshipAllocations(t, 30_000)
	t.Logf("allocations per validation: empty %.0f, loaded %.0f", empty, loaded)
	if loaded > empty+5 {
		t.Fatalf("allocations grew with unrelated records: empty %.0f, loaded %.0f", empty, loaded)
	}
}

func invalidFromRelationshipAllocations(t *testing.T, unrelatedRecords int) float64 {
	t.Helper()
	org, query := invalidFromRelationshipBenchmarkInput(t, unrelatedRecords)
	return testing.AllocsPerRun(10, func() {
		if path, _, invalid := InvalidFromRelationship(org, query); invalid {
			t.Fatalf("rejected valid relationship %s", path)
		}
	})
}

func BenchmarkInvalidFromRelationship(b *testing.B) {
	for _, unrelatedRecords := range []int{0, 30_000} {
		b.Run(fmt.Sprintf("unrelated_records=%d", unrelatedRecords), func(b *testing.B) {
			org, query := invalidFromRelationshipBenchmarkInput(b, unrelatedRecords)
			b.ReportAllocs()
			for b.Loop() {
				if path, _, invalid := InvalidFromRelationship(org, query); invalid {
					b.Fatalf("rejected valid relationship %s", path)
				}
			}
		})
	}
}

func invalidFromRelationshipBenchmarkInput(t testing.TB, unrelatedRecords int) (storage.OrgState, Query) {
	t.Helper()
	org := storage.NewOrgState()
	for _, name := range []string{"Account", "User", "Lead"} {
		storage.EnsureStandardObject(&org, name)
	}
	query, err := Parse("SELECT Id FROM Account, Account.Owner owner")
	if err != nil {
		t.Fatal(err)
	}
	lead := org.Objects["Lead"]
	lead.Records = make(map[storage.ID]storage.Record, unrelatedRecords)
	for i := 0; i < unrelatedRecords; i++ {
		id := storage.ID(fmt.Sprintf("00Q%012d", i))
		lead.Records[id] = storage.Record{ID: id, Fields: map[string]storage.Value{"LastName": storage.StringValue("Synthetic")}}
	}
	org.Objects["Lead"] = lead
	return org, query
}
