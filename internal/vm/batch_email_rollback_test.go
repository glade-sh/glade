package vm

import (
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/ir"
	"github.com/glade-sh/glade/internal/storage"
)

func TestDrainAsyncFailedBatchPhaseRollsBackEmail(t *testing.T) {
	for _, phase := range []string{"execute", "finish"} {
		t.Run(phase, func(t *testing.T) {
			machine := New(nil)
			org := storage.NewOrgState()
			machine.SetOrg(&org)
			compile := func(source string) ir.Program {
				t.Helper()
				p, err := CompileAnonymous(source)
				if err != nil {
					t.Fatal(err)
				}
				return p
			}
			bodies := map[string]string{"execute": rollbackTestEmail("execute"), "finish": rollbackTestEmail("finish")}
			bodies[phase] += "throw new IllegalArgumentException('batch phase failed');"
			context := []Param{{Name: "context", Type: "Database.BatchableContext"}}
			if err := machine.RegisterClass(Class{
				Name: "EmailBatch", Interfaces: []string{"Database.Batchable<Integer>"},
				Methods: map[string]Method{
					"start": {Name: "EmailBatch.start", ClassName: "EmailBatch", ReturnType: "Iterable<Integer>", Params: context,
						Program: compile("return new List<Integer>{1};")},
					"execute": {Name: "EmailBatch.execute", ClassName: "EmailBatch", ReturnType: "void",
						Params: append(context, Param{Name: "scope", Type: "List<Integer>"}), Program: compile(bodies["execute"])},
					"finish": {Name: "EmailBatch.finish", ClassName: "EmailBatch", ReturnType: "void", Params: context, Program: compile(bodies["finish"])},
				},
			}); err != nil {
				t.Fatal(err)
			}
			result, err := machine.Execute(compile("Database.executeBatch(new EmailBatch(), 1);"))
			if err != nil {
				t.Fatal(err)
			}
			if err := machine.DrainAsync(&result); err == nil || !strings.Contains(err.Error(), "batch phase failed") {
				t.Fatalf("drain error = %v", err)
			}
			want := 0
			if phase == "finish" {
				want = 1 // The successful execute has its own transaction.
			}
			rows := org.Objects["EmailMessage"].Records
			if got := len(rows); got != want {
				t.Fatalf("stored messages = %d, want %d", got, want)
			}
			for _, row := range rows {
				if got := row.Fields["Subject"].String; got != "execute" {
					t.Fatalf("surviving stored subject = %q, want execute", got)
				}
			}
			if got := len(machine.capturedEmails); got != want {
				t.Fatalf("captured emails = %d, want %d", got, want)
			}
			if want == 1 && machine.capturedEmails[0].Subject != "execute" {
				t.Fatalf("surviving captured subject = %q, want execute", machine.capturedEmails[0].Subject)
			}
		})
	}
}
