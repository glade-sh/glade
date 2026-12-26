package apextest

import (
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

// Exercise the same statements in a saved method and an anonymous request.
func checkApexStatements(t *testing.T, api string, classes, files map[string]string, body string) {
	t.Helper()
	classes["StatementTest"] = "@IsTest private class StatementTest { @IsTest static void checkRows() { " + body + " } }"
	index := flowRefsIndex(t, api, classes, files)
	inBothTiers(t, func(t *testing.T) {
		run := Run(index, Options{SelectedClasses: []string{"StatementTest"}, NoDiskCache: true, Parallelism: 1})
		if s := run.Summary(); s.Total != 1 || s.Passed != 1 {
			t.Errorf("saved: %+v %s", s, firstRunProblem(run))
		}
		p, err := vm.CompileAnonymousWithOptions(body, vm.CompileOptions{APIVersion: api})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := requestRunner(t, index, api).execute(p); err != nil {
			t.Errorf("anonymous: %v", err)
		}
	})
}
