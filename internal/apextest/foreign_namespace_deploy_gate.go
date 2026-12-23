package apextest

import (
	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/typesys"
)

// foreignNamespaceDeployError reports the native deployment failure that stops
// a test run before any test method is reached. All of these conditions must
// hold:
//   - the org conditions of sema.FindForeignNamespaceComponents: source API
//     50.0 through 68.0, and a plain Developer scratch org with an empty
//     namespace and no package;
//   - the project declares exactly one custom object named
//     <namespace>__<name>__c and exactly one custom field of that form on
//     Contact, the component set of the receipts that deployed an @IsTest
//     class beside them.
//
// Every selected test then reports the component errors as a compile error.
// The object-only receipts are check-only deploys with no test class, so a
// test run with the object alone, and every other component set, keeps
// merge-base behavior.
//
// NATIVE foreign-namespace-component internal/apextest/testdata/conformance/foreign_namespace_component_deploy/org.tsv:2-39 deploy 50.0-68.0
func (sources *sourceCache) foreignNamespaceDeployError(index typesys.Index) error {
	if index.Project.Root == "" {
		return nil
	}
	p, err := sources.capturedProjectSnapshot(index.Project.Root)
	if err != nil {
		return nil
	}
	found := sema.FindForeignNamespaceComponents(index, p)
	if found.Objects != 1 || found.ContactFields != 1 {
		return nil
	}
	return indexCompileError(found.Diagnostics)
}
