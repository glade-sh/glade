package apextest

import (
	"context"
	"errors"

	"github.com/glade-sh/glade/internal/permhint"
	"github.com/glade-sh/glade/internal/vm"
)

// explainRights adds Glade's hint about missing rights to a failure that is
// about to be reported.
func explainRights(machine *vm.VM, err error) {
	var runtimeErr *vm.RuntimeError
	if !errors.As(err, &runtimeErr) || runtimeErr.Type == "UnsupportedFeature" || errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return
	}
	if report := machine.PermissionHint(err); len(report.Groups) != 0 {
		runtimeErr.PermissionHint = permhint.Text(report)
	}
}
