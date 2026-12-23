package sema

import (
	"strings"

	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/typesys"
)

// ForeignNamespaceComponents lists the components the native deploy receipts
// reject with "Cannot create a new component with the namespace: <namespace>.
// Only components in the same namespace as the organization can be created
// through the API". The list is empty unless both of these hold:
//   - the project source API is 50.0 through 68.0;
//   - the org is a plain Developer scratch org with an empty namespace and no
//     package (project.PlainDeveloperOrgHasNoNamespace).
//
// A listed component is declared in this project's source and is either a
// custom object named <namespace>__<name>__c, or a custom field named
// <namespace>__<name>__c on Contact, the only parent object the rows show.
// Objects and ContactFields count them, so each route can key on exactly the
// component set its rows show. A field of a rejected custom object has no
// component result of its own.
//
// NATIVE foreign-namespace-component internal/apextest/testdata/conformance/foreign_namespace_component_deploy/org.tsv:2-39 deploy 50.0-68.0
// NATIVE foreign-namespace-component internal/apextest/testdata/conformance/foreign_namespace_component_deploy/org.tsv:40-58 deploy-check-only 50.0-68.0
type ForeignNamespaceComponents struct {
	Diagnostics            []diagnostic.Diagnostic
	Objects, ContactFields int
}

// FindForeignNamespaceComponents returns the rejected components of p, custom
// objects first, as in the receipts.
func FindForeignNamespaceComponents(index typesys.Index, p project.Project) ForeignNamespaceComponents {
	var found ForeignNamespaceComponents
	if !(apexversion.Range{Since: 50, Until: 69}).Allows(p.RequestedSourceVersion()) || !project.PlainDeveloperOrgHasNoNamespace(p) {
		return found
	}
	reject := func(file, namespace string) {
		found.Diagnostics = append(found.Diagnostics, diagnostic.Diagnostic{
			Severity: diagnostic.Error,
			Code:     "GLADEPROJECT009",
			Message: "Cannot create a new component with the namespace: " + namespace +
				".  Only components in the same namespace as the organization can be created through the API",
			File: file,
		})
	}
	for _, file := range p.ObjectFiles {
		const suffix = ".object-meta.xml"
		base := file[strings.LastIndexAny(file, `/\`)+1:]
		if !strings.HasSuffix(base, suffix) {
			continue
		}
		if namespace, ok := foreignComponentNamespace(strings.TrimSuffix(base, suffix)); ok {
			reject(file, namespace)
			found.Objects++
		}
	}
	deployedFields := make(map[string]bool, len(p.FieldFiles))
	for _, file := range p.FieldFiles {
		deployedFields[file] = true
	}
	for _, object := range index.Objects {
		if object.Name != "Contact" {
			continue
		}
		for _, field := range object.Fields {
			if field.File == "" || !deployedFields[field.File] {
				continue
			}
			if namespace, ok := foreignComponentNamespace(field.Name); ok {
				reject(field.File, namespace)
				found.ContactFields++
			}
		}
	}
	return found
}

// foreignComponentNamespace splits a component name of the captured form
// <namespace>__<name>__c: exactly two "__" separators, a namespace and a
// local name made of letters, digits and single underscores, and the __c
// suffix.
func foreignComponentNamespace(name string) (string, bool) {
	parts := strings.Split(name, "__")
	if len(parts) != 3 || parts[2] != "c" {
		return "", false
	}
	for _, part := range parts[:2] {
		if part == "" || strings.HasPrefix(part, "_") || strings.HasSuffix(part, "_") {
			return "", false
		}
		for _, r := range part {
			if r != '_' && (r < '0' || r > '9') && (r < 'a' || r > 'z') && (r < 'A' || r > 'Z') {
				return "", false
			}
		}
	}
	return parts[0], true
}
