package dml

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// Source: ../apextest/testdata/conformance/email_row_transactions/addresses.tsv.
// The same mailbox can occur under multiple roles. Within a role, case-only
// repeats retain their spelling and a later display expression replaces it.
func TestEmailMessageAddressRolesAndSpelling(t *testing.T) {
	const addr = "one@example.invalid"
	upper := strings.ToUpper(addr)
	const name = "Person A <" + addr + ">"
	const quoted = "\"Person B\" <" + addr + ">"
	emailTransactionFixture(t, func(t *testing.T, engine *Engine) {
		message := emailTransactionMessage("Roles", false)
		message.Fields["FromAddress"] = storage.StringValue(addr)
		message.Fields["ToAddress"] = storage.StringValue(" ; " + upper + " ,, " + addr)
		message.Fields["CcAddress"] = storage.StringValue(name + ";" + quoted)
		message.Fields["BccAddress"] = storage.StringValue(name + "," + addr)
		result := engine.Insert([]storage.Record{message})[0]
		if !result.Success {
			t.Fatalf("message: %+v", result)
		}
		var got []string
		for _, relation := range engine.Org.Objects["EmailMessageRelation"].Records {
			if relation.Fields["EmailMessageId"].ID != result.ID || relation.Fields["RelationId"].ID != "" {
				t.Fatalf("unexpected automatic relation: %+v", relation)
			}
			got = append(got, relation.Fields["RelationType"].String+"="+relation.Fields["RelationAddress"].String)
		}
		slices.Sort(got)
		want := []string{"BccAddress=" + addr, "CcAddress=" + quoted, "FromAddress=" + addr, "ToAddress=" + upper}
		if !slices.Equal(got, want) {
			t.Fatalf("relations = %v, want %v", got, want)
		}
	})
}

func TestEmailMessageInvalidAddressByRole(t *testing.T) {
	emailTransactionFixture(t, func(t *testing.T, engine *Engine) {
		for _, role := range []string{"FromAddress", "ToAddress", "CcAddress", "BccAddress"} {
			message := emailTransactionMessage(role, false)
			message.Fields[role] = storage.StringValue("bad")
			result := engine.Insert([]storage.Record{message})[0]
			want := "bad is not a valid email address."
			if role == "FromAddress" {
				want = "From Address: invalid email address: bad"
			}
			if result.StatusCode != "INVALID_EMAIL_ADDRESS" || !reflect.DeepEqual(result.Fields, []string{role}) || result.Error != want {
				t.Errorf("%s: %+v", role, result)
			}
		}
		if len(engine.Org.Objects["EmailMessage"].Records) != 0 || len(engine.Org.Objects["EmailMessageRelation"].Records) != 0 {
			t.Fatal("invalid messages or relations persisted")
		}
	})
}

func TestEmailMessageMixedAddressErrors(t *testing.T) {
	const valid = "one@example.invalid"
	const invalid = "INVALID_EMAIL_ADDRESS"
	const tooLong = "STRING_TOO_LONG"
	label := strings.Repeat("a", 61)
	long := "recipient@" + strings.Repeat(label+".", 3) + label
	for _, tc := range []struct {
		name  string
		input []string
		codes []string
	}{
		{"row errors before relation insert", []string{"bad", long, valid}, []string{invalid, tooLong, tooLong}},
		{"overlong address in a rejected row", []string{long + ";bad", valid}, []string{invalid, ""}},
		{"display names", []string{"<" + valid + ">", "\"Doe, Jane\" <" + valid + ">", "one @example.invalid", "one@internal", "one+tag@example.invalid"},
			[]string{"", invalid, invalid, invalid, ""}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			emailTransactionFixture(t, func(t *testing.T, engine *Engine) {
				var batch []storage.Record
				for _, address := range tc.input {
					row := emailTransactionMessage("Mixed", false)
					row.Fields["ToAddress"] = storage.StringValue(address)
					batch = append(batch, row)
				}
				wantStored := 0
				for i, result := range engine.Insert(batch) {
					_, stored := engine.Org.Objects["EmailMessage"].Records[result.ID]
					wantSaved := tc.codes[i] == ""
					if result.Success != wantSaved || stored != wantSaved || result.StatusCode != tc.codes[i] {
						t.Errorf("row %d: %+v (stored=%v)", i, result, stored)
					}
					if wantSaved {
						wantStored++
					}
				}
				if got := len(engine.Org.Objects["EmailMessageRelation"].Records); got != wantStored {
					t.Errorf("%d stored relations, want %d", got, wantStored)
				}
			})
		})
	}
}

// Native parent_precedence.apex: an incorrect parent type is row-local. Its
// address reaches recipient creation only when the parent validation passes.
func TestEmailMessageBatchParentPrecedesRecipients(t *testing.T) {
	label := strings.Repeat("a", 61)
	long := "recipient@" + strings.Repeat(label+".", 3) + label
	for _, sameRow := range []bool{true, false} {
		emailTransactionFixture(t, func(t *testing.T, engine *Engine) {
			account := storage.Record{Object: "Account", Fields: map[string]storage.Value{"Name": storage.StringValue("Control")}}
			accounts := engine.Insert([]storage.Record{account})
			if !accounts[0].Success {
				t.Fatal(accounts[0])
			}
			badParent := emailTransactionMessage("Wrong parent", true)
			badParent.Fields["ParentId"] = storage.IDValue(accounts[0].ID)
			neighbor := emailTransactionMessage("Neighbor", true)
			if sameRow {
				badParent.Fields["ToAddress"] = storage.StringValue(long)
			} else {
				neighbor.Fields["ToAddress"] = storage.StringValue(long)
			}
			batch := []storage.Record{account, badParent, neighbor, emailTransactionMessage("Valid", true), account}
			var observed []storage.ID
			engine.ChangeObserver = func(_ string, _, after storage.Record) { observed = append(observed, after.ID) }
			got := engine.Insert(batch)
			if !got[0].Success || got[1].StatusCode != "FIELD_INTEGRITY_EXCEPTION" || !got[4].Success {
				t.Fatalf("mixed insert: %+v", got)
			}
			wantChanges := []storage.ID{got[0].ID}
			for _, i := range []int{2, 3} {
				if sameRow {
					if !got[i].Success {
						t.Fatalf("invalid parent poisoned valid peer %d: %+v", i, got[i])
					}
					wantChanges = append(wantChanges, got[i].ID)
				} else if got[i].StatusCode != "STRING_TOO_LONG" {
					t.Fatalf("peer %d: %+v", i, got[i])
				}
			}
			wantChanges = append(wantChanges, got[4].ID)
			if !slices.Equal(observed, wantChanges) || len(engine.Org.Objects["Account"].Records) != 3 {
				t.Fatalf("changes = %v, want %v; %d Accounts stored", observed, wantChanges, len(engine.Org.Objects["Account"].Records))
			}
		})
	}
}

func TestEmailMessageBatchChecksAddressAfterBeforeSaveFlow(t *testing.T) {
	label := strings.Repeat("a", 61)
	long := "recipient@" + strings.Repeat(label+".", 3) + label
	const short = "okay@example.invalid"
	for _, tc := range []struct {
		name, input, replacement string
		success                  bool
	}{
		{"cleared length error", long, short, true},
		{"introduced length error", short, long, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			emailTransactionFixture(t, func(t *testing.T, engine *Engine) {
				engine.DeferAutomation = false
				messages := engine.Org.Objects["EmailMessage"]
				messages.Definition.FlowRules = []storage.FlowRule{{
					Name: "Change address", Active: true, TriggerType: "RecordBeforeSave", RecordTriggerType: "Create",
					Criteria:     []storage.WorkflowCriteriaItem{{Field: "Subject", Operation: "equals", Value: "Rewrite"}},
					FieldUpdates: []storage.WorkflowFieldUpdate{{Field: "ToAddress", LiteralValue: tc.replacement}},
				}}
				engine.Org.Objects["EmailMessage"] = messages
				row := emailTransactionMessage("Rewrite", true)
				row.Fields["ToAddress"] = storage.StringValue(tc.input)
				for _, result := range engine.Insert([]storage.Record{emailTransactionMessage("Sibling", true), row}) {
					if result.Success != tc.success || (!tc.success && result.StatusCode != "STRING_TOO_LONG") {
						t.Fatalf("post-flow insert: %+v", result)
					}
				}
				if len(engine.Org.Objects["EmailMessage"].Records) != len(engine.Org.Objects["EmailMessageRelation"].Records) {
					t.Fatal("stored message and recipient counts differ")
				}
			})
		})
	}
}
