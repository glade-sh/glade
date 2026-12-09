package vm

import (
	"slices"
	"testing"
)

func TestCommittedDrainResultCarriesQueueableEmail(t *testing.T) {
	for _, api := range []string{"62.0", "67.0"} {
		t.Run(api, func(t *testing.T) {
			org := testDataOrg()
			machine := New(nil)
			machine.SetOrg(&org)
			registerQueueableWorkerForMethodTest(t, machine, "MailWorker", `
				Messaging.SingleEmailMessage message = new Messaging.SingleEmailMessage();
				message.setToAddresses(new String[]{'worker@example.invalid'});
				message.setSubject('From worker');
				message.setPlainTextBody('Body');
				Messaging.sendEmail(new Messaging.SingleEmailMessage[]{message});`)
			program, err := CompileAnonymousWithOptions(`System.enqueueJob(new MailWorker());`, CompileOptions{APIVersion: api})
			if err != nil {
				t.Fatal(err)
			}
			result, err := machine.Execute(program)
			if err != nil {
				t.Fatal(err)
			}
			if got := len(result.CapturedEmails); got != 0 {
				t.Fatalf("captures before drain = %d, want 0", got)
			}
			if err := machine.DrainCommittedAsync(&result, nil); err != nil {
				t.Fatal(err)
			}
			if got := len(machine.capturedEmails); got != 1 {
				t.Fatalf("VM captures after drain = %d, want 1", got)
			}
			if got := len(result.CapturedEmails); got != 1 {
				t.Fatalf("result captures after drain = %d, want 1", got)
			}
		})
	}
}

// Review finding: a run that queues only future methods drains them after the
// caller, and the run's result carries their email like a Queueable drain.
func TestDeferredFutureDrainResultCarriesEmail(t *testing.T) {
	for _, api := range []string{"62.0", "67.0"} {
		t.Run(api, func(t *testing.T) {
			org := testDataOrg()
			machine := New(nil)
			machine.SetOrg(&org)
			machine.EnableDeferredFutures()
			body, err := CompileAnonymousWithOptions(`
				Messaging.SingleEmailMessage message = new Messaging.SingleEmailMessage();
				message.setToAddresses(new String[]{'future@example.invalid'});
				message.setSubject('From future');
				message.setPlainTextBody('Body');
				Messaging.sendEmail(new Messaging.SingleEmailMessage[]{message});
				System.debug('future ran');`, CompileOptions{APIVersion: api})
			if err != nil {
				t.Fatal(err)
			}
			if err := machine.RegisterClass(Class{
				Name: "MailFuture",
				Methods: map[string]Method{"send": {
					Name: "MailFuture.send", ClassName: "MailFuture", ReturnType: "void", IsStatic: true,
					Modifiers: []string{"future"}, Program: body,
				}},
			}); err != nil {
				t.Fatal(err)
			}
			program, err := CompileAnonymousWithOptions(`MailFuture.send();`, CompileOptions{APIVersion: api})
			if err != nil {
				t.Fatal(err)
			}
			result, err := machine.Execute(program)
			if err != nil {
				t.Fatal(err)
			}
			if got := len(result.CapturedEmails); got != 0 {
				t.Fatalf("captures before drain = %d, want 0", got)
			}
			if ran, err := machine.DrainDeferredFutures(&result); err != nil || !ran {
				t.Fatalf("deferred future drain: ran = %t, err = %v", ran, err)
			}
			if got := len(result.CapturedEmails); got != 1 || result.CapturedEmails[0].Subject != "From future" {
				t.Fatalf("result captures after drain = %#v, want the future's email", result.CapturedEmails)
			}
			if !slices.Contains(result.Debug, "future ran") {
				t.Fatalf("result debug after drain = %v, want the future's output", result.Debug)
			}
		})
	}
}
