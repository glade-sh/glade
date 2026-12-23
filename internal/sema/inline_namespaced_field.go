package sema

import (
	"strings"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/soql"
	"github.com/glade-sh/glade/internal/storage"
)

// Read the declared schema before source inference can supply placeholder fields.
func completeQueryFieldSnapshots(snapshotObjects []schema.Object) map[string][]schema.Field {
	var snapshots map[string][]schema.Field
	for _, object := range snapshotObjects {
		if object.HasCompleteFieldSnapshot() {
			if snapshots == nil {
				snapshots = make(map[string][]schema.Field)
			}
			snapshots[normalizeName(object.Name)] = nil
		}
	}
	if len(snapshots) == 0 {
		return nil
	}
	for _, object := range snapshotObjects {
		key := normalizeName(object.Name)
		if fields, complete := snapshots[key]; complete {
			snapshots[key] = append(fields, object.Fields...)
		}
		if key != "activity" {
			continue
		}
		// Concrete activity objects inherit declarations made on Activity.
		for _, target := range schema.ActivityFieldObjects {
			targetKey := normalizeName(target)
			if fields, complete := snapshots[targetKey]; complete {
				snapshots[targetKey] = append(fields, object.Fields...)
			}
		}
	}
	return snapshots
}

func (c querySemanticsChecker) missingInlineNamespacedField(object, path string, ctx queryTextContext, cursor int) (diagnostic.Diagnostic, bool) {
	if len(c.completeFieldSnapshots) == 0 {
		return diagnostic.Diagnostic{}, false
	}
	parts := strings.Split(path, ".")
	field := parts[len(parts)-1]
	if !storage.IsNamespacedCustomFieldName(field) {
		return diagnostic.Diagnostic{}, false
	}
	if len(parts) > 1 && c.apiNamesMatch(parts[0], object) {
		parts = parts[1:]
	}
	parentHops := len(parts) - 1
	// The regular query checker reports an overlong relationship path
	// before validating its leaf.
	if parentHops > maxSOQLParentHops {
		return diagnostic.Diagnostic{}, false
	}
	for _, relationship := range parts[:parentHops] {
		lookup, target, found := c.relationshipField(object, relationship)
		if !found || len(lookup.ReferenceTo) != 1 {
			return diagnostic.Diagnostic{}, false
		}
		object = target
	}
	shape, found := c.object(object)
	if !found {
		return diagnostic.Diagnostic{}, false
	}
	fields, complete := c.completeFieldSnapshots[normalizeName(shape.Name)]
	if !complete {
		return diagnostic.Diagnostic{}, false
	}
	local := storage.StripNamespaceToken(c.namespace, field)
	for _, declared := range fields {
		if strings.EqualFold(declared.Name, field) || strings.EqualFold(declared.Name, local) {
			return diagnostic.Diagnostic{}, false
		}
	}
	offset := ctx.queryIdentifierInCode(path, cursor)
	message := soql.MissingColumnMessage(field, shape.Name)
	if parentHops == maxSOQLParentHops {
		// Native uses the same column as the relationship-depth diagnostic.
		return ctx.nativeSOQLDiagnostic("GLADESEMA_QUERY_FIELD", message, path, offset, true), true
	}
	if offset < 0 {
		return ctx.diagnostic("GLADESEMA_QUERY_FIELD", message, path, offset), true
	}
	return ctx.nativeSOQLDiagnosticAtColumn("GLADESEMA_QUERY_FIELD", message, path, offset, offset+1), true
}

func (ctx queryTextContext) queryIdentifierInCode(ident string, start int) int {
	source := ctx.queryText
	for i := max(0, start); i+len(ident) <= len(source); i++ {
		end := i + len(ident)
		if (i > 0 && isQueryIdentPart(source[i-1])) || (end < len(source) && isQueryIdentPart(source[end])) {
			continue
		}
		if ctx.codeSpans.contains(ctx.queryOffset+i) && strings.EqualFold(source[i:end], ident) {
			return i
		}
	}
	return -1
}
