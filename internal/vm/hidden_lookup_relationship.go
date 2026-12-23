package vm

import "strings"

// unavailableQueryRelationship returns the parent relationship that path reads
// when the query cannot use the lookup behind it. Without the lookup there is
// no relationship. A plain column has no relationship to report.
// NATIVE L2DriftQ.paths internal/apextest/testdata/conformance/standard_catalog_additions/queries.tsv
func (vm *VM) unavailableQueryRelationship(object, path string, available func(field string) bool) string {
	if raw, ok := soqlSecurityExpressionBeforeAlias(path); ok {
		path = raw
	}
	relationship, _, ok := strings.Cut(path, ".")
	if !ok || strings.ContainsAny(relationship, "( ") {
		return ""
	}
	relation, ok := vm.parentRelationshipMetadata(object, relationship)
	if !ok || relation.Field == "" || available(relation.Field) {
		return ""
	}
	return relationship
}
