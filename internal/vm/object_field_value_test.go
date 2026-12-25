package vm

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// objectFieldValueByCopy is the lookup that read every value on its way.
func objectFieldValueByCopy(object Value, name string) (string, Value, bool) {
	if object.Kind != ValueObject || object.Fields == nil {
		return "", Null, false
	}
	if value, ok := object.Fields[name]; ok {
		value = coerceRawRecordTypeDefaultTokenRuntimeValue(name, value)
		if !isExplicitSObjectField(object, name) {
			if aliasName, aliasValue, aliasOK := baselineExplicitAliasObjectFieldValue(object, name); aliasOK {
				return aliasName, aliasValue, true
			}
		}
		if value.Kind == ValueNull {
			if isRelationshipNull(value) {
				return name, value, true
			}
			stripped := storage.StripAnyNamespaceToken(name)
			for candidate, alternate := range object.Fields {
				if candidate != name && strings.EqualFold(storage.StripAnyNamespaceToken(candidate), stripped) && alternate.Kind != ValueNull {
					return candidate, alternate, true
				}
			}
			if isExplicitSObjectField(object, name) {
				return name, value, true
			}
			for candidate, alternate := range object.Fields {
				if candidate != name && strings.EqualFold(candidate, name) && alternate.Kind != ValueNull {
					return candidate, alternate, true
				}
			}
		}
		return name, value, true
	}
	for candidate, value := range object.Fields {
		if strings.EqualFold(candidate, name) {
			return candidate, coerceRawRecordTypeDefaultTokenRuntimeValue(candidate, value), true
		}
	}
	stripped := storage.StripAnyNamespaceToken(name)
	var matchedName string
	var matchedValue Value
	matched := false
	for candidate, value := range object.Fields {
		if !strings.EqualFold(storage.StripAnyNamespaceToken(candidate), stripped) {
			continue
		}
		if matched {
			return "", Null, false
		}
		matchedName, matchedValue, matched = candidate, coerceRawRecordTypeDefaultTokenRuntimeValue(candidate, value), true
	}
	if matched {
		return matchedName, matchedValue, true
	}
	return "", Null, false
}

// Two spellings of one field in a record gave two answers, and the order of the
// map picked one. The lookup gives one of them, and always the same.
func TestObjectFieldValueHasOneOfTheAnswersItHad(t *testing.T) {
	spellings := []string{"Total__c", "total__C", "ns__Total__c", "NS__total__c", "other__Total__c", "Total", "RecordTypeId", "recordtypeid", "ns__RecordType__c",
		"Straße__c", "STRAẞE__c", "K", "\u212a", "s", "\u017f", "Tota\u017f__c", "a__b__c__c", "b__c__c", "__c", ""}
	// No row holds these, so that two fields of a row can match one of them.
	names := append(slices.Clone(spellings), "TOTAL__c", "nS__TOTAL__c", "RECORDTYPEID", "STRASSE__c")
	values := []Value{String("$RecordType.Name"), String("text"), Null, typedNull("Account"), {Kind: ValueNull, Runtime: relationshipNullRuntime}, Int(1)}
	answers := func(find func(Value, string) (string, Value, bool), row Value, name string, tries int) []string {
		var seen []string
		for range tries {
			found, value, ok := find(row, name)
			if answer := fmt.Sprint(found, value.Kind, value.Type, value.Runtime, value.Text, value.Int, ok); !slices.Contains(seen, answer) {
				seen = append(seen, answer)
			}
		}
		slices.Sort(seen)
		return seen
	}
	compared, several := 0, 0
	for i, first := range spellings {
		for j, second := range spellings[i:] {
			for shape := range 4 {
				row := Object("Sample__c")
				for k := range 5 {
					row.Fields[fmt.Sprintf("Field%d__c", k)] = Int(int64(k))
				}
				row.Fields[first], row.Fields[second] = values[(i+shape)%len(values)], values[(j+2*shape)%len(values)]
				if shape == 3 && second != "" {
					markExplicitSObjectField(&row, second)
				}
				for _, name := range names {
					want, got := answers(objectFieldValueByCopy, row, name, 24), answers(objectFieldValue, row, name, 24)
					if len(got) == 1 && !slices.Contains(want, got[0]) { // An order can be rare: one start of a map in eight.
						want = answers(objectFieldValueByCopy, row, name, 4000)
					}
					if len(want) > 1 {
						got = answers(objectFieldValue, row, name, 400)
					}
					if len(got) != 1 || !slices.Contains(want, got[0]) {
						t.Fatalf("%q in a row with %q and %q, shape %d: %q, want one of %q", name, first, second, shape, got, want)
					}
					compared++
					if len(want) > 1 {
						several++
					}
				}
			}
		}
	}
	// Three pairs of spellings match one name, each in rows of four shapes. The
	// samples can miss a rare order in a few of the twelve.
	if compared < 10000 || several < 6 {
		t.Fatalf("%d lookups, %d with several answers", compared, several)
	}
}

// The end of a name rules out most fields, and never one that can answer.
func TestNameEndsRuleOutOnlyOtherFields(t *testing.T) {
	names := []string{"Total__c", "tOTAL__C", "ns__Total__c", "Subtotal__c", "Total", "Id", "id", "OwnerId", "a", "", "__c", "K", "\u212a", "s", "\u017f", "Tota\u017f__c", "Totas__c", "Straße__c", "STRAẞE__c", "Site_c", "Site\u007fc"}
	for _, candidate := range names {
		for _, name := range names {
			stripped := storage.StripAnyNamespaceToken(name)
			answers := strings.EqualFold(candidate, name) || strings.EqualFold(storage.StripAnyNamespaceToken(candidate), stripped)
			if answers && !mayHaveTail(candidate, stripped) {
				t.Errorf("%q cannot answer for %q", candidate, name)
			}
		}
	}
	for _, field := range []string{"Name", "Site__c", "ns__Site__c", "__glade_queried_fields", "CreatedDate"} {
		if mayHaveTail(field, "Total__c") {
			t.Errorf("%s passes for Total__c", field)
		}
	}
}

// The first in the order of the names answers. The order is Glade's own.
func TestObjectFieldValueTakesTheFirstSpelling(t *testing.T) {
	row := Object("Sample__c")
	for i, name := range []string{"total__C", "TOtal__c", "Total__c", "tOTAL__c", "Other__c"} {
		row.Fields[name] = Int(int64(i))
	}
	spare := Object("Sample__c")
	for name, value := range map[string]Value{"Total__c": Null, "b__Total__c": Int(1), "a__Total__c": Int(2), "c__Total__c": Null} {
		spare.Fields[name] = value
	}
	marked := Object("Sample__c")
	for _, name := range []string{"Total__c", "b__Total__c", "a__Total__c", "c__Total__c"} {
		marked.Fields[name] = String(name)
		if name != "Total__c" && name != "a__Total__c" {
			markExplicitSObjectField(&marked, name)
		}
	}
	for range 500 {
		for _, want := range []struct {
			row         Value
			name, first string
		}{{row, "TOTAL__c", "TOtal__c"}, {spare, "Total__c", "a__Total__c"}, {marked, "Total__c", "b__Total__c"}} {
			if got, _, ok := objectFieldValue(want.row, want.name); !ok || got != want.first {
				t.Fatalf("%s = %q, %v, want %q", want.name, got, ok, want.first)
			}
		}
	}
}

func BenchmarkObjectFieldValueMiss(b *testing.B) {
	row := aliasFieldLookupFixture()
	b.ReportAllocs()
	for range b.N {
		if _, _, ok := objectFieldValue(row, "Parent__r"); ok {
			b.Fatal("found a field that the row lacks")
		}
	}
}
