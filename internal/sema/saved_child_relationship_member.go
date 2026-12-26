package sema

import (
	"strings"

	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/typesys"
)

// Only versioned platform edges establish absence on a partial SObject.
func (a *Analyzer) savedChildRelationshipUnavailable(typ typesys.TypeSymbol, parent, name string, model *semaTypeMemberView) bool {
	if strings.Contains(name, ".") || model.anonymous || !semaNamedApexSourceType(typ) {
		return false
	}
	latest := apexversion.SupportedSourceAPIVersions[len(apexversion.SupportedSourceAPIVersions)-1]
	var platformChild, platformField string
	storage.VisitVersionedPlatformChildRelationships(parent, latest, func(child string, relation storage.Relationship) {
		if strings.EqualFold(name, relation.ChildRelationship) {
			platformChild, platformField = child, relation.Field
		}
	})
	if platformChild == "" {
		return false
	}
	members, _, known := semaLookupTypeMembers(model, parent)
	if !known || !members.sobject {
		return false
	}
	if a.declaredChildRelationshipAvailable(members, name, typ.EffectiveAPIVersion) {
		return false
	}
	return !storage.PlatformChildRelationshipAvailableAtVersion(members.name, platformChild, platformField, typ.EffectiveAPIVersion)
}

// The project can bind the same name to a different lookup. Resolve its
// collection type before matching the parent, child, and lookup field.
func (a *Analyzer) declaredChildRelationshipAvailable(parent typeMembers, name, api string) bool {
	member, known := parent.fields[normalizeName(name)]
	if !known {
		return false
	}
	base, args := semaGenericBaseAndArgs(member.Type)
	if !strings.EqualFold(base, "List") || len(args) != 1 {
		return false
	}
	for _, object := range a.queryDeclaredObjects {
		if !strings.EqualFold(args[0], object.Name) {
			continue
		}
		for _, field := range object.Fields {
			if field.ChildRelationshipNameInferred || !strings.EqualFold(member.Name, field.ChildRelationshipName) {
				continue
			}
			for _, target := range field.ReferenceTo {
				if strings.EqualFold(parent.name, target) && storage.PlatformChildRelationshipAvailableAtVersion(parent.name, object.Name, field.Name, api) {
					return true
				}
			}
		}
	}
	return false
}

// A child list can be changed but not replaced. Require a known relationship
// on the final receiver, whether the path starts at a local or a field.
// NATIVE child_list_changes/org.tsv ChgAssignedT
func (a *Analyzer) assignedChildRelationship(receiver, path, api string, model *semaTypeMemberView) (resolvedMember, bool) {
	target, found := semaResolveFieldPath(model, receiver, path)
	if !found || !strings.HasPrefix(strings.ToLower(target.member.Type), "list<") || semaProjectTypeShadowsPlatform(model, target.owner) {
		return resolvedMember{}, false
	}
	parent, _, known := semaLookupTypeMembers(model, target.owner)
	if !known || !parent.sobject || parent.externalPackageSObject {
		return resolvedMember{}, false
	}
	if child, ok := semaStandardChildRelationshipMemberForKey(parent.name, normalizeName(target.member.Name)); ok && sameSemaSignatureType(target.member.Type, child.Type) {
		return resolvedMember{owner: parent.name, member: child}, true
	}
	return target, a.declaredChildRelationshipAvailable(parent, target.member.Name, api)
}
