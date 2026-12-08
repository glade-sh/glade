package dml

import (
	"reflect"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestEmailTransactionExactMessageLink(t *testing.T) {
	org := storage.NewOrgState()
	storage.EnsureDeterministicPlatformData(&org)
	for _, name := range []string{"Contact", "EmailMessage", "EmailMessageRelation"} {
		storage.EnsureStandardObject(&org, name)
	}
	engine := NewEngine(&org)
	insert := func(row storage.Record) storage.ID {
		t.Helper()
		result := engine.Insert([]storage.Record{row})[0]
		if !result.Success {
			t.Fatalf("insert %s: %+v", row.Object, result)
		}
		return result.ID
	}
	address := storage.StringValue("recipient@example.invalid")
	contact := insert(storage.Record{Object: "Contact", Fields: map[string]storage.Value{
		"LastName": storage.StringValue("Recipient"), "Email": address,
	}})
	message := insert(storage.Record{Object: "EmailMessage", Fields: map[string]storage.Value{
		"Subject": storage.StringValue("Original"), "Status": storage.StringValue("3"),
	}})
	// Imported records can retain opaque 18-character IDs. Both messages exist
	// and only the first has an unlinked relation with the recipient's address.
	other := message[:15] + "ZZZ"
	messages := org.Objects["EmailMessage"]
	second := messages.Records[message].Clone()
	second.ID = other
	messages.PutRecord(other, second)
	org.Objects["EmailMessage"] = messages
	unlinked := insert(storage.Record{Object: "EmailMessageRelation", Fields: map[string]storage.Value{
		"EmailMessageId": storage.IDValue(message), "RelationAddress": address, "RelationType": storage.StringValue("ToAddress"),
	}})
	relation := func(messageID storage.ID) storage.Record {
		return storage.Record{Object: "EmailMessageRelation", Fields: map[string]storage.Value{
			"EmailMessageId": storage.IDValue(messageID), "RelationId": storage.IDValue(contact), "RelationType": storage.StringValue("ToAddress"),
		}}
	}
	if got := insert(relation(other)); got == unlinked {
		t.Fatal("a different 18-character message ID linked the first message's relation")
	}
	if got := org.Objects["EmailMessageRelation"].Records[unlinked].Fields["RelationId"].ID; got != "" {
		t.Fatalf("first message was linked to %s", got)
	}

	engine.IsolationJournal = storage.NewIsolationJournal(&org)
	mark := engine.IsolationJournal.Mark()
	var updates int
	engine.ChangeObserver = func(operation string, before, after storage.Record) {
		updates++
		if operation != "UPDATE" || before.ID != unlinked || after.ID != unlinked ||
			before.Fields["RelationId"].ID != "" || after.Fields["RelationId"].ID != contact {
			t.Errorf("change = %s, before=%+v after=%+v", operation, before, after)
		}
	}
	if got := insert(relation(message)); got != unlinked {
		t.Fatalf("exact message link = %s, want existing relation %s", got, unlinked)
	}
	if err := engine.IsolationJournal.Rollback(mark); err != nil {
		t.Fatal(err)
	}
	if got := org.Objects["EmailMessageRelation"].Records[unlinked].Fields["RelationId"].ID; got != "" {
		t.Fatalf("rollback retained RelationId %s", got)
	}
	if got := insert(relation(message[:15])); got != unlinked {
		t.Fatalf("canonical short ID after rollback linked %s, want %s", got, unlinked)
	}
	if updates != 2 || len(org.Objects["EmailMessageRelation"].Records) != 2 {
		t.Fatalf("updates=%d, relations=%d", updates, len(org.Objects["EmailMessageRelation"].Records))
	}
}

func TestEmailTransactionOrdinaryDMLControl(t *testing.T) {
	for _, mode := range []string{"standalone", "ambient"} {
		t.Run(mode, func(t *testing.T) {
			org := testOrg()
			engine := NewEngine(&org)
			if mode == "ambient" {
				engine.IsolationJournal = storage.NewIsolationJournal(&org)
			}
			account := func(id storage.ID, name string) storage.Record {
				return storage.Record{Object: "Account", ID: id, Fields: map[string]storage.Value{"Name": storage.StringValue(name)}}
			}
			ids := storage.NewRuntimeIDGeneratorForOrg(&org)
			nextID := func() storage.ID {
				t.Helper()
				id, err := ids.Next("Account")
				if err != nil {
					t.Fatal(err)
				}
				return id
			}
			first, second, third := nextID(), nextID(), nextID()
			storage.ResetCloneStats()
			inserted := engine.Insert([]storage.Record{account("", "one"), {Object: "Account"}, account("", "two")})
			if !inserted[0].Success || inserted[0].ID != first || inserted[1].Success ||
				inserted[1].StatusCode != "REQUIRED_FIELD_MISSING" || !inserted[2].Success || inserted[2].ID != second {
				t.Fatalf("partial insert = %+v", inserted)
			}
			if count := storage.SnapshotCloneStats().CloneRollbackSnapshotCalls; count != 0 {
				t.Fatalf("ordinary inserts took %d rollback snapshots", count)
			}
			saved := engine.Upsert([]storage.Record{account(first, "renamed"), account("", "three")})
			if !saved[0].Success || saved[0].Created || saved[0].ID != first ||
				!saved[1].Success || !saved[1].Created || saved[1].ID != third {
				t.Fatalf("upsert = %+v", saved)
			}
			ref := []storage.Record{{Object: "Account", ID: second}}
			if result := engine.Delete(ref)[0]; !result.Success || !org.Objects["Account"].Records[second].System.IsDeleted {
				t.Fatalf("delete = %+v", result)
			}
			if result := engine.Undelete(ref)[0]; !result.Success {
				t.Fatalf("undelete = %+v", result)
			}
			records := org.Objects["Account"].Records
			if len(records) != 3 || org.IDSequences["Account"] != 3 || records[second].System.IsDeleted {
				t.Fatalf("records=%d, sequence=%d, restored=%v", len(records), org.IDSequences["Account"], !records[second].System.IsDeleted)
			}
			got := []string{records[first].Fields["Name"].String, records[second].Fields["Name"].String, records[third].Fields["Name"].String}
			if !reflect.DeepEqual(got, []string{"renamed", "two", "three"}) {
				t.Fatalf("stored names = %v", got)
			}
		})
	}
}

func TestEmailTransactionPartialRecipientRollback(t *testing.T) {
	// Native longSecond (APIs 50–68) rejects the row on RelationAddress and
	// leaves neither its message nor its earlier, valid recipient.
	domainPart := strings.Repeat("a", 61)
	longAddress := "recipient@" + strings.Repeat(domainPart+".", 3) + domainPart
	message := func(subject, addresses string) storage.Record {
		return storage.Record{Object: "EmailMessage", Fields: map[string]storage.Value{
			"Subject": storage.StringValue(subject), "Status": storage.StringValue("3"),
			"ToAddress": storage.StringValue(addresses),
		}}
	}
	for _, mode := range []string{"standalone", "ambient"} {
		t.Run(mode, func(t *testing.T) {
			org := storage.NewOrgState()
			storage.EnsureDeterministicPlatformData(&org)
			storage.EnsureStandardObject(&org, "EmailMessage")
			engine := NewEngine(&org)
			if mode == "ambient" {
				engine.IsolationJournal = storage.NewIsolationJournal(&org)
			}

			var observed []storage.ID
			engine.ChangeObserver = func(_ string, _, after storage.Record) {
				if after.Object == "EmailMessage" {
					observed = append(observed, after.ID)
				}
			}
			first := engine.Insert([]storage.Record{message("first", "first@example.invalid")})[0]
			if !first.Success {
				t.Fatalf("first insert = %+v", first)
			}
			invalid := message("failed", "rolledback@example.invalid;"+longAddress)
			for _, batch := range [][]storage.Record{
				{invalid},
				{message("neighbor before", ""), invalid, message("neighbor after", "valid@example.invalid")},
			} {
				// Native propagates the oversized recipient's error to every message
				// in its insert statement, including an unaddressed neighbor.
				for i, result := range engine.Insert(batch) {
					if result.Success || result.StatusCode != "STRING_TOO_LONG" ||
						!reflect.DeepEqual(result.Fields, []string{"RelationAddress"}) {
						t.Fatalf("row %d of %d: %+v", i, len(batch), result)
					}
				}
				if len(org.Objects["EmailMessage"].Records) != 1 || len(org.Objects["EmailMessageRelation"].Records) != 1 {
					t.Fatal("rejected insert changed the stored messages or relations")
				}
			}
			last := engine.Insert([]storage.Record{message("last", "last@example.invalid, other@example.invalid")})[0]
			if !last.Success {
				t.Fatalf("retry = %+v", last)
			}
			if !reflect.DeepEqual(observed, []storage.ID{first.ID, last.ID}) {
				t.Errorf("message notifications = %v", observed)
			}
			msgs := org.Objects["EmailMessage"].Records
			if len(msgs) != 2 || msgs[first.ID].Fields["Subject"].String != "first" || msgs[last.ID].Fields["Subject"].String != "last" {
				t.Fatalf("stored messages = %+v", msgs)
			}
			ids := storage.NewRuntimeIDGeneratorForOrg(&org)
			// Generate the same sequence from its initial state, independent of
			// the allocator and sequence values left by the batch.
			nextID := func(object string) storage.ID {
				t.Helper()
				id, err := ids.Next(object)
				if err != nil {
					t.Fatal(err)
				}
				return id
			}
			if first.ID != nextID("EmailMessage") || last.ID != nextID("EmailMessage") {
				t.Errorf("message IDs did not reuse the failed allocation: %s, %s", first.ID, last.ID)
			}
			relations := org.Objects["EmailMessageRelation"].Records
			if len(relations) != 3 || org.IDSequences["EmailMessage"] != 2 || org.IDSequences["EmailMessageRelation"] != 3 {
				t.Fatalf("relations=%d, message sequence=%d, relation sequence=%d", len(relations), org.IDSequences["EmailMessage"], org.IDSequences["EmailMessageRelation"])
			}
			for _, want := range []struct {
				message storage.ID
				address string
			}{{first.ID, "first@example.invalid"}, {last.ID, "last@example.invalid"}, {last.ID, "other@example.invalid"}} {
				relation := relations[nextID("EmailMessageRelation")]
				if relation.Fields["EmailMessageId"].ID != want.message || relation.Fields["RelationAddress"].String != want.address {
					t.Errorf("stored relation = %+v, want %s on %s", relation, want.address, want.message)
				}
			}
		})
	}
}
