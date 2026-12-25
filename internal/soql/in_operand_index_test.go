package soql

import (
	"fmt"
	"testing"
	"time"

	"github.com/glade-sh/glade/internal/storage"
)

func init() { verifyInOperands = true }

// The index answers IN as the comparison of every operand does, for each pair
// of value kinds, 15- and 18-character IDs, case, namespace and non-ASCII text.
func TestInOperandIndexMatchesOperandComparison(t *testing.T) {
	id := storage.ID("001000000000AbC")
	texts := []string{"", " ", "Account", "ACCOUNT", " account ", "kit__Probe__c", "KIT__probe__C", "Probe__c", "__c", "kit__", "Größe", "GRÖßE", "GRÖSSE", "\u212Ait", "kit", "K", "\u212A", "s", "\u017F",
		string(id), storage.ID18(string(id)), "001000000000aBc", storage.ID18("001000000000aBc"), "001000000000AbCXXX", "42", "000000000000042", "2026-12-23"}
	values := []storage.Value{storage.NullValue(), storage.IntegerValue(42), storage.DecimalValue("42.0"), storage.BooleanValue(true),
		storage.DateValue("2026-12-23"), storage.DateTimeValue("2026-12-23T00:00:00Z"), storage.BlobValue("K"), storage.ListValue()}
	for _, text := range texts {
		values = append(values, storage.StringValue(text), storage.IDValue(storage.ID(text)))
	}
	definition := storage.ObjectDefinition{APIName: "Probe__c", Fields: map[string]storage.Field{
		"Text__c":  {APIName: "Text__c", Type: storage.FieldString},
		"Exact__c": {APIName: "Exact__c", Type: storage.FieldString, Unique: true, CaseSensitive: true},
		"Pick__c":  {APIName: "Pick__c", Type: storage.FieldPicklist},
		"Look__c":  {APIName: "Look__c", Type: storage.FieldReference, ReferenceTo: []string{"Account"}},
	}}
	metadata := definition
	metadata.APIName, metadata.Fields = "Probe__mdt", map[string]storage.Field{"QualifiedApiName": {APIName: "QualifiedApiName", Type: storage.FieldString}}
	site := storage.ObjectDefinition{APIName: "SiteDetail", Fields: map[string]storage.Field{"DurableId": {APIName: "DurableId", Type: storage.FieldString}}}
	found, answered, indexed := 0, 0, 0
	for _, namespace := range []string{"", "kit"} {
		org := storage.NewOrgState()
		org.Namespace = namespace
		for _, shape := range []struct {
			definition storage.ObjectDefinition
			field      string
		}{{definition, "Text__c"}, {definition, "Exact__c"}, {definition, "Pick__c"}, {definition, "Look__c"}, {definition, "Missing__c"}, {metadata, "QualifiedApiName"}, {site, "DurableId"}} {
			for _, locale := range []string{"en_US", "tr_TR"} {
				for skip := range values {
					// Leave one operand out each time, so that every operand
					// is the only match of some row.
					operands := append(append([]storage.Value(nil), values[:skip]...), values[skip+1:]...)
					one := make([]storage.Value, minIndexedOperands)
					for i := range one {
						one[i] = values[skip]
					}
					for _, list := range [][]storage.Value{operands, one} {
						condition := &Condition{Field: shape.field, Op: "IN", Values: list}
						scratch := &predicateScratch{cacheFields: true}
						// The first pass compares until the list is worth
						// indexing; the second asks the index for every value.
						for _, left := range append(append([]storage.Value(nil), values...), values...) {
							got, ok := scratch.inOperands(org, shape.definition, condition, left, locale)
							if !ok {
								continue
							}
							want := false
							for _, value := range list {
								if equalFieldValuesInOrg(org, shape.definition, shape.field, left, value, locale) {
									want = true
									break
								}
							}
							answered++
							if want {
								found++
							}
							if got != want {
								t.Fatalf("namespace %q %s.%s %s: %+v IN %+v = %v, want %v", namespace, shape.definition.APIName, shape.field, locale, left, list, got, want)
							}
						}
						for _, known := range scratch.operands {
							if known.index == nil {
								t.Fatalf("namespace %q %s.%s %s: the list was never indexed", namespace, shape.definition.APIName, shape.field, locale)
							}
							indexed++
						}
					}
				}
			}
		}
	}
	if answered == 0 || found == 0 || found == answered || indexed == 0 {
		t.Fatalf("answered %d, found %d, indexed %d: the table does not exercise the index", answered, found, indexed)
	}
}

func TestInOperandIndexKeepsShortAndPointQueries(t *testing.T) {
	org := storage.NewOrgState()
	definition := storage.ObjectDefinition{APIName: "Probe__c"}
	list := make([]storage.Value, minIndexedOperands)
	for i := range list {
		list[i] = storage.StringValue("a")
	}
	left := storage.StringValue("a")
	if _, ok := (&predicateScratch{cacheFields: true}).inOperands(org, definition, &Condition{Field: "Name", Values: list[1:]}, left, ""); ok {
		t.Fatal("a short list was indexed")
	}
	if _, ok := (&predicateScratch{}).inOperands(org, definition, &Condition{Field: "Name", Values: list}, left, ""); ok {
		t.Fatal("a point query was indexed")
	}
	if _, ok := (*predicateScratch)(nil).inOperands(org, definition, &Condition{Field: "Name", Values: list}, left, ""); ok {
		t.Fatal("a query without scratch was indexed")
	}
}

// namesWithOneStart are operands that all share their first 15 characters, so
// they share one key among the IDs.
func namesWithOneStart(count int) []storage.Value {
	values := make([]storage.Value, count)
	for i := range values {
		values[i] = storage.StringValue(fmt.Sprintf("Integration Test Account %07d", i))
	}
	return values
}

// Indexing takes one pass over the operands, however many share a key.
func TestInOperandIndexBuildIsLinear(t *testing.T) {
	values := namesWithOneStart(100_000)
	values = append(values, values[:1000]...)
	start := time.Now()
	index := buildInOperandIndex("", values)
	// Comparing each operand with those before it under the same key takes five
	// thousand million steps here; one pass is far under the bound.
	if elapsed := time.Since(start); elapsed > 5*time.Second {
		t.Fatalf("indexing %d operands took %v", len(values), elapsed)
	}
	if got := len(index.ids["integration tes"]); got != 100_000 {
		t.Fatalf("%d operands under the shared key, want each once: 100000", got)
	}
}

// A long list is indexed only when the comparisons already made would have paid
// for it: not for rows that match early in the list, and not before a few rows
// have read all of it.
func TestInOperandIndexWaitsForTheComparisonsItSaves(t *testing.T) {
	org := storage.NewOrgState()
	definition := storage.ObjectDefinition{APIName: "Probe__c", Fields: map[string]storage.Field{"Name": {APIName: "Name", Type: storage.FieldString}}}
	const count = 3000
	for _, test := range []struct {
		name    string
		left    storage.Value
		rows    int
		want    bool
		indexed bool
	}{
		{"rows that match the first operand", storage.StringValue("integration test account 0000000"), 16, true, false},
		{"rows that match the tenth operand", storage.StringValue("Integration Test Account 0000009"), 1000, true, false},
		{"as many rows as an operand may cost", storage.StringValue("absent"), comparisonsPerIndexedOperand, false, false},
		{"one row more", storage.StringValue("absent"), comparisonsPerIndexedOperand + 1, false, true},
		{"many rows", storage.StringValue("Integration Test Account 0002999"), 16, true, true},
	} {
		condition := &Condition{Field: "Name", Op: "IN", Values: namesWithOneStart(count)}
		scratch := &predicateScratch{cacheFields: true}
		for row := range test.rows {
			got, ok := scratch.inOperands(org, definition, condition, test.left, "en_US")
			if !ok || got != test.want {
				t.Fatalf("%s: row %d = %v %v, want %v", test.name, row, got, ok, test.want)
			}
		}
		for _, list := range scratch.operands {
			if (list.index != nil) != test.indexed {
				t.Fatalf("%s: indexed = %v, want %v", test.name, list.index != nil, test.indexed)
			}
			if list.compared > (comparisonsPerIndexedOperand+1)*count {
				t.Fatalf("%s: %d comparisons before the index", test.name, list.compared)
			}
		}
		if len(scratch.operands) != 1 {
			t.Fatalf("%s: %d lists", test.name, len(scratch.operands))
		}
	}
}

// The two costs comparisonsPerIndexedOperand relates, for the same list.
func BenchmarkInOperandIndexBuild(b *testing.B) {
	values := namesWithOneStart(3000)
	for b.Loop() {
		buildInOperandIndex("", values)
	}
}

func BenchmarkInOperandComparisons(b *testing.B) {
	org := storage.NewOrgState()
	definition := storage.ObjectDefinition{APIName: "Probe__c", Fields: map[string]storage.Field{"Name": {APIName: "Name", Type: storage.FieldString}}}
	condition := &Condition{Field: "Name", Op: "IN", Values: namesWithOneStart(3000)}
	scratch := &predicateScratch{cacheFields: true}
	for b.Loop() {
		equalsAnyOperand(org, definition, condition, storage.StringValue("absent"), "en_US", scratch)
	}
}
