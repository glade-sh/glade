package storage

import (
	"math/rand/v2"
	"testing"
)

// The filter may ask for a needless lookup. It must not hide a field.
func TestFieldFilterHidesNoField(t *testing.T) {
	names := []string{"Id", "Name", "NAME", "name", "Total__c", "total__C", "ns__Total__c", "NS__total__c", "other__Total__c", "Site__r", "ns__Site__r",
		"Stri\u212Ae__c", "Strike__c", "\u017Fite__c", "site__c", "IsPartner", "ispartner", "", "_", "ns__Total__latitude__s"}
	random := rand.New(rand.NewPCG(7, 8))
	misses := 0
	for range 3000 {
		record := Record{Object: []string{"Account", "Order__c"}[random.IntN(2)], Fields: map[string]Value{}}
		filter := NewFieldFilter(record)
		for i := range random.IntN(5) {
			key := names[random.IntN(len(names))]
			record.Fields[key] = StringValue("x")
			if i%2 == 0 {
				filter.Add(key)
			} else {
				filter = NewFieldFilter(record)
			}
		}
		for _, name := range names {
			_, held := record.GetField(name)
			if short := StripAnyNamespaceToken(name); short != name && !held {
				_, held = record.GetField(short)
			}
			for key := range record.Fields {
				held = held || MatchesAPIName("", key, name)
			}
			if held && !filter.MayHold(name) {
				t.Fatalf("%q is hidden in %v", name, record.Fields)
			}
			if !filter.MayHold(name) {
				misses++
			}
		}
	}
	if misses == 0 {
		t.Fatal("the filter ruled nothing out")
	}
}

func TestKeptOverlayAnswerBelongsToItsDefinition(t *testing.T) {
	org := NewOrgState()
	EnsureStandardObject(&org, "Contact")
	definition, owner := org.Objects["Contact"].Definition, new(int)
	KeepDefinitionNames(owner, definition)
	for range 2 {
		same := definition
		if RefreshStandardObjectFieldOverlay(&same) {
			t.Fatal("a prepared definition was written again")
		}
	}
	if answer, kept := namesOf(&definition).links.load(definitionName{question: askOverlayNeedsWrite + 1, name: definition.SharingModel}); !kept || answer.OK {
		t.Errorf("kept answer = %v, %v", answer, kept)
	}
	unsearched := definition
	unsearched.EnableSearch = false
	if !RefreshStandardObjectFieldOverlay(&unsearched) || !unsearched.EnableSearch {
		t.Error("a definition without search got the kept answer")
	}
	// A copy with another field gets the answer that it would get alone.
	stale := 0
	for name := range definition.Fields {
		copied := definition.Clone()
		field := copied.Fields[name]
		field.PicklistValues, field.ReferenceTo, field.Nillable = nil, nil, nil
		copied.Fields[name] = field
		want := standardObjectFieldsNeedWrite(copied, copied.Metadata[standardFieldsOverlayMarker])
		if want {
			stale++
		}
		if got := RefreshStandardObjectFieldOverlay(&copied); got != want {
			t.Errorf("%s: written %v, want %v", name, got, want)
		}
	}
	if stale == 0 {
		t.Error("no changed field needs a repair")
	}
	*owner++
}
