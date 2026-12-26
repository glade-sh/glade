package vm

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// The success cases preserve the behavior of main; only the missing sender in
// a populated catalog is supported by the native absent_org_wide_email rows.
func TestSendEmailOrgWideSenderCatalogBoundary(t *testing.T) {
	const sender = storage.ID("0D2000000000001")
	const other = storage.ID("0D2000000000002")
	for _, tc := range []struct {
		name      string
		id        string
		records   map[storage.ID]storage.Record
		wantError bool
	}{
		{name: "unpopulated", id: string(sender)},
		{name: "existing", id: string(sender), records: map[storage.ID]storage.Record{sender: {ID: sender}}},
		{name: "deleted", id: string(sender), records: map[storage.ID]storage.Record{sender: {ID: sender, System: storage.SystemFields{IsDeleted: true}}}},
		{name: "missing with only unrelated deleted sender", id: string(sender), records: map[storage.ID]storage.Record{other: {ID: other, System: storage.SystemFields{IsDeleted: true}}}},
		{name: "missing in populated catalog", id: string(sender), records: map[storage.ID]storage.Record{other: {ID: other}}, wantError: true},
		{name: "other prefix", id: "001000000000001", records: map[storage.ID]storage.Record{other: {ID: other}}},
		{name: "malformed sender", id: "0D2bad", records: map[storage.ID]storage.Record{other: {ID: other}}},
		{name: "bad checksum", id: "0D2000000000001AAA", records: map[storage.ID]storage.Record{other: {ID: other}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			org := storage.NewOrgState()
			org.APIVersion = "67.0"
			storage.EnsureStandardObject(&org, "OrgWideEmailAddress")
			object := org.Objects["OrgWideEmailAddress"]
			object.Records = tc.records
			org.Objects["OrgWideEmailAddress"] = object
			assertion := "System.assertEquals(true, result.isSuccess());"
			if tc.wantError {
				assertion = `System.assertEquals(false, result.isSuccess());
System.assertEquals(1, result.getErrors().size());
System.assertEquals('INVALID_CROSS_REFERENCE_KEY', String.valueOf(result.getErrors()[0].getStatusCode()));
System.assertEquals('invalid cross reference id', result.getErrors()[0].getMessage());`
			}
			program, err := CompileAnonymous(fmt.Sprintf(`
Messaging.SingleEmailMessage message = new Messaging.SingleEmailMessage();
message.setToAddresses(new String[]{'recipient@example.invalid'});
message.setSubject('probe'); message.setPlainTextBody('probe');
message.setOrgWideEmailAddressId('%s');
Messaging.SendEmailResult result = Messaging.sendEmail(new Messaging.SingleEmailMessage[]{message}, false)[0];
%s`, tc.id, assertion))
			if err != nil {
				t.Fatal(err)
			}
			machine := New(nil)
			machine.SetOrg(&org)
			if _, err := machine.Execute(program); err != nil {
				t.Fatal(err)
			}
		})
	}
}

// Main accepts a missing sender for these overloads. Compare with the same
// message without a sender so each overload keeps that behavior independently.
func TestSendEmailOrgWideSenderUncapturedOverloadsMatchMain(t *testing.T) {
	for _, tc := range []struct {
		name  string
		extra []Value
	}{
		{name: "default"},
		{name: "all or nothing", extra: []Value{Bool(true)}},
		{name: "send options", extra: []Value{Object("Messaging.SendEmailOptions")}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			send := func(sender string) (Value, error) {
				org := storage.NewOrgState()
				storage.EnsureStandardObject(&org, "OrgWideEmailAddress")
				object := org.Objects["OrgWideEmailAddress"]
				const other = storage.ID("0D2000000000002")
				object.Records = map[storage.ID]storage.Record{other: {ID: other}}
				org.Objects["OrgWideEmailAddress"] = object
				machine := New(nil)
				machine.SetOrg(&org)
				message := newSingleEmailMessage()
				message.Fields["toAddresses"] = List(String("recipient@example.invalid"))
				message.Fields["subject"] = String("probe")
				message.Fields["plainTextBody"] = String("probe")
				if sender != "" {
					message.Fields["orgWideEmailAddressId"] = String(sender)
				}
				return machine.sendEmail(append([]Value{List(message)}, tc.extra...), &Result{})
			}
			want, err := send("")
			if err != nil {
				t.Fatalf("main control: %v", err)
			}
			got, err := send("0D2000000000001")
			if err != nil {
				t.Fatalf("missing sender differs from main: %v", err)
			}
			if len(want.Coll.GetList()) != 1 || !want.Coll.GetList()[0].Fields["success"].Bool || len(want.Coll.GetList()[0].Fields["errors"].Coll.GetList()) != 0 {
				t.Fatal("main control did not succeed without errors")
			}
			if len(got.Coll.GetList()) != 1 || !got.Coll.GetList()[0].Fields["success"].Bool || len(got.Coll.GetList()[0].Fields["errors"].Coll.GetList()) != 0 {
				t.Fatal("missing sender differs from main control")
			}
		})
	}
}

// These neighbors had no current-user activity error on the base tree.
func TestCurrentUserActivityUncapturedNeighborsMatchMain(t *testing.T) {
	for _, tc := range []struct {
		name      string
		api       string
		namespace string
		cc        bool
		sender    string
	}{
		{name: "anonymous API 68", api: "68.0", sender: "0D2000000000001"},
		{name: "namespaced", api: "67.0", namespace: "example", sender: "0D2000000000001"},
		{name: "copied recipient", api: "67.0", cc: true, sender: "0D2000000000001"},
		{name: "no sender", api: "67.0"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			org := storage.NewOrgState()
			org.Namespace = tc.namespace
			machine := New(nil)
			machine.SetOrg(&org)
			machine.currentMethod = Method{APIVersion: tc.api}
			message := newSingleEmailMessage()
			message.Fields["targetObjectId"] = String(string(storage.DefaultUserID))
			message.Fields["orgWideEmailAddressId"] = String(tc.sender)
			message.Fields["toAddresses"] = List(String("recipient@example.invalid"))
			if tc.cc {
				message.Fields["ccAddresses"] = List(String("copy@example.invalid"))
			}
			if got := machine.currentUserTargetActivityValidation(message, true, true); got.Kind != ValueNull {
				t.Fatalf("uncaptured neighbor differs from main: %v", got)
			}
		})
	}
}

// The API 68 anonymous send now has a captured error. The other neighbors keep their baseline behavior.
func TestSendEmailSenderCatalogNeighbors(t *testing.T) {
	for _, tc := range []struct {
		name, api, namespace                     string
		cc, twoTo, html, reply, existingTemplate bool
	}{
		{name: "API 68", api: "68.0"},
		{name: "namespace", api: "67.0", namespace: "example"},
		{name: "copied recipient", api: "67.0", cc: true},
		{name: "two recipients", api: "67.0", twoTo: true},
		{name: "HTML body", api: "67.0", html: true},
		{name: "reply-to address", api: "67.0", reply: true},
		{name: "existing template and address", api: "67.0", existingTemplate: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			org := storage.NewOrgState()
			org.Namespace = tc.namespace
			storage.EnsureStandardObject(&org, "OrgWideEmailAddress")
			object := org.Objects["OrgWideEmailAddress"]
			const other = storage.ID("0D2000000000002")
			object.Records = map[storage.ID]storage.Record{other: {ID: other}}
			org.Objects["OrgWideEmailAddress"] = object
			if tc.existingTemplate {
				storage.EnsureStandardObject(&org, "EmailTemplate")
				templates := org.Objects["EmailTemplate"]
				const templateID = storage.ID("00X000000000010AAA")
				templates.Records = map[storage.ID]storage.Record{templateID: {ID: templateID, Object: "EmailTemplate"}}
				org.Objects["EmailTemplate"] = templates
			}
			machine := New(nil)
			machine.SetOrg(&org)
			machine.currentMethod = Method{APIVersion: tc.api}
			message := newSingleEmailMessage()
			message.Fields["toAddresses"] = List(String("recipient@example.invalid"))
			if tc.cc {
				message.Fields["ccAddresses"] = List(String("copy@example.invalid"))
			}
			if tc.twoTo {
				message.Fields["toAddresses"] = List(String("recipient@example.invalid"), String("other@example.invalid"))
			}
			message.Fields["subject"] = String("probe")
			message.Fields["plainTextBody"] = String("probe")
			if tc.html {
				message.Fields["plainTextBody"] = Null
				message.Fields["htmlBody"] = String("<p>probe</p>")
			}
			if tc.reply {
				message.Fields["replyTo"] = String("reply@example.invalid")
			}
			if tc.existingTemplate {
				message.Fields["templateId"] = String("00X000000000010AAA")
			}
			message.Fields["orgWideEmailAddressId"] = String("0D2000000000001")
			got, err := machine.sendEmail([]Value{List(message), Bool(false)}, &Result{})
			if err != nil || len(got.Coll.GetList()) != 1 {
				t.Fatalf("unexpected send result: %v (%v)", got, err)
			}
			result := got.Coll.GetList()[0]
			errors := result.Fields["errors"].Coll.GetList()
			if tc.api == "68.0" {
				if result.Fields["success"].Bool || len(errors) != 1 || errors[0].Fields["statusCode"].Text != "INVALID_CROSS_REFERENCE_KEY" {
					t.Fatalf("expected missing sender error: %v", result)
				}
			} else if !result.Fields["success"].Bool || len(errors) != 0 {
				t.Fatalf("expected successful send: %v", result)
			}
		})
	}
}

// NATIVE current user and To address internal/apextest/testdata/conformance/g2p_email/org.tsv:2 anonymous 67.0
// NATIVE missing sender in populated catalog internal/apextest/testdata/conformance/g2p_email/org.tsv:3 anonymous 68.0
// NATIVE current user and To address internal/apextest/testdata/conformance/g2p_email/org.tsv:4-41 anonymous 50.0 through 68.0
// NATIVE missing sender in populated catalog internal/apextest/testdata/conformance/g2p_email/org.tsv:42-79 anonymous 50.0 through 68.0
func TestAnonymousEmailSenderNativeConformance(t *testing.T) {
	for _, tc := range []struct{ source, want string }{
		{"current_user_to", "INVALID_SAVE_AS_ACTIVITY_FLAG"},
		{"missing_sender", "INVALID_CROSS_REFERENCE_KEY"},
	} {
		t.Run(tc.source, func(t *testing.T) {
			source, err := os.ReadFile(filepath.Join("../apextest/testdata/conformance/g2p_email", tc.source+".apex"))
			if err != nil {
				t.Fatal(err)
			}
			for major := 50; major <= 68; major++ {
				api := fmt.Sprintf("%d.0", major)
				t.Run(api, func(t *testing.T) {
					org := storage.NewOrgState()
					org.APIVersion = api
					if tc.source == "missing_sender" {
						storage.EnsureStandardObject(&org, "OrgWideEmailAddress")
						object := org.Objects["OrgWideEmailAddress"]
						const other = storage.ID("0D2000000000002")
						object.Records = map[storage.ID]storage.Record{other: {ID: other, Object: "OrgWideEmailAddress"}}
						org.Objects["OrgWideEmailAddress"] = object
					}
					program, err := CompileAnonymousWithOptions(string(source), CompileOptions{APIVersion: api})
					if err != nil {
						t.Fatal(err)
					}
					machine := New(nil)
					machine.SetOrg(&org)
					result, err := machine.Execute(program)
					if err != nil {
						t.Fatal(err)
					}
					if len(result.Debug) != 1 || result.Debug[0] != "NEIGHBOR_RESULT=false:"+tc.want {
						t.Fatalf("native status %s, got %q", tc.want, result.Debug)
					}
				})
			}
		})
	}
}
