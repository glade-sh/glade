package storage

import (
	"strings"
	"testing"
)

// shortNames holds every string of up to length letters of alphabet.
func shortNames(alphabet []string, length int) []string {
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

// A suffix is found as a case-insensitive comparison of the name's last bytes
// finds it, also where a multi-byte character stands before them.
func TestHasAPISuffixFoldsAsEqualFold(t *testing.T) {
	names := shortNames([]string{"_", "c", "C", "s", "\u017F", "\u212A", "x", "é", "\x80"}, 5)
	for _, suffix := range []string{"__c", "__r", "__e", "__s", "__mdt", "__share", "__feed", "_c", "c", ""} {
		found := 0
		for _, name := range append(names, "Probe__c", "Probe__C", "Probe__\u017Fhare", "Probe__SHARE", "Probe__feed", "Probe__mdt", "Probe__R", "Probe__e", "__c") {
			want := len(name) >= len(suffix) && strings.EqualFold(name[len(name)-len(suffix):], suffix)
			if got := hasAPISuffix(name, suffix); got != want {
				t.Fatalf("hasAPISuffix(%q, %q) = %v, want %v", name, suffix, got, want)
			}
			if want {
				found++
			}
		}
		if found == 0 {
			t.Fatalf("no name ends in %q", suffix)
		}
	}
}

// ResolveFieldName strips a candidate field only when the candidate has a
// namespace token: without one the stripping gives the candidate back.
func TestStripAnyNamespaceTokenNeedsAToken(t *testing.T) {
	stripped := 0
	for _, name := range shortNames([]string{"_", "a", "c", "r", "__c", "__feed", "Knowledge"}, 5) {
		if got := StripAnyNamespaceToken(name); got != name {
			stripped++
			if !hasNamespaceToken(name) {
				t.Fatalf("StripAnyNamespaceToken(%q) = %q without a namespace token", name, got)
			}
		}
	}
	if stripped == 0 {
		t.Fatal("no name lost a namespace")
	}
}

// The field a name resolves to is that of the case-insensitive and
// namespace-stripped comparisons.
func TestResolveFieldNameMatches(t *testing.T) {
	definition := ObjectDefinition{APIName: "Probe__c", Fields: map[string]Field{}}
	for _, name := range []string{"Id", "Name", "OwnerId", "Amount__c", "kit__Code__c", "other__Twin__c", "kit__Twin__c", "kit__Home__Latitude__s", "Größe__c"} {
		definition.Fields[name] = Field{APIName: name}
	}
	for _, check := range []struct {
		namespace, name, want string
	}{
		{"", "name", "Name"},
		{"", "NAME", "Name"},
		{"", "ownerid", "OwnerId"},
		{"", "amount__C", "Amount__c"},
		{"", "Code__c", "kit__Code__c"},
		{"", "code__C", "kit__Code__c"},
		{"", "Twin__c", ""}, // two namespaces hold it
		{"", "kit__Amount__c", ""},
		{"kit", "kit__Amount__c", "Amount__c"},
		{"kit", "code__c", "kit__Code__c"},
		{"kit", "twin__c", "kit__Twin__c"},
		{"kit", "KIT__name", "Name"},
		{"", "größe__c", "Größe__c"},
		{"", "GRÖßE__C", "Größe__c"},
		{"", "Nam", ""},
		{"", "Names", ""},
		{"", "Missing__c", ""},
		{"", "kit__Missing__c", ""},
	} {
		got, ok := ResolveFieldName(definition, check.namespace, check.name)
		if got != check.want || ok != (check.want != "") {
			t.Fatalf("ResolveFieldName(%q, %q) = %q %v, want %q", check.namespace, check.name, got, ok, check.want)
		}
	}
}

func BenchmarkResolveFieldNameMiss(b *testing.B) {
	definition := ObjectDefinition{APIName: "Probe__c", Fields: map[string]Field{}}
	for _, name := range []string{"Id", "Name", "OwnerId", "Amount__c", "CloseDate", "StageName", "AccountId", "Type", "Probability", "Description__c", "IsClosed", "CreatedDate", "kit__Code__c"} {
		definition.Fields[name] = Field{APIName: name}
	}
	for b.Loop() {
		if _, ok := ResolveFieldName(definition, "", "Missing__c"); ok {
			b.Fatal("found")
		}
	}
}

// The namespace prefix is found as a comparison with namespace+"__" finds it,
// also for namespaces and names with characters that fold across byte lengths.
func TestStripNamespaceTokenComparesThePrefix(t *testing.T) {
	alphabet := []string{"_", "k", "K", "\u212A", "s", "\u017F", "i", "é", "\x80"}
	namespaces := shortNames(alphabet, 2)
	names := shortNames(alphabet, 5)
	stripped := 0
	for _, namespace := range namespaces {
		prefix := namespace + "__"
		for _, name := range names {
			want := name
			if namespace != "" && len(name) >= len(prefix) && strings.EqualFold(name[:len(prefix)], prefix) {
				want = name[len(prefix):]
				stripped++
			}
			if got := StripNamespaceToken(namespace, name); got != want {
				t.Fatalf("StripNamespaceToken(%q, %q) = %q, want %q", namespace, name, got, want)
			}
		}
	}
	if stripped == 0 {
		t.Fatal("no name lost its namespace")
	}
}
