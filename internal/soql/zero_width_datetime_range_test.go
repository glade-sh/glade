package soql

import (
	"fmt"
	"testing"
	"time"

	"github.com/glade-sh/glade/internal/storage"
)

func zeroWidthCaseQueryOrg(rows int, loadContact bool) storage.OrgState {
	org := storage.NewOrgState()
	storage.EnsureStandardObject(&org, "Case")
	if loadContact {
		storage.EnsureStandardObject(&org, "Contact")
	}
	cases := org.Objects["Case"]
	for i := 0; i < rows; i++ {
		id := storage.ID(fmt.Sprintf("500%012d", i))
		cases.Records[id] = storage.Record{ID: id, Object: "Case"}
	}
	org.Objects["Case"] = cases
	return org
}

func TestZeroWidthDatetimeRelationshipPredicateAllocation(t *testing.T) {
	for _, loadContact := range []bool{false, true} {
		t.Run(fmt.Sprintf("ContactLoaded=%t", loadContact), func(t *testing.T) {
			org := zeroWidthCaseQueryOrg(1, loadContact)
			cases := org.Objects["Case"]
			record := cases.Records["500000000000000"]
			allocs := func(literal string) float64 {
				query, err := ParseAt("SELECT Id FROM Case WHERE Contact.CreatedDate = "+literal, time.Date(2026, 11, 26, 12, 0, 0, 0, time.UTC))
				if err != nil {
					t.Fatal(err)
				}
				scratch := &predicateScratch{}
				return testing.AllocsPerRun(20, func() {
					if matchesWithScratch(org, cases.Definition, record, query.Where, ExecutionContext{}, scratch) {
						t.Fatalf("null ContactId matched %s", literal)
					}
				})
			}
			baseline := allocs("LAST_N_WEEKS:1")
			if got := allocs("LAST_N_WEEKS:0"); got > baseline {
				t.Fatalf("zero-width range allocated %.0f times per row, ordinary range allocated %.0f", got, baseline)
			}
		})
	}
}

func TestZeroWidthSystemDatetimeSkipsUnloadedRelationshipSchema(t *testing.T) {
	org := zeroWidthCaseQueryOrg(1, false)
	query, err := ParseAt(
		"SELECT Id FROM Case WHERE Contact.CreatedDate = LAST_N_WEEKS:0",
		time.Date(2026, 11, 26, 12, 0, 0, 0, time.UTC),
	)
	if err != nil {
		t.Fatal(err)
	}
	definition := org.Objects["Case"].Definition
	allocations := testing.AllocsPerRun(10, func() {
		scratch := predicateScratch{}
		if scratch.matchesEmptyDateLiteralRange(org, definition, query.Where) {
			t.Fatal("the Datetime comparison matched the empty Date range")
		}
	})
	if allocations > 16 {
		t.Fatalf("classifying a system Datetime field allocated %.0f times with the related schema unloaded", allocations)
	}
}

func TestChildZeroWidthDatePredicateUsesCurrentDeclaration(t *testing.T) {
	org := storage.NewOrgState()
	storage.EnsureStandardObject(&org, "Account")
	storage.EnsureStandardObject(&org, "Contact")
	const parentID = "001000000000001"
	const childID = "003000000000001"
	parents := org.Objects["Account"]
	parents.Records[parentID] = storage.Record{ID: parentID, Object: "Account"}
	children := org.Objects["Contact"]
	children.Records[childID] = storage.Record{ID: childID, Object: "Contact", Fields: map[string]storage.Value{
		"AccountId": storage.IDValue(parentID),
	}}
	query, err := ParseAt(
		"SELECT Id, (SELECT Id FROM Contacts WHERE CreatedDate = LAST_N_WEEKS:0 OR Day__c = LAST_N_WEEKS:0) FROM Account",
		time.Date(2026, 11, 26, 12, 0, 0, 0, time.UTC),
	)
	if err != nil {
		t.Fatal(err)
	}
	cache := NewExecutionCache()
	for _, tt := range []struct {
		fieldType storage.FieldType
		want      int
	}{
		{storage.FieldDate, 1},
		{storage.FieldDateTime, 0},
		{storage.FieldDate, 1},
	} {
		children.Definition.Fields["Day__c"] = storage.Field{APIName: "Day__c", Type: tt.fieldType}
		org.Objects["Contact"] = children
		result, err := ExecuteWithCache(org, query, cache)
		if err != nil || result.Rows != 1 {
			t.Fatalf("field type %v: parent rows %d, err=%v", tt.fieldType, result.Rows, err)
		}
		if got := len(result.Records[0].Children["Contacts"]); got != tt.want {
			t.Fatalf("field type %v: got %d child rows, want %d", tt.fieldType, got, tt.want)
		}
	}
}

func BenchmarkZeroWidthDatetimeRelationshipQuery(b *testing.B) {
	for _, loadContact := range []bool{false, true} {
		b.Run(fmt.Sprintf("ContactLoaded=%t", loadContact), func(b *testing.B) {
			org := zeroWidthCaseQueryOrg(1000, loadContact)
			if _, loaded := org.Objects["Contact"]; loaded != loadContact {
				b.Fatalf("unexpected initial Contact metadata state")
			}
			query, err := ParseAt("SELECT Id FROM Case WHERE Contact.CreatedDate = LAST_N_WEEKS:0", time.Date(2026, 11, 26, 12, 0, 0, 0, time.UTC))
			if err != nil {
				b.Fatal(err)
			}
			b.ReportAllocs()
			for b.Loop() {
				result, err := Execute(org, query)
				if err != nil || result.Rows != 0 {
					b.Fatalf("query returned %d rows, err=%v", result.Rows, err)
				}
			}
			if _, loaded := org.Objects["Contact"]; loaded != loadContact {
				b.Fatalf("query changed Contact metadata state")
			}
		})
	}
}
