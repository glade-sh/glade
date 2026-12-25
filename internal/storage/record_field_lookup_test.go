package storage

import (
	"strings"
	"testing"
)

// foldingNames holds every short string over characters that fold in unusual
// ways: the Kelvin sign folds to k and the long s to s, and '@' and '`' differ
// only in the case bit without being a pair.
func foldingNames(length int) []string {
	alphabet := []string{"a", "A", "k", "K", "\u212A", "s", "S", "\u017F", "_", "@", "`", "1", "é", "É", "\x80"}
	names, last := []string{""}, []string{""}
	for range length {
		var next []string
		for _, prefix := range last {
			for _, letter := range alphabet {
				next = append(next, prefix+letter)
			}
		}
		names, last = append(names, next...), next
	}
	return names
}

// A field name is found, or missed, as a case-insensitive comparison with
// every key finds it.
func TestRecordFieldLookupFoldsAsEqualFold(t *testing.T) {
	names := foldingNames(2)
	found := 0
	for _, key := range names {
		fields := map[string]Value{key: StringValue(key)}
		for _, name := range names {
			want := strings.EqualFold(key, name)
			if got, ok := foldedKey(fields, name); ok != want || ok && got != key {
				t.Fatalf("key %q asked %q: %q %v, want %v", key, name, got, ok, want)
			}
			value, ok := (Record{Object: "Probe__c", Fields: fields}).GetField(name)
			if ok != want || ok && value.String != key {
				t.Fatalf("record with %q asked %q: %+v %v, want %v", key, name, value, ok, want)
			}
			if want {
				found++
			}
		}
	}
	if found <= len(names) {
		t.Fatalf("found %d of %d names: no pair differs in case", found, len(names))
	}
	account := Record{Object: "account", Fields: map[string]Value{"Name": StringValue("x")}}
	if value, ok := account.GetField("ispartner"); !ok || value.Boolean {
		t.Fatalf("IsPartner of an Account that does not store it: %+v %v", value, ok)
	}
}

func BenchmarkRecordFieldMiss(b *testing.B) {
	fields := map[string]Value{}
	for _, name := range []string{"Id", "Name", "OwnerId", "Amount__c", "CloseDate", "StageName", "AccountId", "Type", "Probability", "Description", "IsClosed", "CreatedDate"} {
		fields[name] = StringValue(name)
	}
	record := Record{Object: "Opportunity", Fields: fields}
	for b.Loop() {
		if _, ok := record.GetField("HasActivationRequired"); ok {
			b.Fatal("found")
		}
	}
}
