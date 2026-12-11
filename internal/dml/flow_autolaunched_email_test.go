package dml

import (
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/testutil"
)

// An interview-run Flow resolves Send Email inputs from its own variables and
// formulas, and records an EmailMessage only when logEmailOnSend is true.
// The BLANKVALUE expression is a local formula variation.
func TestAutolaunchedFlowEmailSimpleUsesInterviewVariables(t *testing.T) {
	for api := range testutil.FlowCaptureAPIs {
		t.Run(api, func(t *testing.T) {
			checkAutolaunchedFlowEmailVariables(t, api)
		})
	}
}

func checkAutolaunchedFlowEmailVariables(t *testing.T, api string) {
	t.Helper()
	native := flowTextEmailNativeRows(t, api)
	for _, viaSubflow := range []bool{false, true} {
		for _, tc := range []struct {
			name, logSend, nativeSuffix string
			want                        int
		}{
			{"unlogged", "false", "false", 0},
			{"logged", "true", "formula", 1},
		} {
			name := tc.name
			nativePrefix := "direct"
			if viaSubflow {
				name += " subflow"
				nativePrefix = "subflow"
			}
			t.Run(name, func(t *testing.T) {
				rule := storage.FlowRule{
					Name: "ScalarEmail", Active: true, ProcessType: "AutoLaunchedFlow",
					Variables: []storage.FlowVariable{
						{Name: "bodyText", DataType: "String", IsInput: true},
						{Name: "bodyHtml", DataType: "String", IsInput: true},
					},
					Steps: []storage.FlowStep{{Kind: "action", Action: storage.FlowAction{
						Name: "Send", ActionType: "emailSimple", ActionName: "emailSimple",
						Inputs: []storage.WorkflowFieldUpdate{
							{Name: "emailSubject", SourceField: "bodyText"},
							{Name: "emailBody", Formula: "BLANKVALUE(bodyHtml, bodyText)"},
							{Name: "logEmailOnSend", LiteralValue: tc.logSend},
						},
					}}},
				}
				org := storage.NewOrgState()
				org.APIVersion = api
				run := rule
				if viaSubflow {
					child := rule
					child.Name = "ScalarEmailChild"
					org.Metadata.Flows = []storage.FlowRule{child}
					run = storage.FlowRule{
						Name: "ScalarEmailParent", Active: true, ProcessType: "AutoLaunchedFlow",
						Variables: rule.Variables,
						Steps: []storage.FlowStep{{Kind: "subflow", Subflow: storage.FlowSubflow{
							Name: "Call", FlowName: "ScalarEmailChild",
							InputAssignments: []storage.WorkflowFieldUpdate{
								{Name: "bodyText", SourceField: "bodyText"},
								{Name: "bodyHtml", SourceField: "bodyHtml"},
							},
						}}},
					}
				}
				engine := NewEngine(&org)
				_, err := engine.RunAutolaunchedFlowWithOutput(run, FlowInterviewInput{Scalars: map[string]storage.Value{
					"bodyText": storage.StringValue("plain"), "bodyHtml": storage.StringValue(""),
				}})
				if err != nil {
					t.Fatal(err)
				}
				records := org.Objects["EmailMessage"].Records
				if len(records) != tc.want {
					t.Fatalf("EmailMessage count = %d, want %d", len(records), tc.want)
				}
				nativeCase := nativePrefix + "_email_" + tc.nativeSuffix
				want := native[nativeCase].Count
				if want == nil {
					t.Fatalf("missing native email count for %s", nativeCase)
				}
				if len(records) != *want {
					t.Fatalf("EmailMessage count = %d, %s native count = %d", len(records), nativeCase, *want)
				}
				for _, record := range records {
					if got := record.Fields["TextBody"].String; got != "plain" {
						t.Fatalf("TextBody = %q, want plain", got)
					}
					if got := record.Fields["Subject"].String; got != "plain" {
						t.Fatalf("Subject = %q, want plain", got)
					}
				}
			})
		}
	}
}

func TestLoggedFlowEmailRetriesOccupiedRecipient(t *testing.T) {
	org, engine := emailTransactionEngine(false)
	occupied := occupyEmailRelation(t, org, 1)
	accountID := scopeInsert(t, engine, "Account", map[string]storage.Value{"Name": storage.StringValue("Flow parent")})
	rule := loggedFlowEmailRule(accountID, "Retry")
	err := engine.RunAutolaunchedFlow(rule, FlowInterviewInput{})
	if err == nil || !strings.Contains(err.Error(), "duplicate id "+string(occupied.ID)) {
		t.Fatalf("first send should report the occupied recipient, got %v", err)
	}
	if tasks, messages := len(org.Objects["Task"].Records), len(org.Objects["EmailMessage"].Records); tasks != 0 || messages != 0 {
		t.Fatalf("failed send left %d tasks and %d messages", tasks, messages)
	}
	if err := engine.RunAutolaunchedFlow(rule, FlowInterviewInput{}); err != nil {
		t.Fatalf("retry failed: %v", err)
	}
	tasks, messages, recipients := org.Objects["Task"].Records, org.Objects["EmailMessage"].Records, org.Objects["EmailMessageRelation"].Records
	if len(tasks) != 1 || len(messages) != 1 || len(recipients) != 2 {
		t.Fatalf("retry left %d tasks, %d messages, and %d recipients", len(tasks), len(messages), len(recipients))
	}
	message := messages[emailFixtureID(t, org, "EmailMessage", 1)]
	task := tasks[message.Fields["ActivityId"].ID]
	recipient := recipients[emailFixtureID(t, org, "EmailMessageRelation", 2)]
	if message.ID == "" || task.Fields["WhatId"].ID != accountID || message.Fields["RelatedToId"].ID != accountID || recipient.Fields["EmailMessageId"].ID != message.ID {
		t.Fatal("retry did not link the message, activity, and recipient")
	}
}

func loggedFlowEmailRule(accountID storage.ID, subject string) storage.FlowRule {
	action := storage.FlowAction{Name: "Send", ActionType: "emailSimple", Inputs: []storage.WorkflowFieldUpdate{
		{Name: "emailAddresses", LiteralValue: "recipient@example.com"},
		{Name: "relatedRecordId", LiteralValue: string(accountID)},
		{Name: "emailSubject", LiteralValue: subject},
		{Name: "logEmailOnSend", LiteralValue: "true"},
	}}
	return storage.FlowRule{Name: "LoggedEmail", Steps: []storage.FlowStep{{Kind: "action", Action: action}}}
}

func TestLoggedFlowEmailFreshEngine(t *testing.T) {
	org, engine := emailTransactionEngine(false)
	accountID := scopeInsert(t, engine, "Account", map[string]storage.Value{"Name": storage.StringValue("Flow parent")})
	rule := loggedFlowEmailRule(accountID, "Logged")
	for i := 0; i < 2; i++ {
		interview := NewEngine(org)
		// Both deferred and immediate automation must publish the generated IDs.
		interview.DeferAutomation = i == 1
		if err := interview.RunAutolaunchedFlow(rule, FlowInterviewInput{}); err != nil {
			t.Errorf("interview %d: %v", i+1, err)
		}
	}
	ordinary := NewEngine(org)
	scopeInsert(t, &ordinary, "Task", map[string]storage.Value{"Subject": storage.StringValue("Follow up")})
	if messages, tasks := len(org.Objects["EmailMessage"].Records), len(org.Objects["Task"].Records); messages != 2 || tasks != 3 {
		t.Fatalf("stored %d messages and %d tasks, want 2 and 3", messages, tasks)
	}
}
