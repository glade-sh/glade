package sema

import (
	"strings"
	"sync"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/storage"
)

var standardObjectShapeOrgs sync.Map // feature signature -> *storage.OrgState

// semaStandardObjectAbsentFromShape reports that the project declares an org
// shape and that shape lacks the feature a standard object needs. Native rows
// (standard_object_shape_compile): a plain Developer org rejects every static
// reference to such an object at compile time, anonymous and named, API 62.0
// and 67.0: "Invalid type: X" for type positions, `new`, DML and class
// literals, "Invalid type: Schema.X" for a static SOQL FROM, and "Variable does
// not exist: X" for X.SObjectType. Dynamic SOQL, describe calls and
// Type.forName stay run-time answers. An unspecified or empty shape cannot
// establish absence, so it stays ungated. The runtime
// predicate is storage.OrgState.AllowsStandardObject.
func semaStandardObjectAbsentFromShape(features []string, name string, declared ...schema.Object) bool {
	if !semaStandardObjectAbsentFromShapeWithSchema(features, name, false) {
		return false
	}
	// Check the original project declarations only when the catalog-only
	// shape would reject the object. The member model also includes objects
	// inferred from source references, which cannot prove installation.
	short := standardObjectShapeName(name)
	for i := range declared {
		if strings.EqualFold(declared[i].Name, short) {
			return semaStandardObjectAbsentFromShapeWithSchema(features, short, true)
		}
	}
	return true
}

func semaStandardObjectAbsentFromShapeWithSchema(features []string, name string, projectSchema bool) bool {
	if len(features) == 0 {
		return false
	}
	for _, feature := range features {
		if feature == project.UnspecifiedStandardFieldShape {
			return false
		}
	}
	name = standardObjectShapeName(name)
	if name == "" || strings.ContainsAny(name, ".<>[](), ") {
		return false
	}
	canonical, ok := storage.ResolveKnownStandardObjectName(name)
	if !ok {
		return false
	}
	runtime, staticOnly := splitStaticOnlyShapeFeatures(features)
	if len(runtime) == 0 {
		return false
	}
	if semaShapeOrg(runtime).AllowsStandardObjectWithSchema(canonical, projectSchema) {
		return false
	}
	// A feature only an unreferenced definition enables cannot prove absence.
	if len(staticOnly) > 0 && semaShapeOrg(append(append([]string(nil), runtime...), staticOnly...)).AllowsStandardObjectWithSchema(canonical, projectSchema) {
		return false
	}
	return true
}

// StandardObjectUnavailableInOrg reports an object name that is not custom and
// that an org of this shape does not have, although the project may declare
// parts of it.
func StandardObjectUnavailableInOrg(features []string, name string) bool {
	if canonical, known := storage.ResolveKnownStandardObjectName(name); known {
		return semaStandardObjectAbsentFromShapeWithSchema(features, canonical, true)
	}
	_, known := semaProjectReferencedStandardSObjectNames()[name]
	return !known && !strings.EqualFold(name, "Activity")
}

func standardObjectShapeName(reference string) string {
	name := strings.TrimSpace(reference)
	if len(name) > len("schema.") && strings.EqualFold(name[:len("schema.")], "schema.") {
		return name[len("schema."):]
	}
	return name
}

func splitStaticOnlyShapeFeatures(features []string) (runtime, staticOnly []string) {
	for _, feature := range features {
		if strings.HasPrefix(feature, project.StaticOnlyShapeFeaturePrefix) {
			staticOnly = append(staticOnly, strings.TrimPrefix(feature, project.StaticOnlyShapeFeaturePrefix))
		} else {
			runtime = append(runtime, feature)
		}
	}
	return runtime, staticOnly
}

func semaShapeOrg(features []string) *storage.OrgState {
	key := strings.Join(features, ",")
	if cached, ok := standardObjectShapeOrgs.Load(key); ok {
		return cached.(*storage.OrgState)
	}
	org := storage.NewOrgState()
	storage.ApplyProjectOrgShape(&org, features)
	actual, _ := standardObjectShapeOrgs.LoadOrStore(key, &org)
	return actual.(*storage.OrgState)
}

// standardObjectAbsentFromDeclaredShape applies the gate to a type reference
// unless a project class or a platform class (Network) owns the spelling.
func (a *Analyzer) standardObjectAbsentFromDeclaredShape(model *semaTypeMemberView, owner, reference string) bool {
	if model == nil || model.state == nil || model.state.base == nil {
		return false
	}
	features := model.state.base.orgShapeFeatures
	if len(features) == 0 || !semaStandardObjectAbsentFromShape(features, reference, a.queryDeclaredObjects...) {
		return false
	}
	short := standardObjectShapeName(reference)
	// Schema.X is only ever the object
	// (deployed_components query-class-name, query-nested-class-name).
	if short != strings.TrimSpace(reference) {
		return true
	}
	// Network is also a System class: native compiles the type spelling in a
	// shape without Networks (standard_object_shape_compile fam_Network_t,
	// fam_Network_n); only its static SOQL is rejected.
	if strings.EqualFold(short, "Network") {
		return false
	}
	// A nested type of the owner, of an enclosing type or of a superclass
	// shadows a standard object of the same name, as does a top-level project
	// or platform type (native: standard_object_shape_compile rows, H07,
	// H09, H13-H16).
	if _, nested := a.scopedNestedType(model, owner, short); nested {
		return false
	}
	if members, known := model.lookupName(short); known && !members.sobject {
		return false
	}
	return true
}

// StandardFieldPresent reports whether an org of this shape has the standard
// field. The fields of Activity are those of Task and Event.
func StandardFieldPresent(features []string, object, field string) bool {
	if strings.EqualFold(object, "Activity") {
		return StandardFieldPresent(features, "Task", field) || StandardFieldPresent(features, "Event", field)
	}
	canonical, ok := storage.ResolveKnownStandardObjectName(object)
	if !ok {
		canonical = object
	}
	runtime, _ := splitStaticOnlyShapeFeatures(features)
	org := storage.NewOrgState()
	storage.ApplyProjectOrgShape(&org, runtime)
	storage.EnsureStandardObject(&org, canonical)
	_, _, present := storage.ResolveFieldDefinition(org.Objects[canonical].Definition, "", field)
	return present
}
