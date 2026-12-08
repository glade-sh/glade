package dml_test

import (
	"testing"

	"github.com/glade-sh/glade/internal/dml"
	"github.com/glade-sh/glade/internal/soql"
	"github.com/glade-sh/glade/internal/storage"
)

func TestContentVersionKeepsDocumentSharingPrivacy(t *testing.T) {
	org := storage.NewOrgState()
	for _, object := range []string{"ContentVersion", "ContentDocument", "ContentDocumentLink"} {
		storage.EnsureStandardObject(&org, object)
	}
	storage.EnsureDeterministicPlatformData(&org)
	engine := dml.NewEngine(&org)
	insert := func(fields map[string]storage.Value) storage.ID {
		t.Helper()
		fields["Title"] = storage.StringValue("Version")
		fields["PathOnClient"] = storage.StringValue("version.txt")
		fields["VersionData"] = storage.BlobValue("contents")
		result := engine.Insert([]storage.Record{{Object: "ContentVersion", Fields: fields}})[0]
		if !result.Success {
			t.Fatalf("insert ContentVersion: %#v", result)
		}
		return result.ID
	}
	first := insert(map[string]storage.Value{"SharingPrivacy": storage.StringValue("P")})
	documentID := org.Objects["ContentVersion"].Records[first].Fields["ContentDocumentId"].ID
	assertPrivacy := func(object string, id storage.ID, want string) {
		t.Helper()
		if got := org.Objects[object].Records[id].Fields["SharingPrivacy"].String; got != want {
			t.Errorf("%s SharingPrivacy = %q, want %q", object, got, want)
		}
	}
	assertPrivacy("ContentDocument", documentID, "P")

	// Native anonymous Apex at 62.0, 67.0 and 68.0 inherits the document's
	// privacy on a new version and updates the document from the latest version.
	next := insert(map[string]storage.Value{"ContentDocumentId": storage.IDValue(documentID)})
	assertPrivacy("ContentVersion", next, "P")
	assertPrivacy("ContentDocument", documentID, "P")

	documents := org.Objects["ContentDocument"]
	documents.Definition.Indexes = append(documents.Definition.Indexes, storage.IndexDefinition{
		Name: "ContentDocument.SharingPrivacy", Object: "ContentDocument", Fields: []string{"SharingPrivacy"},
	})
	org.Objects["ContentDocument"] = documents
	storage.RebuildObjectIndexes(&org, "ContentDocument")
	assertIndexedPrivacy := func(privacy string, want ...storage.ID) {
		t.Helper()
		value := storage.StringValue(privacy)
		if _, indexed := storage.LookupIndex(org.Objects["ContentDocument"], "SharingPrivacy", value); !indexed {
			t.Fatal("ContentDocument.SharingPrivacy index is missing")
		}
		result, err := soql.Execute(org, soql.Query{
			Object: "ContentDocument",
			Fields: []string{"Id"},
			Where:  &soql.Condition{Field: "SharingPrivacy", Op: "=", Value: value},
		})
		if err != nil {
			t.Fatalf("query ContentDocument by SharingPrivacy %q: %v", privacy, err)
		}
		if len(result.Records) != len(want) {
			t.Fatalf("SharingPrivacy %q query returned %d records, want %d", privacy, len(result.Records), len(want))
		}
		for i, record := range result.Records {
			if record.ID != want[i] {
				t.Errorf("SharingPrivacy %q query returned document %s, want %s", privacy, record.ID, want[i])
			}
		}
	}
	assertIndexedPrivacy("P", documentID)

	result := engine.Update([]storage.Record{{
		Object: "ContentVersion", ID: next,
		Fields: map[string]storage.Value{"SharingPrivacy": storage.StringValue("N")},
	}})[0]
	if !result.Success {
		t.Fatalf("update ContentVersion: %#v", result)
	}
	assertPrivacy("ContentDocument", documentID, "N")
	assertIndexedPrivacy("N", documentID)
	assertIndexedPrivacy("P")
}
