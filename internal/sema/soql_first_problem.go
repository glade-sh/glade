package sema

import (
	"cmp"
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/soql"
)

// soqlCheckOrder collects the column problems of one static query by clause.
// The native query compiler stops at the first problem, and it resolves the
// SELECT list left to right (child queries and TYPEOF branches in place), then
// the parent relationships in WHERE, then GROUP BY, ORDER BY, WHERE subqueries, WHERE and HAVING.
//
// NATIVE soql_query_problem internal/apextest/testdata/conformance/soql_query_problem/deploy.tsv deploy 50.0, 62.0, 68.0
type soqlCheckOrder struct {
	selected []soqlSelectProblem

	grouped, sorted, semiJoins, filtered, having []diagnostic.Diagnostic
}

type soqlSelectProblem struct {
	offset  int
	problem diagnostic.Diagnostic
}

func (o *soqlCheckOrder) selectAt(offset int, problems []diagnostic.Diagnostic) {
	for _, problem := range problems {
		o.selected = append(o.selected, soqlSelectProblem{offset: offset, problem: problem})
	}
}

// first returns the one problem native reports, or nothing.
func (o *soqlCheckOrder) first() []diagnostic.Diagnostic {
	if len(o.selected) > 0 {
		first := slices.MinFunc(o.selected, func(a, b soqlSelectProblem) int { return a.offset - b.offset })
		return []diagnostic.Diagnostic{first.problem}
	}
	// WHERE paths join their parents before any later clause resolves a column.
	for _, problem := range o.filtered {
		if problem.Code == "GLADESEMA_QUERY_RELATIONSHIP" {
			return []diagnostic.Diagnostic{problem}
		}
	}
	for _, clause := range [][]diagnostic.Diagnostic{o.grouped, o.sorted, o.semiJoins, o.filtered, o.having} {
		if len(clause) > 0 {
			return clause[:1]
		}
	}
	return nil
}

// anonymousQueryProblems returns the problems of one query of anonymous Apex in
// native order: the select list, its child queries and TYPEOF branches, the
// names of every semi-join and then their field types, and the other clauses.
//
// NATIVE soql_access_mode_order/org.tsv aSemiAfterWhere, aJoinTypeSecond anonymous 50.0-68.0
func (c querySemanticsChecker) anonymousQueryProblems(objectName string, query soql.Query, order soqlCheckOrder, ctx queryTextContext, cursor int, aggregateAliases map[string]bool) []diagnostic.Diagnostic {
	var problems []diagnostic.Diagnostic
	for _, item := range order.selected {
		problems = append(problems, item.problem)
	}
	later := slices.Concat(order.grouped, order.sorted, order.filtered, order.having)
	joins, ok := soql.SemiJoins(query.Where)
	if !ok || len(later) < 2 {
		return append(problems, later...)
	}
	structure := c.checkSOQLCondition(objectName, joins, ctx, cursor, aggregateAliases)
	phases := [][]diagnostic.Diagnostic{
		slices.DeleteFunc(slices.Clone(structure), func(item diagnostic.Diagnostic) bool { return item.Message != soql.SemiJoinSameObjectMessage }),
		c.semiJoinNameDiagnostics(joins, ctx, cursor),
		structure,
	}
	phase := func(item diagnostic.Diagnostic) int {
		for i, list := range phases {
			if slices.ContainsFunc(list, func(join diagnostic.Diagnostic) bool {
				return join.Message == item.Message && join.Range != nil && item.Range != nil && *join.Range == *item.Range
			}) {
				return i
			}
		}
		return len(phases)
	}
	slices.SortStableFunc(later, func(a, b diagnostic.Diagnostic) int { return phase(a) - phase(b) })
	return append(problems, later...)
}

// deployedQueryProblem gives a query problem its deployment text and position:
// the excerpt of the printed query, and the opening bracket in the source.
func (c querySemanticsChecker) deployedQueryProblem(ctx queryTextContext, item diagnostic.Diagnostic, offset int, message string) diagnostic.Diagnostic {
	if c.anonymousRoute || offset < 0 || item.NativeMessage != "" {
		return item
	}
	item.NativeMessage = nativeQueryProblemText(ctx.queryText, cmp.Or(ctx.writtenQuery, ctx.queryText), offset, message)
	item.NativePosition = new(ctx.locator.position(ctx.openingBracket))
	return item
}

// staticQueryProblems merges the problems of one static query with those of
// its binds. An undeclared bind variable stops the query compiler before it
// resolves a column, and a column problem stops it before it compares bind
// types. NATIVE soql_query_problem.
func staticQueryProblems(columns, undeclaredBinds, bindTypes []diagnostic.Diagnostic) []diagnostic.Diagnostic {
	failed := func(items []diagnostic.Diagnostic) bool {
		return slices.ContainsFunc(items, func(item diagnostic.Diagnostic) bool { return item.Severity == diagnostic.Error })
	}
	switch {
	case failed(undeclaredBinds):
		return undeclaredBinds
	case failed(columns):
		return columns
	default:
		return slices.Concat(columns, undeclaredBinds, bindTypes)
	}
}

// deployedQueryMessage is deployedQueryProblem for the problems native reports
// without an excerpt, such as a TYPEOF branch column.
func (c querySemanticsChecker) deployedQueryMessage(ctx queryTextContext, item diagnostic.Diagnostic) diagnostic.Diagnostic {
	if !c.anonymousRoute && item.NativeMessage == "" {
		item.NativeMessage = item.Message
		item.NativePosition = new(ctx.locator.position(ctx.openingBracket))
	}
	return item
}

// groupedSelectionProblem renames the missing-column problem of a selected
// column in a grouped or aggregate query: native reports "Invalid field".
func (c querySemanticsChecker) groupedSelectionProblem(ctx queryTextContext, query soql.Query, field string, offset int, problems []diagnostic.Diagnostic) []diagnostic.Diagnostic {
	if len(query.Aggregates)+len(query.GroupBy) == 0 {
		return problems
	}
	return c.selectionProblem(ctx, field, offset, problems)
}

// selectionProblem renames the missing-column problem of a selected column
// that is part of an expression.
func (c querySemanticsChecker) selectionProblem(ctx queryTextContext, field string, offset int, problems []diagnostic.Diagnostic) []diagnostic.Diagnostic {
	if c.anonymousRoute || len(problems) != 1 || problems[0].Code != "GLADESEMA_QUERY_FIELD" {
		return problems
	}
	item := problems[0]
	item.NativeMessage = ""
	return []diagnostic.Diagnostic{c.deployedQueryProblem(ctx, item, offset, "Invalid field: '"+semaSOQLFieldReference(field)+"'")}
}

// functionColumn returns the context and the offset of a column inside a query
// function that is written at or after start. Native points at the column.
func (ctx queryTextContext) functionColumn(column string, start int) (queryTextContext, int) {
	offset := findQueryIdentifier(ctx.queryText, column, start)
	ctx.fieldStart, ctx.fieldEnd = offset, offset+len(column)
	return ctx, offset
}

// withheldPathProblem rejects a path through a field the target org lacks:
// its relationship name (Parent__r for Parent__c) or the last field.
func (c querySemanticsChecker) withheldPathProblem(objectName, path string, ctx queryTextContext, cursor int) (diagnostic.Diagnostic, bool) {
	parts := strings.Split(path, ".")
	if len(parts) < 2 || c.anonymousRoute {
		return diagnostic.Diagnostic{}, false
	}
	offset := findQueryIdentifier(ctx.queryText, path, cursor)
	if c.apiNamesMatch(parts[0], objectName) {
		parts = parts[1:]
	}
	current := objectName
	for _, name := range parts[:len(parts)-1] {
		field := name
		if prefix, custom := strings.CutSuffix(name, "__r"); custom {
			field = prefix + "__c"
		}
		if c.queryFieldWithheld(current, field) {
			message := soql.MissingRelationshipMessage(name, "field path")
			item := ctx.nativeSOQLDiagnostic("GLADESEMA_QUERY_RELATIONSHIP", message, path, offset, true)
			return c.deployedQueryProblem(ctx, item, offset, message), true
		}
		_, target, ok := c.relationshipField(current, name)
		if !ok {
			return diagnostic.Diagnostic{}, false
		}
		current = target
	}
	leaf := parts[len(parts)-1]
	if !c.queryFieldWithheld(current, leaf) {
		return diagnostic.Diagnostic{}, false
	}
	message := soql.MissingColumnMessage(leaf, current)
	item := ctx.nativeSOQLDiagnostic("GLADESEMA_QUERY_FIELD", message, path, offset, true)
	return c.deployedQueryProblem(ctx, item, offset, message), true
}

// unresolvedNameProblems returns the undeclared bind or missing column of a
// query that also breaks an aggregate or grouping rule: native resolves the
// names of every clause first.
func (c querySemanticsChecker) unresolvedNameProblems(query soql.Query, ctx queryTextContext, bindings map[string]string) []diagnostic.Diagnostic {
	if undeclared := inlineQueryBindDiagnostics(ctx, bindings, c.isKnownType, false); len(undeclared) > 0 {
		return undeclared
	}
	return slices.DeleteFunc(c.checkSOQLQuery(query, query.Object, ctx, 0, nil, true), func(item diagnostic.Diagnostic) bool {
		return item.NativePosition == nil || item.Code != "GLADESEMA_QUERY_FIELD" && item.Code != "GLADESEMA_QUERY_RELATIONSHIP"
	})
}
