package sema

import (
	"cmp"

	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/typesys"
)

// newRefusals reports whether a refusal added after Glade 0.5.4, with rows at
// API 50 and later only, applies to the code of typ. The saved version decides:
// the effective one is raised to the floor.
func newRefusals(typ typesys.TypeSymbol) bool {
	return apexversion.NewRefusalsApply(cmp.Or(typ.RequestedAPIVersion, typ.EffectiveAPIVersion))
}

// sourceFieldVersion reports whether the code of typ can name a standard field,
// and whether that is known. Account.Tier has rows from API 50.0 on only.
func sourceFieldVersion(typ typesys.TypeSymbol, object, field string) (visible, captured bool) {
	if storage.StandardAccountTier(object, field) && !newRefusals(typ) {
		return false, false
	}
	return storage.StandardSourceFieldVersion(object, field, typ.EffectiveAPIVersion)
}

// restrictedSetterSince is the version from which Salesforce asks who may write
// a static property. Versions 42 to 44 have no row and keep the 0.5.4 answer.
const restrictedSetterSince = 45

// restrictedSetterChecked reports whether the access modifier of a setter is
// checked. An instance property is checked at every version. A static one is
// written freely when the writing class and the declaring class are both older.
//
// NATIVE PsStat PsInst testdata/old_class_versions/org.tsv deploy 30.0, 41.0, 45.0, 49.0, 50.0, 62.0
func restrictedSetterChecked(typ typesys.TypeSymbol, model *semaTypeMemberView, target resolvedMember) bool {
	if !hasModifier(target.member.Modifiers, "static") ||
		!apexversion.Before(cmp.Or(typ.RequestedAPIVersion, typ.EffectiveAPIVersion), restrictedSetterSince) {
		return true
	}
	owner, known := model.lookupName(target.owner)
	return known && !apexversion.Before(owner.requestedAPIVersion, restrictedSetterSince)
}
