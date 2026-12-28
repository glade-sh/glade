package sema

import (
	"strings"

	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/typesys"
)

// A field that a standard SObject does not have is a compile error natively,
// on both routes, for a read, an assignment, a compound assignment, an
// increment and every step of a relationship path: "Variable does not exist:
// <field>" (unknown_sobject_field/org.tsv, 62.0 and 67.0; the constructor form
// "Field does not exist: <field> on <Object>" is checkIRConstructorCall). The
// open fallback for standard objects (semaOpenSObjectFieldMember) cannot tell
// an absent field from one the standard baseline omits, so only the two
// cases the project's own metadata can decide are rejected:
//
//   - a custom field name (a single __c or __r token, or one in the project's
//     own namespace) that the project's declared object metadata does not
//     define. Names in another namespace stay open: an installed package
//     supplies them and the project may not declare it.
//   - a standard field name on an object with a captured closed field
//     surface (standard_field_policy constructor_fields), checked with the
//     same predicate the constructor uses.
//
// A standard field name on any other object stays open, as does a field that
// needs an org feature or a field grant (case_standard_field_fls), and a
// string-keyed put or get, which fails at run time.

// semaUnknownSObjectFieldPath walks a dotted path whose root is a local with
// an SObject type (or a class field that holds one) and returns the first
// path prefix ending in a segment that an SObject provably lacks.
func (a *Analyzer) semaUnknownSObjectFieldPath(root, path string, scope irSemaScope, model *semaTypeMemberView, currentType string) (missingPath, owner string, ok bool) {
	if model == nil || model.state == nil || model.state.base == nil {
		return "", "", false
	}
	var current string
	if strings.EqualFold(root, "this") {
		current = currentType
	} else {
		scoped, found := scope.lookup(root)
		if !found {
			return "", "", false
		}
		current = scoped
	}
	// A hop through a custom object's lookup reaches a standard parent whose
	// field list the project may extend partially (relationship_parent_open_field).
	viaCustom := false
	parts := strings.Split(path, ".")
	for i, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" || strings.ContainsAny(part, "[]()<> ") || strings.EqualFold(part, "class") || strings.EqualFold(part, "SObjectType") {
			return "", "", false
		}
		members, _, known := semaLookupTypeMembers(model, current)
		if !known {
			return "", "", false
		}
		// A field the running user cannot see is unknown, whatever the catalog
		// lists (schema.Object.WithheldFields).
		if members.sobject && members.withheldFields[normalizeName(part)] {
			return strings.Join(parts[:i+1], "."), members.name, true
		}
		target, resolved := semaResolveField(model, current, part, make(map[string]bool))
		if !resolved && members.sobject {
			target, resolved = semaStandardSObjectFieldMember(current, part)
		}
		if resolved {
			if members.sobject && strings.Contains(members.name, "__") {
				viaCustom = true
			}
			if semaGuessedFieldType(members.name, part, target.member) {
				return "", "", false
			}
			current = strings.TrimSpace(target.member.Type)
			if current == "" {
				return "", "", false
			}
			continue
		}
		if semaCustomFieldMissing(model, members, part) || members.sobject && !(viaCustom && !strings.Contains(members.name, "__")) && a.semaStandardSObjectLacksField(model, members, part) {
			return strings.Join(parts[:i+1], "."), members.name, true
		}
		return "", "", false
	}
	return "", "", false
}

func semaCustomFieldName(name string) bool {
	return semaHasAPISuffixFold(name, "__c") || semaHasAPISuffixFold(name, "__r") || semaHasAPISuffixFold(name, "__s")
}

// semaCustomFieldMissing reports a custom field, or relationship, that the
// target org does not have because its custom schema is the project's
// (typesys.Index.CustomSchemaClosed). A change event of a standard object also
// carries that object's custom fields, which its own entry does not list.
//
// NATIVE deployed_components internal/apextest/testdata/conformance/deployed_components/deploy.tsv deploy 50.0, 62.0, 68.0
func semaCustomFieldMissing(model *semaTypeMemberView, members typeMembers, field string) bool {
	if model == nil || model.state == nil || model.state.base == nil || !model.state.base.customSchemaClosed ||
		!members.sobject || members.externalPackageSObject || !semaCustomFieldName(field) ||
		strings.EqualFold(members.name, "SObject") || strings.EqualFold(members.name, "AggregateResult") ||
		semaHasAPISuffixFold(members.name, "ChangeEvent") {
		return false
	}
	return !schema.CustomFieldDeclared(members.name, field, func(owner, name string) (string, bool) {
		declared := members
		if owner != members.name {
			var ok bool
			if declared, _, ok = semaLookupTypeMembers(model, "Schema."+owner); !ok {
				return "", false
			}
		}
		member, ok := declared.fields[normalizeName(name)]
		return member.Type, ok
	})
}

// missingCustomFieldToken returns the path to, and the name of, a custom field
// the target org lacks in a static field token such as Account.Site__c.
func (a *Analyzer) missingCustomFieldToken(path string, scope irSemaScope, model *semaTypeMemberView, owner string) (string, string) {
	if !strings.Contains(path, "__") || strings.ContainsAny(path, "()[]<>? ") {
		return "", ""
	}
	root, _, _ := strings.Cut(path, ".")
	if _, bound := scope.lookup(root); bound {
		return "", ""
	}
	object, field := semaSObjectFieldTokenPath(path)
	if object == "" || !semaCustomFieldName(field) {
		return "", ""
	}
	members, _, ok := semaLookupTypeMembers(model, resolveNestedTypeName(model, owner, object))
	if !ok || !members.sobject {
		return "", ""
	}
	if a.missingPackageField(model, members, field) {
		return path, field
	}
	if scope.anonymous || !members.withheldFields[normalizeName(field)] && !semaCustomFieldMissing(model, members, field) {
		return "", ""
	}
	return path, field
}

// missingCustomFieldReceiver is missingCustomFieldToken for the receiver of a
// call, which can also start at a record.
func (a *Analyzer) missingCustomFieldReceiver(path string, scope irSemaScope, model *semaTypeMemberView, owner string) (string, string) {
	if scope.anonymous || !strings.Contains(path, "__") {
		return "", ""
	}
	root, rest, _ := strings.Cut(path, ".")
	if missing, _, ok := a.semaUnknownSObjectFieldPath(root, rest, scope, model, owner); ok {
		if field := missing[strings.LastIndexByte(missing, '.')+1:]; semaCustomFieldName(field) {
			return root + "." + missing, field
		}
	}
	return a.missingCustomFieldToken(path, scope, model, owner)
}

// A local field does not supply an absent packaged column. A declared
// dependency can provide a field independently of the local schema.
// NATIVE package_standard_field_identity, package_schema_identity.
func (a *Analyzer) missingPackageField(model *semaTypeMemberView, members typeMembers, field string) bool {
	// Before 50.0 the name reads the local field, as in 0.5.4.
	if model != nil && model.bodyOwner != nil && !newRefusals(*model.bodyOwner) {
		return false
	}
	if !members.sobject || !storage.IsNamespacedCustomFieldName(field) || !semaIsExternalManagedPackageAPIName(a.namespace, field) {
		return false
	}
	ns := normalizeName(semaNamespaceFromAPIName(field))
	if a.sourceNamespaces[ns] || a.opaqueDeps[ns] {
		return false
	}
	// Declared nowhere, the prefix stands for the local field, as in v0.5.4.
	if !localSchemaPrefix("", a.declaredPackages, field) {
		return false
	}
	if _, exists := members.fields[normalizeName(field)]; exists {
		return false
	}
	_, local := members.fields[normalizeName(storage.StripAnyNamespaceToken(field))]
	return local
}

// semaStandardSObjectLacksField decides one segment on a standard SObject.
func (a *Analyzer) semaStandardSObjectLacksField(model *semaTypeMemberView, members typeMembers, field string) bool {
	if a.missingPackageField(model, members, field) {
		return true
	}
	if members.externalPackageSObject || strings.EqualFold(members.name, "SObject") || strings.EqualFold(members.name, "AggregateResult") || strings.EqualFold(members.name, "AuthSession") {
		return false
	}
	if semaHasAPISuffixFold(members.name, "__c") {
		// A custom object's declared metadata is the whole field list (the
		// Widget__c rows). Callers resolve declared fields first.
		return !members.partialSObject && strings.Count(members.name, "__") == 1 && strings.TrimSpace(field) != ""
	}
	if strings.Contains(members.name, "__") {
		return false
	}
	if isOutboundTemplateView(members.name) {
		return members.completeSchemaSObject && strings.TrimSpace(field) != ""
	}
	object, standard := storage.ResolveKnownStandardObjectName(members.name)
	if !standard {
		return false
	}
	field = strings.TrimSpace(field)
	if field == "" || storage.StandardObjectFieldRequiresFeature(object, field) {
		return false
	}
	features := model.state.base.orgShapeFeatures
	definition := a.standardConstructorDefinition(object, features, model)
	if _, declared := storage.ResolveFieldName(definition, a.namespace, field); declared {
		return false
	}
	// A project's field files are not the org's complete field list unless a
	// pinned snapshot asserts it (standard_field_access, snapshot rows):
	// custom names on a standard object stay open otherwise.
	closed := members.completeSchemaSObject
	switch strings.Count(field, "__") {
	case 0:
		return !storage.StandardObjectConstructorFieldAllowedForFeatures(object, field, features, definition)
	case 1:
		return closed && (semaHasAPISuffixFold(field, "__c") || semaHasAPISuffixFold(field, "__r"))
	default:
		// ns__Name__c: the project's own namespace is fully declared; another
		// namespace belongs to a package Glade may not see.
		return closed && a.namespace != "" && strings.EqualFold(semaNamespaceFromAPIName(field), a.namespace) &&
			(semaHasAPISuffixFold(field, "__c") || semaHasAPISuffixFold(field, "__r"))
	}
}

func (a *Analyzer) unavailablePermissionToken(typ typesys.TypeSymbol, object, field string, model *semaTypeMemberView) bool {
	if !strings.EqualFold(object, "Profile") && !strings.EqualFold(object, "PermissionSet") {
		return false
	}
	if !strings.HasPrefix(strings.ToLower(field), "permissions") || strings.Contains(field, ".") || strings.Contains(field, "__") {
		return false
	}
	api, _ := apexversion.Major(typ.EffectiveAPIVersion)
	if api < 50 || api > 68 || model == nil || model.state == nil || model.state.base == nil {
		return false
	}
	profile, known := storage.PermissionCaptureProfile(model.state.base.orgShapeFeatures)
	if !known {
		return false
	}
	owner := resolveNestedTypeName(model, typ.Name, object)
	if members, _, found := semaLookupTypeMembers(model, owner); !found || !members.sobject || !strings.EqualFold(members.name, object) {
		return false
	}
	if _, present, observed := storage.PermissionToken(profile, object, field, api); observed {
		if present {
			return false
		}
		definition := a.standardConstructorDefinition(object, model.state.base.orgShapeFeatures, model)
		return !storage.StandardFieldPolicyPreservesConfiguredField(definition, field)
	}
	if _, found := semaResolveField(model, object, field, make(map[string]bool)); found {
		return false
	}
	return !storage.PermissionNameKnown(profile, object, field)
}
