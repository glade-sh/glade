package dml

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func emailTransactionEngine(ambient bool) (*storage.OrgState, *Engine) {
	org := storage.NewOrgState()
	storage.EnsureDeterministicPlatformData(&org)
	for _, object := range []string{"EmailMessage", "EmailMessageRelation", "Case", "Contact"} {
		storage.EnsureStandardObject(&org, object)
	}
	engine := NewEngine(&org)
	engine.DeferAutomation = true
	if ambient {
		engine.IsolationJournal = storage.NewIsolationJournal(&org)
	}
	return &org, &engine
}

func transactionMessage(subject string, addressed bool) storage.Record {
	row := storage.Record{Object: "EmailMessage", Fields: map[string]storage.Value{
		"Status": storage.StringValue("3"), "Subject": storage.StringValue(subject),
	}}
	if addressed {
		row.Fields["ToAddress"] = storage.StringValue("recipient@example.invalid")
		row.Fields["ToIds"] = storage.ListValue(storage.IDValue(storage.DefaultUserID))
	}
	return row
}

// Reserve a particular generated ID without advancing the engine's allocator.
func emailFixtureID(t *testing.T, org *storage.OrgState, object string, sequence uint64) storage.ID {
	t.Helper()
	gen := storage.NewRuntimeIDGeneratorForOrg(org)
	gen.Sequences[object] = sequence - 1
	id, err := gen.Next(object)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func occupyEmailRelation(t *testing.T, org *storage.OrgState, slot uint64) storage.Record {
	t.Helper()
	id := emailFixtureID(t, org, "EmailMessageRelation", slot)
	row := storage.Record{Object: "EmailMessageRelation", ID: id}
	object := org.Objects[row.Object]
	object.PutRecord(id, row)
	org.Objects[row.Object] = object
	return row
}

func TestEmailMessageTransactionOccupiedRelation(t *testing.T) {
	for _, mode := range []string{"standalone", "ambient"} {
		for _, retry := range []string{"same batch", "fresh engine"} {
			t.Run(mode+"/"+retry, func(t *testing.T) {
				org, engine := emailTransactionEngine(mode == "ambient")
				occupied := occupyEmailRelation(t, org, 2)
				rows := []storage.Record{transactionMessage("First", true), transactionMessage("Failed", true), transactionMessage("Retry", true)}
				var observed []storage.ID
				observe := func(_ string, _, after storage.Record) {
					if after.Object == "EmailMessage" {
						observed = append(observed, after.ID)
					}
				}
				engine.ChangeObserver = observe
				var results []Result
				if retry == "same batch" {
					results = engine.Insert(rows)
				} else {
					results = engine.Insert(rows[:2])
					journal := engine.IsolationJournal
					fresh := NewEngine(org)
					engine = &fresh
					engine.IsolationJournal = journal
					engine.DeferAutomation = true
					engine.ChangeObserver = observe
					results = append(results, engine.Insert(rows[2:])...)
				}
				if !results[0].Success || results[1].Success || results[1].StatusCode != "DUPLICATE_VALUE" || !results[2].Success {
					t.Fatalf("row results = %+v", results)
				}
				wantIDs := []storage.ID{emailFixtureID(t, org, "EmailMessage", 1), emailFixtureID(t, org, "EmailMessage", 2)}
				if results[0].ID != wantIDs[0] || results[2].ID != wantIDs[1] || !reflect.DeepEqual(observed, wantIDs) {
					t.Errorf("successful message IDs = [%s %s], observed %v, want %v", results[0].ID, results[2].ID, observed, wantIDs)
				}
				messages, relations := org.Objects["EmailMessage"].Records, org.Objects["EmailMessageRelation"].Records
				if len(messages) != 2 || messages[wantIDs[1]].Fields["Subject"].String != "Retry" || len(relations) != 3 || !reflect.DeepEqual(relations[occupied.ID], occupied) {
					t.Fatalf("unexpected stored rows: messages=%d relations=%d, retry subject=%q", len(messages), len(relations), messages[wantIDs[1]].Fields["Subject"].String)
				}
				for i, slot := range []uint64{1, 3} {
					rel := relations[emailFixtureID(t, org, "EmailMessageRelation", slot)]
					if rel.Fields["EmailMessageId"].ID != wantIDs[i] {
						t.Errorf("relation in slot %d links to %s, want %s", slot, rel.Fields["EmailMessageId"].ID, wantIDs[i])
					}
				}
			})
		}
	}
}

func TestEmailMessageTransactionSummaryUpdates(t *testing.T) {
	for _, mode := range []string{"standalone", "ambient"} {
		for _, previous := range []bool{false, true} {
			name := "new parent update"
			if previous {
				name = "previously queued parent update"
			}
			t.Run(mode+"/"+name, func(t *testing.T) {
				org, engine := emailTransactionEngine(mode == "ambient")
				cases := org.Objects["Case"]
				cases.Definition.Fields["EmailCount__c"] = storage.Field{APIName: "EmailCount__c", Type: storage.FieldSummary, SummaryOperation: "count", SummaryForeignKey: "EmailMessage.ParentId"}
				org.Objects["Case"] = cases
				parent := engine.Insert([]storage.Record{{Object: "Case", Fields: map[string]storage.Value{"Subject": storage.StringValue("Count email")}}})[0]
				if !parent.Success {
					t.Fatal(parent)
				}
				message := transactionMessage("Counted", false)
				message.Fields["ParentId"] = storage.IDValue(parent.ID)
				wantCount := int64(0)
				if previous {
					if result := engine.Insert([]storage.Record{message})[0]; !result.Success {
						t.Fatal(result)
					}
					wantCount = 1
				}
				occupyEmailRelation(t, org, 1)
				failed := transactionMessage("Failed", true)
				failed.Fields["ParentId"] = storage.IDValue(parent.ID)
				if result := engine.Insert([]storage.Record{failed})[0]; result.Success || result.StatusCode != "DUPLICATE_VALUE" {
					t.Fatal(result)
				}
				if got := org.Objects["Case"].Records[parent.ID].Fields["EmailCount__c"].Integer; got != wantCount {
					t.Errorf("stored count = %d, want %d", got, wantCount)
				}
				updates := engine.TakeSummaryUpdates()
				if len(updates) != int(wantCount) {
					t.Fatalf("%d pending parent updates, want %d", len(updates), wantCount)
				}
				if previous && (updates[0].After.ID != parent.ID || updates[0].After.Fields["EmailCount__c"].Integer != 1) {
					t.Errorf("pending parent update contains failed child: %+v", updates[0])
				}
			})
		}
	}
}

func TestEmailMessageTransactionDuplicateReportOwnership(t *testing.T) {
	for _, mode := range []string{"standalone", "ambient"} {
		t.Run(mode, func(t *testing.T) {
			org, engine := emailTransactionEngine(mode == "ambient")
			messages := org.Objects["EmailMessage"]
			messages.Definition.DuplicateRules = []storage.DuplicateRule{{
				Object: "EmailMessage", Name: "Subject", Active: true, ActionOnInsert: "Allow", OperationsOnInsert: []string{"Report"},
				MatchRules: []storage.MatchingRule{{Object: "EmailMessage", Name: "BySubject", Status: "Active", Items: []storage.MatchingRuleItem{{Field: "Subject", Method: "Exact", BlankBehavior: "NullNotAllowed"}}}},
			}}
			org.Objects["EmailMessage"] = messages
			engine.Options.EnforceDuplicateRules = true
			original := engine.Insert([]storage.Record{transactionMessage("Match", false)})[0]
			if !original.Success {
				t.Fatal(original)
			}
			occupyEmailRelation(t, org, 1)
			results := engine.Insert([]storage.Record{transactionMessage("Match", false), transactionMessage("Match", true), transactionMessage("Unrelated", false)})
			if !results[0].Success || results[1].Success || results[1].StatusCode != "DUPLICATE_VALUE" || !results[2].Success {
				t.Fatalf("row results = %+v", results)
			}
			reports := engine.TakeDuplicateReports()
			if len(reports) != 1 || reports[0].RecordID != results[0].ID || len(reports[0].Matches) != 1 || reports[0].Matches[0].ID != original.ID {
				t.Errorf("expected one report for committed match %s; got %+v", results[0].ID, reports)
			}
			if engine.RecordCreations.InsertedAsDuplicate(results[2].ID) {
				t.Error("unrelated message inherited the rolled-back duplicate marker")
			}
			if results[2].ID != emailFixtureID(t, org, "EmailMessage", 3) {
				t.Errorf("unrelated row did not reuse the failed message ID: %s", results[2].ID)
			}
		})
	}
}

func TestEmailMessageTransactionExactRecipientLink(t *testing.T) {
	org, engine := emailTransactionEngine(false)
	insert := func(row storage.Record) storage.ID {
		t.Helper()
		r := engine.Insert([]storage.Record{row})[0]
		if !r.Success {
			t.Fatal(r)
		}
		return r.ID
	}
	address := storage.StringValue("recipient@example.invalid")
	contact := insert(storage.Record{Object: "Contact", Fields: map[string]storage.Value{
		"LastName": storage.StringValue("Recipient"), "Email": address,
	}})
	// Imported fixtures can contain opaque 18-character IDs with the same
	// first 15 characters. The explicit relation names an exact stored row.
	first := storage.ID(storage.ID18(string(emailFixtureID(t, org, "EmailMessage", 1))))
	second := first[:15] + "XYZ"
	if len(first) != 18 || len(second) != 18 || first == second {
		t.Fatal("fixture requires distinct 18-character message IDs")
	}
	messages := org.Objects["EmailMessage"]
	for _, id := range []storage.ID{first, second} {
		msg := transactionMessage("Imported", false)
		msg.ID = id
		messages.PutRecord(id, msg)
	}
	org.Objects["EmailMessage"] = messages
	auto := insert(storage.Record{Object: "EmailMessageRelation", Fields: map[string]storage.Value{
		"EmailMessageId": storage.IDValue(first), "RelationType": storage.StringValue("ToAddress"), "RelationAddress": address,
	}})
	explicit := storage.Record{Object: "EmailMessageRelation", Fields: map[string]storage.Value{
		"EmailMessageId": storage.IDValue(second), "RelationType": storage.StringValue("ToAddress"), "RelationId": storage.IDValue(contact),
	}}
	created := insert(explicit)
	if created == auto || org.Objects["EmailMessageRelation"].Records[created].Fields["EmailMessageId"].ID != second ||
		org.Objects["EmailMessageRelation"].Records[auto].Fields["RelationId"].ID != "" {
		t.Fatal("explicit relation linked a different message sharing its first 15 characters")
	}
	explicit.Fields["EmailMessageId"] = storage.IDValue(first)
	if linked := insert(explicit); linked != auto || org.Objects["EmailMessageRelation"].Records[auto].Fields["RelationId"].ID != contact {
		t.Fatal("explicit relation failed to link the address-only row on its exact message")
	}
}

func TestEmailMessageTransactionPartialRecipientRollback(t *testing.T) {
	for _, mode := range []string{"standalone", "ambient"} {
		t.Run(mode, func(t *testing.T) {
			org, engine := emailTransactionEngine(mode == "ambient")
			var observedRelations []storage.ID
			engine.ChangeObserver = func(_ string, _, after storage.Record) {
				if after.Object == "EmailMessageRelation" {
					observedRelations = append(observedRelations, after.ID)
				}
			}
			bad := transactionMessage("Invalid second address", false)
			bad.Fields["ToAddress"] = storage.StringValue("first@example.invalid;" + "recipient@" + strings.Repeat(strings.Repeat("a", 61)+".", 3) + strings.Repeat("d", 61))
			result := engine.Insert([]storage.Record{bad})[0]
			if result.Success || result.StatusCode != "STRING_TOO_LONG" || !reflect.DeepEqual(result.Fields, []string{"RelationAddress"}) {
				t.Fatalf("long second address: %+v", result)
			}
			if len(org.Objects["EmailMessage"].Records) != 0 || len(org.Objects["EmailMessageRelation"].Records) != 0 ||
				len(observedRelations) != 0 || org.IDSequences["EmailMessage"] != 0 || org.IDSequences["EmailMessageRelation"] != 0 {
				t.Fatal("failed second address retained a message, relation, observer notification, or sequence")
			}
			ok := transactionMessage("First committed", true)
			result = engine.Insert([]storage.Record{ok})[0]
			relation := org.Objects["EmailMessageRelation"].Records[emailFixtureID(t, org, "EmailMessageRelation", 1)]
			if !result.Success || result.ID != emailFixtureID(t, org, "EmailMessage", 1) || relation.Fields["EmailMessageId"].ID != result.ID {
				t.Fatalf("retry did not reuse rolled-back message and relation IDs: %+v, relation %s", result, relation.ID)
			}
		})
	}
}

func TestEmailMessageTransactionBatchSnapshotBudget(t *testing.T) {
	for _, tc := range []struct {
		name         string
		address      string
		maxSnapshots uint64
	}{
		{"addressed", "recipient@example.invalid", 1},
		{"empty recipients", "", 0},
		{"empty address list", " , ; \t", 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			org := storage.NewOrgState()
			storage.EnsureDeterministicPlatformData(&org)
			storage.EnsureStandardObject(&org, "EmailMessage")
			engine := NewEngine(&org)
			rows := make([]storage.Record, 200)
			for i := range rows {
				rows[i] = transactionMessage("Budget", true)
				rows[i].Fields["ToAddress"] = storage.StringValue(tc.address)
			}
			storage.ResetCloneStats()
			for i, result := range engine.Insert(rows) {
				if !result.Success {
					t.Fatalf("row %d: %+v", i, result)
				}
			}
			if got := storage.SnapshotCloneStats().CloneRollbackSnapshotCalls; uint64(got) > tc.maxSnapshots {
				t.Errorf("full snapshots = %d, maximum %d", got, tc.maxSnapshots)
			}
			if tc.maxSnapshots == 0 {
				if _, exists := org.Objects["EmailMessageRelation"]; exists {
					t.Error("blank address prepared relation schema")
				}
			} else if len(org.Objects["EmailMessageRelation"].Records) != len(rows) {
				t.Error("missing automatic relations after lazy schema preparation")
			}
			if engine.IsolationJournal != nil {
				t.Error("row journal outlived insert")
			}
		})
	}
}

func TestEmailMessageTransactionReusesHolesBeforeOccupiedRelation(t *testing.T) {
	for _, ambient := range []bool{false, true} {
		org, e := emailTransactionEngine(ambient)
		occupied := occupyEmailRelation(t, org, 3)
		// An imported row can use either spelling of this generated ID.
		if ambient {
			relations := org.Objects["EmailMessageRelation"]
			relations.DeleteRecord(occupied.ID)
			occupied.ID = storage.ID(storage.ID18(string(occupied.ID)))
			relations.PutRecord(occupied.ID, occupied)
			org.Objects["EmailMessageRelation"] = relations
		}
		msg := transactionMessage("Multiple recipients", false)
		msg.Fields["ToAddress"] = storage.StringValue("a@example.invalid;b@example.invalid;c@example.invalid")
		if result := e.Insert([]storage.Record{msg})[0]; result.Success || result.StatusCode != "DUPLICATE_VALUE" {
			t.Fatalf("initial collision: %+v", result)
		}
		if got := len(org.Objects["EmailMessageRelation"].Records); got != 1 {
			t.Fatalf("after rollback: got %d relations", got)
		}
		retry := NewEngine(org)
		retry.IsolationJournal = e.IsolationJournal
		result := retry.Insert([]storage.Record{msg})[0]
		if !result.Success {
			t.Fatal(result)
		}
		rows := org.Objects["EmailMessageRelation"].Records
		for _, n := range []uint64{1, 2, 4} {
			row := rows[emailFixtureID(t, org, "EmailMessageRelation", n)]
			if row.Fields["EmailMessageId"].ID != result.ID {
				t.Errorf("relation sequence %d not used by committed message", n)
			}
		}
		if !reflect.DeepEqual(rows[occupied.ID], occupied) {
			t.Fatal("occupied relation changed")
		}
	}
}

func TestEmailMessageTransactionOuterRollback(t *testing.T) {
	for _, mode := range []string{"standalone", "ambient"} {
		t.Run(mode, func(t *testing.T) {
			org, e := emailTransactionEngine(mode == "ambient")
			cases := org.Objects["Case"]
			cases.Definition.Fields["Count__c"] = storage.Field{APIName: "Count__c", Type: storage.FieldSummary, SummaryOperation: "count", SummaryForeignKey: "EmailMessage.ParentId"}
			org.Objects["Case"] = cases
			parent := e.Insert([]storage.Record{{Object: "Case", Fields: map[string]storage.Value{"Subject": storage.StringValue("Parent")}}})[0]
			if !parent.Success {
				t.Fatal(parent)
			}
			stop := errors.New("abort after addressed insert")
			mark := e.IsolationJournal.Mark()
			msg := transactionMessage("Addressed", true)
			msg.Fields["ParentId"] = storage.IDValue(parent.ID)
			err := e.WithTransaction(func(tx *Engine) error {
				if result := tx.Insert([]storage.Record{msg})[0]; !result.Success {
					t.Fatal(result)
				}
				return stop
			})
			if err != stop || len(e.TakeSummaryUpdates()) != 0 || e.IsolationJournal.Mark() != mark {
				t.Fatalf("outer rollback retained queued work or journal entries (error %v)", err)
			}
			if len(org.Objects["EmailMessage"].Records) != 0 || len(org.Objects["EmailMessageRelation"].Records) != 0 ||
				org.Objects["Case"].Records[parent.ID].Fields["Count__c"].Integer != 0 {
				t.Fatal("outer rollback retained a derived row or rollup")
			}
			if saved := e.Insert([]storage.Record{msg})[0]; !saved.Success || saved.ID != emailFixtureID(t, org, "EmailMessage", 1) {
				t.Fatalf("retry after outer rollback: %+v", saved)
			}
		})
	}
}

func TestEmailMessageTransactionLazySchemaRollback(t *testing.T) {
	for _, mode := range []string{"standalone", "ambient"} {
		t.Run(mode, func(t *testing.T) {
			org := storage.NewOrgState()
			storage.EnsureDeterministicPlatformData(&org)
			storage.EnsureStandardObject(&org, "EmailMessage")
			e := NewEngine(&org)
			if mode == "ambient" {
				e.IsolationJournal = storage.NewIsolationJournal(&org)
			}
			msg := transactionMessage("Temporary", false)
			msg.Fields["ToAddress"] = storage.StringValue("first@example.invalid;" + "recipient@" + strings.Repeat(strings.Repeat("a", 61)+".", 3) + strings.Repeat("d", 61))
			r := e.Insert([]storage.Record{msg})[0]
			if r.Success || r.StatusCode != "STRING_TOO_LONG" {
				t.Fatal(r)
			}
			if _, ok := org.Objects["EmailMessageRelation"]; ok {
				t.Fatal("failed message left recipient schema installed")
			}
		})
	}
}

func TestEmailMessageInsertValidatesSubjectAfterBeforeSaveFlow(t *testing.T) {
	org, engine := emailTransactionEngine(false)
	engine.DeferAutomation = false
	messages := org.Objects["EmailMessage"]
	messages.Definition.FlowRules = []storage.FlowRule{{
		Name: "ShortenSubject", Active: true, TriggerType: "RecordBeforeSave",
		FieldUpdates: []storage.WorkflowFieldUpdate{{Field: "Subject", LiteralValue: "Corrected"}},
	}}
	org.Objects["EmailMessage"] = messages

	overlong := strings.Repeat("s", 3001)
	for _, batch := range [][]storage.Record{
		{transactionMessage(overlong, false)},
		{transactionMessage("Sibling", false), transactionMessage(overlong, false)},
	} {
		for i, result := range engine.Insert(batch) {
			if !result.Success {
				t.Fatalf("batch of %d, row %d: %s", len(batch), i, result.StatusCode)
			}
			if got := org.Objects["EmailMessage"].Records[result.ID].Fields["Subject"].String; got != "Corrected" {
				t.Fatalf("stored Subject = %q", got)
			}
		}
	}
}

func TestEmailMessageTransactionOuterJournalRollsBackCollisionRepair(t *testing.T) {
	org, engine := emailTransactionEngine(true)
	imported := occupyEmailRelation(t, org, 1)
	rows := []storage.Record{transactionMessage("Addressed", true)}
	mark := engine.IsolationJournal.Mark()

	if got := engine.Insert(rows)[0]; got.StatusCode != "DUPLICATE_VALUE" {
		t.Fatalf("initial collision = %+v", got)
	}
	if err := engine.IsolationJournal.Rollback(mark); err != nil {
		t.Fatal(err)
	}
	if got := engine.Insert(rows)[0]; got.StatusCode != "DUPLICATE_VALUE" {
		t.Fatalf("collision after outer rollback = %+v", got)
	}
	if got := org.Objects["EmailMessageRelation"].Records[imported.ID]; !reflect.DeepEqual(got, imported) {
		t.Fatalf("imported relation changed after retry: %+v", got)
	}
	if got := engine.Insert(rows)[0]; !got.Success {
		t.Fatalf("retry without outer rollback = %+v", got)
	}
}
