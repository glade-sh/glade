package dml

import (
	"fmt"
	"path/filepath"
	"testing"
	"time"

	"github.com/glade-sh/glade/internal/storage"
)

func TestEmailRecipientLinkUsesExactMessageID(t *testing.T) {
	const target storage.ID = "02s000000000001AAA"
	const other storage.ID = "02s000000000001AAB"
	for _, otherOnly := range []bool{true, false} {
		name := "both have matching rows"
		if otherOnly {
			name = "only the other message has a matching row"
		}
		t.Run(name, func(t *testing.T) {
			engine, recipient := emailRecipientLinkTestEngine(t, target, other)
			otherRelation := putEmailRecipientLinkTestRow(engine.Org, "0XB000000000001AAA", other)
			var targetRelation storage.ID
			if !otherOnly {
				targetRelation = putEmailRecipientLinkTestRow(engine.Org, "0XB000000000002AAA", target)
			}
			result := insertEmailRecipientLinkTestRow(engine, target, recipient)
			if !result.Success {
				t.Fatalf("explicit insert: %+v", result)
			}
			relations := engine.Org.Objects["EmailMessageRelation"].Records
			if got := relations[otherRelation].Fields["RelationId"].ID; got != "" {
				t.Errorf("other message's relation linked to %s", got)
			}
			if targetRelation != "" && result.ID != targetRelation {
				t.Errorf("explicit insert returned %s, want existing relation %s", result.ID, targetRelation)
			}
			saved := relations[result.ID]
			if got := saved.Fields["EmailMessageId"].ID; got != target {
				t.Errorf("linked message = %s, want %s", got, target)
			}
			if got := saved.Fields["RelationId"].ID; got != recipient {
				t.Errorf("linked recipient = %s, want %s", got, recipient)
			}
			if len(relations) != 2 {
				t.Errorf("stored %d relations, want 2", len(relations))
			}
		})
	}
}

func TestEmailRecipientLinkDifferential(t *testing.T) {
	const target storage.ID = "02s000000000001AAA"
	const other storage.ID = "02s000000000002AAA"
	engine, recipient := emailRecipientLinkTestEngine(t, target, other)
	otherRelation := putEmailRecipientLinkTestRow(engine.Org, "0XB000000000001AAA", other)
	targetRelation := putEmailRecipientLinkTestRow(engine.Org, "0XB000000000002AAA", target)
	relations := engine.Org.Objects["EmailMessageRelation"].Records
	legacy := relations[targetRelation]
	legacy.Fields = map[string]storage.Value{
		"emailmessageid":  storage.IDValue(target),
		"relationaddress": storage.StringValue("recipient@example.invalid"),
		"relationtype":    storage.StringValue("ToAddress"),
	}
	relations[targetRelation] = legacy

	result := insertEmailRecipientLinkTestRow(engine, target, recipient)
	relations = engine.Org.Objects["EmailMessageRelation"].Records
	if !result.Success || result.ID != targetRelation || len(relations) != 2 ||
		relations[targetRelation].Fields["RelationId"].ID != recipient ||
		relations[otherRelation].Fields["RelationId"].ID != "" {
		t.Fatalf("legacy same-address insert: %+v, relations: %+v", result, relations)
	}
}

func TestEmailRecipientUpsertReplacesAddressRow(t *testing.T) {
	const message storage.ID = "02s000000000001AAA"
	engine, recipient := emailRecipientLinkTestEngine(t, message)
	original := putEmailRecipientLinkTestRow(engine.Org, "0XB000000000001AAA", message)

	result := engine.Upsert([]storage.Record{{Object: "EmailMessageRelation", Fields: map[string]storage.Value{
		"EmailMessageId": storage.IDValue(message),
		"RelationId":     storage.IDValue(recipient),
		"RelationType":   storage.StringValue("ToAddress"),
	}}})[0]
	relations := engine.Org.Objects["EmailMessageRelation"].Records
	if !result.Success || !result.Created || !result.UpsertCreated || result.ID == original {
		t.Errorf("expected a newly created relation: %+v", result)
	}
	if _, exists := relations[original]; exists || len(relations) != 1 {
		t.Errorf("expected the original address row replaced, found %d relations", len(relations))
	}
	saved := relations[result.ID]
	if saved.Fields["RelationId"].ID != recipient || saved.Fields["RelationAddress"].String != "recipient@example.invalid" {
		t.Errorf("upsert did not persist the linked recipient and address: %v", saved.Fields)
	}
}

func TestEmailRecipientLinkPreservesLowercaseRelationID(t *testing.T) {
	const message storage.ID = "02s000000000001AAA"
	engine, firstContact := emailRecipientLinkTestEngine(t, message)
	secondContact := engine.Insert([]storage.Record{{Object: "Contact", Fields: map[string]storage.Value{
		"LastName": storage.StringValue("Second"),
		"Email":    storage.StringValue("recipient@example.invalid"),
	}}})[0]
	if !secondContact.Success {
		t.Fatalf("second contact insert: %+v", secondContact)
	}
	firstRelation := putEmailRecipientLinkTestRow(engine.Org, "0XB000000000099AAA", message)
	original := engine.Org.Objects["EmailMessageRelation"].Records[firstRelation]
	original.Fields["relationid"] = storage.IDValue(firstContact)
	original.Fields["RelationId"] = storage.NullValue()

	result := insertEmailRecipientLinkTestRow(engine, message, secondContact.ID)
	relations := engine.Org.Objects["EmailMessageRelation"].Records
	if !result.Success || result.ID == firstRelation || len(relations) != 2 {
		t.Fatalf("second insert: %+v, relations: %d", result, len(relations))
	}
	if relations[firstRelation].Fields["relationid"].ID != firstContact ||
		relations[firstRelation].Fields["RelationId"].Kind != storage.ValueNull || relations[result.ID].Fields["RelationId"].ID != secondContact.ID {
		t.Fatalf("insert changed the original recipient or lost the new one: %+v", relations)
	}
}

func TestEmailRecipientLinkSelectsStableRelation(t *testing.T) {
	const message storage.ID = "02s000000000001AAA"
	for i := range 32 {
		engine, recipient := emailRecipientLinkTestEngine(t, message)
		later := putEmailRecipientLinkTestRow(engine.Org, "0XB000000000098AAA", message)
		earlier := putEmailRecipientLinkTestRow(engine.Org, "0XB000000000097AAA", message)
		addressOnly := engine.Org.Objects["EmailMessageRelation"].Records[earlier]
		addressOnly.Fields["relationid"] = storage.NullValue()
		addressOnly.ExplicitNulls = map[string]bool{"relationid": true}
		engine.Org.Objects["EmailMessageRelation"].Records[earlier] = addressOnly
		result := insertEmailRecipientLinkTestRow(engine, message, recipient)
		relations := engine.Org.Objects["EmailMessageRelation"].Records
		if !result.Success || result.ID != earlier || len(relations) != 2 ||
			relations[earlier].Fields["RelationId"].ID != recipient ||
			relations[earlier].HasExplicitNull("RelationId") ||
			relations[later].Fields["RelationId"].ID != "" {
			t.Fatalf("iteration %d: insert %+v, want %s linked and %s untouched", i, result, earlier, later)
		}
	}
}

func emailRecipientLinkTestEngine(t *testing.T, messages ...storage.ID) (Engine, storage.ID) {
	t.Helper()
	org := storage.NewOrgState()
	org.APIVersion = "62.0"
	storage.EnsureDeterministicPlatformData(&org)
	for _, object := range []string{"EmailMessage", "EmailMessageRelation"} {
		storage.EnsureStandardObject(&org, object)
	}
	messageObject := org.Objects["EmailMessage"]
	for _, id := range messages {
		messageObject.PutRecord(id, storage.Record{ID: id, Object: "EmailMessage"})
	}
	org.Objects["EmailMessage"] = messageObject
	engine := NewEngine(&org)
	recipient := engine.Insert([]storage.Record{{Object: "Contact", Fields: map[string]storage.Value{
		"LastName": storage.StringValue("Recipient"),
		"Email":    storage.StringValue("recipient@example.invalid"),
	}}})[0]
	if !recipient.Success {
		t.Fatalf("contact insert: %+v", recipient)
	}
	return engine, recipient.ID
}

func putEmailRecipientLinkTestRow(org *storage.OrgState, id, message storage.ID) storage.ID {
	object := org.Objects["EmailMessageRelation"]
	object.PutRecord(id, storage.Record{Object: "EmailMessageRelation", ID: id, Fields: map[string]storage.Value{
		"EmailMessageId":  storage.IDValue(message),
		"RelationAddress": storage.StringValue("recipient@example.invalid"),
		"RelationType":    storage.StringValue("ToAddress"),
	}})
	org.Objects["EmailMessageRelation"] = object
	return id
}

func insertEmailRecipientLinkTestRow(engine Engine, message, recipient storage.ID) Result {
	return engine.Insert([]storage.Record{{Object: "EmailMessageRelation", Fields: map[string]storage.Value{
		"EmailMessageId": storage.IDValue(message),
		"RelationId":     storage.IDValue(recipient),
		"RelationType":   storage.StringValue("ToAddress"),
	}}})[0]
}

func TestEmailRecipientUpsertShortContactID(t *testing.T) {
	const short storage.ID = "00300000000000A"
	full := storage.ID(storage.ID18(string(short)))
	const recipientAddress = "recipient@example.invalid"
	const otherAddress = "other@example.invalid"
	upsert := func(target, ref storage.ID) (Result, bool, bool, map[storage.ID]storage.Record) {
		engine, originalContact := emailRecipientLinkTestEngine(t)
		contacts := engine.Org.Objects["Contact"]
		recipient := contacts.Records[originalContact].Clone()
		contacts.DeleteRecord(originalContact)
		recipient.ID = target
		contacts.PutRecord(recipient.ID, recipient)
		other := recipient.Clone()
		other.ID = short + "AAA"
		other.Fields["Email"] = storage.StringValue(otherAddress)
		contacts.PutRecord(other.ID, other)
		engine.Org.Objects["Contact"] = contacts

		message := engine.Insert([]storage.Record{{Object: "EmailMessage", Fields: map[string]storage.Value{
			"Subject":     storage.StringValue("Two recipients"),
			"FromAddress": storage.StringValue("sender@example.invalid"),
			"ToAddress":   storage.StringValue(recipientAddress + ";" + otherAddress),
			"Status":      storage.StringValue("3"),
		}}})[0]
		if !message.Success {
			t.Fatalf("email insert: %+v", message)
		}
		original := make(map[string]storage.ID)
		for id, row := range engine.Org.Objects["EmailMessageRelation"].Records {
			if row.Fields["RelationType"].String == "FromAddress" {
				continue
			}
			if row.Fields["RelationId"].ID != "" || row.Fields["EmailMessageId"].ID != message.ID ||
				row.Fields["RelationType"].String != "ToAddress" {
				t.Fatalf("unexpected automatic address row: %+v", row)
			}
			original[row.Fields["RelationAddress"].String] = id
		}
		first, second := original[recipientAddress], original[otherAddress]
		if len(original) != 2 || first == "" || second == "" ||
			len(engine.Org.Objects["EmailMessageRelation"].Records) != 3 {
			t.Fatalf("expected two To rows plus From row, got %v", original)
		}
		result := engine.Upsert([]storage.Record{{Object: "EmailMessageRelation", Fields: map[string]storage.Value{
			"EmailMessageId": storage.IDValue(message.ID), "RelationId": storage.IDValue(ref),
			"RelationType": storage.StringValue("ToAddress"),
		}}})[0]
		rows := engine.Org.Objects["EmailMessageRelation"].Records
		firstPresent := rows[first].ID == first && rows[first].Fields["RelationId"].ID == ""
		secondPresent := rows[second].ID == second && rows[second].Fields["RelationId"].ID == ""
		return result, firstPresent, secondPresent, rows
	}
	for _, pair := range [][2]storage.ID{{full, short}, {short, full}} {
		var correct int
		for range 128 {
			result, firstPresent, secondPresent, rows := upsert(pair[0], pair[1])
			if result.Success && result.UpsertCreated && !firstPresent && secondPresent && len(rows) == 3 &&
				storage.ID18(string(rows[result.ID].Fields["RelationId"].ID)) == string(full) &&
				rows[result.ID].Fields["RelationAddress"].String == recipientAddress {
				correct++
			}
		}
		if correct != 128 {
			t.Errorf("stored Contact %s and reference %s: %d of 128 upserts replaced the correct address", pair[0], pair[1], correct)
		}
	}
	for _, pair := range [][2]storage.ID{
		{short + "BBB", short}, {short + "BBB", full}, {short, short + "BBB"}, {short, "003000000ZZZZZZ"},
	} {
		result, firstPresent, secondPresent, rows := upsert(pair[0], pair[1])
		if result.Success || len(result.Errors) != 1 || result.Errors[0].StatusCode != "INVALID_CROSS_REFERENCE_KEY" ||
			!firstPresent || !secondPresent || len(rows) != 3 {
			t.Errorf("stored Contact %s and unresolved reference %s: expected cross-reference failure with both addresses intact, got %+v", pair[0], pair[1], result)
		}
	}
}

func TestInsertEmailMessageRelationNotifiesWhenLinkingRecipient(t *testing.T) {
	org := storage.NewOrgState()
	storage.EnsureDeterministicPlatformData(&org)
	for _, object := range []string{"Contact", "EmailMessage", "EmailMessageRelation"} {
		storage.EnsureStandardObject(&org, object)
	}
	engine := NewEngine(&org)
	address := storage.StringValue("recipient@example.invalid")
	contact := engine.Insert([]storage.Record{{Object: "Contact", Fields: map[string]storage.Value{
		"LastName": storage.StringValue("Recipient"), "Email": address,
	}}})[0]
	message := engine.Insert([]storage.Record{{Object: "EmailMessage", Fields: map[string]storage.Value{
		"Subject": storage.StringValue("Message"), "Status": storage.StringValue("3"), "ToAddress": address,
	}}})[0]
	if !contact.Success || !message.Success {
		t.Fatalf("setup inserts = %#v, %#v", contact, message)
	}
	var automaticID storage.ID
	for id := range org.Objects["EmailMessageRelation"].Records {
		automaticID = id
	}
	if automaticID == "" {
		t.Fatal("missing automatic recipient relation")
	}

	calls := 0
	engine.ChangeObserver = func(operation string, before, after storage.Record) {
		calls++
		if operation != "UPDATE" || before.ID != automaticID || after.ID != automaticID ||
			before.Fields["RelationId"].ID != "" || after.Fields["RelationId"].ID != contact.ID {
			t.Errorf("notification = %s, before %#v, after %#v", operation, before, after)
		}
	}
	linked := engine.Insert([]storage.Record{{Object: "EmailMessageRelation", Fields: map[string]storage.Value{
		"EmailMessageId": storage.IDValue(message.ID), "RelationId": storage.IDValue(contact.ID),
		"RelationType": storage.StringValue("ToAddress"),
	}}})[0]
	if !linked.Success || linked.ID != automaticID {
		t.Fatalf("relation insert = %#v, want reused ID %s", linked, automaticID)
	}
	if got := org.Objects["EmailMessageRelation"].Records[linked.ID].Fields["RelationId"].ID; got != contact.ID {
		t.Errorf("linked RelationId = %s, want %s", got, contact.ID)
	}
	if calls != 1 {
		t.Errorf("change notifications = %d, want 1", calls)
	}
}

const emailRecipientLookupBudget = 2 * time.Second

func putImportedEmailRecipientLinkTestRows(org *storage.OrgState, importedRows int) {
	messages := org.Objects["EmailMessage"]
	for i := 1; i <= importedRows; i++ {
		short := storage.ID(fmt.Sprintf("02s%012d", i))
		full := storage.ID(storage.ID18(string(short)))
		messages.PutRecord(full, storage.Record{Object: "EmailMessage", ID: full})
		relation := storage.ID(fmt.Sprintf("0XB%012dAAA", i))
		putEmailRecipientLinkTestRow(org, relation, short)
	}
	org.Objects["EmailMessage"] = messages
}

func TestEmailRecipientShortReferencesStayWithinLookupBudget(t *testing.T) {
	const target storage.ID = "02s000000090000AAA"
	const importedRows = 24000
	engine, recipient := emailRecipientLinkTestEngine(t, target)
	putImportedEmailRecipientLinkTestRows(engine.Org, importedRows)

	row := storage.Record{Object: "EmailMessageRelation", Fields: map[string]storage.Value{
		"EmailMessageId": storage.IDValue(target),
		"RelationId":     storage.IDValue(recipient),
		"RelationType":   storage.StringValue("ToAddress"),
	}}
	for _, route := range []struct {
		name  string
		write func([]storage.Record) []Result
	}{
		{"insert", engine.Insert},
		{"upsert", engine.Upsert},
	} {
		t.Run(route.name, func(t *testing.T) {
			started := time.Now()
			result := route.write([]storage.Record{row.Clone()})[0]
			elapsed := time.Since(started)
			if !result.Success || result.ID == "" {
				t.Fatalf("recipient write failed: %+v", result)
			}
			saved := engine.Org.Objects["EmailMessageRelation"].Records[result.ID]
			if saved.Fields["EmailMessageId"].ID != target || saved.Fields["RelationId"].ID != recipient {
				t.Fatal("recipient write did not save the target relation")
			}
			if elapsed > emailRecipientLookupBudget {
				t.Errorf("lookup across %d short references took %s, budget %s", importedRows, elapsed, emailRecipientLookupBudget)
			}
		})
	}
	if got := len(engine.Org.Objects["EmailMessageRelation"].Records); got != importedRows+2 {
		t.Fatalf("stored %d relations, want %d", got, importedRows+2)
	}
}

func TestEmailRecipientLinkShortMessageReferenceAfterRollback(t *testing.T) {
	const short storage.ID = "02s00000000000A"
	full := storage.ID(storage.ID18(string(short)))
	engine, recipient := emailRecipientLinkTestEngine(t, full)
	const importedRows = 24000
	putImportedEmailRecipientLinkTestRows(engine.Org, importedRows)
	// A higher ID keeps the matching relation from pruning the unrelated rows
	// from the lookup when map iteration encounters the match early.
	relation := putEmailRecipientLinkTestRow(engine.Org, "0XB000000090000AAA", short)
	engine.IsolationJournal = storage.NewIsolationJournal(engine.Org)
	mark := engine.IsolationJournal.Mark()
	if result := insertEmailRecipientLinkTestRow(engine, full, recipient); !result.Success || result.ID != relation {
		t.Fatalf("first link did not reuse the imported relation: %+v", result)
	}
	if err := engine.IsolationJournal.Rollback(mark); err != nil {
		t.Fatal(err)
	}
	started := time.Now()
	result := insertEmailRecipientLinkTestRow(engine, full, recipient)
	elapsed := time.Since(started)
	if !result.Success || result.ID != relation {
		t.Fatalf("link after rollback did not reuse the imported relation: %+v", result)
	}
	if elapsed > emailRecipientLookupBudget {
		t.Fatalf("relink after rollback across %d short references took %s, budget %s", importedRows, elapsed, emailRecipientLookupBudget)
	}
	t.Logf("relink after rollback took %s", elapsed)
	if result := insertEmailRecipientLinkTestRow(engine, full, recipient); !result.Success || result.ID == relation {
		t.Fatalf("subsequent insert reused the linked relation: %+v", result)
	}
}

func TestEmailRecipientLookupBudgetWithImportedShortReferences(t *testing.T) {
	const target storage.ID = "02s900000000001AAA"
	engine, recipient := emailRecipientLinkTestEngine(t, target)
	want := putEmailRecipientLinkTestRow(engine.Org, "0XB900000000001AAA", target[:15])
	messages := engine.Org.Objects["EmailMessage"]
	for i := range 5000 {
		id := storage.ID(fmt.Sprintf("02s%012dAAA", i))
		messages.PutRecord(id, storage.Record{ID: id, Object: "EmailMessage"})
		putEmailRecipientLinkTestRow(engine.Org, storage.ID(fmt.Sprintf("0XB%012dAAA", i)), id[:15])
	}
	engine.Org.Objects["EmailMessage"] = messages
	input := storage.Record{Object: "EmailMessageRelation", Fields: map[string]storage.Value{
		"EmailMessageId": storage.IDValue(target[:15]),
		"RelationId":     storage.IDValue(recipient),
		"RelationType":   storage.StringValue("ToAddress"),
	}}
	relations := engine.Org.Objects[input.Object]
	const budget = time.Second
	deadline := time.Now().Add(budget)
	for i := range 100 {
		id, _, _ := engine.findEmailMessageRecipient(relations, input)
		if id != want {
			t.Fatalf("lookup %d found %s, want %s", i, id, want)
		}
		if time.Now().After(deadline) {
			t.Fatalf("recipient lookup exceeded %v after %d lookups", budget, i+1)
		}
	}
}

func TestEmailRecipientIndexTracksInsertsAndRollback(t *testing.T) {
	org := storage.NewOrgState()
	storage.EnsureDeterministicPlatformData(&org)
	for _, name := range []string{"Contact", "EmailMessage", "EmailMessageRelation"} {
		storage.EnsureStandardObject(&org, name)
	}
	engine := NewEngine(&org)
	insert := func(record storage.Record) storage.ID {
		t.Helper()
		result := engine.Insert([]storage.Record{record})[0]
		if !result.Success {
			t.Fatalf("insert %s: %#v", record.Object, result)
		}
		return result.ID
	}
	address := storage.StringValue("recipient@example.invalid")
	contact := insert(storage.Record{Object: "Contact", Fields: map[string]storage.Value{
		"LastName": storage.StringValue("Recipient"), "Email": address,
	}})
	message := storage.Record{Object: "EmailMessage", Fields: map[string]storage.Value{
		"Subject": storage.StringValue("Message"), "Status": storage.StringValue("3"),
	}}
	withoutAddress := insert(message)
	// Warm the lookup against an existing record map before adding an automatic row.
	insert(storage.Record{Object: "EmailMessageRelation", Fields: map[string]storage.Value{
		"EmailMessageId": storage.IDValue(withoutAddress), "RelationType": storage.StringValue("ToAddress"),
		"RelationAddress": address,
	}})
	explicit := storage.Record{Object: "EmailMessageRelation", Fields: map[string]storage.Value{
		"EmailMessageId": storage.IDValue(withoutAddress), "RelationType": storage.StringValue("ToAddress"),
		"RelationId": storage.IDValue(contact),
	}}
	insert(explicit)
	warmedIndex := engine.RecordCreations.emailRecipients
	if warmedIndex == nil {
		t.Fatal("explicit insert did not build the recipient index")
	}

	message.Fields["ToAddress"] = address
	addressed := insert(message)
	var automaticID storage.ID
	for id, relation := range org.Objects["EmailMessageRelation"].Records {
		if relation.Fields["EmailMessageId"].ID == addressed {
			automaticID = id
			break
		}
	}
	if automaticID == "" {
		t.Fatal("missing automatic relation")
	}
	token, versioned := org.Objects["EmailMessageRelation"].RecordsToken()
	if !versioned || engine.RecordCreations.emailRecipients != warmedIndex || warmedIndex.token != token {
		t.Fatal("automatic relation insert did not advance the existing recipient index")
	}
	candidates := warmedIndex.byMessage[creationID(addressed)]
	if _, present := candidates[automaticID]; !present || len(candidates) != 1 {
		t.Fatalf("indexed candidates for %s = %v, want [%s]", addressed, candidates, automaticID)
	}

	engine.IsolationJournal = storage.NewIsolationJournal(&org)
	mark := engine.IsolationJournal.Mark()
	explicit.Fields["EmailMessageId"] = storage.IDValue(addressed[:15])
	if id := insert(explicit); id != automaticID {
		t.Fatalf("first link used %s, want %s", id, automaticID)
	}
	if err := engine.IsolationJournal.Rollback(mark); err != nil {
		t.Fatal(err)
	}
	if id := insert(explicit); id != automaticID {
		t.Fatalf("link after rollback used %s, want %s", id, automaticID)
	}
	if id := insert(explicit); id == automaticID {
		t.Fatal("linked relation was reused for a subsequent insert")
	}
}

func TestEmailRecipientLookupReusesIndexesAfterSQLiteReload(t *testing.T) {
	const target storage.ID = "02s900000000001AAA"
	engine, recipient := emailRecipientLinkTestEngine(t, target)
	want := putEmailRecipientLinkTestRow(engine.Org, "0XB900000000001AAA", target[:15])
	messages := engine.Org.Objects["EmailMessage"]
	for i := range 1024 {
		id := storage.ID(fmt.Sprintf("02s%012dAAA", i))
		messages.PutRecord(id, storage.Record{ID: id, Object: "EmailMessage"})
		putEmailRecipientLinkTestRow(engine.Org, storage.ID(fmt.Sprintf("0XB%012dAAA", i)), id[:15])
	}
	engine.Org.Objects["EmailMessage"] = messages
	store, err := storage.OpenSQLite(filepath.Join(t.TempDir(), "recipient.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	if err := store.Save(*engine.Org); err != nil {
		t.Fatal(err)
	}
	org, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	engine = NewEngine(&org)
	input := storage.Record{Object: "EmailMessageRelation", Fields: map[string]storage.Value{
		"EmailMessageId": storage.IDValue(target[:15]),
		"RelationId":     storage.IDValue(recipient),
		"RelationType":   storage.StringValue("ToAddress"),
	}}
	relations := org.Objects[input.Object]
	lookup := func() {
		t.Helper()
		if id, _, _ := engine.findEmailMessageRecipient(relations, input); id != want {
			t.Fatalf("found relation %s, want %s", id, want)
		}
	}

	lookup()
	recipientIndex := engine.RecordCreations.emailRecipients
	messageIndex := engine.RecordCreations.emailRecipientMessages
	if recipientIndex == nil || messageIndex == nil {
		t.Fatalf("indexes missing after first lookup: recipient=%t, message=%t", recipientIndex != nil, messageIndex != nil)
	}
	// Each full-table build creates a new snapshot. Allow one build per table.
	for i := range 100 {
		lookup()
		if engine.RecordCreations.emailRecipients != recipientIndex || engine.RecordCreations.emailRecipientMessages != messageIndex {
			t.Fatalf("lookup %d rebuilt an index for an unchanged table", i+2)
		}
	}
}
