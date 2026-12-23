package vm

import (
	"errors"

	"github.com/glade-sh/glade/internal/soql"
	"github.com/glade-sh/glade/internal/storage"
)

const nonCountRouteMessage = "Use query() for non-count queries"

func (vm *VM) scalarCountRouteError(raw string, expand func(string) (string, error)) error {
	return vm.countRouteError(raw, expand, "use countQuery() for [select count()...] queries")
}

// Invalid names and filters win over the rejection of a scalar COUNT on a query
// method and of any other query on countQuery. Use the normal
// bind, literal and schema checks without executing the query or spending limits.
// Keep the caller's bind source, independent of any downstream bookkeeping map.
func (vm *VM) countRouteError(raw string, expand func(string) (string, error), message string) error {
	if query, err := vm.parseSOQLAt(raw); err == nil {
		if err := vm.validateSOQLSelection(query, true); err != nil {
			return err
		}
	}
	text, err := expand(raw)
	if err != nil {
		return newExceptionError("QueryException", err.Error())
	}
	query, err := vm.parseSOQLAt(text)
	if err == nil {
		err = vm.validateSOQLSelection(query, false)
		if err != nil {
			return err
		}
		var definition storage.ObjectDefinition
		if vm.Org != nil {
			name, ok := storage.ResolveObjectName(*vm.Org, query.Object)
			if !ok {
				return newExceptionError("QueryException", soql.MissingObjectMessage(query.Object))
			}
			definition = vm.Org.Objects[name].Definition
		}
		err = soql.ValidateScalarCountRowLocking(query)
		if err == nil && vm.Org != nil {
			err = soql.ValidateReferences(*vm.Org, definition, query)
		}
	}
	if err != nil {
		var queryErr *soql.QueryError
		if errors.As(err, &queryErr) {
			return soqlQueryException(queryErr, text)
		}
		return newExceptionError("QueryException", err.Error())
	}
	return newExceptionError("QueryException", message)
}
