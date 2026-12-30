package dml

import (
	"slices"

	"github.com/glade-sh/glade/internal/storage"
)

// ParentRuleMayRefuse reports whether a save of rows of these objects can change
// a roll-up of a parent, on any level, that has an active validation rule. Only
// the metadata counts, so it costs nothing for each row.
func (e *Engine) ParentRuleMayRefuse(op string, objects []string) bool {
	if e == nil || e.Org == nil {
		return false
	}
	names := make([]string, 0, len(objects))
	for _, object := range objects {
		if name, ok := storage.ResolveObjectName(*e.Org, object); ok && !slices.Contains(names, name) {
			names = append(names, name)
		}
	}
	if op == "delete" || op == "undelete" {
		// The details that go or come back with a record can have another parent.
		names = e.CascadeObjects(names)
	}
	seen := make(map[string]bool)
	var refuses func(string) bool
	refuses = func(object string) bool {
		if seen[object] {
			return false
		}
		seen[object] = true
		return slices.ContainsFunc(e.SummaryParents(object), func(parent string) bool {
			return e.MayRefuseSummaryUpdate(parent) || refuses(parent)
		})
	}
	return slices.ContainsFunc(names, refuses)
}
