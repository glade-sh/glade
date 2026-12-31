package server

import (
	"log"

	"github.com/glade-sh/glade/internal/permhint"
	"github.com/glade-sh/glade/internal/testreport"
	"github.com/glade-sh/glade/internal/vm"
)

// logPermissionHint adds Glade's hint about missing rights to the server log
// for Apex that failed. The response stays as Salesforce gives it.
func logPermissionHint(machine *vm.VM, err error) {
	if report := machine.PermissionHint(err); len(report.Groups) != 0 {
		log.Print(permhint.Text(report))
	}
}

// logTestHints does the same for the failed tests of a run. The hint names
// users and records, so it is not in the answer to the client.
func logTestHints(run testreport.Run) {
	for _, suite := range run.Suites {
		for _, c := range suite.Cases {
			if c.Problem != nil && c.Problem.Hint != "" {
				log.Printf("%s.%s: %s", c.ClassName, c.MethodName, c.Problem.Hint)
			}
		}
	}
}
