package dml

import (
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// NATIVE partial_insert_neighbors/org.tsv:2-5 istest 50.0,62.0,67.0,68.0
func TestUniqueReferenceIdentity(t *testing.T) {
	full := storage.DefaultUserID
	short := full[:15]
	for _, first := range []string{short, full} {
		org := fileTestOrg()
		storage.EnsureStandardObject(&org, "ServiceResource")
		resource := func(name, id string) storage.Record {
			return storage.Record{Object: "ServiceResource", Fields: map[string]storage.Value{
				"Name": storage.StringValue(name), "RelatedRecordId": storage.IDValue(storage.ID(id)),
			}}
		}
		second := short
		if first == short {
			second = full
		}
		engine := NewEngine(&org)
		rows := engine.Insert([]storage.Record{resource("First", first), resource("Second", second)})
		if len(rows) != 2 || !rows[0].Success || rows[1].StatusCode != "DUPLICATE_VALUE" || rows[1].Success {
			t.Errorf("batch starting with %d characters: %+v", len(first), rows)
		}
		fresh := NewEngine(&org)
		later := fresh.Insert([]storage.Record{resource("Later", second)})
		if len(later) != 1 || later[0].StatusCode != "DUPLICATE_VALUE" || later[0].Success {
			t.Errorf("rebuilt index starting with %d characters: %+v", len(first), later)
		}
	}
}

func TestUniqueReferenceKeysPreserveCaseAndText(t *testing.T) {
	full := storage.DefaultUserID
	short := full[:15]
	overlap := func(kind storage.FieldType, left, right storage.Value) bool {
		field := storage.Field{Type: kind}
		keys := uniqueValueKeys(field, left)
		for _, key := range uniqueValueKeys(field, right) {
			if slices.Contains(keys, key) {
				return true
			}
		}
		return false
	}
	if !overlap(storage.FieldReference, storage.StringValue(short), storage.IDValue(storage.ID(full))) {
		t.Error("mixed reference representations do not share a key")
	}
	if overlap(storage.FieldReference, storage.StringValue(short), storage.StringValue(strings.ToLower(short))) {
		t.Error("distinct case-sensitive identities share a key")
	}
	if overlap(storage.FieldString, storage.StringValue(short), storage.StringValue(full)) {
		t.Error("ordinary text was shortened as a reference")
	}
}
