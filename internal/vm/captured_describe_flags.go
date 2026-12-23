package vm

import (
	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/storage"
)

// capturedDescribeFlagAPIs is the source API range the describe flag captures
// cover, on the anonymous and saved-test routes, with and without a same-user
// runAs (finance_transaction_loaded_matrix/org.tsv:8-17). Other versions keep
// the catalog values.
var capturedDescribeFlagAPIs = apexversion.Range{Since: 50, Until: 69}

// capturedDescribeFlagAPI returns the source API the describe flag captures
// apply at. The captures ran every class at one API, so a call chain that
// mixes source APIs keeps the catalog values.
func (vm *VM) capturedDescribeFlagAPI() (int, bool) {
	version := vm.currentMethod.APIVersion
	if version == "" && vm.Org != nil {
		version = vm.Org.APIVersion
	}
	if !capturedDescribeFlagAPIs.Allows(version) || !vm.singleSourceAPIChain(version) {
		return 0, false
	}
	return apexversion.Major(version)
}

// capturedDescribeUndeletable reports a describe-only delete denial. DML
// permission checks do not use it.
func (vm *VM) capturedDescribeUndeletable(objectName string) bool {
	if !storage.CapturedStandardDescribeUndeletable(objectName) {
		return false
	}
	_, captured := vm.capturedDescribeFlagAPI()
	return captured
}

// capturedNamePointing returns the describe namePointing value a capture
// recorded for this standard lookup at the current source API. The captures
// ran in Developer scratch orgs with no namespace
// (threat_feedback_user_name_pointing/org.tsv:2-58 with empty features and
// settings, threat_feedback_user_name_pointing_omitted/org.tsv:2-11 with both
// omitted). They cover anonymous Apex, saved tests, sharing helpers, runAs, a
// trigger, a queueable and @future at one source API. An org outside the plain
// Developer object shape, or a namespaced project or class, keeps the catalog
// value.
func (vm *VM) capturedNamePointing(objectName, fieldName string) (bool, bool) {
	since, found := storage.CapturedStandardNamePointingSince(objectName, fieldName)
	if !found && storage.CapturedPlainDeveloperNamePointing(objectName, fieldName) &&
		vm.Org != nil && vm.Org.HasFeature(project.PlainDeveloperObjectShape) &&
		vm.Org.Namespace == "" && vm.currentMethod.Namespace == "" {
		since, found = 50, true
	}
	if !found {
		return false, false
	}
	api, captured := vm.capturedDescribeFlagAPI()
	if !captured {
		return false, false
	}
	return api >= since, true
}
