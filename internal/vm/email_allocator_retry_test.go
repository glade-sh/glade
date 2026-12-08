package vm

import (
	"fmt"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestSendEmailRetriesOccupiedID(t *testing.T) {
	for _, object := range []string{"EmailMessage", "EmailMessageRelation"} {
		for _, atomic := range []bool{true, false} {
			t.Run(fmt.Sprintf("%s/atomic=%t", object, atomic), func(t *testing.T) {
				org := storage.NewOrgState()
				storage.EnsureStandardObject(&org, "EmailMessage")
				storage.EnsureStandardObject(&org, "EmailMessageRelation")
				machine := New(nil)
				machine.SetOrg(&org)
				gen := storage.NewRuntimeIDGeneratorForOrg(&org)
				id, err := gen.Next(object)
				if err != nil {
					t.Fatal(err)
				}
				imported := org.Objects[object]
				imported.PutRecord(id, storage.Record{ID: id, Object: object})
				org.Objects[object] = imported

				failure := `
					System.assertEquals('DUPLICATE_VALUE', String.valueOf(
						Messaging.sendEmail(messages, false)[0].getErrors()[0].getStatusCode()));`
				if atomic {
					failure = `
						try {
							Messaging.sendEmail(messages, true);
							System.assert(false, 'expected occupied ID');
						} catch (EmailException e) {
							System.assert(e.getMessage().contains('DUPLICATE_VALUE'), e.getMessage());
						}`
				}
				program, err := CompileAnonymous(`
					Messaging.SingleEmailMessage m = new Messaging.SingleEmailMessage();
					m.setToAddresses(new String[]{'retry@example.invalid'});
					m.setSubject('Retry');
					m.setPlainTextBody('Body');
					Messaging.SingleEmailMessage[] messages = new Messaging.SingleEmailMessage[]{m};` +
					failure + fmt.Sprintf(`
					System.assert(Messaging.sendEmail(messages, %t)[0].isSuccess(), 'retry failed');`, atomic))
				if err != nil {
					t.Fatal(err)
				}

				// The first pass runs in an enclosing journal. Rolling it back must
				// restore both the rows and the allocator's original collision behavior.
				outer := machine.beginDMLRollbackPoint(true, false)
				for pass := 0; pass < 2; pass++ {
					result, err := machine.Execute(program)
					if err != nil {
						t.Fatalf("pass %d: %v", pass, err)
					}
					if len(result.CapturedEmails) != 1 {
						t.Fatalf("captured %d emails, want 1", len(result.CapturedEmails))
					}
					for _, name := range []string{"EmailMessage", "EmailMessageRelation"} {
						want := 1
						if name == object {
							want++
						}
						if got := len(org.Objects[name].Records); got != want {
							t.Fatalf("%s rows = %d, want %d", name, got, want)
						}
					}
					if pass == 0 {
						if err := machine.restoreDMLRollbackPoint(outer); err != nil {
							t.Fatal(err)
						}
					}
				}
			})
		}
	}
}
