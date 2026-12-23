package vm

import "strings"

// The owned pagination observations cover the bind-map SYSTEM_MODE and USER_MODE overloads.
// Preserve the prior boundary for other pagination forms until observed.
func (vm *VM) scopeMinePaginationBoundary(raw string, capturedMode bool) error {
	query, err := vm.parseSOQLAt(raw)
	if err != nil || !strings.EqualFold(query.UsingScope, "mine") {
		return nil
	}
	// A USER_MODE or SYSTEM_MODE clause next to the AccessLevel argument is
	// refused by the query route itself, after the names of the query.
	if capturedMode && (query.SecurityMode == "" || query.SecurityMode == "USER_MODE" || query.SecurityMode == "SYSTEM_MODE") {
		return nil
	}
	return &RuntimeError{Type: "UnsupportedFeature", Message: "soql: USING SCOPE " + query.UsingScope + " is not supported by the local SOQL runtime"}
}
