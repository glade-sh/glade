package vm

import (
	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/soql"
)

// Restricted picklists ignore explicit null placement at source APIs 50–65.
// Unrestricted picklists have the same captured policy at source APIs 62–65.
func (vm *VM) applyPicklistSourcePolicy(query soql.Query) soql.Query {
	major, ok := apexversion.Major(vm.currentSourceExecutionPolicy().APIVersion)
	if !ok || major < 50 || major >= 66 {
		return query
	}
	return withLegacyPicklistNullOrder(query, major >= 62)
}

func withLegacyPicklistNullOrder(query soql.Query, unrestricted bool) soql.Query {
	query.LegacyPicklistNullOrder = unrestricted
	query.LegacyRestrictedPicklistNullOrder = true
	if len(query.ChildQueries) != 0 {
		query.ChildQueries = append([]soql.ChildQuery(nil), query.ChildQueries...)
		for i := range query.ChildQueries {
			query.ChildQueries[i].Query = withLegacyPicklistNullOrder(query.ChildQueries[i].Query, unrestricted)
		}
	}
	return query
}
