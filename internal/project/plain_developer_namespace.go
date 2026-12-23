package project

import (
	"encoding/json"
	"strings"
)

// PlainDeveloperOrgHasNoNamespace reports the org shape of the native
// foreign-namespace deployment receipts: a plain Developer scratch org with
// an empty namespace and no package. All of these conditions must hold:
//   - the loaded project is the consuming project, not a dependency view;
//   - sfdx-project.json declares no namespace, and no loaded sub-project
//     declares one;
//   - the project declares no managed package dependency, external namespace
//     or package shim, and has no dependency diagnostic;
//   - the scratch definitions Glade reads describe the plain Developer shape
//     (capturedDeveloperObjectShape), with no org features in glade.yml;
//   - each of those definitions has only the keys the receipts' definition
//     has: orgName and edition.
//
// A project without a readable scratch definition says nothing about its
// org. The same sources can target an org that has the namespace or the
// package, so that shape is not captured and reports false.
//
// NATIVE foreign-namespace-component internal/apextest/testdata/conformance/foreign_namespace_component_deploy/org.tsv:2-58 deploy 50.0-68.0
func PlainDeveloperOrgHasNoNamespace(p Project) bool {
	if p.DependencyView || strings.TrimSpace(p.Namespace) != "" || len(p.SourceNamespaces) != 0 {
		return false
	}
	if len(p.ManagedPackageDependencies) != 0 || len(p.PackageShims) != 0 || len(p.DependencyDiagnostics) != 0 {
		return false
	}
	if capturedDeveloperObjectShape(p) != PlainDeveloperObjectShape {
		return false
	}
	for _, path := range scratchOrgConfigFiles(p.inputs, p.Root) {
		data, err := p.ReadFile(path)
		if err != nil {
			continue
		}
		var definition map[string]json.RawMessage
		if json.Unmarshal(data, &definition) != nil {
			return false
		}
		for key := range definition {
			if key != "orgName" && key != "edition" {
				return false
			}
		}
	}
	return true
}
