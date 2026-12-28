package vm

import (
	"strings"

	"github.com/glade-sh/glade/internal/soql"
	"github.com/glade-sh/glade/internal/storage"
)

// The parser already removes aliases. An object qualifier can still
// precede the first relationship. NATIVE qualified_members/org.tsv:6-9.
func (vm *VM) splitQueryRelationship(object, path string) (string, string, bool) {
	head, rest, dotted := strings.Cut(path, ".")
	if dotted && strings.Contains(rest, ".") && vm.soqlFieldQualifierMatchesObject(object, head) {
		return strings.Cut(rest, ".")
	}
	return head, rest, dotted
}

// unavailableQueryRelationship returns the parent relationship that path reads
// when the query cannot use the lookup behind it. Without the lookup there is
// no relationship. A plain column has no relationship to report.
// NATIVE L2DriftQ.paths internal/apextest/testdata/conformance/standard_catalog_additions/queries.tsv
func (vm *VM) unavailableQueryRelationship(object, path string, available func(field string) bool) string {
	if raw, ok := soqlSecurityExpressionBeforeAlias(path); ok {
		path = raw
	}
	relationship, _, ok := vm.splitQueryRelationship(object, path)
	if !ok || strings.ContainsAny(relationship, "( ") {
		return ""
	}
	relation, ok := vm.parentRelationshipMetadata(object, relationship)
	if !ok || relation.Field == "" || available(relation.Field) {
		return ""
	}
	return relationship
}

func (vm *VM) queryFieldAvailable(object, field, securityMode string, captured map[string]storage.ApexSchemaFieldObservation, omitViewAllFields bool) bool {
	observation := captured[strings.ToLower(field)]
	switch {
	case !vm.staticSOQLQuery:
		if observation.DynamicQuery != nil {
			return *observation.DynamicQuery
		}
	case securityMode != "SYSTEM_MODE":
		// The inline capture uses default access. An explicit system-mode
		// query can read a field that the default query rejects.
		if observation.InlineQuery != nil {
			return *observation.InlineQuery
		}
	}
	if !(omitViewAllFields && isObjectPermissionsViewAllFields(object, field)) && !vm.featureFieldHiddenForQuery(object, field) {
		return true
	}
	// The inventory of the org shape wins over the feature policy.
	_, known := vm.sourcePermissionToken(object, field)
	return known
}

// NATIVE schema_paths/org.tsv:27-36,42-51 and catalog_paths/org.tsv:6-13.
// Each SELECT has its own object. TYPEOF branches have separate field lists.
func (vm *VM) validateDynamicProjection(object string, query soql.Query, systemBinds bool) error {
	// NATIVE dynamic_parent_paths/org.tsv:2-9 and event_parent_paths/org.tsv:2-8.
fields:
	for _, path := range query.Fields {
		parent, field, dotted := vm.splitQueryRelationship(object, path)
		if !dotted || strings.ContainsAny(path, "()") {
			continue
		}
		// Only the root can have an object qualifier. Follow unambiguous
		// parents to the object that actually owns the final lookup.
		source := object
		for strings.Contains(field, ".") {
			hop, ok := vm.parentRelationshipMetadata(source, parent)
			if !ok || hop.Polymorphic || len(hop.ParentObjects) != 1 {
				continue fields
			}
			source = hop.ParentObjects[0]
			parent, field, _ = strings.Cut(field, ".")
		}
		relation, found := vm.parentRelationshipMetadata(source, parent)
		if !found || !relation.Polymorphic {
			continue
		}
		if systemBinds {
			if err := vm.validateExplicitAccessLevel(accessLevelValue("SYSTEM_MODE")); err != nil {
				return err
			}
		}
		if !vm.queryFieldAvailable(source, relation.Field, query.SecurityMode, vm.capturedApexSchemaFields(source), false) {
			return &soql.QueryError{Message: userModeMissingRelationMessage(parent, source)}
		}
		if storage.StandardTargetOnlyField(source, relation.Field, field) {
			return &soql.QueryError{Message: soql.MissingColumnMessage(field, "Name")}
		}
	}
	for _, child := range query.ChildQueries {
		if name, ok := vm.soqlChildRelationshipObject(object, child.Relationship); ok {
			if err := vm.validateDynamicProjection(name, child.Query, systemBinds); err != nil {
				return err
			}
		}
	}
	return nil
}
