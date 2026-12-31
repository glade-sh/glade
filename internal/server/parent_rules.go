package server

import (
	"github.com/glade-sh/glade/internal/storage"
)

// parentRuleMayRefuse reports whether a parent of these rows has a validation rule
// that its new total can break. Such a save goes through the VM, also in a
// project without a trigger: only the VM gives the parents their turn.
func (e *requestDML) parentRuleMayRefuse(op string, rows []storage.Record) bool {
	var objects []string
	for i, row := range rows {
		if i == 0 || row.Object != rows[i-1].Object {
			objects = append(objects, row.Object)
		}
	}
	return e.Engine.ParentRuleMayRefuse(op, objects)
}
