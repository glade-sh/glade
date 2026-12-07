package dml_test

import (
	"testing"

	"github.com/glade-sh/glade/internal/dml"
	"github.com/glade-sh/glade/internal/soql"
	"github.com/glade-sh/glade/internal/storage"
)

func TestGeneratedEmailRecipientsAppearInIndexedSOQL(t *testing.T) {
	org := storage.NewOrgState()
	storage.EnsureDeterministicPlatformData(&org)
	for _, name := range []string{"EmailMessage", "EmailMessageRelation"} {
		storage.EnsureStandardObject(&org, name)
	}
	engine := dml.NewEngine(&org)
	insertMessage := func(subject string) storage.ID {
		t.Helper()
		result := engine.Insert([]storage.Record{{Object: "EmailMessage", Fields: map[string]storage.Value{
			"Subject": storage.StringValue(subject), "Status": storage.StringValue("3"),
			"ToAddress": storage.StringValue("recipient@example.invalid"),
		}}})[0]
		if !result.Success {
			t.Fatalf("insert %s: %+v", subject, result)
		}
		return result.ID
	}

	first := insertMessage("Message A")
	relations := org.Objects["EmailMessageRelation"]
	relations.Definition.Indexes = []storage.IndexDefinition{{
		Name: "EmailMessageRelation.EmailMessageId", Object: "EmailMessageRelation", Fields: []string{"EmailMessageId"},
	}}
	org.Objects["EmailMessageRelation"] = relations
	storage.RebuildObjectIndexes(&org, "EmailMessageRelation")
	if ids, indexed := storage.LookupIndex(org.Objects["EmailMessageRelation"], "EmailMessageId", storage.IDValue(first)); !indexed || len(ids) != 1 {
		t.Fatal("expected message A's relation in the rebuilt index")
	}

	second := insertMessage("Message B")
	for _, message := range []storage.ID{first, second} {
		value := storage.IDValue(message)
		// The equality lookup must supply SOQL with exactly one candidate.
		ids, indexed := storage.LookupIndex(org.Objects["EmailMessageRelation"], "EmailMessageId", value)
		if !indexed || len(ids) != 1 {
			t.Fatalf("message %s: indexed=%v, candidates=%d, want one indexed candidate", message, indexed, len(ids))
		}
		rows, err := soql.Execute(org, soql.Query{Object: "EmailMessageRelation", Fields: []string{"Id"},
			Where: &soql.Condition{Field: "EmailMessageId", Op: "=", Value: value}})
		if err != nil || len(rows.Records) != 1 || rows.Records[0].ID != ids[0] {
			t.Fatalf("message %s: got %d rows, want indexed relation %s (%v)", message, len(rows.Records), ids[0], err)
		}
	}
}
