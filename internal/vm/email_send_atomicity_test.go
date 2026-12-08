package vm

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestSendEmailMailboxNativeConformance(t *testing.T) {
	data, err := os.ReadFile("testdata/conformance/send_email_mailbox/org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	caseData, err := os.ReadFile("testdata/conformance/send_email_mailbox/cases.tsv")
	if err != nil {
		t.Fatal(err)
	}
	cases := strings.Split(strings.TrimSpace(string(caseData)), "\n")
	rows := strings.Split(strings.TrimSpace(string(data)), "\n")
	if len(rows) != 79 || len(cases) != len(rows) || rows[0] != "api\troute\tfield\tcase\trecipient\toutcome\tcount" {
		t.Fatal("incomplete mailbox observations")
	}
	for i, row := range rows[1:] {
		fields := strings.Split(row, "\t")
		if len(fields) != 7 {
			t.Fatalf("invalid observation %q", row)
		}
		api, route, role, shape := fields[0], fields[1], fields[2], fields[3]
		expected, count := fields[5], fields[6]
		probe := strings.Split(cases[i+1], "\t")
		if len(probe) != 9 || probe[0] != strings.Join(fields[:4], "/") || probe[7] != expected || probe[8] != count {
			t.Fatalf("case does not match observation %q", row)
		}
		t.Run(strings.Join(fields[:4], "/"), func(t *testing.T) {

			send := `
				Messaging.SendEmailResult r = %s[0];
				String observed = 'success';
				if (!r.isSuccess()) {
					Messaging.SendEmailError e = r.getErrors()[0];
					observed = String.valueOf(e.getStatusCode());
					DETAIL
				}
			`
			detail := ""
			switch shape {
			case "short":
				detail = `observed += '|' + e.getMessage() + '|' + e.getFields().size();`
			case "oversized", "plain-oversized":
				send = `
					Messaging.SingleEmailMessage first = new Messaging.SingleEmailMessage();
					first.setToAddresses(new String[]{'first@example.invalid'});
					first.setSubject('Q2Long1');
					first.setPlainTextBody('Body');
					String observed = 'success';
					try {
						%s;
					} catch (Exception e) {
						observed = e.getTypeName() + '|' + e.getMessage();
					}
				`
			}
			source := fmt.Sprintf(`
				Messaging.SingleEmailMessage m = new Messaging.SingleEmailMessage();
				%s
				m.setSubject('Q2Long2');
				m.setPlainTextBody('Body');
			`, probe[5]) + fmt.Sprintf(strings.ReplaceAll(send, "DETAIL", detail), probe[6]) + fmt.Sprintf(`
				System.assertEquals('%s', observed);
				System.assertEquals(%s, [SELECT COUNT() FROM EmailMessageRelation WHERE RelationType='%sAddress']);
			`, expected, count, role)
			if expected != "success" {
				source += "System.assertEquals(0, [SELECT COUNT() FROM EmailMessage]);"
			}
			program, err := CompileAnonymousWithOptions(source, CompileOptions{APIVersion: api})
			if err != nil {
				t.Fatal(err)
			}
			machine := New(nil)
			org := storage.NewOrgState()
			storage.EnsureStandardObject(&org, "EmailMessage")
			storage.EnsureStandardObject(&org, "EmailMessageRelation")
			machine.SetOrg(&org)
			var result Result
			if route == "istest" {
				machine.EnableTestContext()
				result, err = machine.ExecuteTestInClass(program, "MailboxProbeTest")
			} else {
				result, err = machine.Execute(program)
			}
			if err != nil {
				t.Fatal(err)
			}
			if expected != "success" && len(result.CapturedEmails) != 0 {
				t.Fatalf("captured %d emails from rejected send", len(result.CapturedEmails))
			}
		})
	}
}
