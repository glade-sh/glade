package vm

import (
	"github.com/glade-sh/glade/internal/ir"
	"strings"
	"testing"
)

// Jobs between barriers follow the rank rule the async_stop_order,
// async_stop_mix, async_stop_boundary and async_stop_shape rows establish. A
// delayed Queueable and a schedule before startTest follow it too. The other
// expected strings are local consequences of that rule, not captures.
//
// NATIVE a delay and a schedule before startTest ../apextest/testdata/conformance/test-late-jobs/org.tsv LjeStopOrderTest isTest 50.0, 62.0, 67.0, 68.0
func TestStopOrderBarriersPreserveSubmissionOrder(t *testing.T) {
	const s, e = "Test.startTest(); ", " Test.stopTest();"
	const q, f, b, fault = "System.enqueueJob(new BarrierQ());", "BarrierFuture.go();", "Database.executeBatch(new BarrierBatch());", "Database.executeBatch(new BarrierBatch(), 1);"
	const sched = "System.schedule('job', '0 0 0 1 1 ? 2099', new BarrierSched());"
	for _, tc := range []struct{ name, source, want string }{
		// A batch with a scope of one takes its turn like any other.
		// NATIVE ../apextest/testdata/conformance/test-failed-jobs/org.tsv FjbMixETest.mix014 mix038 isTest 50.0, 62.0, 67.0, 68.0
		{"scope of one", s + q + fault + f + e, "f,q,bs,bx,bf"},
		// Barriers: work no row covers. A Future or a batch phase does not pass one.
		{"delayed queueable", s + "System.enqueueJob(new BarrierQ(), 1);" + f + e, "f,q"},
		{"scheduled batch between", s + q + "System.scheduleBatch(new BarrierBatch(), 'batch', 1);" + f + e, "q,f"},
		{"pre schedulable between", q + sched + s + f + e, "f,q,s"},
		{"pre schedulable same side", sched + s + q + f + e, "f,q,s"},
		{"scheduled batch same side", s + "System.scheduleBatch(new BarrierBatch(), 'batch', 1);" + q + f + e, "f,q"},
		{"batch then delayed queueable", s + b + "System.enqueueJob(new BarrierQ(), 1);" + e, "bs,q,bx,bf"},
		// Rule applied beyond the captured job counts (qqf, qfqf, bqf, bboom, qfs, sb, bsch, pre).
		{"three queueables then future", s + q + q + q + f + e, "f,q,q,q"},
		{"queueable future queueable queueable", s + q + f + q + q + e, "f,q,q,q"},
		{"two queueables two futures", s + q + q + f + f + e, "f,f,q,q"},
		{"five jobs", s + q + f + q + f + q + e, "f,f,q,q,q"},
		{"batch then three queueables", s + b + q + q + q + e, "bs,q,q,q,bx,bf"},
		{"two queueables batch future", s + q + q + b + f + e, "f,q,q,bs,bx,bf"},
		{"schedulable then queueable", s + sched + q + e, "q,s"},
		{"schedulable then future", s + sched + f + e, "f,s"},
		{"schedulable batch queueable", s + sched + b + q + e, "bs,q,bx,bf,s"},
		{"pre batch pre queueable", b + q + s + e, "bs,q,bx,bf"},
		{"pre future in-test queueable", f + s + q + e, "f,q"},
		// Captured controls (async_stop_order qqf, async_stop_mix bxq).
		{"captured qqf", s + q + q + f + e, "f,q,q"},
		{"captured bq", s + b + q + e, "bs,q,bx,bf"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			machine := New(nil)
			org := testDataOrg()
			org.APIVersion = "62.0"
			machine.SetOrg(&org)
			machine.EnableTestContext()
			compile := func(s string) ir.Program {
				t.Helper()
				p, err := CompileAnonymousWithOptions(s, CompileOptions{APIVersion: "62.0"})
				if err != nil {
					t.Fatal(err)
				}
				return p
			}
			classes := []Class{
				{Name: "BarrierQ", Interfaces: []string{"Queueable"}, Methods: map[string]Method{"execute": {Name: "BarrierQ.execute", ClassName: "BarrierQ", ReturnType: "void", Params: []Param{{Name: "ctx", Type: "QueueableContext"}}, Program: compile(`System.debug('q');`)}}},
				{Name: "BarrierFuture", Methods: map[string]Method{"go": {Name: "BarrierFuture.go", ClassName: "BarrierFuture", ReturnType: "void", IsStatic: true, Modifiers: []string{"future"}, Program: compile(`System.debug('f');`)}}},
				{Name: "BarrierSched", Interfaces: []string{"Schedulable"}, Methods: map[string]Method{"execute": {Name: "BarrierSched.execute", ClassName: "BarrierSched", ReturnType: "void", Params: []Param{{Name: "ctx", Type: "SchedulableContext"}}, Program: compile(`System.debug('s');`)}}},
				{Name: "BarrierBatch", APIVersion: "62.0", Interfaces: []string{"Database.Batchable<SObject>"}, Methods: map[string]Method{
					"start":   {Name: "BarrierBatch.start", ClassName: "BarrierBatch", ReturnType: "Iterable<SObject>", Params: []Param{{Name: "ctx", Type: "Database.BatchableContext"}}, Program: compile(`System.debug('bs'); return new List<SObject>{new Account(Name='scope')};`)},
					"execute": {Name: "BarrierBatch.execute", ClassName: "BarrierBatch", ReturnType: "void", Params: []Param{{Name: "ctx", Type: "Database.BatchableContext"}, {Name: "scope", Type: "List<SObject>"}}, Program: compile(`System.debug('bx');`)},
					"finish":  {Name: "BarrierBatch.finish", ClassName: "BarrierBatch", ReturnType: "void", Params: []Param{{Name: "ctx", Type: "Database.BatchableContext"}}, Program: compile(`System.debug('bf');`)},
				}},
			}
			for _, c := range classes {
				if err := machine.RegisterClass(c); err != nil {
					t.Fatal(err)
				}
			}
			result, err := machine.Execute(compile(tc.source))
			if err != nil {
				t.Fatal(err)
			}
			got := strings.Join(result.Debug, ",")
			if got != tc.want {
				t.Fatalf("order=%s want=%s", got, tc.want)
			}
		})
	}
}
