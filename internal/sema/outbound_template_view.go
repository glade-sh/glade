package sema

import (
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/vm"
)

// The compiler knows the stock engagement template view from API 63.0, with
// the fields of its describe (outbound_template_stock_view_inline/org.tsv and
// outbound_template_stock_view_static/org.tsv).
const outboundTemplateViewName = storage.OutboundTemplateViewName

func isOutboundTemplateView(name string) bool {
	return strings.EqualFold(name, outboundTemplateViewName)
}

// outboundTemplateView reports a query of the view in source that sees it.
func (c querySemanticsChecker) outboundTemplateView(objectName string) bool {
	object, ok := c.knownObject(normalizeName(objectName))
	return ok && isOutboundTemplateView(object.Name) && !object.Partial
}

// semaOutboundTemplateViewTokenMiss reports a field token of the view that
// names no field of it, such as OutboundEngagementTmplView.Name.
func semaOutboundTemplateViewTokenMiss(root, field string, model *semaTypeMemberView) (string, bool) {
	if !isOutboundTemplateView(root) || strings.Contains(field, ".") || strings.EqualFold(field, "SObjectType") || strings.EqualFold(field, "fields") || strings.EqualFold(field, "class") {
		return "", false
	}
	members, ok := model.lookupName(root)
	if !ok || !members.sobject || !members.completeSchemaSObject {
		return "", false
	}
	_, known := members.fields[normalizeName(field)]
	return field, !known
}

// semaOutboundTemplateViewOperand reports a DML operand of the view's type or
// of a list of it.
func semaOutboundTemplateViewOperand(operandType string, model *semaTypeMemberView) bool {
	members, _, ok := semaLookupTypeMembers(model, semaDMLObjectType(operandType))
	return ok && members.sobject && members.completeSchemaSObject && isOutboundTemplateView(members.name)
}

// semaOutboundTemplateViewDMLMessage is the compile error of a DML statement
// or Database method on the view. The rows show insert, update and delete.
func semaOutboundTemplateViewDMLMessage(operation string) string {
	return "DML operation " + strings.ToUpper(operation[:1]) + strings.ToLower(operation[1:]) + " not allowed on " + outboundTemplateViewName
}

// outboundTemplateViewAtAPI reports whether source of this API sees the view.
func outboundTemplateViewAtAPI(version string) bool {
	return (apexversion.Range{Since: 63, Until: 69}).Allows(version)
}

// withOutboundTemplateView adds the view to the analyzed objects. It returns
// the index unchanged for an org shape without a native row and for a project
// that has a type or an object of that name: there the name keeps its answer.
func withOutboundTemplateView(index typesys.Index) typesys.Index {
	if !vm.CapturedTemplateViewOrg(index.OrgShapeFeatures) ||
		slices.ContainsFunc(index.Objects, func(object schema.Object) bool {
			return isOutboundTemplateView(object.Name)
		}) ||
		slices.ContainsFunc(index.Types, func(typ typesys.TypeSymbol) bool {
			return isOutboundTemplateView(shortNestedTypeName(typ.Name))
		}) {
		return index
	}
	index.Objects = append(slices.Clip(index.Objects), schema.Object{
		Name: outboundTemplateViewName, FieldsComplete: true, CompleteSnapshot: true, Triggerable: new(bool),
		Fields: semaSchemaFieldsFromStandardDefinition(storage.OutboundTemplateViewDefinition()),
	})
	return index
}

// prepareProjectIndex prepares the index and adds the view when the project's
// own source names it and every source that does has an API that knows it. One
// analysis has one set of objects, so a project that also names the view in
// older source keeps the unknown type in all of it.
func prepareProjectIndex(index typesys.Index, sources *semaSources) typesys.Index {
	index = prepareAnalysisIndexWithSources(index, sources)
	if vm.CapturedTemplateViewOrg(index.OrgShapeFeatures) && outboundTemplateViewNamed(index, sources) {
		index = withOutboundTemplateView(index)
	}
	return index
}

func outboundTemplateViewNamed(index typesys.Index, sources *semaSources) bool {
	named := false
	for _, typ := range index.Types {
		if skipProjectDiagnosticType(typ) || typ.File == "" || typ.NestingDepth > 0 {
			continue
		}
		if source, ok := sources.normalizedForType(typ); ok && namesOutboundTemplateView(source) {
			if !outboundTemplateViewAtAPI(typ.EffectiveAPIVersion) {
				return false
			}
			named = true
		}
	}
	for _, trigger := range index.Triggers {
		if trigger.Dependency || trigger.File == "" {
			continue
		}
		if source, ok := sources.normalizedForTrigger(trigger); ok && namesOutboundTemplateView(source) {
			if !outboundTemplateViewAtAPI(trigger.EffectiveAPIVersion) {
				return false
			}
			named = true
		}
	}
	return named
}

// namesOutboundTemplateView reports whether code outside comments and strings
// names the view.
func namesOutboundTemplateView(source string) bool {
	const name = outboundTemplateViewName
	part := func(i int) bool {
		return i >= 0 && i < len(source) && source[i] != '.' && isSemaIdentifierChar(source[i])
	}
	var facts *sourceFacts
	for at := 0; at+len(name) <= len(source); at++ {
		if c := source[at]; c != 'O' && c != 'o' || !strings.EqualFold(source[at:at+len(name)], name) {
			continue
		}
		if part(at-1) || part(at+len(name)) {
			continue
		}
		if facts == nil {
			facts = newSourceFacts(source)
		}
		if facts.containsCode(at) {
			return true
		}
	}
	return false
}
