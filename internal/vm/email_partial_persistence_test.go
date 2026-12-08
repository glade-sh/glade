package vm

import (
	"fmt"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestPartialSendEmailPersistenceFailures(t *testing.T) {
	label := strings.Repeat("a", 61)
	oversized := "recipient@" + strings.Join([]string{label, label, label, label}, ".")
	for _, tc := range []struct {
		name, recipient, status, message, field string
	}{
		{"oversized recipient", oversized, "STRING_TOO_LONG", "Relation Address: data value too large: " + oversized + " (max length=255)", "RelationAddress"},
		{"rejected activity", "rejected@example.invalid", "FIELD_CUSTOM_VALIDATION_EXCEPTION", "Activity rejected", "Subject"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			org := storage.NewOrgState()
			storage.EnsureDeterministicPlatformData(&org)
			for _, object := range []string{"Contact", "Task", "EmailMessage", "EmailMessageRelation"} {
				storage.EnsureStandardObject(&org, object)
			}
			task := org.Objects["Task"]
			task.Definition.ValidationRules = []storage.ValidationRule{{
				Name:                  "RejectActivity",
				Active:                true,
				ErrorConditionFormula: `Subject = "Email: Rejected"`,
				ErrorMessage:          "Activity rejected",
				ErrorDisplayField:     "Subject",
			}}
			org.Objects["Task"] = task
			machine := New(nil)
			machine.SetOrg(&org)
			program, err := CompileAnonymousWithOptions(fmt.Sprintf(`
				Contact target = new Contact(LastName='Target', Email='target@example.invalid');
				insert target;
				Messaging.SingleEmailMessage rejected = new Messaging.SingleEmailMessage();
				rejected.setTargetObjectId(target.Id);
				rejected.setToAddresses(new String[]{'%s'});
				rejected.setSubject('Rejected');
				rejected.setPlainTextBody('Body');
				Messaging.SingleEmailMessage accepted = new Messaging.SingleEmailMessage();
				accepted.setTargetObjectId(target.Id);
				accepted.setToAddresses(new String[]{'accepted@example.invalid'});
				accepted.setSubject('Accepted');
				accepted.setPlainTextBody('Body');
				Messaging.SendEmailResult[] results = Messaging.sendEmail(new Messaging.SingleEmailMessage[]{rejected, accepted}, false);
				System.assertEquals(2, results.size());
				System.assertEquals(false, results[0].isSuccess());
				System.assertEquals(1, results[0].getErrors().size());
				Messaging.SendEmailError failure = results[0].getErrors()[0];
				System.assertEquals('%s', String.valueOf(failure.getStatusCode()));
				System.assertEquals('%s', failure.getMessage());
				System.assertEquals('%s', failure.getFields()[0]);
				System.assert(results[1].isSuccess());
				System.assertEquals(1, [SELECT COUNT() FROM EmailMessage]);
				System.assertEquals('Accepted', [SELECT Subject FROM EmailMessage LIMIT 1].Subject);
				System.assertEquals(1, [SELECT COUNT() FROM EmailMessageRelation]);
				System.assertEquals('accepted@example.invalid', [SELECT RelationAddress FROM EmailMessageRelation LIMIT 1].RelationAddress);
				System.assertEquals(1, [SELECT COUNT() FROM Task]);
				System.assertEquals('Email: Accepted', [SELECT Subject FROM Task LIMIT 1].Subject);
			`, tc.recipient, tc.status, tc.message, tc.field), CompileOptions{APIVersion: "67.0"})
			if err != nil {
				t.Fatal(err)
			}
			result, err := machine.Execute(program)
			if err != nil {
				t.Fatal(err)
			}
			if len(result.CapturedEmails) != 1 || result.CapturedEmails[0].Subject != "Accepted" {
				t.Fatal("expected only the successful email to be captured")
			}
		})
	}
}
