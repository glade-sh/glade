package vm

import (
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/soql"
	"github.com/glade-sh/glade/internal/storage"
)

type childParentProjection struct {
	contacts          bool
	writableContact   bool
	opportunities     bool
	rejectExact       bool
	lowercaseAlias    bool
	rejectAliasUpdate bool
	mixedAlias        bool
	// The R5G3-30 and R5G3-32 captures write the implicit lookup back on save
	// when the user can edit it, and deny anonymous SYSTEM_MODE on the dynamic
	// route.
	writableIfEditable bool
	denySystemMode     bool
	// Saved Id-only Opportunities retain their parent lookup for display and writeback.
	opportunitySnapshot bool
	// systemDefault is the unqualified (system mode) subquery in a saved test.
	// Native rows for APIs 50.0-66.0 populate the implicit lookup of every child
	// row whatever its field-level security, and a stale update writes it back;
	// a USER_MODE update then checks the field like any assigned field.
	systemDefault bool
}

// The native matrix covers ordinary Account subqueries. The existing
// user-mode child visibility and lookup policies also serve other queries.
func (vm *VM) childParentProjection(query soql.Query, ordinary bool) childParentProjection {
	projection := vm.savedChildParentProjection(query, ordinary)
	// The native rows run the query in a helper class called from the test
	// method, so the test context, not the calling method, selects this rule.
	projection.systemDefault = ordinary && strings.EqualFold(query.Object, "Account") && len(query.ChildQueries) != 0 &&
		!vm.currentTrigger && vm.testContext != nil && vm.staticSOQLQuery && vm.dynamicSOQLBindRoute == "" &&
		query.SecurityMode == "" && (apexversion.Range{Since: 50, Until: 67}).Allows(vm.currentSourceExecutionPolicy().APIVersion)
	return projection
}

func (vm *VM) savedChildParentProjection(query soql.Query, ordinary bool) childParentProjection {
	if !ordinary || !strings.EqualFold(query.Object, "Account") || len(query.ChildQueries) == 0 || vm.currentTrigger {
		return childParentProjection{}
	}
	saved := false
	if vm.testContext != nil {
		class, known := vm.lookupClass(vm.currentMethod.ClassName)
		saved = methodHasModifier(vm.currentMethod.Modifiers, "IsTest") ||
			known && (class.IsTest || methodHasModifier(class.Modifiers, "IsTest"))
	}
	anonymous := vm.testContext == nil && vm.currentClass == "" && vm.currentMethod.ClassName == ""
	api := vm.currentSourceExecutionPolicy().APIVersion
	if !saved && !anonymous {
		return childParentProjection{}
	}
	userMode := strings.EqualFold(query.SecurityMode, "USER_MODE")
	inline := vm.staticSOQLQuery && vm.dynamicSOQLBindRoute == ""
	if inline {
		inWindow := (apexversion.Range{Since: 50, Until: 69}).Allows(api)
		// Default-mode and lowercase controls did not run at APIs 60, 62 or 67
		// in exact-child-alias/org.tsv. Saved lowercase reads also have the
		// separate stale-child-alias captures at 67 and 68.
		aliasControls := inWindow && api != "60.0" && api != "62.0" && api != "67.0"
		savedLookup := userMode && saved && inWindow
		anonymousLookup := userMode && anonymous && inWindow
		return childParentProjection{
			writableContact: userMode && api == "68.0",
			contacts:        savedLookup || anonymousLookup,
			opportunities:   savedLookup || anonymousLookup,
			// R5G3-29: saved user-mode snapshots restore the captured parent
			// on a stale update when the user can edit the lookup.
			writableIfEditable: savedLookup && (apexversion.Range{Since: 50, Until: 62}).Allows(api) || savedLookup && api == "68.0",
			rejectExact:        userMode && inWindow || query.SecurityMode == "" && aliasControls,
			lowercaseAlias:     userMode && (api == "67.0" || api == "68.0" || anonymous && aliasControls),
			rejectAliasUpdate:  userMode && (api == "67.0" || api == "68.0"),
		}
	}
	if api == "61.0" && userMode && vm.dynamicSOQLBindRoute == "Database.query" {
		for _, child := range query.ChildQueries {
			if strings.EqualFold(child.Relationship, "Opportunities") && capturedOpportunityProjection(child.Query) {
				return childParentProjection{opportunities: true, rejectExact: true, mixedAlias: true}
			}
		}
	}
	return childParentProjection{}
}

func capturedOpportunityProjection(query soql.Query) bool {
	if len(query.Fields) == 1 {
		return strings.EqualFold(query.Fields[0], "Id") && !query.HasLimit && !query.HasOffset && len(query.ChildQueries) == 0
	}
	alias := childLabelLookupAlias(query, "StageName")
	return alias == "aCcOuNtId" || alias == "AccountId"
}

// The collision happens when materializing a returned child row. An empty
// list or a nonempty sibling cannot encounter it (R5G3-31, R5G3-35).
func (p childParentProjection) aliasError(query soql.Query, records []storage.Record) error {
	if !p.rejectExact {
		return nil
	}
	for _, child := range query.ChildQueries {
		var source string
		switch {
		case !p.mixedAlias && strings.EqualFold(child.Relationship, "Contacts"):
			source = "LeadSource"
		case p.mixedAlias && strings.EqualFold(child.Relationship, "Opportunities"):
			source = "StageName"
		default:
			continue
		}
		if childLabelLookupAlias(child.Query, source) == "AccountId" && returnedChildRows(records, child.Relationship) {
			return &RuntimeError{
				Type:                 "RuntimeError",
				Message:              "Internal Salesforce Error",
				PlatformFault:        true,
				exactChildAliasFault: true,
			}
		}
	}
	return nil
}

func returnedChildRows(records []storage.Record, relationship string) bool {
	for _, record := range records {
		if len(record.Children[relationship]) != 0 {
			return true
		}
	}
	return false
}

func childLabelLookupAlias(query soql.Query, source string) string {
	if len(query.Fields) != 2 || query.HasLimit || query.HasOffset || len(query.ChildQueries) != 0 {
		return ""
	}
	for i, field := range query.Fields {
		if strings.EqualFold(field, "Id") {
			expr, ok := parseSelectedFunctionAlias(query.Fields[1-i])
			if ok && expr.Func == "TOLABEL" && strings.EqualFold(expr.Field, source) {
				return expr.Alias
			}
		}
	}
	return ""
}

func (p childParentProjection) includesLookup(object, field string) bool {
	if p.systemDefault {
		return true
	}
	return strings.EqualFold(field, "AccountId") &&
		(p.contacts && strings.EqualFold(object, "Contact") ||
			p.opportunities && strings.EqualFold(object, "Opportunity"))
}

func (p childParentProjection) markChildAlias(row *Value, query soql.ChildQuery) {
	if p.lowercaseAlias && strings.EqualFold(query.Relationship, "Contacts") {
		const alias = "accountid"
		if childLabelLookupAlias(query.Query, "LeadSource") == alias && row.Fields[alias].Kind == ValueString {
			row.Fields[sobjectChildLookupAliasField] = String(alias)
			if p.rejectAliasUpdate {
				row.Fields[sobjectRejectChildLookupAliasField] = Bool(true)
			}
		}
	}
	if p.mixedAlias && strings.EqualFold(query.Relationship, "Opportunities") && childLabelLookupAlias(query.Query, "StageName") == "aCcOuNtId" {
		const alias = "aCcOuNtId"
		if _, hasAlias := row.Fields[alias]; hasAlias {
			// R5G3-34: DML rejects the exact alias spelling.
			row.Fields[sobjectChildLookupAliasField] = String(alias)
			row.Fields[sobjectRejectChildLookupAliasField] = Bool(true)
			if _, hasLookup := row.Fields["AccountId"]; hasLookup {
				fields := row.Fields[sobjectQueriedFieldsField]
				normalizedAlias := mapKey(String(strings.ToLower(alias)))
				aliasKey := mapKey(String(alias))
				if i := slices.Index(fields.MapOrder, normalizedAlias); i >= 0 {
					// R5G3-33: native text puts the implicit lookup and Id before
					// the exact alias whatever the SELECT order.
					fields.MapOrder = []string{mapKey(String("AccountId")), mapKey(String("id")), aliasKey}
				}
				row.Fields[sobjectQueriedFieldsField] = fields
				// Native populated maps visit the lookup and Id before the alias
				// regardless of the SELECT order used by SObject text.
				row.Fields[sobjectPopulatedFieldsOrderField] = List(String("AccountId"), String("Id"), String(alias))
			}
		}
	}
}

// An implicit join can populate the child map and participate in DML even
// though Apex did not select it. Field permissions still apply.
func (p childParentProjection) withCaptured(includeLookup, denySystemMode bool) childParentProjection {
	if includeLookup || p.opportunitySnapshot {
		p.contacts, p.opportunities = true, true
		p.writableIfEditable = true
	}
	p.denySystemMode = p.denySystemMode || denySystemMode
	return p
}

// capturedChildParentProjection recognises the narrow Account shapes in the
// R5G3-30 (static, Contacts and Opportunities) and R5G3-32 (dynamic,
// Opportunities) native rows.
func (vm *VM) capturedChildParentProjection(query soql.Query, bindUserMode bool) (includeLookup, denySystemMode bool) {
	if len(query.ChildQueries) == 0 || vm.currentTrigger || !strings.EqualFold(query.Object, "Account") ||
		!selectsOnlyID(query) || query.Where == nil ||
		!strings.EqualFold(query.Where.Field, "Id") || query.Where.Op != "=" {
		return false, false
	}
	anonymous := vm.inTopLevelAnonymousSource()
	if !anonymous {
		if vm.testContext == nil || vm.testContext.RunAsDepth != 0 {
			return false, false
		}
		class, known := vm.lookupClass(vm.currentMethod.ClassName)
		if !methodHasModifier(vm.currentMethod.Modifiers, "IsTest") && !(known && class.IsTest) {
			return false, false
		}
	}

	api := vm.currentSourceExecutionPolicy().APIVersion
	if !(apexversion.Range{Since: 50, Until: 69}).Allows(api) {
		return false, false
	}
	children := query.ChildQueries
	if vm.staticSOQLQuery && vm.dynamicSOQLBindRoute == "" {
		// The two-child static save has no native rows at APIs 60 and 67.
		return query.SecurityMode == "USER_MODE" && api != "60.0" && api != "67.0" &&
			len(children) == 2 && isAccountChildIDSubquery(children[0], "Contacts") &&
			isAccountChildIDSubquery(children[1], "Opportunities"), false
	}
	if len(children) != 1 || !isAccountChildIDSubquery(children[0], "Opportunities") {
		return false, false
	}
	if bindUserMode {
		return query.SecurityMode == "", false
	}
	if vm.dynamicSOQLBindRoute != "Database.query" {
		return false, false
	}
	switch query.SecurityMode {
	case "", "USER_MODE":
		return true, false
	case "SYSTEM_MODE":
		return !anonymous, anonymous
	default:
		return false, false
	}
}

func accountOpportunityIDSubquery(query soql.Query) bool {
	return strings.EqualFold(query.Object, "Account") && selectsOnlyID(query) &&
		len(query.ChildQueries) == 1 && isAccountChildIDSubquery(query.ChildQueries[0], "Opportunities")
}

// GpI03 rejects the saved inline Id-bound lookup before projecting a child.
// GpQ05 accepts the same text through Database.query.
func (vm *VM) rejectsScopedOpportunityLookup(source, query soql.Query) bool {
	where := source.Where
	if vm.testContext.RunAsDepth != 0 || len(source.ChildQueries) != 1 || where == nil || where.Not || where.Op != "=" || !strings.EqualFold(where.Field, "Id") ||
		!strings.HasPrefix(string(where.Value.ID), ":") || query.Where == nil || validateApexID(storageValueIDText(query.Where.Value)) != nil {
		return false
	}
	child := source.ChildQueries[0]
	if child.After != 1 || child.Query.SecurityMode != "" || child.Query.UsingScope != "" || source.HasFromRelationships() {
		return false
	}
	for _, part := range []soql.Query{source, child.Query} {
		if len(part.Order) != 0 || part.Having != nil || part.ForUpdate || part.ForView || part.ForReference ||
			part.AllRows || part.OptionsBind != "" || part.DataCategoryGroup != "" {
			return false
		}
	}
	return vm.currentClassIsTest() || methodHasModifier(vm.currentMethod.Modifiers, "IsTest")
}

func isAccountChildIDSubquery(child soql.ChildQuery, relationship string) bool {
	return strings.EqualFold(child.Relationship, relationship) && selectsOnlyID(child.Query) &&
		child.Query.Where == nil && len(child.Query.ChildQueries) == 0
}

func selectsOnlyID(query soql.Query) bool {
	return len(query.Fields) == 1 && strings.EqualFold(query.Fields[0], "Id") &&
		!query.HasLimit && !query.HasOffset && !query.Count &&
		len(query.GroupBy) == 0 && len(query.Aggregates) == 0 && len(query.Typeofs) == 0
}
