package vm

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// NATIVE g2p_email/org.tsv:226-227 anonymous CC at API 66.0.
func TestSendEmailEmptySenderNeighbors(t *testing.T) {
	for _, tc := range []struct {
		name, api, wantError string
		saved, future        bool
		cc, bcc              bool
		allOrNothing         bool
		messageCount         int
	}{
		{name: "anonymous copy at API 66", api: "66.0", cc: true, wantError: "INVALID_CROSS_REFERENCE_KEY"},
		{name: "saved copy at API 67", api: "67.0", saved: true, cc: true},
		{name: "anonymous CC and BCC", api: "67.0", cc: true, bcc: true},
		{name: "explicit true", api: "67.0", cc: true, allOrNothing: true},
		{name: "multiple messages", api: "67.0", cc: true, messageCount: 2},
		{name: "future outside a test", api: "67.0", saved: true, future: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			org := storage.NewOrgState()
			storage.EnsureStandardObject(&org, "OrgWideEmailAddress")
			machine := New(nil)
			machine.SetOrg(&org)
			machine.currentMethod = Method{APIVersion: tc.api}
			if tc.saved {
				machine.currentClass = "Example"
				machine.currentMethod.ClassName = machine.currentClass
			}
			if tc.future {
				machine.currentAsyncKind = "Future"
				machine.currentMethod.Modifiers = []string{"future"}
			}
			message := newSingleEmailMessage()
			message.Fields["orgWideEmailAddressId"] = String("0D2000000000001")
			message.Fields["toAddresses"] = List(String("recipient@example.invalid"))
			message.Fields["subject"] = String("example")
			message.Fields["plainTextBody"] = String("example")
			if tc.cc {
				message.Fields["ccAddresses"] = List(String("copy@example.invalid"))
			}
			if tc.bcc {
				message.Fields["bccAddresses"] = List(String("blind@example.invalid"))
			}
			messages := make([]Value, max(tc.messageCount, 1))
			for i := range messages {
				messages[i] = message
			}
			result, err := machine.sendEmail([]Value{List(messages...), Bool(tc.allOrNothing)}, &Result{})
			if err != nil || len(result.Coll.GetList()) != len(messages) {
				t.Fatalf("response differs from main: %v (%v)", result, err)
			}
			for _, item := range result.Coll.GetList() {
				errors := item.Fields["errors"].Coll.GetList()
				if tc.wantError != "" {
					if item.Fields["success"].Bool || len(errors) != 1 || errors[0].Fields["statusCode"].Text != tc.wantError {
						t.Fatalf("want sender error %s, got %v", tc.wantError, item)
					}
				} else if !item.Fields["success"].Bool || len(errors) != 0 {
					t.Fatalf("send result differs from main: %v", item)
				}
			}
		})
	}
}
