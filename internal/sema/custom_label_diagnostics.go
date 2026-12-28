package sema

import (
	"strings"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/typesys"
)

func semaCustomLabelDiagnostic(typ typesys.TypeSymbol, name string, scope irSemaScope, model *semaTypeMemberView, start int, source string) (diagnostic.Diagnostic, bool) {
	if model == nil || model.state == nil || model.state.base == nil || !model.state.base.customLabelsKnown || !semaIRCustomLabelReference(name, scope, model, typ.Name) {
		return diagnostic.Diagnostic{}, false
	}
	root, _, _ := strings.Cut(strings.TrimSpace(name), ".")
	if semaProjectTypeShadowsPlatform(model, root) {
		return diagnostic.Diagnostic{}, false
	}
	label := strings.TrimSpace(name[strings.LastIndexByte(name, '.')+1:])
	key := label
	if typ.Namespace != "" {
		key = typ.Namespace + "__" + label
	}
	parts := strings.Split(name, ".")
	undeclared := ""
	if len(parts) == 4 || len(parts) == 3 && strings.EqualFold(root, "Label") {
		namespace := parts[len(parts)-2]
		if strings.EqualFold(namespace, "Site") {
			return diagnostic.Diagnostic{}, false
		}
		if !strings.EqualFold(namespace, "c") {
			for _, managed := range model.state.base.managedLabelNamespaces {
				if strings.EqualFold(namespace, managed) {
					return diagnostic.Diagnostic{}, false
				}
			}
			key = namespace + "__" + label
			if !strings.EqualFold(namespace, typ.Namespace) && !semaHasLabelsOf(model.state.base.customLabelNames, namespace) {
				undeclared = namespace
			}
		}
	}
	if model.state.base.customLabelNames[normalizeName(key)] {
		return diagnostic.Diagnostic{}, false
	}
	// Before 50.0 the project's own label answers under any prefix, as in 0.5.4.
	if !newRefusals(typ) && model.state.base.customLabelNames[normalizeName(label)] {
		return diagnostic.Diagnostic{}, false
	}
	message := "External string does not exist: " + label
	end := start + max(1, len(name))
	if at, last, found := semaIRNameSpan(source, start, name); found {
		start, end = at, last
	}
	return diagnostic.Diagnostic{
		Severity:      diagnostic.Error,
		Code:          "GLADESEMA013",
		Message:       message + semaUndeclaredLabelPackage(undeclared),
		NativeMessage: message,
		File:          typ.File,
		Range:         semaRange(source, start, end),
	}, true
}

// The local message names the ways out that also give a test the label's text.
// project.externalNamespaces does not: it only lets the code compile.
func semaUndeclaredLabelPackage(namespace string) string {
	if namespace == "" {
		return ""
	}
	return ". To read a label of package " + namespace + ", add the source of the package, or an artifact built from it, to project.managedPackageDependencies in glade.yml. If this project is the package, set \"namespace\": \"" + namespace + "\" in sfdx-project.json"
}

func semaHasLabelsOf(names map[string]bool, namespace string) bool {
	prefix := normalizeName(namespace + "__")
	for name := range names {
		if strings.HasPrefix(name, prefix) {
			return true
		}
	}
	return false
}
