package vm

import (
	"slices"
	"testing"
)

// A future outside of a test gets a copy of its arguments when it is called,
// and two arguments that are one list are one list in the copy.
//
// NATIVE internal/apextest/testdata/conformance/job_state_at_enqueue/real.tsv future 50.0, 68.0
func TestFutureOutsideATestCopiesItsArgumentsOnce(t *testing.T) {
	for _, api := range []string{"50.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			compile := func(source string) Method {
				program, err := CompileAnonymousWithOptions(source, CompileOptions{APIVersion: api})
				if err != nil {
					t.Fatal(err)
				}
				return Method{Name: "JobReal.later", ClassName: "JobReal", ReturnType: "void", Access: "public", IsStatic: true,
					Modifiers: []string{"future"}, APIVersion: api, Program: program,
					Params: []Param{{Name: "one", Type: "List<String>"}, {Name: "two", Type: "List<String>"}}}
			}
			machine := New(nil)
			org := testDataOrg()
			machine.SetOrg(&org)
			machine.EnableDeferredFutures()
			if err := machine.RegisterClass(Class{Name: "JobReal", APIVersion: api, Methods: map[string]Method{
				"later": compile("one.add('j'); System.debug('future ' + String.join(one, '') + ' ' + String.join(two, '') + ' same ' + (one === two));"),
			}}); err != nil {
				t.Fatal(err)
			}
			program, err := CompileAnonymousWithOptions("List<String> l = new List<String>{ 'a' }; JobReal.later(l, l); l.add('b');", CompileOptions{APIVersion: api})
			if err != nil {
				t.Fatal(err)
			}
			if _, err := machine.Execute(program); err != nil {
				t.Fatal(err)
			}
			var drained Result
			if ran, err := machine.DrainDeferredFutures(&drained); err != nil || !ran {
				t.Fatalf("ran %t: %v", ran, err)
			}
			if want := "future aj aj same true"; !slices.Contains(drained.Debug, want) {
				t.Fatalf("the future says %q, want %q", drained.Debug, want)
			}
			if got := len(machine.Globals["l"].Coll.GetList()); got != 2 {
				t.Fatalf("the caller's list has %d entries, want 2: the job must not change it", got)
			}
		})
	}
}
