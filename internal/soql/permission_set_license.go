package soql

import (
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

// A test without SeeAllData never gets the License of a permission set. The row
// keeps its LicenseId, and License is null however it is read.
// NATIVE permission_set_license_in_test/org.tsv.
func setLicenseHidden(org storage.OrgState, objectName, relationship string) bool {
	return org.HidesSetLicenses && objectName == "PermissionSet" && strings.EqualFold(relationship, "License")
}

// filtersHiddenLicense reports a filter that names such a License outside a NOT.
// No row fits it, whatever stands beside it, also with OR. A comparison under
// NOT reads the stored license. So does one with null, which has no recorded
// answer: Salesforce ends the test with an internal error.
func filtersHiddenLicense(org storage.OrgState, definition storage.ObjectDefinition, condition *Condition) bool {
	if condition == nil || condition.Not {
		return false
	}
	test := func(part Condition) bool { return filtersHiddenLicense(org, definition, &part) }
	if slices.ContainsFunc(condition.And, test) || slices.ContainsFunc(condition.Or, test) {
		return true
	}
	if condition.Op == "=" && !condition.Range && condition.Value.Kind == storage.ValueNull {
		return false
	}
	path := condition.Field
	if base, ok := stripQualifiedCurrentObjectField(org, definition, path); ok {
		path = base
	}
	return followsSetLicense(org, definition, path)
}

func followsSetLicense(org storage.OrgState, definition storage.ObjectDefinition, path string) bool {
	relationship, rest, ok := strings.Cut(path, ".")
	if !ok {
		return false
	}
	if definition.APIName == "PermissionSet" && strings.EqualFold(relationship, "License") {
		return true
	}
	for _, relation := range matchingParentRelations(&org, definition, relationship) {
		for _, parent := range relation.ParentObjects {
			if name, ok := storage.ResolveObjectName(org, parent); ok && followsSetLicense(org, org.Objects[name].Definition, rest) {
				return true
			}
		}
	}
	return false
}
